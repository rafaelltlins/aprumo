# Quickstart & Validation: JavaScript and TypeScript Adapter

Runnable checks that prove the feature works end to end. Formats are in
[contracts/](contracts/), entities in [data-model.md](data-model.md), decisions in
[research.md](research.md). The quickstarts of specs 001 and 002 must keep passing unchanged.

## Prerequisites

- Go 1.27. Neither Node.js nor npm: fixtures ship with their result files.
- Commands run from the repository root, in PowerShell 7 or Bash.

```powershell
go build -o bin/aprumo.exe ./cmd/aprumo
gofmt -l . ; go vet ./... ; go test ./...
```

Expected: nothing from `gofmt`; everything passes.

## Validation scenarios

Run `bin/aprumo audit testdata/fixtures/<name>`.

| # | Fixture | Exit | Expected |
|---|---|---|---|
| 1 | `js-node-clean` | 0 | No findings. Comment links, title links and equal links in both forms; nested groups; titles with `(`, `/`, `,`, quotes and accents (Story 1: 1, 2, 5, 8) |
| 2 | `js-node-drift` | 1 | Exactly 3 findings: a requirement without a test, an orphan `001/FR-099`, a done task whose test failed (Story 1, independent test) |
| 3 | `js-skipped` | 1 | The done task whose only test skipped itself (Story 1: 6) |
| 4 | `js-link-mismatch` | 2 | File, line and both values (Story 1: 3, FR-020) |
| 5 | `js-malformed-link` | 1 | `[FR-003]`, `// Spec: FR-003` and `// Spec: 003` are orphan tests with the expected form; `[EN/FR]` and `// Spec: see the RFC` are not reported (Story 1: 7, Story 2: 5) |
| 6 | `js-adoption` | 0 | 150 unlinked tests in mixed styles, run-time titles, a file that is not valid code, failing old tests (Story 2, SC-002) |
| 7 | `js-runtime-title` | 2 | File and line; asks for a fixed title (Story 3: 1) |
| 8 | `js-repeated-title` | 1 | Node 22 report: the task finding names the other test (Story 3: 2) |
| 9 | `js-repeated-title-files` | 0 | The same tests with a Node 24 report: each gets its own result (Story 3: 3) |
| 10 | `js-link-on-group` | 2 | File and line (Story 3: 8) |
| 11 | `js-hidden-parent` | 1 | The task finding says the result is hidden by subtests (FR-013) |
| 12 | `js-vitest` | 1 | Exactly the planted findings, TypeScript sources (Story 4: 1) |
| 13 | `js-jest` | 1 | Exactly the planted findings, including a `test.todo` that the report shows as passed (Story 4: 2, 4, 6) |
| 14 | `js-jest-default` | 1 | The task finding points to the Jest settings (Story 4: 3) |
| 15 | `js-monorepo` | 0 | Two packages with the same file names below different folders; package-relative paths are matched when one file alone has the titles |
| 16 | `js-monorepo-excluded` | 1 | One package is excluded; its passing result does not prove the other package's test (Story 3: 6) |
| 17 | `js-compiled` | 1, 0 | Report naming `dist/…`: the finding names that file (Story 3: 7). Report written with source maps: no findings |
| 18 | `js-commented-out` | 1 | The link of a commented-out test does not cover its requirement through the next test (FR-003) |
| 19 | `js-partly-skipped` | 1 | Passed in one project, skipped in another: not proven, with the reason (FR-012) |
| 20 | `mixed-three-languages` | 0 | .NET, Go and JavaScript each cover one requirement, no configuration (Story 5: 1) |
| 21 | `mixed-three-languages` with `--config …/js-off.yml` | 1 | Only the requirement covered in JavaScript is reported (Story 5: 2) |
| 22 | `js-repeated-title-other-file` | 1 | The linked test did not run; a passing test in `checks.mjs` has the same titles, and the Node 22 report does not prove the task (Story 3: 4) |
| 23 | `js-no-result` | 1 | The task finding says that no result was found (Story 3: 5) |
| 24 | `js-expected-failure` | 1 | A linked `test.fails` reported as passed does not prove the task (Story 4: 5) |
| 25 | `js-custom-files` | 0 | `tests.javascript.files` selects files with other names (Story 5: 4) |

Hard source cases (regular expressions, JSX, generics, templates) are unit tests of the scanner.

## Nothing changes for .NET and Go (SC-004)

```powershell
git diff --stat origin/main -- testdata/golden
```

Expected: only new files. Every golden report that existed before is byte-identical.

## Determinism and speed (SC-006, SC-007)

```powershell
go test ./cmd/aprumo -run TestDeterminism -v
go test ./internal/javascript -run TestJavaScriptAuditWithinBudget -v
```

Expected: 10 identical reports on `mixed-three-languages`; 5,000 tests in under 5 s.

## Regenerating the result fixtures (only when a runner version is added)

Follow `testdata/fixtures/js-README.md`: it lists the runner, version and command of each file, and
how machine paths are replaced. Never edit a result file by hand to make a test pass.

## Real project (RO-006, before the release)

In a working copy of the first real project, with its owner:

1. Write its first spec (without a `specs` folder the audit stops with exit 2) and link one test.
2. Run its tests with the Node command of [conventions.md](contracts/conventions.md) §J5.
3. Run `aprumo audit`: it passes. Note the time from step 1 to here, following only the README
   (SC-005: under 15 minutes).
4. Mark a task that cites the linked requirement as done, make the linked test fail, run steps 2 and
   3 again: the audit reports that task. Undo the change.
5. If a wrong verdict, a crash or a stop on valid code happened, the release is blocked (RO-006).

Expected: findings only about the new spec, none about old tests, and no file changed by the audit.
The owner makes every change to the project. Record every surprise as an issue, without copying the
project's code into this repository.

## Validation results

Run on 2026-12-29 (T058) with `bin/aprumo.exe` built from branch `004-javascript-adapter`, on Windows
11 with Go 1.27.4. `gofmt -l .` was empty, and `go vet ./...` and `go test ./...` passed. The six
platforms built with `CGO_ENABLED=0`.

| # | Exit | Report (last line or stderr) | Result |
|---|---|---|---|
| 1, 6, 9, 15, 20, 25 | 0 | `Result: no findings` | Pass |
| 2, 12, 13 | 1 | 3 findings, one per rule | Pass |
| 3, 8, 11, 14, 16, 19, 22, 23, 24 | 1 | 1 finding: the done task, with the reason except in 3 | Pass |
| 4 | 2 | `tests/name.test.mjs:6: the comment links to 001/FR-003 but the title links to 001/FR-004; …` | Pass |
| 5 | 1 | 3 orphan tests | Pass |
| 7 | 2 | `tests/name.test.mjs:8: a linked test needs a fixed title; …` | Pass |
| 10 | 2 | `tests/name.test.mjs:3: "// Spec:" is on describe, which is not a test; …` | Pass |
| 17 | 1, 0 | 2 findings that name the `dist/…` file; with source maps, no findings | Pass |
| 18 | 1 | 1 requirement without a test | Pass |
| 21 | 1 | 2 findings, both about `001/FR-003` | Pass |

- **Specs 001 and 002**: their 15 and 14 scenarios gave the same exit codes as before. Pass.
- **Nothing changes for .NET and Go**: no earlier file in `testdata/golden` changed. Pass.
- **Determinism**: 10 runs on `mixed-three-languages` gave 1 distinct report. Pass.
- **Speed**: 5,000 tests in about 10 MB of source were audited in about 0.7 s; the slowest of 21
  hostile files of 10 MB took about 2 s (budget 5 s). Pass.
- **Real project (T059)**: run on 2026-12-29, at its owner's request, on a full copy of the project;
  the project itself was not changed. Node 22.21.1, 26 test files and 154 reported tests, 6 of them
  failing in that copy and 2 skipped, none related to Aprumo. Pass.
  - One spec with one real requirement, linked to an existing test with a comment: `no findings`,
    exit 0, in about 0.2 s. No finding about old tests, failing ones included, and the audit changed
    no file.
  - With the linked test made to fail: exit 1, only the done task that cites its requirement.
  - No wrong verdict, crash or stop on valid code, so nothing blocks the release.
  - SC-005 was not measured with a person following only the README. Running the project's tests took
    1 min 50 s of the 15 minutes.
