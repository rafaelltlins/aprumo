# Feature Specification: Minimal Audit CLI

**Feature Branch**: `001-minimal-audit-cli`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "Versão mínima do Aprumo: CLI que audita um repositório com Spec Kit e projeto .NET e falha (exit code ≠ 0) quando encontra requisito sem teste, teste órfão ou tarefa concluída sem teste passando. Ver docs/discovery-notes.md e a constituição."

## User Scenarios & Testing *(mandatory)*

The primary user is a **developer** (or an AI coding agent working for one) who builds a .NET
project with GitHub Spec Kit. The secondary user is the **CI pipeline / Git hook** that runs
Aprumo unattended and blocks a commit or merge when the audit fails.

### User Story 1 - Find requirements that no test covers (Priority: P1)

A developer runs Aprumo at the root of their repository. Aprumo reads every functional
requirement (FR-xxx) in the repository's Spec Kit specs, finds the tests in the .NET test projects
that declare which requirement they cover, and lists each requirement that no test covers. If any
requirement is uncovered, Aprumo fails.

**Why this priority**: "Requirement without a test" is the most common and most damaging drift:
behavior promised in the spec that nothing verifies. Detecting it alone already makes Aprumo
useful as a gate.

**Independent Test**: Run Aprumo on a fixture repository with three requirements, two of them
linked to tests; it reports exactly the third one and fails.

**Acceptance Scenarios**:

1. **Given** a spec with FR-001, FR-002 and FR-003 and tests linked to FR-001 and FR-002,
   **When** the developer runs the audit, **Then** Aprumo reports FR-003 as "requirement without a
   test", names the spec file where FR-003 is defined, and exits with the "drift found" code.
2. **Given** every requirement in every spec is linked to at least one test, **When** the
   developer runs the audit, **Then** Aprumo reports no finding for this rule and exits with the
   success code (if no other rule fails).
3. **Given** two features that each define their own FR-001, **When** the audit runs, **Then**
   each requirement is identified by its feature and ID, so a test for one feature's FR-001 does
   not cover the other's.

---

### User Story 2 - Find orphan tests (Priority: P2)

A developer runs Aprumo and it lists every test that declares a link to a requirement that does
not exist in any spec (for example, a typo, or a requirement that was removed or renumbered).

**Why this priority**: Orphan tests give false confidence: the test still passes, but the link to
the spec is broken, so coverage reported by Story 1 would be wrong without this check.

**Independent Test**: Run Aprumo on a fixture repository with a test linked to "FR-099", which no
spec defines; it reports that test as an orphan and fails.

**Acceptance Scenarios**:

1. **Given** a test linked to FR-099 and no spec defining FR-099, **When** the audit runs,
   **Then** Aprumo reports the test (test name and source file) as "orphan test", naming the
   missing requirement, and exits with the "drift found" code.
2. **Given** a test linked to two requirements where only one exists, **When** the audit runs,
   **Then** the test is reported as orphan for the missing link only, and still counts as covering
   the existing requirement.

---

### User Story 3 - Find tasks marked done without a passing test (Priority: P3)

A developer marks a task as done in a feature's task list. Aprumo checks that the task is backed by
at least one test that passed in the most recent test run, and fails when it is not.

**Why this priority**: It closes the loop between "done" in the task list and real evidence. It
depends on reading test run results, so it builds on Stories 1 and 2.

**Independent Test**: Run Aprumo on a fixture repository where one done task is backed only by a
failing test, and another done task is backed by a passing test; it reports only the first.

**Acceptance Scenarios**:

1. **Given** a task marked done that is backed by a test whose latest result is "passed",
   **When** the audit runs, **Then** no finding is reported for that task.
2. **Given** a task marked done whose backing tests all failed, were skipped, or have no result,
   **When** the audit runs, **Then** Aprumo reports the task (ID, description and task file) as
   "task done without a passing test" and exits with the "drift found" code.
3. **Given** a task that is not marked done, **When** the audit runs, **Then** it is ignored by
   this rule.
4. **Given** a done task that cites FR-003 in its line (for example
   `- [X] T012 [US1] [FR-003] Validate the name`), **When** Aprumo decides which tests back it,
   **Then** the backing tests are the tests linked to FR-003 of the same feature.
5. **Given** a done task that cites no requirement (for example a setup or documentation task),
   **When** the audit runs, **Then** the task is outside this rule and produces no finding.
6. **Given** a done task that cites FR-003 and FR-004, where only FR-003 has a passing test,
   **When** the audit runs, **Then** the task is reported, naming FR-004 as the requirement
   without passing evidence.

---

### User Story 4 - Use Aprumo as a gate in a Git hook and in CI (Priority: P1)

A developer adds Aprumo to a pre-commit/pre-push hook and to the CI pipeline. Aprumo runs without
prompts, prints a readable report, and its exit code alone decides whether the commit or the
pipeline passes.

**Why this priority**: The constitution puts the hard gate in the Git hook and CI (Principle III).
Without a reliable exit code, the rules above cannot block anything.

**Independent Test**: Run Aprumo on a clean fixture, a fixture with drift, and a fixture with an
invalid configuration; the exit codes are, respectively, success, "drift found" and "could not
run".

**Acceptance Scenarios**:

1. **Given** no findings, **When** Aprumo runs, **Then** it exits with code 0.
2. **Given** at least one finding from any rule, **When** Aprumo runs, **Then** it exits with
   code 1 and the report lists every finding, grouped by rule.
3. **Given** Aprumo cannot run (unreadable or invalid configuration, repository without Spec Kit
   artifacts, unreadable test result file), **When** Aprumo runs, **Then** it exits with code 2
   and explains the problem without reporting partial findings as a verdict.
4. **Given** the same repository state, **When** Aprumo runs twice, **Then** both runs produce
   byte-identical reports and the same exit code.
5. **Given** a CI system, **When** the developer requests machine-readable output, **Then** Aprumo
   writes the same findings in a structured format to the location the developer chose.

---

### Edge Cases

- A spec has no functional requirements: no finding for that spec; Aprumo still runs.
- The repository has Spec Kit specs but no .NET test project: every requirement is reported as
  "requirement without a test".
- A requirement ID is mentioned in the spec text without being defined (for example, "see FR-002"
  inside another requirement): only the definition line counts as a requirement.
- The same test is linked to the same requirement twice: counted once.
- A test result file lists a test that no longer exists in the source: ignored by all rules.
- The test result file is older than the last change to the tests: not detected in this version
  (see Assumptions); the result file is taken as given.
- Test names with parameters (theories / data-driven tests) produce several result entries: the
  test counts as passed only if every entry passed.
- Line endings (LF/CRLF) and file encoding (UTF-8 with or without BOM) do not change findings.
- A task line that does not follow the Spec Kit task format is reported as unreadable (code 2),
  not silently skipped.
- A `Spec` attribute value that does not match `<feature>/<requirement ID>` (for example
  `FR-003` without a feature, or `001-FR-003`) is reported as an orphan test link, naming the
  malformed value.
- A test name appears in TRX and in JUnit XML results with different outcomes: the test counts
  as passed only if every entry passed.

## Requirements *(mandatory)*

### Functional Requirements

**Reading the spec side**

- **FR-001**: Aprumo MUST discover every Spec Kit feature directory in the audited repository and
  read the functional requirements (lines that define an `FR-NNN` ID) from each feature's spec.
- **FR-002**: Aprumo MUST identify each requirement by its feature and its ID, so equal IDs in
  different features are distinct requirements.
- **FR-003**: Aprumo MUST read each feature's task list and determine, for every task, its ID,
  description, whether it is marked done, and the requirement IDs it cites (bracketed `[FR-NNN]`
  markers in the task line, referring to requirements of the same feature).

**Reading the test side (.NET)**

- **FR-004**: Aprumo MUST find tests in the .NET test projects of the audited repository and the
  requirements each test declares it covers. A test declares a requirement with a key/value test
  attribute whose key is `Spec` and whose value is `<feature>/<requirement ID>`, where `<feature>`
  is the prefix of the feature directory name (for example `001` for `001-minimal-audit-cli`).
  A test MAY carry several such attributes to cover several requirements.
- **FR-005**: Aprumo MUST recognize that attribute in the three common .NET test frameworks:
  xUnit (`[Trait("Spec", "001/FR-003")]`), NUnit (`[Property("Spec", "001/FR-003")]`) and
  MSTest (`[TestProperty("Spec", "001/FR-003")]`).
- **FR-006**: Aprumo MUST read test run results from result files that the project's test run
  already produced, in both the .NET native TRX format and the JUnit XML format. When a test has
  entries in more than one result file, all of them are taken into account (see FR-011).
- **FR-007**: Aprumo MUST NOT build, run or test the audited project, and MUST NOT modify any file
  in it (Constitution, Principle II).

**Audit rules**

- **FR-008**: Aprumo MUST report every requirement not linked to any test as "requirement without
  a test", with the feature, the ID and the spec file.
- **FR-009**: Aprumo MUST report every link from a test to a requirement that does not exist as
  "orphan test", with the test name, its source file and the missing ID.
- **FR-010**: For every task marked done that cites at least one requirement, Aprumo MUST check
  that each cited requirement has at least one linked test whose latest result is "passed". If
  any cited requirement lacks such a test (or does not exist), Aprumo MUST report the task as
  "task done without a passing test", with the task ID, its description, the task file and the
  requirement IDs that lack passing evidence. Done tasks that cite no requirement are outside
  this rule.
- **FR-011**: A test MUST count as "passed" only if every result entry for it (including each
  data-driven case) passed; failed, skipped, inconclusive or missing results do not count.

**Running and reporting**

- **FR-012**: Aprumo MUST run as a command-line tool, non-interactively, from the root of the
  audited repository or with the repository path given as an argument.
- **FR-013**: Aprumo MUST exit with 0 when there are no findings, 1 when there is at least one
  finding, and 2 when it cannot complete the audit.
- **FR-014**: Aprumo MUST print a human-readable report that lists findings grouped by rule, each
  naming the artifact it came from, followed by a summary with the count per rule.
- **FR-015**: Aprumo MUST be able to write the same findings in a structured, machine-readable
  format to a path the user chooses.
- **FR-016**: Given the same repository state and options, Aprumo MUST produce identical reports
  (same findings, same order) and the same exit code (Constitution, Principle I).
- **FR-017**: Aprumo MUST work with sensible defaults and no configuration file; an optional
  configuration file MAY override where specs, test projects and test results are found.
- **FR-018**: Aprumo MUST read Spec Kit artifacts in the format of Spec Kit 1.5.0 and MUST state
  that version as the supported one (Constitution, Principle IV).

### Key Entities

- **Feature**: a Spec Kit feature directory; has a spec and, optionally, a task list.
- **Requirement**: a functional requirement defined in a spec; identified by feature + ID; has the
  file and line where it is defined.
- **Task**: an item of a feature's task list; has an ID, a description, a done flag and the file
  and line where it is written.
- **Test**: a test method in a .NET test project; has a fully qualified name, a source file, and
  the requirement IDs it declares.
- **Test Result**: the outcome of one test (or one data-driven case) in the latest run: passed,
  failed, skipped or inconclusive.
- **Finding**: one violation of one rule; has the rule, the artifact it points to (file and line)
  and a message.
- **Audit Report**: the ordered list of findings, the count per rule, and the exit code.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On a reference fixture set with known drift, Aprumo reports 100% of the planted
  violations and 0 false positives for each of the three rules.
- **SC-002**: Running Aprumo 10 times on the same repository state yields 10 identical reports and
  exit codes.
- **SC-003**: A developer who has never used Aprumo can add it to a Git hook and to a CI pipeline
  in under 15 minutes by following its documentation.
- **SC-004**: A full audit of a repository with 50 features, 1,000 requirements and 5,000 tests
  completes in under 5 seconds on a typical developer laptop, so it is acceptable in a pre-commit
  hook.
- **SC-005**: Every finding can be acted on without further investigation: it names the rule, the
  file, the line and the ID or test involved.

## Assumptions

- Requirements are the `FR-NNN` items of the spec's Functional Requirements; user stories,
  acceptance scenarios and success criteria are not audited in this version.
- All Spec Kit features in the repository are audited together; filtering by feature is out of
  scope for this version.
- The audited repository's test projects are .NET projects with test source in C#; F# and VB test
  sources are out of scope for this version.
- Test results come from the most recent test run that the developer or CI produced before
  calling Aprumo; Aprumo does not check whether that run is up to date with the code.
- Rules beyond the three in this spec (spec changed after code, feature changing another without
  a reference note, executable constitution checks, open questions) are out of scope.
- The Spec Kit extension (`/speckit.aprumo.*` commands) is out of scope; this feature delivers the
  CLI that the hook, CI and a later extension will call.
- The structured output format can be chosen during planning (JSON is the expected default).
- Spec Kit's default task template does not cite requirements in task lines. Making
  `/speckit-tasks` write the `[FR-NNN]` markers (via a project template override or a later
  Aprumo preset/extension) is outside this feature; until then, the markers are added by the
  developer or agent when writing tasks. Aprumo documents the convention.
- Producing the result files is the developer's or CI's job (for example `dotnet test` with the
  TRX logger, or a JUnit XML logger); Aprumo only reads them.

## Clarifications

### Session 2026-12-14

- Q: How is a task linked to the tests that prove it? → A: The task line cites the requirements
  it implements (`[FR-NNN]`); it is backed by the tests linked to those requirements. Tasks that
  cite no requirement are outside the rule.
- Q: Which convention links a .NET test to a requirement? → A: A `Spec` key/value test attribute
  with value `<feature>/<FR-ID>` (xUnit `Trait`, NUnit `Property`, MSTest `TestProperty`).
- Q: Which test result file formats are read? → A: Both TRX and JUnit XML.
