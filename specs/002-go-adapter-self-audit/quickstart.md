# Quickstart & Validation: Go Adapter and Self-Audit

Runnable checks that prove the feature works end to end. Formats are defined in
[contracts/](contracts/); entities in [data-model.md](data-model.md); decisions in
[research.md](research.md). Spec 001's [quickstart](../001-minimal-audit-cli/quickstart.md) must
keep passing unchanged (its fixtures have no `go.mod`, so Go detection finds nothing there).

## Prerequisites

- Go 1.27. No .NET SDK: fixtures ship hand-written sources and result files.
- PowerShell 7 or Bash. The commands below run from the repository root.

## Build and test Aprumo

```powershell
go build -o bin/aprumo.exe ./cmd/aprumo
go test ./...
```

Expected: build succeeds; all tests pass, including golden reports, determinism (10 runs) and the
read-only check with the new fixtures.

## Validation scenarios

Each fixture is a small repository in `testdata/fixtures/<name>/` with `specs/`, a `go.mod`,
`_test.go` files and `TestResults/go-test.json` (plus .NET files for `mixed-*`).

| # | Fixture | Command | Exit | Expected report |
|---|---|---|---|---|
| 1 | `go-clean` | `bin/aprumo audit testdata/fixtures/go-clean` | 0 | `Result: no findings`; tests linked by `// Spec:` (Story 1, scenarios 1, 2, 5) |
| 2 | `go-drift` | `bin/aprumo audit testdata/fixtures/go-drift` | 1 | Exactly 3 findings: `001/FR-003` without test, orphan test linking `001/FR-099`, done task backed by a test with a failing subtest (Story 1 independent test, scenarios 3–4) |
| 3 | `go-junit-subtests` | `bin/aprumo audit testdata/fixtures/go-junit-subtests` | 1 | Results only in JUnit (`name="TestX/case"`); one failing case makes the task finding appear (clarification Q4) |
| 4 | `go-misplaced-spec` | `bin/aprumo audit testdata/fixtures/go-misplaced-spec` | 2 | stdout empty; stderr `…_test.go:<line>: "// Spec:" is on <name>, which is not a test function` (FR-003) |
| 5 | `go-external-package` | `bin/aprumo audit testdata/fixtures/go-external-package` | 0 | Tests in `package x_test` match their results (edge case) |
| 6 | `go-nested-modules` | `bin/aprumo audit testdata/fixtures/go-nested-modules` | 0 | Each module's tests use their own module path; `testdata/` and `vendor/` sources ignored (FR-004, FR-005) |
| 7 | `exclude-fixtures` | `bin/aprumo audit testdata/fixtures/exclude-fixtures` | 0 | A sample `.csproj` with links and a malformed `.trx` under an excluded `samples/` directory are ignored (Story 2) |
| 8 | `exclude-invalid` | `bin/aprumo audit testdata/fixtures/exclude-invalid` | 2 | stderr names the `..` pattern (Story 2, scenario 3) |
| 9 | `mixed-dotnet-go` | `bin/aprumo audit testdata/fixtures/mixed-dotnet-go` | 0 | FR-001 covered only by a .NET test, FR-002 only by a Go test; no configuration file (Story 3, SC-006) |
| 10 | `mixed-dotnet-go` | `bin/aprumo audit --config testdata/fixtures/mixed-dotnet-go/go-only.yml testdata/fixtures/mixed-dotnet-go` | 0 | `tests.go.projects` set; .NET still detected (Story 3, scenario 2) |
| 11 | `invalid-config-language` | `bin/aprumo audit testdata/fixtures/invalid-config-language` | 2 | stderr `aprumo.yml:<line>: unknown key "python"` (Story 3, scenario 3) |
| 12 | `invalid-config-v1` | `bin/aprumo audit testdata/fixtures/invalid-config-v1` | 2 | stderr has the migration hint for `tests.projects` ([contracts/config.md](contracts/config.md)) |
| 13 | `go-clean` | `bin/aprumo audit testdata/fixtures/go-clean` | 0 | The fixture also holds an unrelated `TestResults/settings.json`, ignored without error (FR-008, Story 1 scenario 6) |
| 14 | `exclude-everything` | `bin/aprumo audit testdata/fixtures/exclude-everything` | 1 | `exclude: ["**"]`: specs still read, so every requirement is reported as without test (FR-012, Story 2 scenario 4) |

Unparseable Go source and other error inputs that must not be committed as `.go` files are
covered by unit tests that write them to a temporary directory (research R13).

## Run from the current directory (spec 001 FR-012)

```powershell
Push-Location testdata/fixtures/go-clean; ../../../bin/aprumo.exe audit; $LASTEXITCODE; Pop-Location
```

Expected: the same report as scenario 1 and `0`.

## Self-audit (RO-001 – RO-003, SC-001)

```bash
mkdir -p TestResults
go test -json ./... > TestResults/go-test.json
go run ./cmd/aprumo audit
```

Expected: `Result: no findings`, exit 0. `aprumo.yml` excludes `**/testdata`, so no fixture is
read; `TestResults/` is ignored by Git.

## Drift check on Aprumo itself (SC-003)

In a scratch copy (or a throwaway branch), delete one `// Spec: 001/FR-008` line from every test
that carries it, then repeat the self-audit.

Expected: exit 1 with `requirement-without-test` for `001/FR-008`. Restore the lines afterwards.

## Determinism (SC-005)

```powershell
1..10 | ForEach-Object { bin/aprumo audit testdata/fixtures/mixed-dotnet-go | Out-String } |
  Sort-Object -Unique | Measure-Object | Select-Object -ExpandProperty Count
```

Expected: `1`. Covered automatically by the determinism test.

## Performance (SC-004)

```powershell
go test ./internal/golang -run TestGoAuditWithinBudget -v
```

Expected: the generated module with 5,000 Go tests is audited in under 5 s.

## Validation results

Run on 2026-12-14 (T048) with `bin/aprumo.exe` built from branch `002-go-adapter-self-audit`, on
Windows 11 with Go 1.27.4. `gofmt -l .` was empty, and `go vet ./...` and `go test ./...` passed
(12 packages). CI (ubuntu-latest and windows-latest) ran the self-audit steps and passed.

| # | Fixture | Exit | Report (last line or stderr) | Result |
|---|---|---|---|---|
| 1 | `go-clean` | 0 | `Result: no findings` | Pass |
| 2 | `go-drift` | 1 | 3 findings: `001/FR-003` without test, orphan `001/FR-099`, `001/T002` | Pass |
| 3 | `go-junit-subtests` | 1 | 1 finding: `001/T002` (one failing `TestAccepts/unicode` case) | Pass |
| 4 | `go-misplaced-spec` | 2 | `name/name_test.go:9: "// Spec:" is on check, which is not a test function` | Pass |
| 5 | `go-external-package` | 0 | `Result: no findings` | Pass |
| 6 | `go-nested-modules` | 0 | `Result: no findings` | Pass |
| 7 | `exclude-fixtures` | 0 | `Result: no findings` (exit 2 without the `exclude`, from the malformed TRX) | Pass |
| 8 | `exclude-invalid` | 2 | `aprumo.yml:3: exclude: invalid glob "../outside": ".." is not allowed` | Pass |
| 9 | `mixed-dotnet-go` | 0 | `Result: no findings` | Pass |
| 10 | `mixed-dotnet-go` + `go-only.yml` | 0 | Same report as scenario 9 | Pass |
| 11 | `invalid-config-language` | 2 | `aprumo.yml:2: unknown key "python"` | Pass |
| 12 | `invalid-config-v1` | 2 | `aprumo.yml:3: unknown key "projects"; test projects are set per language, …` | Pass |
| 13 | `go-clean` | 0 | `TestResults/settings.json` ignored, no error | Pass |
| 14 | `exclude-everything` | 1 | 3 requirements without test, 2 tasks: specs still read | Pass |

- **Run from the current directory**: same report as scenario 1, exit 0. Pass.
- **Self-audit**: `Result: no findings`, exit 0, locally and in both CI jobs. Pass.
- **Drift check**: with every `// Spec: 001/FR-008` line removed (run locally with the CI
  commands, then restored), the audit exits 1 with `requirement-without-test` for `001/FR-008`.
  Pass.
- **Determinism**: 10 runs on `mixed-dotnet-go` gave 1 distinct report. Pass.
- **Performance**: `TestGoAuditWithinBudget` audited 5,000 Go tests in about 0.16 s (budget 5 s). Pass.
