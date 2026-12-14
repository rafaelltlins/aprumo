# Research: Minimal Audit CLI

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md) | **Date**: 2026-12-14

Each entry resolves an unknown from the plan's Technical Context.

## R1. Go version

- **Decision**: Go 1.27 (latest stable on 2026-12-14 is go1.27.5). `go.mod` declares `go 1.27`.
- **Rationale**: Newest stable line with the full support window; the project starts fresh, so
  there is no reason to target an older release.
- **Alternatives considered**: Go 1.26 (still supported, but would leave the project one release
  behind from day one).
- **Note**: Go is not installed on the author's machine yet. It is needed from `/speckit-implement`
  on: `winget install --id GoLang.Go --exact`.

## R2. Dependencies

- **Decision**: Go standard library only, plus `go.yaml.in/yaml/v3` (v3.0.6) for the optional
  configuration file.
- **Rationale**: Fewer dependencies mean a smaller supply-chain surface and simpler builds. The
  standard library already covers CLI flags (`flag`), XML (`encoding/xml`), JSON
  (`encoding/json`), regular expressions (`regexp`) and directory walking (`io/fs`).
  `go.yaml.in/yaml/v3` is the YAML organization's maintained continuation of `gopkg.in/yaml.v3`.
- **Alternatives considered**:
  - `go.yaml.in/yaml/v4` (v4.0.0, released 2026-11-04): too new to be the first choice.
  - JSON configuration (no dependency): YAML matches Spec Kit's own files (`extension.yml`,
    `workflow.yml`) and is easier to write by hand.
  - CLI frameworks (cobra, urfave/cli): unnecessary for one command and a few flags.

## R3. Reading requirements from `spec.md`

- **Decision**: line-based scan. A requirement is defined by a line matching
  `^\s*[-*]\s+\*\*(FR-\d{3,})\*\*\s*:` (the Spec Kit 1.5.0 template format,
  e.g. `- **FR-001**: System MUST ...`). Every other mention of an `FR-NNN` ID is a reference,
  not a definition.
- **Rationale**: deterministic, fast, and exactly the format Spec Kit generates. Edge case "see
  FR-002" inside text is naturally excluded.
- **Alternatives considered**: a full Markdown parser (adds a dependency and still needs the same
  pattern on top); counting any `FR-NNN` mention (creates false requirements).
- **Duplicates**: the same ID defined twice in one spec is an input error (exit 2), because it
  makes coverage ambiguous.

## R4. Reading tasks from `tasks.md`

- **Decision**: a task is a line matching `^\s*-\s+\[( |x|X)\]\s+(T\d{3,})\b(.*)$`. Done = `x`/`X`.
  Cited requirements = every `\[(FR-\d{3,})\]` in the rest of the line. A checkbox line
  (`- [ ]`/`- [x]`) without a `T`-ID is "unreadable" (exit 2), as the spec requires.
- **Rationale**: matches the Spec Kit 1.5.0 task format `- [ ] T012 [P] [US1] Description`; the
  `[FR-NNN]` marker reuses the same bracket style as `[P]` and `[US1]`.
- **Alternatives considered**: reading only tasks inside "Phase" sections (fragile to heading
  changes, no benefit).

## R5. Feature discovery and the feature key

- **Decision**: features are the direct subdirectories of `specs/` that contain a `spec.md`. The
  feature key used in test links is the directory name's numeric prefix: the leading digits for
  sequential numbering (`001`), or the `YYYYMMDD-HHMMSS` prefix for timestamp numbering.
  Two features with the same key are an input error (exit 2).
- **Rationale**: short, stable when the short name changes, and unique by Spec Kit's numbering.
- **Alternatives considered**: the full directory name (long and breaks when the feature is
  renamed).
- **Spec Kit version**: Aprumo reads `.specify/init-options.json` → `speckit_version`. If it is not
  `1.5.0`, the report shows a notice that the version is not verified; it does not change the
  verdict or the exit code (Principle IV: support is pinned, mismatches are visible).

## R6. Finding .NET test projects

- **Decision**: a test project is a `*.csproj` that has `<IsTestProject>true</IsTestProject>`,
  uses `Sdk="MSTest.Sdk"`, or references one of the packages `Microsoft.NET.Test.Sdk`,
  `xunit`, `xunit.v3`, `NUnit`, `MSTest.TestFramework`, `MSTest`. Its test sources are the
  `*.cs` files under the project's directory, excluding `bin/` and `obj/`.
- **Rationale**: covers the default templates of all three frameworks (`dotnet new xunit`,
  `nunit`, `mstest`) without evaluating MSBuild (which would mean running the toolchain,
  forbidden by Principle II).
- **Alternatives considered**: scanning every `.cs` in the repository (slower and finds
  production code); evaluating MSBuild (needs the .NET SDK).

## R7. Reading `Spec` attributes from C# source

- **Decision**: a small, purpose-built C# scanner (no full parser):
  1. Tokenize while skipping comments and all string forms (regular, verbatim `@"..."`,
     interpolated `$"..."`, raw `"""..."""`) and character literals.
  2. Track namespaces (block and file-scoped) and type declarations (`class`, `record`,
     `struct`, including nested and `partial`) to build fully qualified names.
  3. Collect attribute lists `[...]` and attach them to the next member. When the member is a
     method, read every attribute named `Trait`/`TraitAttribute` (xUnit), `Property`/
     `PropertyAttribute` (NUnit) or `TestProperty`/`TestPropertyAttribute` (MSTest), with or
     without a namespace prefix, whose first argument is the string `"Spec"`.
  4. The second argument must be a string literal. Its value must match
     `^(\d{3,}|\d{8}-\d{6})/(FR-\d{3,})$`; otherwise the link is malformed (reported as orphan,
     as the spec requires).
- **Placement**: only method-level `Spec` attributes count in this version. A `Spec` attribute on
  a class is reported as an input error (exit 2) instead of being silently ignored.
- **Non-literal values** (constants, `nameof`, concatenation): reported as an input error
  (exit 2), because resolving them needs a compiler.
- **Rationale**: deterministic and independent of the .NET SDK; the patterns used in tests are
  narrow and well-known.
- **Alternatives considered**: Roslyn (needs .NET, breaks Principle II and the single-binary
  constraint); tree-sitter (needs cgo, breaks the static single binary); plain regex over raw text
  (fooled by comments and strings).

## R8. Test identity and matching results to source

- **Decision**: a test's identity is `Namespace.Type.Method`, with nested types joined by `+`
  (the form .NET reports). Result entries are normalized to the same key:
  - TRX: `TestDefinitions/UnitTest/TestMethod` gives `className` and `name`; results join on
    `testId`. The method name drops any argument list `(…)`.
  - JUnit XML: `testcase@classname` + `.` + `testcase@name` with any argument list `(…)` dropped.
  Matching is case-sensitive and exact. Overloaded methods with the same name share a key and are
  treated as one test.
- **Rationale**: both formats carry class and method names; dropping arguments groups the cases of
  data-driven tests, so FR-011 ("passed only if every entry passed") can be applied.
- **Alternatives considered**: matching on display names (configurable per framework, unstable).

## R9. Reading TRX

- **Decision**: `encoding/xml` with the namespace
  `http://microsoft.com/schemas/VisualStudio/TeamTest/2010`. Outcome `Passed` → passed;
  `Failed`, `Error`, `Timeout`, `Aborted` → failed; `NotExecuted`, `Inconclusive`, `Pending`,
  `Disconnected`, `Warning`, `Completed`, others → not passed.
- **Rationale**: TRX is what `dotnet test --logger trx` writes without extra packages.
- **Alternatives considered**: none; the format is fixed by the spec.

## R10. Reading JUnit XML

- **Decision**: accept a root `<testsuites>` or `<testsuite>`. A `<testcase>` with a `<failure>` or
  `<error>` child → failed; with `<skipped>` → skipped; with none → passed.
- **Rationale**: this is the common subset that all JUnit producers agree on (for .NET:
  `JunitXml.TestLogger`; also Go, Jest, pytest, which keeps the reader reusable for future
  language adapters).
- **Alternatives considered**: a strict schema (producers differ in optional attributes).

## R11. Finding result files

- **Decision**: by default, every `*.trx` file in the repository, and every `*.xml` file under a
  directory named `TestResults` whose root element is `testsuites` or `testsuite`. Directories
  `.git`, `bin`, `obj` and `node_modules` are skipped. A configuration file can replace these
  globs. A result file that cannot be parsed is an input error (exit 2).
- **Rationale**: matches `dotnet test`'s default output folder (`TestResults/`) with zero
  configuration.
- **No result files found**: not an error; done tasks that cite requirements then have no passing
  evidence and are reported (strict by design).

## R12. Configuration file

- **Decision**: optional `aprumo.yml` at the repository root (or the path in `--config`). Keys:
  `specs` (directory, default `specs`), `tests.projects` (globs of `.csproj`), `tests.results`
  (globs of result files). Unknown keys are an input error (exit 2), so typos cannot silently
  change the audit. Contract in [contracts/config.md](contracts/config.md).
- **Rationale**: FR-017 asks for zero-config defaults with optional overrides.

## R13. Determinism and output

- **Decision**:
  - Walk directories in lexical order; sort every collection before rules run.
  - Findings sorted by rule (fixed order: requirement-without-test, orphan-test,
    task-done-without-passing-test), then path, line and ID.
  - Paths are repository-relative with `/` separators on every OS.
  - Inputs: strip a UTF-8 BOM and treat `\r\n` as `\n`.
  - No timestamps, durations, absolute paths or host names in any report.
  - JSON written with stable field order (Go structs) and a trailing newline.
- **Rationale**: Principle I and FR-016 require byte-identical reports.

## R14. Exit codes and errors

- **Decision**: `0` no findings; `1` at least one finding; `2` the audit could not complete
  (bad flags, invalid configuration, no `specs/` directory, unreadable or malformed input as
  listed above). On exit 2 nothing is printed as a verdict; errors go to stderr. Contract in
  [contracts/cli.md](contracts/cli.md).

## R15. Testing approach for Aprumo itself

- **Decision**: Go's `testing` package. Unit tests next to each package; fixture repositories
  under `testdata/` (small Spec Kit + .NET trees, with hand-written `.trx` and JUnit files, so no
  .NET SDK is needed to run Aprumo's tests); golden files for text and JSON reports
  (`-update` flag to regenerate); a determinism test that runs the same audit 10 times.
  Each Go test that verifies a requirement carries a comment `// Spec: 001/FR-NNN` so the links can
  be audited once a Go adapter exists (Principle VI).
- **Alternatives considered**: `testscript`/external e2e tooling (extra dependency; the CLI exposes
  a `run(args, stdout, stderr) int` function that tests call directly).

## R16. Distribution

- **Decision**: static binaries with `CGO_ENABLED=0` for windows/linux/darwin × amd64/arm64.
  Release automation (for example GoReleaser) and CI templates are out of scope for this feature;
  a short build script documents the cross-compilation commands.
- **Rationale**: satisfies the constitution's single-executable constraint now, and leaves
  release tooling to a later feature.

## R17. Performance (SC-004)

- **Decision**: single-threaded, streaming file reads; no concurrency in this version. A
  test over a generated fixture (50 features, 1,000 requirements, 5,000 tests) fails when the
  full audit exceeds the 5-second budget; a Go benchmark on the same fixture tracks the trend
  (benchmarks measure, they do not fail).
- **Rationale**: the work is small file I/O and regex scanning; concurrency would add
  ordering risks (Principle I) for no measured gain. It can be added later behind sorted output.
