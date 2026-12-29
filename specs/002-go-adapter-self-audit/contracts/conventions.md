# Contract: Conventions Aprumo Reads — Go and Result Identity

> Spec 004 adds JavaScript and TypeScript: [conventions.md](../../004-javascript-adapter/contracts/conventions.md).

Adds to [spec 001's conventions](../../001-minimal-audit-cli/contracts/conventions.md), which stay
in force (requirements, feature keys, task lines, .NET links and projects). Section numbers here
start with **G**. Changing them is a breaking change.

## G1. Test ↔ requirement link (Go)

A test function carries one `// Spec:` line per requirement it covers, in its doc comment (the
`//` comment lines directly above `func`, with no blank line between):

```go
// Spec: 001/FR-003
// Spec: 001/FR-004
func TestRejectsEmptyName(t *testing.T) { ... }

// TestParse checks the parser.     ← other doc text is allowed around the Spec lines
// Spec: 001/FR-005
func TestParse(t *testing.T) { ... }
```

- One value per line, after `Spec:` (case-sensitive), trimmed. Value pattern:
  `^(\d{3,}|\d{8}-\d{6})/(FR-\d{3,})$`. A value that does not match is a malformed link and is
  reported as an orphan test.
- Not links: comments inside a function, comments separated from `func` by a blank line,
  `/* */` comments, subtests (`t.Run`) — only top-level tests carry links.
- A `// Spec:` line in the doc comment of anything that is not a test (helper, `TestMain`,
  benchmark, fuzz target, example, type, variable, constant, package clause) is an error (exit 2):

  ```text
  aprumo: error: internal/name/name_test.go:12: "// Spec:" is on helper, which is not a test function
  ```

## G2. Go tests and their identity

- **Modules**: every `go.mod` in the repository outside directories the Go tool ignores (or
  those `tests.go.projects` selects), read for its `module` directive.
- **Test files**: `*_test.go` files in the module's directories, except `testdata`, `vendor`,
  directories starting with `.` or `_`, directories with their own `go.mod`, and excluded paths.
  Build constraints are not evaluated.
- **Test**: a top-level `func TestXxx(t *testing.T)` with no receiver, no type parameters and no
  results, where `Xxx` is empty or does not start with a lower-case letter (the `go test` rule).
- **Identity**: `<import path>.<function>`, where import path = module path + `/` + directory
  relative to the module (e.g. `example.com/app/internal/name.TestRejectsEmptyName`). Tests in
  `package name_test` have the same import path as `package name` in that directory; two
  functions with the same identity are one test whose links are the union of both.
- `go.work` files and `replace` directives are ignored.

## G3. Go test results

Produced by the developer or CI before running Aprumo, for example:

```text
go test -json ./... > TestResults/go-test.json                   # native, no extra tool
gotestsum --junitfile TestResults/junit.xml ./...                # JUnit XML, third-party tool
```

- **Go JSON stream** (`go test -json`): one JSON event per line. Lines that do not start with `{`
  are ignored; a `{` line that is not valid JSON is an error naming the file and line. A `.json`
  file with no `{` line is a valid, empty result. A `.json` file whose first `{` line is JSON but
  not a Go test event (no `Action`), or that is as a whole one JSON document (such as a
  pretty-printed settings file), is not a Go result file. Only events with a `Test` field and
  action `run`, `pass`, `fail` or `skip` are used. UTF-8 (BOM allowed) or UTF-16 with a BOM.
- Redirect only standard output into the file; `2>&1` is tolerated (plain-text lines are ignored)
  but not needed.

## G4. Result identity (all formats; replaces spec 001 §6 identity rule)

Test identity in results = class name + `.` + method name, with the method cut at the first `(`
or `/`. What follows names a case of the test: a data-driven case (`Rejects(name: "x")`) or a Go
subtest (`TestParse/empty`). Go JSON events use `Package` as the class and `Test` as the method.

A test counts as passed only if it has at least one result and every result for it — its own and
each case's or subtest's — passed. Failed, skipped and unfinished results are not passed. A Go
test or subtest is unfinished when the stream has its `run` event but no `pass`, `fail` or `skip`
for it (a panic or timeout ended the run).
