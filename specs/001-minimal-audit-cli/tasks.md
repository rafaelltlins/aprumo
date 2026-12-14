---

description: "Task list for 001-minimal-audit-cli"
---

# Tasks: Minimal Audit CLI

**Input**: Design documents from `/specs/001-minimal-audit-cli/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. The constitution requires them (Principle VI: every rule has a violation
test and a clean-case test; Workflow: rule and parser changes ship with fixtures; Principle I:
determinism test). Write each test first and see it fail before implementing.

**Organization**: Tasks are grouped by user story so each story can be implemented and tested on
its own.

## Format: `[ID] [P?] [Story] [FR-NNN…] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: Which user story the task belongs to (US1–US4)
- **[FR-NNN]**: Requirements of this feature that the task implements or tests (Aprumo convention,
  [contracts/conventions.md](contracts/conventions.md) §3). Tasks without a marker (setup,
  scaffolding, docs) are outside the "task done without a passing test" rule.
- Go tests that verify a requirement carry a `// Spec: 001/FR-NNN` comment (research R15).

## Path Conventions

Single Go module at the repository root (plan.md → Project Structure): `cmd/aprumo/`,
`internal/<package>/`, tests next to code as `*_test.go`, fixtures in `testdata/fixtures/`, golden
reports in `testdata/golden/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [X] T001 Initialize the Go module `github.com/rafaelltlins/aprumo` with `go 1.27` in go.mod (research R1)
- [X] T002 Create the directory layout from plan.md (cmd/aprumo, internal/{core,rules,speckit,dotnet,results/trx,results/junit,config,report}, testdata/{fixtures,golden}, scripts) with a `doc.go` package comment in each internal package
- [X] T003 [P] Add .gitignore entries for Go build output (`bin/`, `*.exe`, `*.test`, `*.out`) and the local JSON report `out.json` in .gitignore
- [X] T004 [P] Add .editorconfig (UTF-8, LF, tabs for .go, 2 spaces for .md/.yml/.json) in .editorconfig
- [X] T005 [P] Add cross-compilation scripts for windows/linux/darwin × amd64/arm64 with `CGO_ENABLED=0` in scripts/build.ps1 (`#Requires -Version 7`) and scripts/build.sh (research R16)
- [X] T006 Add a GitHub Actions workflow that runs on push and pull_request: `gofmt -l .` (fails if any file is listed), `go vet ./...` and `go test ./...` on ubuntu-latest and windows-latest, with the Go version read from go.mod (`actions/setup-go` `go-version-file`); do it after T002 so the module has packages, in .github/workflows/ci.yml

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Model, ports, readers and the CLI skeleton that every story needs

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

### Core model and ports

- [X] T007 Implement the core entities in internal/core/model.go: data-model.md `Location.Path`, `Location.Line`, `Feature.Key`, `Feature.Dir`, `Requirement.ID`, `Task.ID`, `Task.Description`, `Task.Done`, `Task.Cites`, `Test.Name`, `Link.Raw`, `Link.Key`, `TestResult.Outcome`, `Finding.Rule`, `Finding.Subject`, `Finding.Related`, `Report.SchemaVersion`, `Report.Counts`, `Report.ExitCode`; include the requirement key and task key helpers
- [X] T008 Define the `SpecSource`, `TestSource` and `ResultSource` ports in internal/core/ports.go (data-model.md → Ports)
- [X] T009 [P] Implement shared input helpers in internal/core/textio.go: UTF-8 BOM stripping, CRLF → LF, repository-relative `/` paths for data-model.md `Location.Path` (research R13)
- [X] T010 [P] Implement the deterministic directory walker (lexical order; skips `.git`, `bin`, `obj`, `node_modules`) and `**` glob matching in internal/core/walk.go (research R11, R13)
- [X] T011 [P] Unit tests for BOM/CRLF handling, path normalization, walk order and glob matching in internal/core/textio_test.go and internal/core/walk_test.go

### Spec Kit adapter (SDD input)

- [X] T012 [P] [FR-001] [FR-002] [FR-003] [FR-018] Create Spec Kit 1.5.0 parser fixtures copied from real generated artifacts (spec.md with FR lines and "see FR-002" references, tasks.md with done/pending tasks and `[FR-NNN]` markers, sequential and timestamp feature directories, `.specify/init-options.json`) in internal/speckit/testdata/
- [X] T013 [P] [FR-001] [FR-002] Write failing tests for feature discovery, data-model.md `Feature.Key` derivation, requirement definition parsing, duplicate `Requirement.ID` and duplicate `Feature.Key` errors in internal/speckit/spec_test.go
- [X] T014 [P] [FR-003] Write failing tests for task parsing (data-model.md `Task.ID`, `Task.Done`, `Task.Cites` de-duplicated and sorted) and the "checkbox line without a T-ID" error in internal/speckit/tasks_test.go
- [X] T015 [FR-001] [FR-002] Implement feature discovery and requirement parsing (research R3, R5; data-model.md `Feature.Requirements` sorted by ID, `Requirement.Feature` = the feature key, `Requirement.Where` = the definition line) in internal/speckit/spec.go
- [X] T016 [FR-003] Implement task parsing (research R4; data-model.md `Feature.Tasks` sorted by ID, `Task.Feature` = the feature key, `Task.Where` = the task line) in internal/speckit/tasks.go
- [X] T017 [FR-018] Implement `.specify/init-options.json` version detection and the `SpecSource` adapter in internal/speckit/source.go

### .NET adapter (language)

- [X] T018 [P] [FR-004] [FR-005] Create C# fixtures in internal/dotnet/testdata/: xUnit, NUnit and MSTest test classes with `Spec` attributes (short names, `Attribute` suffix, namespace prefix, several per method), block and file-scoped namespaces, nested and partial classes, attributes and `"Spec"` text inside comments and every string form (regular, verbatim, interpolated, raw), plus .csproj files for each detection rule
- [X] T019 [P] [FR-004] Write failing tests for test-project detection (research R6) in internal/dotnet/project_test.go
- [X] T020 [P] [FR-004] [FR-005] Write failing tests for the C# scanner: data-model.md `Test.Name` (namespace + type + method, nested with `+`), `Link.Raw`, `Link.Key` (well-formed vs malformed values), class-level `Spec` error and non-literal value error, in internal/dotnet/scanner_test.go
- [X] T021 [FR-004] Implement test-project detection from .csproj content in internal/dotnet/project.go
- [X] T022 [FR-004] [FR-005] Implement the C# tokenizer that skips comments, strings and char literals in internal/dotnet/lexer.go (research R7 step 1)
- [X] T023 [FR-004] [FR-005] Implement the scanner (namespaces, types, attribute lists, `Spec` links) on top of the tokenizer, with data-model.md `Test.Links` de-duplicated and sorted, `Test.Where` = the method declaration line and `Link.Where` = the attribute line, in internal/dotnet/scanner.go (research R7 steps 2–4)
- [X] T024 [FR-004] Implement the `TestSource` adapter that scans every test project in internal/dotnet/source.go

### Audit flow and CLI skeleton

- [X] T025 [FR-016] Implement the audit orchestrator in internal/core/audit.go: load via ports, run registered rules, sort data-model.md `Report.Findings` by `Finding.Rule` order then `Location.Path`, `Location.Line`, `Finding.Subject`, fill `Report.Counts` with every rule (zeros included) and `Report.ExitCode`
- [X] T026 [FR-014] Implement the text report writer in internal/report/text.go per contracts/cli.md → Text report format (header, Spec Kit notice, rule sections with counts, result line)
- [X] T027 [FR-012] [FR-013] Implement `run(args, stdout, stderr) int` with the `audit`, `version` and `help` commands, the `<repository>` argument and exit codes 0/1/2 in cmd/aprumo/run.go, and `os.Exit(run(...))` in cmd/aprumo/main.go (contracts/cli.md)

**Checkpoint**: `aprumo audit` runs end to end with no rules registered and prints `Result: no findings`

---

## Phase 3: User Story 1 - Find requirements that no test covers (Priority: P1) 🎯 MVP

**Goal**: Report every requirement that no test links to, and fail.

**Independent Test**: `aprumo audit testdata/fixtures/uncovered-requirement` reports only
`001/FR-003` and exits 1 (quickstart.md scenario 2).

### Tests for User Story 1

- [X] T028 [P] [US1] [FR-008] Create fixtures testdata/fixtures/clean, testdata/fixtures/uncovered-requirement, testdata/fixtures/same-id-two-features (spec.md, tasks.md, a .NET test project with linked tests) and testdata/fixtures/no-test-project (specs without any .NET test project)
- [X] T029 [P] [US1] [FR-008] [FR-002] Write failing rule tests (violation, clean case, same ID in two features, no test project → every requirement reported) in internal/rules/uncovered_requirement_test.go
- [X] T030 [P] [US1] [FR-008] [FR-014] Write failing end-to-end tests with golden text reports for the four fixtures in cmd/aprumo/run_us1_test.go and testdata/golden/

### Implementation for User Story 1

- [X] T031 [US1] [FR-008] Implement the `requirement-without-test` rule (data-model.md → Rules; `Finding.Where` = requirement definition; build data-model.md `Finding.Message` from the finding's own fields only) in internal/rules/uncovered_requirement.go
- [X] T032 [US1] [FR-008] Register the rule in the audit flow in cmd/aprumo/run.go and make T028–T030 pass

**Checkpoint**: User Story 1 works on its own; MVP gate for uncovered requirements

---

## Phase 4: User Story 4 - Use Aprumo as a gate in a Git hook and in CI (Priority: P1)

**Goal**: Reliable exit codes, no partial verdicts, optional config, JSON output, identical
reports on every run.

**Independent Test**: clean fixture → 0, drift fixture → 1, invalid config → 2 with empty stdout;
10 runs produce identical output (quickstart.md scenarios 1, 10, 12 and the determinism check).

### Tests for User Story 4

- [X] T033 [P] [US4] [FR-013] [FR-017] Create fixtures testdata/fixtures/invalid-config (unknown key in aprumo.yml), testdata/fixtures/class-level-spec and testdata/fixtures/no-specs
- [X] T034 [P] [US4] [FR-017] Write failing tests for config loading: defaults, overrides, unknown keys, wrong types, absolute paths and `..` rejected, in internal/config/config_test.go
- [X] T035 [P] [US4] [FR-015] Write failing tests that the JSON report validates against contracts/report.schema.json and matches golden files in internal/report/json_test.go
- [X] T036 [P] [US4] [FR-013] Write failing end-to-end tests for exit codes 0/1/2 (exit 2 for testdata/fixtures/invalid-config, testdata/fixtures/class-level-spec and testdata/fixtures/no-specs), empty stdout and no JSON file on exit 2, `--json` pointing at an input file → exit 2 with the file unchanged, and the unknown-command usage error in cmd/aprumo/run_exit_test.go
- [X] T037 [P] [US4] [FR-016] Write a failing determinism test that runs the same audit 10 times and compares text and JSON byte for byte in cmd/aprumo/determinism_test.go
- [X] T038 [P] [US4] [FR-007] Write a failing read-only test that hashes every fixture file before and after an audit in cmd/aprumo/readonly_test.go

### Implementation for User Story 4

- [X] T039 [US4] [FR-017] Implement `aprumo.yml` loading and validation with go.yaml.in/yaml/v3 (strict mode, contracts/config.md) in internal/config/config.go, and run `go get go.yaml.in/yaml/v3@v3.0.6`
- [X] T040 [US4] [FR-017] Apply config overrides (`specs`, `tests.projects`, `tests.results`) to the adapters and add the `--config` flag in cmd/aprumo/run.go
- [X] T041 [US4] [FR-015] Implement the JSON writer (data-model.md `Report.Tool`, `Report.SchemaVersion`, `Report.Counts`, `Report.ExitCode`; findings with `path`, `line`, `subject`, `related`, `message`) in internal/report/json.go
- [X] T042 [US4] [FR-015] [FR-013] Add the `--json <file>` flag; write the file only when the audit completes, and reject (exit 2) a path that is one of the audit's input files, in cmd/aprumo/run.go
- [X] T043 [US4] [FR-013] Route every adapter and config error to `aprumo: error: …` on stderr with exit 2 and no stdout in cmd/aprumo/run.go
- [X] T044 [US4] [FR-018] Show the "Spec Kit <detected> is not verified" notice in internal/report/text.go and data-model.md `Report.SpecKit` in internal/report/json.go

**Checkpoint**: Aprumo can gate a hook or pipeline: exit code alone decides, output is stable

---

## Phase 5: User Story 2 - Find orphan tests (Priority: P2)

**Goal**: Report every test link that points to a missing requirement or is malformed.

**Independent Test**: `aprumo audit testdata/fixtures/orphan-test` reports the link to
`001/FR-099` and exits 1; the same test still covers its valid requirement (quickstart.md
scenarios 4 and 5).

### Tests for User Story 2

- [X] T045 [P] [US2] [FR-009] Create fixtures testdata/fixtures/orphan-test (one valid and one missing link on the same test) and testdata/fixtures/malformed-link (value `FR-003` without feature)
- [X] T046 [P] [US2] [FR-009] Write failing rule tests (missing requirement, malformed value, test with one valid and one dangling link, duplicate link counted once) in internal/rules/orphan_link_test.go
- [X] T047 [P] [US2] [FR-009] Write failing end-to-end tests with golden reports for both fixtures in cmd/aprumo/run_us2_test.go

### Implementation for User Story 2

- [X] T048 [US2] [FR-009] Implement the `orphan-test` rule (data-model.md `Link.Key` empty or unresolved → finding; `Finding.Related` = `[Link.Raw]`; build data-model.md `Finding.Message` from the finding's own fields only) in internal/rules/orphan_link.go
- [X] T049 [US2] [FR-009] Register the rule in the audit flow in cmd/aprumo/run.go and make T045–T047 pass

**Checkpoint**: User Stories 1, 4 and 2 work independently

---

## Phase 6: User Story 3 - Find tasks marked done without a passing test (Priority: P3)

**Goal**: Read TRX and JUnit XML results and report done tasks whose cited requirements lack a
passing test.

**Independent Test**: `aprumo audit testdata/fixtures/task-failing-test` reports only the task
backed by a failing test and exits 1 (quickstart.md scenarios 6–9).

### Tests for User Story 3

- [X] T050 [P] [US3] [FR-006] Create hand-written result fixtures in internal/results/trx/testdata/ and internal/results/junit/testdata/: all outcome values, theory/data-driven cases with argument lists, nested classes, `<testsuites>` and `<testsuite>` roots, and one malformed file each
- [X] T051 [P] [US3] [FR-006] [FR-011] Write failing tests for the TRX reader (data-model.md `TestResult.Name`, `TestResult.Outcome` mapping from research R9) in internal/results/trx/trx_test.go
- [X] T052 [P] [US3] [FR-006] [FR-011] Write failing tests for the JUnit XML reader (data-model.md `TestResult.Name`, `TestResult.Outcome` mapping from research R10) in internal/results/junit/junit_test.go
- [X] T053 [P] [US3] [FR-010] [FR-011] Create fixtures testdata/fixtures/task-failing-test, testdata/fixtures/task-partial-evidence, testdata/fixtures/theory-one-case-fails and testdata/fixtures/trx-and-junit
- [X] T054 [P] [US3] [FR-010] [FR-011] Write failing rule tests (passing evidence, failing/skipped/missing results, partial evidence, task without `[FR-NNN]` ignored, pending task ignored, cited requirement that does not exist, aggregate outcome across files, result entry for a test that no longer exists in the source is ignored) in internal/rules/unproven_task_test.go
- [X] T055 [P] [US3] [FR-010] Write failing end-to-end tests with golden reports for the four fixtures in cmd/aprumo/run_us3_test.go

### Implementation for User Story 3

- [X] T056 [P] [US3] [FR-006] Implement the TRX reader (research R8, R9; data-model.md `TestResult.Source` = the result file with line 0) in internal/results/trx/trx.go
- [X] T057 [P] [US3] [FR-006] Implement the JUnit XML reader (research R8, R10; data-model.md `TestResult.Source` = the result file with line 0) in internal/results/junit/junit.go
- [X] T058 [US3] [FR-006] Implement default result-file discovery and the combined `ResultSource` (research R11; JUnit roots detected by element name; parse errors → exit 2) in internal/results/source.go
- [X] T059 [US3] [FR-011] Implement the aggregate outcome per test (data-model.md → TestResult, "passed only if every result passed") in internal/core/outcome.go
- [X] T060 [US3] [FR-010] Implement the `task-done-without-passing-test` rule (data-model.md `Task.Done`, `Task.Cites`; `Finding.Related` = unproven requirement keys; data-model.md `Finding.Description` = the task description without markers; build data-model.md `Finding.Message` from the finding's own fields only) in internal/rules/unproven_task.go
- [X] T061 [US3] [FR-010] Wire the result sources and register the rule in cmd/aprumo/run.go and make T050–T055 pass

**Checkpoint**: All three rules and the gate work; quickstart.md scenarios 1–15 pass

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Performance, documentation and final validation

- [ ] T062 [P] Write a generator for a large fixture (50 features, 1,000 requirements, 5,000 tests) a test that fails if the full audit takes longer than 5 s, and a benchmark for tracking, in internal/core/audit_perf_test.go (SC-004, research R17)
- [ ] T063 [P] Write the English README (what Aprumo checks, install/build, conventions summary linking contracts/conventions.md, Git hook and CI examples, exit codes) in README.md
- [ ] T064 [P] Write the pt-BR reading copy of the README, same content and version, in README.pt-BR.md (constitution → pt-BR reading copies)
- [ ] T065 Run `gofmt -l .`, `go vet ./...` and `go test ./...` and fix every issue
- [ ] T066 Run every scenario in specs/001-minimal-audit-cli/quickstart.md, including the determinism, read-only and gate checks, and record the results in specs/001-minimal-audit-cli/quickstart.md

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: no dependencies
- **Foundational (Phase 2)**: depends on Setup; blocks every user story
- **US1 (Phase 3)**: depends on Foundational
- **US4 (Phase 4)**: depends on Foundational; its end-to-end tests use the US1 fixtures and rule,
  so run it after US1
- **US2 (Phase 5)**: depends on Foundational only
- **US3 (Phase 6)**: depends on Foundational only
- **Polish (Phase 7)**: depends on all stories

### User Story Dependencies

```text
Setup → Foundational ─┬─ US1 (P1, MVP) ── US4 (P1, gate)
                      ├─ US2 (P2)
                      └─ US3 (P3)
                                         └──────── Polish
```

US1, US2 and US3 each add one rule and touch only their own rule file, fixtures and test files;
their only shared file is cmd/aprumo/run.go (one registration line each).

### Within Each Phase

- Fixtures and failing tests before implementation
- Tokenizer (T022) before scanner (T023) before source (T024)
- Readers (T056, T057) before the combined source (T058)
- Rule implementation before registration in cmd/aprumo/run.go

### Parallel Opportunities

- Setup: T003, T004, T005 (T006 after T002)
- Foundational: T009–T011; the Spec Kit block (T012–T017) and the .NET block (T018–T024) run in
  parallel with each other
- Tests of each story ([P] tasks) run in parallel
- After Foundational, US2 and US3 can proceed in parallel with US1 → US4
- Polish: T062, T063, T064

---

## Parallel Example: User Story 3

```text
# Fixtures and failing tests together:
Task: "T050 Create hand-written result fixtures in internal/results/{trx,junit}/testdata/"
Task: "T051 Write failing tests for the TRX reader in internal/results/trx/trx_test.go"
Task: "T052 Write failing tests for the JUnit XML reader in internal/results/junit/junit_test.go"
Task: "T053 Create task fixtures in testdata/fixtures/"

# Both readers together:
Task: "T056 Implement the TRX reader in internal/results/trx/trx.go"
Task: "T057 Implement the JUnit XML reader in internal/results/junit/junit.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Phase 1: Setup
2. Phase 2: Foundational
3. Phase 3: User Story 1
4. **Stop and validate**: quickstart.md scenarios 1–3
5. Usable already as a local check for uncovered requirements

### Incremental Delivery

1. Setup + Foundational → skeleton CLI
2. US1 → uncovered requirements (MVP)
3. US4 → safe to put in a Git hook and CI (config, JSON, exit 2, determinism)
4. US2 → orphan tests
5. US3 → done tasks proven by passing tests
6. Polish → performance check, README (en + pt-BR), full quickstart run

---

## Notes

- [P] tasks = different files, no dependencies on incomplete tasks
- `[FR-NNN]` markers make this list auditable by Aprumo itself once a Go adapter exists
- Commit after each task or logical group; stop at any checkpoint to validate a story
- Go is new to the author: implementation should explain Go idioms briefly where they first
  appear (errors as values, packages, interfaces, table-driven tests)
