---

description: "Task list for 002-go-adapter-self-audit"
---

# Tasks: Go Adapter and Self-Audit

**Input**: Design documents from `/specs/002-go-adapter-self-audit/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. The constitution requires them (Principle VI; Workflow: parser changes ship
with fixtures; Principle I: determinism test). Write each test first and see it fail before
implementing.

**Organization**: Tasks are grouped by user story so each story can be implemented and tested on
its own.

## Format: `[ID] [P?] [Story] [FR-NNN…] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: Which user story the task belongs to (US1–US4)
- **[FR-NNN]**: Requirements of **this** feature (002) that the task implements or tests (spec 001
  [conventions.md](../001-minimal-audit-cli/contracts/conventions.md) §3). Tasks for the
  repository obligations RO-001 – RO-003, setup and docs carry no marker: they are outside the
  "task done without a passing test" rule.
- Every Go test that verifies a requirement of this feature carries `// Spec: 002/FR-NNN` lines in
  its doc comment ([contracts/conventions.md](contracts/conventions.md) G1). Once US4 is done,
  Aprumo audits these markers and links itself.

## Path Conventions

Single Go module at the repository root (plan.md → Project Structure): `cmd/aprumo/`,
`internal/<package>/`, tests next to code as `*_test.go`, unit fixtures in each package's
`testdata/`, end-to-end fixtures in `testdata/fixtures/`, golden reports in `testdata/golden/`.
Go source that must fail to parse is written by tests into `t.TempDir()`, never committed
(research R13).

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Package skeletons and repository hygiene

- [X] T001 Create package docs for the new packages in internal/golang/doc.go and internal/results/gotest/doc.go (one paragraph each, as the existing doc.go files)
- [X] T002 [P] Add `/TestResults/` (anchored to the root, so the committed fixture results stay tracked) to .gitignore (research R12)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Language-neutral core helpers both adapters and every story use

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 [P] [FR-002] Write failing tests for `core.ParseLink` (well-formed values of both key forms, malformed values, trimming; data-model.md → Link.Key, Link.Raw) in internal/core/link_test.go
- [X] T004 [P] [FR-011] Write failing tests for the exclusion (pattern matches the path or a parent directory, `**/testdata`, excluded directory not entered, start directory inside the repository; data-model.md → Exclusion.patterns) in internal/core/walk_test.go
- [X] T005 [P] [FR-009] Write failing tests for `core.TestSources` (order of sources, merge of same-name tests with united links, sorted result, first error stops; data-model.md → TestSources) in internal/core/ports_test.go
- [X] T006 [FR-002] Implement `core.ParseLink` and the link pattern (data-model.md → Link.Key, Link.Raw) in internal/core/link.go; switch internal/dotnet/scanner.go to it and delete its private pattern (existing .NET tests must stay green)
- [X] T007 [FR-011] Add the exclusion type (data-model.md → Exclusion.patterns) and the start-directory/exclusion parameters to `WalkFiles` in internal/core/walk.go; update every caller (internal/dotnet, internal/results) with an empty exclusion so behavior is unchanged; internal/speckit does not use `WalkFiles` and stays untouched (FR-012)
- [X] T008 [FR-009] Implement `core.TestSources` in internal/core/ports.go and update the `Test.Name` comment in internal/core/model.go for Go identities (data-model.md → Test)

**Checkpoint**: `go test ./...` is green with no behavior change; the core is ready for a second language

---

## Phase 3: User Story 1 - Audit a repository whose tests are written in Go (Priority: P1) 🎯 MVP

**Goal**: Go tests, their `// Spec:` links and `go test -json` results feed the three rules.

**Independent Test**: `aprumo audit testdata/fixtures/go-drift` reports exactly three findings and
exits 1 (quickstart.md scenario 2).

### Tests for User Story 1

- [X] T009 [P] [US1] [FR-001] [FR-002] [FR-004] [FR-005] Create unit fixture modules in internal/golang/testdata/ (tests and non-tests by name and signature, aliased and dot-imported `testing`, doc comments with and without Spec lines, `package x_test`, nested module, `testdata/`, `vendor/`, `.hidden/` and `_skip/` directories, `go.work`, `replace`); all `.go` files gofmt-formatted
- [X] T010 [P] [US1] [FR-001] [FR-002] [FR-003] [FR-013] Write failing scanner tests in internal/golang/scanner_test.go: test detection (research R3), links from doc comments only (blank line, body and `/* */` comments are not links), one value per line, malformed values, `Spec:` on a helper/`TestMain`/benchmark/type/package clause is an error with `path:line` (contract G1), unparseable source written to `t.TempDir()` is an error with `path:line:col`
- [X] T011 [P] [US1] [FR-004] [FR-005] Write failing source tests in internal/golang/source_test.go: module path from `go.mod` (comments, quotes, missing directive → error), import paths and identities, external test package, merged identities, nested modules, skipped directories, `go.work`/`replace` ignored, sorted output, `InputFiles` (data-model.md → Module, Source)
- [X] T012 [P] [US1] [FR-006] [FR-007] Create hand-written streams in internal/results/gotest/testdata/ (passing, failing subtest, skipped subtest, unfinished test, plain-text lines, package and build events only, UTF-8 BOM, UTF-16 LE with BOM, CRLF, corrupt `{` line)
- [X] T013 [P] [US1] [FR-006] [FR-007] [FR-013] Write failing reader tests in internal/results/gotest/gotest_test.go: outcomes, subtests mapped to the top-level test, unfinished → other, ignored lines and events, corrupt line → error with `path:line`, encodings (research R6)
- [X] T014 [P] [US1] [FR-007] Write failing tests in internal/core/outcome_test.go for `ResultTestName` cutting at the first `(` or `/` (data-model.md → TestResult table), and in internal/results/junit/junit_test.go for a Go JUnit file with `TestX/case` entries
- [X] T015 [P] [US1] [FR-008] [FR-013] Write failing tests in internal/results/source_test.go: default search adds `*.json` Go streams under `TestResults`, unrelated JSON ignored, `.json` without `{` line is an empty stream, configured non-result JSON is an error, corrupt stream is an error in both modes (research R7)
- [X] T016 [P] [US1] [FR-001] [FR-002] [FR-003] [FR-004] [FR-006] [FR-007] [FR-008] Create end-to-end fixtures testdata/fixtures/go-clean (with an unrelated `TestResults/settings.json`), go-drift, go-junit-subtests, go-misplaced-spec, go-external-package and go-nested-modules (quickstart.md scenarios 1–6 and 13)
- [X] T017 [US1] [FR-001] [FR-003] [FR-006] [FR-007] [FR-008] Write failing end-to-end tests with golden text reports (and one JSON golden for go-drift) in cmd/aprumo/run_go_test.go and testdata/golden/

### Implementation for User Story 1

- [X] T018 [P] [US1] [FR-004] [FR-005] Implement module discovery and the `module` directive reader in internal/golang/module.go (data-model.md → Module.Path, Module.File, Module.Dir; Module.Path required)
- [X] T019 [P] [US1] [FR-001] [FR-002] [FR-003] Implement the scanner with `go/parser` and `go/ast` in internal/golang/scanner.go (research R2–R4)
- [X] T020 [US1] [FR-004] [FR-005] Implement `golang.Source` (data-model.md → Source.Modules, Source.Exclude, Test.Name, Test.Links; packages, identities, merge, `InputFiles`) in internal/golang/source.go; make T010–T011 pass
- [X] T021 [P] [US1] [FR-006] [FR-007] Implement the Go JSON reader (data-model.md → gotest event.Action, event.Package, event.Test; TestResult.Name, TestResult.Outcome) in internal/results/gotest/gotest.go; make T013 pass
- [X] T022 [P] [US1] [FR-007] Change `ResultTestName` (data-model.md → TestResult.Name) in internal/core/outcome.go to cut at the first `(` or `/`; make T014 pass
- [X] T023 [US1] [FR-008] Add content sniffing and the `*.json` default search to internal/results/source.go (data-model.md → results Source.Globs), calling the gotest reader; make T015 pass
- [X] T024 [US1] [FR-001] [FR-006] Wire `core.TestSources{dotnet, golang}` and the Go input files (`--json` input check) in cmd/aprumo/run.go; make T016–T017 pass

**Checkpoint**: quickstart.md scenarios 1–6 and 13 pass; spec 001 scenarios still pass

---

## Phase 4: User Story 2 - Leave fixtures and other paths out of the audit (Priority: P1)

**Goal**: An `exclude` list keeps sample projects and result files out of the audit.

**Independent Test**: `aprumo audit testdata/fixtures/exclude-fixtures` ignores the sample
`.csproj` and the malformed `.trx` under the excluded directory and exits 0 (quickstart.md
scenario 7).

### Tests for User Story 2

- [X] T025 [P] [US2] [FR-011] [FR-013] Write failing config tests for `exclude` (list of globs, absolute, `..`, empty and malformed patterns are errors with `aprumo.yml:<line>`) in internal/config/config_test.go
- [X] T026 [P] [US2] [FR-011] Write failing adapter tests: excluded projects and sources are not read in internal/dotnet/source_test.go and internal/golang/source_test.go; excluded result files are not read even when `tests.results` selects them in internal/results/source_test.go
- [X] T027 [P] [US2] [FR-011] [FR-012] Create fixtures testdata/fixtures/exclude-fixtures, exclude-invalid and exclude-everything (`exclude: ["**"]`) (quickstart.md scenarios 7, 8, 14)
- [X] T028 [US2] [FR-011] [FR-012] Write failing end-to-end tests with golden reports in cmd/aprumo/run_exclude_test.go, including that the specs directory and the configuration file are read under `exclude: ["**"]`

### Implementation for User Story 2

- [X] T029 [US2] [FR-011] Parse and validate `exclude` (data-model.md → Configuration.Exclude) in internal/config/config.go (contracts/config.md); make T025 pass
- [X] T030 [US2] [FR-011] Add the `Exclude` field (data-model.md → Source.Exclude of the .NET, Go and results sources) and pass it to `WalkFiles` in internal/dotnet/source.go, internal/golang/source.go and internal/results/source.go; make T026 pass
- [X] T031 [US2] [FR-011] [FR-012] Pass the configured exclusion to the three sources (not to the Spec Kit source) in cmd/aprumo/run.go; make T027–T028 pass

**Checkpoint**: quickstart.md scenarios 7, 8 and 14 pass

---

## Phase 5: User Story 3 - Audit a repository with both .NET and Go tests (Priority: P2)

**Goal**: Both languages detected in one run; configuration version 2 selects projects per
language.

**Independent Test**: `aprumo audit testdata/fixtures/mixed-dotnet-go` with no configuration
exits 0, FR-001 covered only by .NET and FR-002 only by Go (quickstart.md scenario 9).

### Tests for User Story 3

- [X] T032 [P] [US3] [FR-010] Rewrite the configuration tests for version 2 in internal/config/config_test.go: `tests.dotnet.projects` and `tests.go.projects` (absent = detect, list, empty list = off), unknown language key, and the migration hint for `tests.projects` (contracts/config.md)
- [X] T033 [P] [US3] [FR-010] Write failing tests for selecting Go modules by `go.mod` globs (no match inside `testdata`/`vendor`, exclusion wins) in internal/golang/source_test.go
- [X] T034 [P] [US3] [FR-009] [FR-010] Create fixtures testdata/fixtures/mixed-dotnet-go (with `go-only.yml`), invalid-config-language and invalid-config-v1 (quickstart.md scenarios 9–12)
- [X] T035 [US3] [FR-009] [FR-010] Write failing end-to-end tests with golden reports in cmd/aprumo/run_mixed_test.go, and move the `tests.projects` cases of cmd/aprumo/run_exit_test.go to `tests.dotnet.projects`

### Implementation for User Story 3

- [X] T036 [US3] [FR-010] Implement configuration version 2 (data-model.md → Configuration.DotnetProjects, Configuration.GoProjects, Configuration.TestResults; nil ≠ empty; per-language sections; unknown-key hint) in internal/config/config.go; make T032 pass
- [X] T037 [US3] [FR-010] Implement module selection by globs (data-model.md → golang Source.Modules ← Configuration.GoProjects) in internal/golang/source.go; make T033 pass
- [X] T038 [US3] [FR-009] [FR-010] Wire per-language selection in cmd/aprumo/run.go; make T034–T035 pass

**Checkpoint**: quickstart.md scenarios 9–12 pass; all earlier scenarios still pass

---

## Phase 6: User Story 4 - Aprumo audits itself in its own CI (Priority: P2)

**Goal**: Aprumo's repository passes its own audit, and CI runs it on every change (RO-001 –
RO-003).

**Independent Test**: in a scratch copy, remove every link to one requirement and run the CI
steps; the audit step fails naming it (quickstart.md "Drift check on Aprumo itself").

- [ ] T039 [US4] Write the test for spec 001 FR-012 (run `audit` with no repository argument from inside testdata/fixtures/go-clean (created by T016) using `t.Chdir`), linked with `// Spec: 001/FR-012`, in cmd/aprumo/run_cwd_test.go (RO-002)
- [ ] T040 [US4] Add aprumo.yml at the repository root with `exclude: ["**/testdata"]` (research R12; RO-003)
- [ ] T041 [US4] Run the self-audit locally (quickstart.md "Self-audit"); fix every finding by adding missing `// Spec:` links or tests (never by excluding Aprumo's own tests) until it reports no findings (RO-002)
- [ ] T042 [US4] Add to .github/workflows/ci.yml, on both OS of the matrix: `mkdir -p TestResults && go test -json ./... > TestResults/go-test.json` and `go run ./cmd/aprumo audit`, both with `if: ${{ !cancelled() }}` and `shell: bash`, after the readable `go test ./...` step; no `-short` (research R12; RO-001)
- [ ] T043 [US4] Push and confirm both CI jobs run the audit and pass; then, on a throwaway branch, remove every link to one requirement and confirm the audit step fails naming it (SC-001, SC-003)

**Checkpoint**: CI audits Aprumo on every push and pull request; constitution Principle VI is fully met

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Guarantees that span stories, docs and the final validation

- [ ] T044 [P] [FR-013] Add the mixed-dotnet-go and go-drift fixtures to the determinism test (10 runs, identical output) in cmd/aprumo/determinism_test.go and to the read-only test in cmd/aprumo/readonly_test.go
- [ ] T045 [P] Write `TestGoAuditWithinBudget` (generated module with 5,000 Go tests in a 50-feature, 1,000-requirement repository; full audit under 5 s; skipped with `-short`) in internal/golang/perf_test.go (SC-004)
- [ ] T046 [P] Update README.md and README.pt-BR.md in the same commit: Go link comment, Go result command, mixed repositories, `exclude`, configuration version 2 with the migration table (research R14)
- [ ] T047 [P] Add a one-line note pointing to this feature's contracts at the top of specs/001-minimal-audit-cli/contracts/config.md and specs/001-minimal-audit-cli/contracts/conventions.md (research R14)
- [ ] T048 Run `gofmt -l .`, `go vet ./...` and `go test ./...`; run every quickstart.md scenario with the built binary and append a "Validation results" section to specs/002-go-adapter-self-audit/quickstart.md
- [ ] T049 Draft the pull request description, including the identity-rule change for result names with `/` (constitution: changes that alter existing findings) and the configuration v1 → v2 migration

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: no dependencies
- **Foundational (Phase 2)**: depends on Setup; blocks every user story
- **US1 (Phase 3)**: depends on Foundational
- **US2 (Phase 4)**: depends on Foundational; its Go-adapter parts (T026, T030) need T020 from US1,
  so run it after US1
- **US3 (Phase 5)**: depends on US1 (Go adapter) and US2 (`exclude` in the config it rewrites)
- **US4 (Phase 6)**: depends on US1 and US2 (Go adapter and exclusion); T039 needs the go-clean
  fixture from T016; T041 runs after US3 so the self-audit sees the final configuration shape
- **Polish (Phase 7)**: depends on all stories

### User Story Dependencies

```text
Setup → Foundational → US1 (P1, MVP) → US2 (P1) → US3 (P2) → US4 (P2, self-audit) → Polish
```

The stories are sequential because they share cmd/aprumo/run.go, internal/config/config.go and
internal/golang/source.go; each story stays independently testable through its own fixtures.

### Within Each Phase

- Fixtures and failing tests before implementation
- Module reader (T018) and scanner (T019) before the source (T020)
- Readers (T021, T022) before the combined result source (T023)
- Adapters before wiring in cmd/aprumo/run.go (T024, T031, T038)

### Parallel Opportunities

- Setup: T001, T002
- Foundational: T003–T005 together; T006–T008 touch different files and can run together after
  their tests
- US1: T009–T016 together; T018, T019, T021, T022 together
- US2: T025–T027 together
- US3: T032–T034 together
- Polish: T044–T047 together

---

## Parallel Example: User Story 1

```text
# Fixtures and failing tests together:
Task: "T009 Create unit fixture modules in internal/golang/testdata/"
Task: "T012 Create hand-written streams in internal/results/gotest/testdata/"
Task: "T013 Write failing reader tests in internal/results/gotest/gotest_test.go"
Task: "T014 Write failing ResultTestName and JUnit subtest tests"

# Independent implementations together:
Task: "T018 Implement module discovery in internal/golang/module.go"
Task: "T019 Implement the scanner in internal/golang/scanner.go"
Task: "T021 Implement the Go JSON reader in internal/results/gotest/gotest.go"
Task: "T022 Change ResultTestName in internal/core/outcome.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Phase 1: Setup
2. Phase 2: Foundational
3. Phase 3: User Story 1
4. **Stop and validate**: quickstart.md scenarios 1–6 and 13
5. Usable already on Go repositories without sample fixtures

### Incremental Delivery

1. Setup + Foundational → neutral core helpers, no behavior change
2. US1 → Go repositories audited (MVP)
3. US2 → `exclude` makes repositories with fixtures auditable
4. US3 → mixed repositories and configuration version 2
5. US4 → Aprumo audits itself in CI
6. Polish → determinism, performance, README (en + pt-BR), full quickstart run, PR notes

---

## Notes

- [P] tasks = different files, no dependencies on incomplete tasks
- `[FR-NNN]` markers refer to spec 002; after US4, Aprumo checks them on every CI run
- One commit per phase on branch `002-go-adapter-self-audit`, pushed after each phase
- Go is new to the author: implementation should explain new Go idioms briefly where they first
  appear (`go/ast` walking, `encoding/json` line decoding, `t.Chdir`, `t.TempDir`)
