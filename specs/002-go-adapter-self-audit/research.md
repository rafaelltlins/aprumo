# Research: Go Adapter and Self-Audit

Decisions for [spec.md](spec.md). Decisions of spec 001 ([../001-minimal-audit-cli/research.md](../001-minimal-audit-cli/research.md))
still hold unless a decision below replaces them.

## R1. Where the new code lives

- **Decision**: a language adapter `internal/golang` (sibling of `internal/dotnet`) implements
  `core.TestSource`; a result reader `internal/results/gotest` (sibling of `trx` and `junit`)
  reads the Go JSON stream and is called by the existing `internal/results.Source`.
- **Rationale**: Constitution V: a new audited language is an adapter behind the existing ports.
  The package cannot be named `go` (a keyword); `golang` mirrors `dotnet`.
- **Alternatives considered**: one `internal/golang` package that also reads results (mixes the
  "tests" and "results" ports, and the result side is already format-based, not language-based).

## R2. Reading Go source

- **Decision**: parse each `_test.go` file with the standard library (`go/parser.ParseFile` with
  `ParseComments | SkipObjectResolution`) and walk the top-level declarations of the `*ast.File`.
  Build constraints (`//go:build`) are not evaluated: every `_test.go` file is scanned.
- **Rationale**: the official parser is exact (no home-made lexer as for C#), deterministic and in
  the standard library (only stdlib + YAML are allowed). Evaluating build constraints would make
  the test list depend on the OS running Aprumo, breaking Principle I. A test excluded by a
  constraint simply has no result, which the task rule already reports.
- **Alternatives considered**: `go/packages` or running `go list` (runs the Go toolchain,
  violates Principle II and needs Go installed); regex scanning (fragile with comments and
  strings).
- **Parse errors**: an input error (exit 2) naming `file:line:col`.

## R3. What counts as a Go test (FR-001)

- **Decision**: a top-level function declaration with no receiver and no type parameters whose
  name is `Test` or `Test` followed by a character that is not a lower-case letter, with exactly
  one parameter of type `*T` from package `testing` and no results. The parameter type is
  `*<name>.T`, where `<name>` is the file's local name for the `"testing"` import (`testing`, or
  its alias); with a dot-import of `"testing"`, `*T`.
- **Rationale**: the same rule `go test` uses, so Aprumo and the Go tool agree on what a test is.
  `TestMain(m *testing.M)`, benchmarks (`*testing.B`), fuzz targets (`*testing.F`) and examples are
  not tests (spec Assumptions).
- **Alternatives considered**: name-only check (would treat `TestMain` and helpers named
  `TestHelper(x int)` as tests).

## R4. Link syntax in Go (FR-002, FR-003)

- **Decision**:
  - Only the **doc comment** of a declaration counts: the `//` comment group that ends on the line
    right above it (`ast.FuncDecl.Doc`). A comment separated by a blank line, a comment inside a
    body, and `/* */` block comments are not links.
  - In that group, each line whose text (after `//` and spaces) starts with `Spec:` is one link;
    the value is the rest of the line, trimmed. `Spec:` is case-sensitive. One value per line:
    `// Spec: 001/FR-001, 001/FR-002` is one malformed link.
  - Values are checked with the same pattern as .NET (`^(\d{3,}|\d{8}-\d{6})/(FR-\d{3,})$`); the
    pattern and the `Link` construction move from `internal/dotnet` to `internal/core` so both
    adapters share them.
  - A `Spec:` line in the doc comment of anything that is not a test (another function, a
    benchmark, `TestMain`, a type, a variable or constant, the package clause) is an input error:
    `path:line: "// Spec:" is on <name>, which is not a test function`.
- **Rationale**: matches the form Aprumo's own tests already use (spec 001, R15: `// Spec:` lines
  right above the function), and mirrors the .NET rule that a misplaced `Spec` is an error rather
  than a silent non-link.
- **Alternatives considered**: a structured call inside the test (`aprumo.Spec(t, "001/FR-003")`,
  needs a runtime dependency in audited projects); struct tags or build tags (no place for them on
  functions).

## R5. Modules, packages and test identity (FR-004, FR-005)

- **Decision**:
  - **Modules**: every `go.mod` file found by the repository walk, outside directories the Go tool
    ignores (`testdata`, `vendor`, `.`/`_` directories). The module path is read from
    its `module` directive (first `module <path>` line, `//` comments stripped, quoted paths
    accepted). A `go.mod` without a module directive is an input error. `go.work` is ignored.
  - **Packages of a module**: the module directory and its subdirectories, skipping
    `testdata`, `vendor`, directories whose name starts with `.` or `_` (the Go tool ignores
    them too), directories that hold another `go.mod` (they are their own module), the directories
    of spec 001 (`.git`, `bin`, `obj`, `node_modules`) and excluded paths (R11).
  - **Import path** = module path, plus `/` and the directory relative to the module root (none for
    the root).
  - **Test identity** = import path + `.` + function name, e.g.
    `github.com/rafaelltlins/aprumo/internal/rules.TestUncoveredRequirement`. Tests of an external
    test package (`package foo_test`) get the import path of the directory, which is the
    `Package` value `go test -json` reports for them, so tests and results match.
  - Two functions with the same identity (internal and external test package of one directory)
    are merged into one test, as .NET merges partial classes.
- **Rationale**: the identity equals what both result formats carry (JSON `Package` + `Test`;
  JUnit `classname` = package, `name` = test), so no mapping table is needed.
- **Alternatives considered**: `golang.org/x/mod/modfile` to parse `go.mod` (third-party
  dependency, not allowed; the `module` line is all Aprumo needs); identity without the module path
  (collides between packages with the same name).

## R6. Go JSON result stream (FR-006, FR-007)

- **Decision**: `internal/results/gotest` reads the line-by-line stream of `go test -json`
  (`test2json` events). For each line:
  - a line whose first non-space character is not `{` is ignored (plain text, for example when
    stderr was redirected into the file);
  - a line starting with `{` is decoded as an event `{Action, Package, Test}`; a line that does
    not decode is an input error `path:line: ...` (a corrupt stream);
  - events without `Test` (package and build events) and actions other than `run`, `pass`, `fail`
    and `skip` (`output`, `pause`, `cont`, `bench`, `start`, build events) are ignored.
  - Each `pass`, `fail` or `skip` event gives one `TestResult`: name = `Package` + `.` + the part of
    `Test` before the first `/` (a subtest counts toward its top-level test), outcome passed,
    failed or skipped.
  - A test or subtest with a `run` event and no `pass`/`fail`/`skip` (a panic or timeout cut the
    run) gives one result with outcome `other` (not passed).
  - Encoding: UTF-8 with or without BOM, or UTF-16 with a BOM (what Windows PowerShell 5.1 writes
    with `>`); CRLF accepted.
- **Rationale**: `go test -json` is the only machine-readable result format the Go toolchain
  writes by itself; JUnit for Go needs third-party tools (`gotestsum`, `go-junit-report`). The
  constitution's "JUnit preferred, native formats when justified" is met: JUnit keeps working
  (R8) and the native format avoids an extra tool in the Aprumo CI and in users' pipelines.
  Results are combined with `core.AggregateOutcomes`, so FR-007's "every subtest passed" rule is
  the existing spec 001 FR-011 rule.
- **Alternatives considered**: require JUnit through `gotestsum` (adds a tool to every Go
  pipeline); use only the top-level test's own `pass` (Go already fails a parent when a subtest
  fails, but a skipped subtest still lets the parent pass, and the spec says skipped is not
  passed).

## R7. Finding result files (FR-008)

- **Decision**: the default search (no `tests.results`) reads every `*.trx`, every `*.xml` under a
  `TestResults` directory with a JUnit root (spec 001, R11), and now every `*.json` under a
  `TestResults` directory that is a Go stream. A file **is a Go stream** when its first line
  starting with `{` decodes to an object with a non-empty `Action`. A `.json` file with no
  line starting with `{` (empty, blank or plain text only) is an empty Go stream. A `.json` file
  whose first `{` line is valid JSON without an `Action` is not a Go stream: ignored in the
  default search. A first `{` line that is not valid JSON is an input error in both modes (a
  corrupt stream, spec edge cases), unless the whole file is one valid JSON document (for
  example a pretty-printed settings file whose first line is a lone `{`): that is not a Go
  stream either. A file with no `{` line that is one valid JSON document (`[]`) is not a Go
  stream. With `tests.results`, every matched file that is not
  excluded (exclusion wins, R11) must be TRX, JUnit XML or a Go stream; anything else is an
  error. The format is chosen by content, not by extension: a first non-space byte `<` → XML
  sniffing as before; otherwise the first `{` line decides as above (and a non-`.json` file with
  no `{` line is not a result file).
- **Rationale**: same pattern as JUnit in spec 001 (clarified option A), works with
  `go test -json ./... > TestResults/go-test.json` and no configuration.
- **Alternatives considered**: a fixed file name; recognizing `.json` anywhere in the repository
  (would read unrelated JSON files of the audited project).

## R8. Result identity and subtests in any format

- **Decision**: `core.ResultTestName(class, method)` cuts the method at the first `(` **or** `/`,
  whichever comes first: `Rejects(name: "a/b")` → `Rejects`; `TestParse/empty(1)` → `TestParse`.
  JUnit files written by Go tools (`classname` = package, `name` = `TestX/case`) therefore map to
  `package.TestX`, and every case counts toward it (clarification 2026-12-14).
- **Rationale**: one language-neutral rule: what follows `(` or `/` names a case of the test (a
  data-driven case or a subtest). C# and other .NET identifiers cannot contain `/`, and argument
  lists are cut at `(` first, so .NET identities do not change for any real test name.
- **Impact on existing findings**: a JUnit or TRX test name that contained `/` before any `(`
  (only possible with a custom display name) now maps to a shorter identity. The pull request
  must say so (constitution, workflow gates).
- **Alternatives considered**: cutting only in the JUnit reader when the class looks like a Go
  import path (heuristic, not deterministic in meaning); not supporting Go subtests in JUnit
  (rejected by the clarification).

## R9. Several languages in one run (FR-009)

- **Decision**: `core.TestSources` (a list of `TestSource`) implements `TestSource`: it calls every
  adapter in a fixed order (.NET, then Go), merges tests with the same name (links united and
  de-duplicated) and returns them sorted by name. `cmd/aprumo` always builds both adapters;
  configuration only narrows what each one reads. `InputFiles` of both adapters are joined for the
  `--json` input check.
- **Rationale**: the core stays neutral (it only knows a list of sources); detection costs only a
  directory walk when a language is absent (SC-006).
- **Alternatives considered**: changing `Auditor.Tests` to a slice (touches every caller and test);
  a "languages:" switch in the configuration (needs configuration for the common case).

## R10. Configuration contract, version 2 (FR-010, FR-011)

- **Decision**: see [contracts/config.md](contracts/config.md). Summary:
  - new top-level `exclude` (list of globs);
  - `tests.projects` is replaced by per-language sections: `tests.dotnet.projects` (`.csproj`
    globs) and `tests.go.projects` (`go.mod` globs, clarification 2026-12-14);
  - `tests.results` stays language-neutral;
  - per language: key absent → detect; list → use exactly the matches (an empty list turns the
    language off); a setting for one language never changes another;
  - unknown keys (including a language Aprumo does not support) are errors, as before. The old key
    gets a hint: `aprumo.yml:3: unknown key "projects"; test projects are set per language, for
    example tests.dotnet.projects`.
- **Rationale**: one shape for every language, room for more languages, and the breaking change is
  acceptable because nothing is released yet (spec Assumptions). The hint turns the break into a
  one-line fix.
- **Alternatives considered**: keeping `tests.projects` as a mixed list of `.csproj` and `go.mod`
  globs (one setting would turn off the detection of both languages, against FR-010); a
  `modules:` key for Go (two names for the same idea).

## R11. Exclusions (FR-011, FR-012, RO-003)

- **Decision**: `exclude` patterns use the glob rules of spec 001 (repository-relative, `/`,
  `**`, no absolute paths, no `..`). A path is excluded when the pattern matches the path itself
  or one of its parent directories, so `**/testdata` excludes every `testdata` directory and all
  it contains. The walk skips excluded directories without entering them. Exclusions apply to the
  .NET and Go adapters (projects and sources) and to result files, including files that
  `tests.results` or a `projects` glob would select (exclusion wins). They do not apply to the specs
  directory or to the configuration file. A pattern that matches nothing is not an error.
- **Implementation**: `core.WalkFiles` gains an exclusion list (and a start directory inside the
  repository, so project-relative walks still match repository-relative patterns); the Spec Kit
  adapter keeps walking without exclusions.
- **Alternatives considered**: a `.aprumoignore` file (a second configuration file for one list);
  gitignore syntax (negations and anchoring rules are a larger contract than needed).

## R12. Aprumo's own audit (RO-001, RO-002, RO-003)

- **Decision**:
  - `aprumo.yml` at the repository root:
    ```yaml
    exclude:
      - "**/testdata"   # sample repositories used by Aprumo's own tests
    ```
  - `.gitignore` adds `/TestResults/` (anchored to the root: the fixtures keep their committed
    `tests/**/TestResults/*.trx` files).
  - CI (`.github/workflows/ci.yml`, both OS): after `go vet`, the steps are
    1. `go test ./...` (readable log; fails the job when a test fails);
    2. `mkdir -p TestResults && go test -json ./... > TestResults/go-test.json` with `if: ${{ !cancelled() }}` (served from
       the test cache, so it costs seconds; still runs when step 1 failed);
    3. `go run ./cmd/aprumo audit` with `if: ${{ !cancelled() }}`; any non-zero exit fails the job.
    Steps 2 and 3 use `shell: bash`, so the redirect writes UTF-8 on Windows too.
  - Missing links are added: a test for spec 001 FR-012 (runs `aprumo audit` with no repository
    argument from inside a fixture, using `t.Chdir`), and `// Spec: 002/FR-NNN` on the new tests.
- **Rationale**: RO-001 asks for the audit to run even when tests fail; running the binary from
  source avoids a separate build step and works on both runners.
- **Alternatives considered**: `tee` the JSON stream into the log (unreadable logs); one
  `go test -json` step only (CI log becomes JSON); a released binary (none exists yet).

## R13. Testing approach for this feature

- **Decision**:
  - Unit tests next to each new package, with small Go modules in `internal/golang/testdata` and
    hand-written JSON streams in `internal/results/gotest/testdata`.
  - End-to-end fixtures in `testdata/fixtures/go-*` and `testdata/fixtures/mixed-*` (Spec Kit +
    `go.mod` + `_test.go` + `TestResults/go-test.json`), with golden reports, as in spec 001.
  - Go source that must fail to parse is written by the test into `t.TempDir()`, never committed:
    the CI `gofmt -l .` step would fail on an unparseable `.go` file.
  - Fixture `.go` files are gofmt-formatted; `go vet ./...` and `go test ./...` skip `testdata`,
    and each fixture's own `go.mod` keeps it out of Aprumo's module.
  - The determinism test (10 runs) and the read-only test gain a mixed .NET + Go fixture.
  - A performance test generates a module with 5,000 Go tests and checks the full audit stays
    under 5 s (SC-004), skipped with `-short` like the spec 001 one.
  - Every new test that verifies a requirement carries `// Spec: 002/FR-NNN`.
- **Rationale**: same approach as spec 001 (R15), plus the two traps found while planning
  (gofmt on broken fixtures, the root-anchored `TestResults` ignore).

## R14. Documentation

- **Decision**: `README.md` and `README.pt-BR.md` (same commit) document the Go link comment, the
  Go result command, mixed repositories, `exclude` and the new configuration shape with a
  migration note. Spec 001's `contracts/config.md` and `contracts/conventions.md` get a one-line
  note pointing to this feature's contracts; their content stays as the record of spec 001.
- **Rationale**: constitution, pt-BR reading copies; the README is the user-facing reference.
