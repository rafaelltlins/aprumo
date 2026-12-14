# Quickstart & Validation: Minimal Audit CLI

Runnable checks that prove the feature works end to end. Formats and flags are defined in
[contracts/](contracts/); entities in [data-model.md](data-model.md).

## Prerequisites

- Go 1.27 (`winget install --id GoLang.Go --exact` on Windows).
- No .NET SDK is needed: fixtures ship hand-written source and result files.

## Build and test Aprumo

```powershell
go build -o bin/aprumo.exe ./cmd/aprumo
go test ./...
```

Expected: build succeeds; all tests pass, including the determinism test and golden reports.

## Validation scenarios

Each fixture lives in `testdata/fixtures/<name>/` as a small repository with `specs/`, a .NET
test project and result files.

| # | Fixture | Command | Expected exit | Expected report |
|---|---|---|---|---|
| 1 | `clean` | `bin/aprumo audit testdata/fixtures/clean` | 0 | `Result: no findings` (Story 4, scenario 1) |
| 2 | `uncovered-requirement` | `bin/aprumo audit testdata/fixtures/uncovered-requirement` | 1 | One `requirement-without-test` for `001/FR-003` (Story 1) |
| 3 | `same-id-two-features` | `bin/aprumo audit testdata/fixtures/same-id-two-features` | 1 | Only `002/FR-001` uncovered; `001/FR-001` covered (Story 1, scenario 3) |
| 4 | `orphan-test` | `bin/aprumo audit testdata/fixtures/orphan-test` | 1 | One `orphan-test` naming `001/FR-099`; the test still covers its valid link (Story 2) |
| 5 | `malformed-link` | `bin/aprumo audit testdata/fixtures/malformed-link` | 1 | `orphan-test` naming the raw value `FR-003` |
| 6 | `task-failing-test` | `bin/aprumo audit testdata/fixtures/task-failing-test` | 1 | One `task-done-without-passing-test`; the task backed by a passing test is not reported (Story 3) |
| 7 | `task-partial-evidence` | `bin/aprumo audit testdata/fixtures/task-partial-evidence` | 1 | Task citing FR-003 and FR-004 reported with `Related: 001/FR-004` (Story 3, scenario 6) |
| 8 | `theory-one-case-fails` | `bin/aprumo audit testdata/fixtures/theory-one-case-fails` | 1 | Data-driven test with one failed case does not count as passed (FR-011) |
| 9 | `trx-and-junit` | `bin/aprumo audit testdata/fixtures/trx-and-junit` | 1 | Test passed in TRX, failed in JUnit → not passed |
| 10 | `invalid-config` | `bin/aprumo audit testdata/fixtures/invalid-config` | 2 | stdout empty; stderr names the unknown key |
| 11 | `class-level-spec` | `bin/aprumo audit testdata/fixtures/class-level-spec` | 2 | stderr explains that `Spec` must be on methods |
| 12 | `uncovered-requirement` | `bin/aprumo audit --json out.json testdata/fixtures/uncovered-requirement` | 1 | `out.json` validates against [report.schema.json](contracts/report.schema.json) |
| 13 | `no-test-project` | `bin/aprumo audit testdata/fixtures/no-test-project` | 1 | Every requirement reported as `requirement-without-test` (spec edge case) |
| 14 | `no-specs` | `bin/aprumo audit testdata/fixtures/no-specs` | 2 | stdout empty; stderr says the specs directory was not found |
| 15 | `uncovered-requirement` | `bin/aprumo audit --json testdata/fixtures/uncovered-requirement/specs/001-sample/spec.md testdata/fixtures/uncovered-requirement` | 2 | stderr says the path is an audit input; the spec.md is unchanged |

## Determinism check

```powershell
1..10 | ForEach-Object { bin/aprumo audit testdata/fixtures/uncovered-requirement | Out-String } |
  Sort-Object -Unique | Measure-Object | Select-Object -ExpandProperty Count
```

Expected: `1` (ten identical reports). Covered automatically by the determinism test.

## Read-only check

```powershell
git -C testdata/fixtures status --porcelain
```

Run after the scenarios above. Expected: empty output (Aprumo changed no fixture file).

## Gate check (Git hook / CI)

```powershell
bin/aprumo audit; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Expected: the hook or pipeline step fails on exit 1 or 2 and passes on 0.
