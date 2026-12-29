---

description: "Task list for 004-javascript-adapter"
---

# Tasks: JavaScript and TypeScript Adapter

**Input**: Design documents from `/specs/004-javascript-adapter/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. The constitution requires them (Principle VI; parser changes ship with
fixtures; Principle I: determinism test). Write each test first and see it fail before
implementing.

**Organization**: Tasks are grouped by user story so each story can be implemented and tested on
its own.

## Format: `[ID] [P?] [Story] [FR-NNN…] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: Which user story the task belongs to (US1–US5)
- **[FR-NNN]**: Requirements of **this** feature (004) that the task implements or tests. Setup,
  docs and the repository obligations RO-001 – RO-006 carry no marker: they are outside the "task
  done without a passing test" rule.
- Every Go test that verifies a requirement carries `// Spec: 004/FR-NNN` in its doc comment.
- Aprumo audits this list in CI. Mark a task `[X]` only when every requirement it cites has a
  passing linked test. In a phase, that is normally at the end, in the phase's commit.

## Path Conventions

Single Go module at the repository root (plan.md → Project Structure). Tests sit next to code as
`*_test.go`; end-to-end fixtures in `testdata/fixtures/js-*`; golden reports in `testdata/golden/`.
Every fixture is invented. Source that must fail to parse may be committed here (Go tools ignore
it). `J…` means a section of [contracts/conventions.md](contracts/conventions.md), `R…` one of
[research.md](research.md).

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green CI from the first commit, and real reports to build against

> `run_javascript_test.go` cannot be called `run_js_test.go`: Go would build it only for `GOOS=js`.

- [X] T001 Create the package doc of the new adapter in internal/javascript/doc.go (one paragraph, as the existing doc.go files)
- [X] T002 Create internal/javascript/pending_test.go with one skipped test per requirement FR-001 to FR-020, each linked with its `// Spec: 004/FR-NNN` line and calling `t.Skip("spec 004: not implemented")`; confirm the self-audit reports no findings (R12). A later task that adds a real linked test for a requirement deletes its placeholder
- [X] T003 Ask the maintainer once for all the downloads this feature needs, to a scratch folder outside the repository: Node 20, 22, 24 and 26, TypeScript 5, Vitest 3, 4 and 5, and Jest 29 and 30 with jest-junit 16 and 17. Then run invented tests with every Node version and confirm in the real JUnit output: the `file` attribute from Node 24 on, its value for TypeScript compiled with source maps and `--enable-source-maps`, the escaping of quotes and line breaks, and the entry of a test marked `expectFailure`. Run the same invented tests with every Vitest and Jest version too, and save one report per version in internal/javascript/testdata/reports/ for the matcher tests. Record the results in specs/004-javascript-adapter/research.md (R7, R8); if a fact is wrong, stop and correct spec.md and the contract first
- [X] T004 Create testdata/fixtures/js-README.md: per result file, here and in internal/javascript/testdata/reports/, the runner, its exact version and the command; how machine paths are replaced with `/repo/...`; the rule that result files are never edited by hand to pass a test (R12; RO-005)

**Checkpoint**: CI is green with 20 placeholders; the Node facts of the spec are confirmed by real
runs

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: the tokenizer, the raw report entries and the matching port that every story uses

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T005 [P] [FR-015] Write failing tokenizer tests in internal/javascript/lexer_test.go: a table of hard cases (nested templates, division or regular expression, character classes, JSX text and attributes, `<T>` as type arguments, assertion or generic arrow function by extension, comments, `#!` line, BOM, CRLF, missing `;` before a block), the errors for each unterminated construct with its line, and the 1,000-level limit (R2, R4)
- [X] T006 [P] [FR-018] Write failing tests in internal/results/junit/junit_test.go and internal/results/source_test.go for the raw entries: uncut titles, class name, `file`, nested suite names, groups, root without attributes, document order; and that the existing results of every current test file are unchanged (R6)
- [X] T007 [P] [FR-018] Write failing tests in internal/core/audit_test.go for the matchers: called after the tests are read, matched results added to the existing ones, unused results passed to the checks, no change when there is no matcher
- [X] T008 [FR-015] Implement the tokenizer with its own bounded stack in internal/javascript/lexer.go; make T005 pass; add a fuzz test (`FuzzLexer`: no panic, always ends) in internal/javascript/lexer_test.go
- [X] T009 [P] [FR-018] Add `ReportEntry` (data-model.md → ReportEntry.Class, ReportEntry.Title, ReportEntry.File, ReportEntry.Suites, ReportEntry.Group, ReportEntry.PlainRoot, ReportEntry.Outcome, ReportEntry.Source) and `UnusedResult` (data-model.md → UnusedResult.Test, UnusedResult.Reason) to internal/core/model.go, the `ResultMatcher` and `EntrySource` ports to internal/core/ports.go, and `Auditor.Matchers`, `Auditor.Entries` and `Input.Unused` to internal/core/audit.go; make T007 pass
- [X] T010 [FR-018] Return the raw entries from internal/results/junit/junit.go and expose them with `Entries()` in internal/results/source.go; make T006 pass (needs T009)

**Checkpoint**: `go test ./...` is green and every existing golden report is byte-identical

---

## Phase 3: User Story 1 - Audit a project tested with Node's own runner (Priority: P1) 🎯 MVP

**Goal**: tests written for `node:test`, with links in comments or titles, feed the three rules.

**Independent Test**: `aprumo audit testdata/fixtures/js-node-drift` reports exactly three findings
and exits 1 (quickstart.md scenario 2).

### Tests for User Story 1

- [X] T011 [P] [US1] [FR-002] [FR-003] [FR-004] [FR-008] Write failing scanner tests in internal/javascript/scanner_test.go: every test and group name and variant of J3, calls that are not tests (`x.test(...)`, `test.before`, method definitions), type arguments, `await`, nested groups, subtests, tests in loops and helper functions, decoded titles, comment blocks (blank line, other lines, block comments), several links, and a commented-out test that must not pass its link on
- [X] T012 [P] [US1] [FR-005] [FR-020] Write failing tests in internal/javascript/links_test.go: a table of every value given as an example in FR-005 and J1 (link, malformed, ignored; letter case; spaces in brackets), and equal, different and partly malformed sets in both forms with the error text's file, line and values, including a form that is wrong only in letter case
- [X] T013 [P] [US1] [FR-001] [FR-008] Write failing source tests in internal/javascript/source_test.go: the eight extensions, default names and `__tests__`, exact case, folders never searched, exclusion, identities and their display, merged identities, sorted output, `InputFiles`
- [X] T014 [P] [US1] [FR-009] [FR-010] [FR-011] [FR-012] [FR-013] Write failing matcher tests in internal/javascript/match_test.go for the Node reports in internal/javascript/testdata/reports/: with and without `file`, whole titles with `(`, `/`, `,`, ` > `, quotes and line breaks from each Node version, repeated titles in test files and in other files, absolute path of the repository, a parent hidden by its subtests, failed, skipped and repeated results
- [X] T015 [P] [US1] Create the fixtures js-node-clean, js-node-drift, js-skipped, js-link-mismatch, js-malformed-link and js-commented-out in testdata/fixtures/ with result files from real Node runs, listed in js-README.md (quickstart.md scenarios 1–5 and 18)
- [X] T016 [US1] [FR-001] [FR-005] [FR-009] [FR-020] Write failing end-to-end tests with golden reports (text, and JSON for js-node-drift) in cmd/aprumo/run_javascript_test.go and testdata/golden/

### Implementation for User Story 1

- [X] T017 [US1] [FR-003] [FR-004] [FR-005] Implement link reading, values close to a link and link text in internal/javascript/links.go with the patterns of J1; make the table of T012 pass
- [X] T018 [US1] [FR-002] [FR-003] [FR-004] [FR-008] [FR-020] Implement the scanner (data-model.md → Scanned call.kind, Scanned call.path, Scanned call.line, Scanned call.comment links, Scanned call.title links) in internal/javascript/scanner.go; make T011 and T012 pass
- [X] T019 [US1] [FR-001] [FR-008] Implement the source and its index of all tests (data-model.md → Source.Root, Source.Files with `nil` only, Source.Exclude, Test.Name) in internal/javascript/source.go; make T013 pass
- [X] T020 [US1] [FR-009] [FR-010] [FR-011] [FR-012] [FR-013] Implement the matcher for Node reports in internal/javascript/match.go: runner recognition, title comparison (R7), file by absolute path, titles alone with the lazily read other files (R8), hidden parents (R10); make T014 pass
- [X] T021 [US1] [FR-001] [FR-009] Wire the adapter as test source and matcher, and its input files, in cmd/aprumo/run.go; make T016 pass
- [X] T022 [US1] Delete the placeholders of the requirements now covered from internal/javascript/pending_test.go, and run the self-audit

**Checkpoint**: quickstart.md scenarios 1–5 and 18 pass; all earlier fixtures give the same reports

---

## Phase 4: User Story 2 - Adopt Aprumo in a project full of older tests (Priority: P1)

**Goal**: old, unlinked tests of any style cause no finding and no error.

**Independent Test**: `aprumo audit testdata/fixtures/js-adoption` exits 0 with no findings
(quickstart.md scenario 6).

### Tests for User Story 2

- [X] T023 [P] [US2] [FR-015] Write failing tests in internal/javascript/source_test.go: a file that cannot be parsed is skipped without link text and an error with it (each kind of link text of J2), unlinked run-time titles, prose `// Spec:` comments, Flow syntax without links
- [X] T024 [P] [US2] Create the fixture testdata/fixtures/js-adoption: 150 invented unlinked tests in varied styles, one file that is not valid code, one prose `// Spec:` comment, failing old results, and one new feature with a passing linked test (quickstart.md scenario 6; SC-002)
- [X] T025 [US2] [FR-015] [FR-018] Write the failing end-to-end test with its golden report in cmd/aprumo/run_javascript_test.go

### Implementation for User Story 2

- [X] T026 [US2] [FR-015] Apply the link-text rule to files that cannot be parsed in internal/javascript/source.go; make T023–T025 pass

**Checkpoint**: quickstart.md scenario 6 passes

---

## Phase 5: User Story 3 - Know why a test's result could not be used (Priority: P1)

**Goal**: a line to fix, or a reason in the finding, for everything Aprumo cannot be sure of.

**Independent Test**: js-runtime-title exits 2 with file and line; js-repeated-title,
js-repeated-title-other-file, js-hidden-parent and js-no-result report the done task with its reason
(quickstart.md scenarios 7, 8, 11, 22 and 23).

### Tests for User Story 3

- [X] T027 [P] [US3] [FR-006] [FR-007] [FR-019] Write failing tests in internal/javascript/scanner_test.go and internal/javascript/source_test.go: run-time titles of tests and groups, placeholders with `.each` and `.for`, links on groups, hooks, helpers, `import` lines and subtests in both forms, comments inside a test's body that are ignored, close values that are ignored there, and the first error in path and line order
- [X] T028 [P] [US3] [FR-011] [FR-013] [FR-014] Write failing matcher tests in internal/javascript/match_test.go: relative and foreign absolute paths that mean one or several files, excluded and unselected files as candidates, titles deciding between readable candidates, an exact path that is not preferred, a drive letter in another case, and each reason of J6 except the Jest and marked-test ones, including the shared sentence when no report has JavaScript results
- [X] T029 [P] [US3] [FR-014] [FR-018] Write failing rule tests in internal/rules/unproven_task_test.go: reasons in test order, equal reasons printed once, requirements that also have tests without reasons, no language name in the rule's own text, and a byte-identical message without unused results
- [X] T030 [P] [US3] Create the fixtures js-runtime-title, js-repeated-title, js-repeated-title-files, js-link-on-group, js-hidden-parent, js-compiled (with and without source maps), js-repeated-title-other-file and js-no-result in testdata/fixtures/ with result files from real runs, listed in js-README.md (quickstart.md scenarios 7–11, 17, 22 and 23). Add an exception for the `dist/` folder of js-compiled to .gitignore, as for the existing `bin/` fixtures, and confirm with `git status` that its files are listed
- [X] T031 [US3] [FR-006] [FR-007] [FR-011] [FR-013] [FR-014] Write failing end-to-end tests with golden reports in cmd/aprumo/run_javascript_test.go

### Implementation for User Story 3

- [X] T032 [US3] [FR-006] [FR-007] Implement the errors of J2 in internal/javascript/scanner.go, naming what the link is on and the way out
- [X] T033 [US3] [FR-019] Report the first error in path and line order in internal/javascript/source.go; make T027 pass
- [X] T034 [US3] [FR-011] [FR-013] [FR-014] Implement file candidates (R8, rule 2) and the unused results with their reasons (data-model.md → UnusedResult.Test, UnusedResult.Reason) in internal/javascript/match.go; make T028 pass
- [X] T035 [US3] [FR-014] Append the reasons to the message in internal/rules/unproven_task.go, printing equal ones once and knowing no language (constitution, Principle V); make T029 and T031 pass

**Checkpoint**: quickstart.md scenarios 7–11, 17, 22 and 23 pass

---

## Phase 6: User Story 4 - Audit projects tested with Vitest or Jest (Priority: P2)

**Goal**: the same audit with the reports of Vitest and Jest.

**Independent Test**: js-vitest and js-jest report exactly their planted findings (quickstart.md
scenarios 12 and 13).

### Tests for User Story 4

- [ ] T036 [P] [US4] [FR-009] [FR-010] Write failing matcher tests in internal/javascript/match_test.go for the Vitest and Jest reports in internal/javascript/testdata/reports/: recognition, relative paths with `/` and `\`, top-level tests with an empty class name, default Jest settings (a linked test recognized by its titles joined with spaces), unknown reports
- [ ] T037 [US4] [FR-012] [FR-014] Write failing tests in internal/javascript/scanner_test.go and internal/javascript/match_test.go for tests marked to-do or expected to fail (every modifier and option of J5, `false`, a condition, a mark on a group, with and without a result) and for tests that passed in one run and were skipped in another
- [ ] T038 [P] [US4] Create the fixtures js-vitest (TypeScript), js-jest, js-jest-default, js-partly-skipped, js-expected-failure, and js-monorepo and js-monorepo-excluded with Vitest reports, in testdata/fixtures/ with result files from real runs, listed in js-README.md (quickstart.md scenarios 12–16, 19 and 24)
- [ ] T039 [US4] [FR-009] [FR-011] [FR-012] [FR-014] Write failing end-to-end tests with golden reports in cmd/aprumo/run_javascript_test.go

### Implementation for User Story 4

- [ ] T040 [US4] [FR-009] [FR-010] Add the Vitest and Jest forms (R7) to internal/javascript/match.go; make T036 and the monorepo cases of T039 pass
- [ ] T041 [US4] [FR-012] [FR-014] Read the marks (data-model.md → Scanned call.no evidence) in internal/javascript/scanner.go and add their reasons, "partly skipped" and the Jest settings reason to internal/javascript/match.go; make T037 and T039 pass

**Checkpoint**: quickstart.md scenarios 12–16, 19 and 24 pass

---

## Phase 7: User Story 5 - Mix JavaScript with other languages, or leave it out (Priority: P2)

**Goal**: one report for three languages; JavaScript files selected or turned off by configuration.

**Independent Test**: `aprumo audit testdata/fixtures/mixed-three-languages` with no configuration
exits 0 (quickstart.md scenario 20), and every earlier golden report is unchanged.

### Tests for User Story 5

- [ ] T042 [P] [US5] [FR-017] Write failing configuration tests in internal/config/config_test.go: `tests.javascript.files` absent, a list and empty, invalid globs, and `tests.javascript.projects` as an unknown key (contracts/config.md)
- [ ] T043 [P] [US5] [FR-017] Write failing tests in internal/javascript/source_test.go: globs replace the default names, other extensions ignored, no match is not an error, exclusion wins, empty list reads nothing
- [ ] T044 [P] [US5] Create the fixtures mixed-three-languages (with js-off.yml) and js-custom-files in testdata/fixtures/ with real result files (quickstart.md scenarios 20, 21 and 25)
- [ ] T045 [US5] [FR-016] [FR-017] [FR-018] Write failing end-to-end tests with golden reports in cmd/aprumo/run_javascript_test.go, including a .NET and a Go fixture copied to `t.TempDir()` with an unlinked JavaScript front end and its report, whose findings must not change

### Implementation for User Story 5

- [ ] T046 [US5] [FR-017] Parse and validate the key (data-model.md → Configuration.JavaScriptFiles; nil ≠ empty) in internal/config/config.go; make T042 pass
- [ ] T047 [US5] [FR-017] Apply the globs (data-model.md → Source.Files) in internal/javascript/source.go; make T043 pass
- [ ] T048 [US5] [FR-016] [FR-017] Pass the configured files to the adapter in cmd/aprumo/run.go; make T045 pass

**Checkpoint**: quickstart.md scenarios 20, 21 and 25 pass; `git diff --stat origin/main --
testdata/golden` shows only new files

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: guarantees that span stories, documents, the trial and the pull request

- [ ] T049 [P] [FR-019] Add mixed-three-languages and js-node-drift to cmd/aprumo/determinism_test.go (10 identical runs; SC-007) and cmd/aprumo/readonly_test.go
- [ ] T050 [P] [FR-015] Write `TestJavaScriptAuditWithinBudget` (50 features, 1,000 requirements, 5,000 tests, about 10 MB of source, under 5 s; SC-006) and a 10 MB worst-case file read or refused in under 5 s, both skipped with `-short`, in internal/javascript/perf_test.go
- [ ] T051 [P] Compare the finished scanner with the TypeScript parser on public projects, as in R2, outside the repository; turn every difference into an invented case in internal/javascript/scanner_test.go and record the numbers in specs/004-javascript-adapter/research.md
- [ ] T052 [P] Update README.md and README.pt-BR.md in the same commit with everything RO-003 lists: both link forms, the commands of each runner, Jest settings, configuration, default file names, unsupported cases, first steps in an existing project, CI step and both pre-push hooks, compiled TypeScript, unique titles with Node before 24.11.1, tests that skip themselves, prose and lone numbers after `Spec:`
- [ ] T053 [P] Update docs/roadmap.md and docs/roadmap.pt-BR.md in the same commit: JavaScript/TypeScript next, the first real use is an existing JavaScript project (not named), Refinei later, and the note about the future "unlinked test" rule (RO-001)
- [ ] T054 [P] Mark T037 as done, with the publication date 2026-12-15, in specs/003-release-distribution/tasks.md (RO-002)
- [ ] T055 [P] Add a one-line note pointing to this feature's contracts at the top of config.md and conventions.md in specs/002-go-adapter-self-audit/contracts/
- [ ] T056 Add the `Added` and `Breaking` entries of RO-004 under Unreleased in CHANGELOG.md, with the way to turn the language off
- [ ] T057 Delete internal/javascript/pending_test.go once it is empty; run `gofmt -l .`, `go vet ./...`, `go test ./...` and the self-audit; build the six platforms with `CGO_ENABLED=0`
- [ ] T058 Run every scenario of specs/004-javascript-adapter/quickstart.md with the built binary, and those of specs 001 and 002, and fill in its "Validation results" section
- [ ] T059 With the maintainer, run the trial on the first real project (quickstart.md "Real project"; RO-006): linked test passing and made to fail, no finding about old tests, time to the first passing audit (SC-005). The maintainer makes any change to that project. Record the outcome, without its code, in specs/004-javascript-adapter/quickstart.md
- [ ] T060 Open the pull request to `main`, stating the one case that can change existing findings (R11), and confirm CI is green. Before the merge, move the Unreleased entries of CHANGELOG.md to a `## [0.2.0]` section with the merge day, in this same pull request. The maintainer merges and decides when to push the tag

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: no dependencies. T003 needs the maintainer's yes for all downloads and
  comes before any matcher work, because it can change the contract
- **Foundational (Phase 2)**: depends on Setup; blocks every user story
- **US1 (Phase 3)**: depends on Foundational
- **US2 (Phase 4)**, **US3 (Phase 5)**: depend on US1
- **US4 (Phase 6)**: depends on US3 (file candidates and reasons)
- **US5 (Phase 7)**: depends on US1
- **Polish (Phase 8)**: depends on all stories; T059 needs T052, and T060 needs T059

### User Story Dependencies

```text
Setup → Foundational → US1 (P1, MVP) → US2 (P1) → US3 (P1) → US4 (P2) → US5 (P2) → Polish
```

The stories run in sequence because they share internal/javascript/source.go, match.go and
cmd/aprumo/run_javascript_test.go. Each stays testable on its own through its fixtures.

### Within Each Phase

- Fixtures and failing tests before implementation
- Tokenizer (T008) before scanner (T018), source (T019) and matcher (T020)
- Core types (T009) before the JUnit entries (T010)
- Adapter before wiring in cmd/aprumo/run.go (T021, T048)

### Parallel Opportunities

- Foundational: T005–T007 together; then T008 and T009
- US1: T011–T015 together
- US2: T023 and T024
- US3: T027–T030 together
- US4: T036 and T038 together; T037 after T036 (both edit match_test.go)
- US5: T042–T044 together
- Polish: T049–T055 together

---

## Parallel Example: User Story 1

```text
Task: "T011 Write failing scanner tests in internal/javascript/scanner_test.go"
Task: "T012 Write failing link tests in internal/javascript/links_test.go"
Task: "T013 Write failing source tests in internal/javascript/source_test.go"
Task: "T014 Write failing matcher tests in internal/javascript/match_test.go"
Task: "T015 Create the Node fixtures in testdata/fixtures/"
```

---

## Implementation Strategy

### MVP First

1. Phases 1 and 2: green CI, confirmed Node facts, tokenizer and port
2. Phase 3 (US1): **stop and validate** scenarios 1–5 and 18
3. For the first real project, the useful minimum is US1 to US3, all P1

### Incremental Delivery

1. US1 → a `node:test` project can be audited
2. US2 → an existing project can adopt it without noise
3. US3 → every doubt has a line or a reason
4. US4 → Vitest and Jest
5. US5 → configuration and mixed repositories
6. Polish → documents, budget, trial on the real project, pull request

---

## Notes

- One commit and push per phase on branch `004-javascript-adapter`, after `gofmt`, `go vet` and
  `go test` pass; check that CI is green
- `[FR-NNN]` markers refer to spec 004; Aprumo checks them on every CI run
- Go is new to the author: explain new Go idioms briefly where they first appear (fuzz tests, a
  hand-written tokenizer, optional interfaces)
