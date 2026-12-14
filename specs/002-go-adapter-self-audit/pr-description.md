# Go adapter and self-audit (spec 002)

Aprumo now audits Go as well as .NET, and audits its own repository in CI (constitution,
Principle VI).

## What changes

- **Go tests** (`internal/golang`): tests found with the `go test` rule in every module's
  `_test.go` files; links are `// Spec: <feature key>/FR-NNN` lines in the doc comment. A
  `// Spec:` line on anything that is not a test is an input error (exit 2). Identity is
  `<import path>.<function>`; external test packages share it.
- **Go results** (`internal/results/gotest`): the `go test -json` stream. The default search adds
  `*.json` Go streams under `TestResults`; other JSON there is ignored. Subtests count toward their
  top-level test; failed, skipped or unfinished means not passed.
- **Several languages**: .NET and Go are detected in the same run and combined in one report.
- **`exclude`**: a list of globs never read as test projects, test sources or result files.
- **Self-audit**: root `aprumo.yml` excludes `**/testdata`; CI writes `TestResults/go-test.json`
  and runs `aprumo audit` on Ubuntu and Windows. The missing test for 001/FR-012 is added.

## Changes that can alter existing findings or configurations

- **Result identity**: a result's method name is now cut at the first `(` **or `/`** (spec 002,
  conventions G4; it replaces spec 001 §6). A result named `TestX/case` now counts toward `TestX`
  in TRX and JUnit too. .NET test names cannot contain `/`, so .NET identities only change for
  result files that name a case after a `/`.
- **Configuration version 2**: `tests.projects` is replaced by per-language keys. A version 1 file
  stops with exit 2 and a migration hint.

  | Version 1 | Version 2 |
  |---|---|
  | `tests.projects: [...]` | `tests.dotnet.projects: [...]` |

## Validation

`gofmt`, `go vet` and `go test ./...` pass; all 14 quickstart scenarios, the self-audit, the
drift check, determinism and the performance budget pass (see
[quickstart.md](quickstart.md#validation-results)).

🤖 Generated with [Claude Code](https://claude.com/claude-code)
