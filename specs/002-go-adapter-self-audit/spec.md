# Feature Specification: Go Adapter and Self-Audit

**Feature Branch**: `002-go-adapter-self-audit`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "Adaptador Go e autoauditoria do Aprumo. O Aprumo deve auditar repositórios cujos testes são escritos em Go, além de .NET, para que possa auditar a si mesmo no próprio CI (constituição, Princípio VI). Escopo: (1) adaptador Go que encontra funções Test… em arquivos *_test.go e lê o vínculo pelo comentário `// Spec: <feature key>/FR-NNN` no doc comment da função; identidade do teste = import path do pacote + \".\" + nome da função; ignora testdata/ e vendor/; (2) leitura de resultados no formato nativo `go test -json`, com subtestes agregados no teste pai (passa só se todos passarem), mantendo TRX e JUnit; (3) repositório com mais de uma linguagem: detecção automática de .NET e Go juntos, e configuração por linguagem (mudança no contrato de aprumo.yml); (4) chave `exclude` na configuração para tirar caminhos da auditoria (necessária porque os fixtures em testdata/ do próprio Aprumo têm .csproj e .trx); (5) o CI do Aprumo roda `go test -json` e depois `aprumo audit` no próprio repositório, e o teste que faltava para 001/FR-012 é adicionado. Ver a constituição e specs/001-minimal-audit-cli."

## User Scenarios & Testing *(mandatory)*

The primary user is a **developer** (or an AI coding agent working for one) who builds a Go
project with GitHub Spec Kit, or a repository that mixes Go and .NET tests. The secondary user is
the **CI pipeline / Git hook** that runs Aprumo unattended. A third user is the **Aprumo project
itself**, which must pass its own audit (Constitution, Principle VI).

The three audit rules, the report formats, the exit codes and the existing .NET support are those
of [spec 001](../001-minimal-audit-cli/spec.md). This feature adds a second audited language and
the configuration needed to audit real repositories, including Aprumo's.

### User Story 1 - Audit a repository whose tests are written in Go (Priority: P1)

A developer runs Aprumo on a Spec Kit repository whose tests are written in Go. Aprumo finds the
Go tests, reads which requirement each one covers from a comment above the test, reads the
results of the latest Go test run, and applies the same three rules it applies to .NET:
requirement without a test, orphan test, and task done without a passing test.

**Why this priority**: Go is the second audited language and the language Aprumo is written in.
Without it, Aprumo cannot audit itself, which the constitution requires.

**Independent Test**: Run Aprumo on a fixture Go repository with three requirements, tests linked
to two of them, one link to a requirement that does not exist and one failing test that backs a
done task; it reports exactly those three findings and fails.

**Acceptance Scenarios**:

1. **Given** a Go test preceded by the comment `// Spec: 001/FR-003`, **When** the audit runs,
   **Then** that test counts as covering requirement FR-003 of feature 001.
2. **Given** a Go test with two such comment lines, **When** the audit runs, **Then** it covers
   both requirements.
3. **Given** a Go test linked to `001/FR-099` and no spec defining FR-099, **When** the audit
   runs, **Then** Aprumo reports the test as an orphan test, naming the test and its source file.
4. **Given** a done task citing FR-002, whose only linked Go test had one failing subtest in the
   latest results, **When** the audit runs, **Then** Aprumo reports the task as done without a
   passing test.
5. **Given** a Go test whose result and every subtest result passed, **When** the audit runs,
   **Then** it counts as passing evidence for the requirements it is linked to.
6. **Given** no configuration file, a Go result stream saved as `TestResults/go-test.json` and an
   unrelated `TestResults/settings.json`, **When** the audit runs, **Then** the stream's results
   are used and the other JSON file is ignored without error.

---

### User Story 2 - Leave fixtures and other paths out of the audit (Priority: P1)

A developer lists paths that Aprumo must not read as test sources, test projects or result files,
for example sample repositories used as test fixtures. Aprumo ignores everything under those paths.

**Why this priority**: Repositories that test tools (like Aprumo itself) contain sample projects
and sample result files on purpose, some of them invalid. Without a way to leave them out, those
samples would create false coverage, false findings or stop the audit. It blocks the self-audit
as much as Story 1 does.

**Independent Test**: Run Aprumo on a fixture repository that contains a sample test project and
a malformed result file under an excluded directory; the audit ignores both and reports only the
real project.

**Acceptance Scenarios**:

1. **Given** a sample test project under an excluded directory whose tests link to real
   requirements, **When** the audit runs, **Then** those tests cover nothing.
2. **Given** a malformed result file under an excluded directory, **When** the audit runs,
   **Then** the audit completes and does not report an error for that file.
3. **Given** an exclusion pattern that is absolute or climbs out of the repository, **When** the
   audit starts, **Then** Aprumo stops with the "could not run" code and names the pattern.
4. **Given** an exclusion pattern that also matches the specs directory (for example `**`),
   **When** the audit runs, **Then** the specs and the configuration file are still read and only
   test sources, test projects and result files are left out.

---

### User Story 3 - Audit a repository with both .NET and Go tests (Priority: P2)

A developer runs Aprumo on a repository that has both .NET and Go test projects. Without any
configuration, Aprumo finds the tests and results of both languages and produces one report.

**Why this priority**: Real repositories mix languages (for example a Go CLI with a .NET service).
It extends Story 1 but is not needed for the self-audit, which is Go-only.

**Independent Test**: Run Aprumo on a fixture repository where a requirement is covered only by a
.NET test and another only by a Go test; neither is reported as uncovered.

**Acceptance Scenarios**:

1. **Given** FR-001 covered only by a .NET test and FR-002 only by a Go test, **When** the audit
   runs with no configuration, **Then** neither requirement is reported.
2. **Given** a configuration that selects the test projects of one language, **When** the audit
   runs, **Then** the other language is still detected automatically.
3. **Given** a configuration that names an unknown language, **When** the audit starts, **Then**
   Aprumo stops with the "could not run" code and names the unknown key.

---

### User Story 4 - Aprumo audits itself in its own CI (Priority: P2)

Every change to Aprumo runs its tests, keeps their results, and then runs Aprumo on Aprumo's own
repository. The pipeline fails when Aprumo's specs, tasks, tests and results drift apart.

**Why this priority**: It is the payoff of Stories 1 and 2 and a constitution requirement
(Principle VI), but it depends on them.

**Independent Test**: In a copy of the repository, remove every test link to one requirement and
run the CI steps; the audit step fails and names that requirement.

**Acceptance Scenarios**:

1. **Given** the current repository, **When** CI runs, **Then** the audit step finds no drift and
   passes.
2. **Given** a change that removes the only link to a requirement, **When** CI runs, **Then** the
   audit step fails and names the requirement.
3. **Given** a change whose tests fail, **When** CI runs, **Then** the audit step still runs and
   reports the done tasks that lost their passing evidence.

---

### Edge Cases

- A `// Spec:` comment above a function that is not a test (a helper, a benchmark, an example):
  this is an error that names the file and line, as a class-level `Spec` attribute is for .NET.
- A `// Spec:` comment inside a function body, or separated from the test by a blank line: not a
  link (only the comment block directly above the test counts).
- A test in an external test package (`package foo_test`) and a test in `package foo` of the same
  directory: both have the identity of the package under test, so their results match.
- Two tests with the same name in different packages: different identities, never mixed.
- Two test functions with the same identity (same name in `package foo` and `package foo_test` of
  one directory): one test, whose links are the union of both functions' links.
- A repository with several Go modules (several module files): each module's tests get their own
  module's import path.
- A Go workspace file (`go.work`) or `replace` directives in a module file: ignored; modules and
  identities come only from each module file's `module` line.
- A Go package that failed to build in the latest run: its tests have no passing result.
- A Go test that was skipped, or whose run was interrupted before it finished: not passed.
- A result stream that contains lines which do not start with `{` (plain text, for example
  redirected error output): those lines are ignored. A `.json` result file with no line starting
  with `{` (empty or plain text only), or whose events are all package or build events, is a
  valid, empty result.
- A Go result file with a line that starts with `{` but is not valid JSON: an input error (could
  not run), naming the file and line. A `.json` file whose first `{` line is valid JSON but not a
  Go test event is not a Go result file: ignored by the default search, an error when the
  configuration names it (FR-008).
- Go source that cannot be parsed: an input error naming the file.
- An excluded path that matches nothing: not an error.
- A `testdata` or `vendor` directory: never searched for Go tests, without configuration.
- A Go subtest reported as its own JUnit test case (`TestX/case`): counts toward `TestX`, so one
  failing case makes `TestX` not passed.
- The same test reported by more than one result file (for example a re-run): every entry counts
  (spec 001, FR-011).

## Requirements *(mandatory)*

### Functional Requirements

**Finding Go tests and their links**

- **FR-001**: Aprumo MUST treat as a Go test every top-level test function in a `_test.go` file
  that belongs to a Go module in the repository, using the rule of the Go test tool: the name is
  `Test`, or `Test` followed by a character that is not a lower-case letter, and the function takes
  one `*testing.T` parameter and has no receiver, no type parameters and no results.
- **FR-002**: Aprumo MUST read a Go test's requirement links from the comment block directly above
  the test function: each line of the form `// Spec: <feature key>/<requirement ID>` is one link.
  Values that do not match the link pattern of spec 001 are malformed links (orphan tests).
- **FR-003**: Aprumo MUST stop with the "could not run" code, naming the file and line, when a
  `// Spec:` line is in the comment block above a function or declaration that is not a test.
- **FR-004**: Aprumo MUST identify each Go test as the import path of its package, a dot, and the
  function name (for example `example.com/app/internal/name.TestRejectsEmpty`). Tests in an
  external test package get the import path of the package under test.
- **FR-005**: Aprumo MUST NOT search for Go tests in directories the Go test tool ignores
  (`testdata`, `vendor`, and directories whose name starts with `.` or `_`), in directories that
  belong to another module, or in directories that are not part of a Go module.

**Reading Go test results**

- **FR-006**: Aprumo MUST read Go test results from the line-by-line JSON stream that the Go test
  tool writes in its JSON mode, and keep reading TRX and JUnit XML results as in spec 001.
- **FR-007**: Aprumo MUST count a Go test as passed only if its own result and the result of every
  one of its subtests passed (spec 001, FR-011); a failed, skipped or unfinished test or subtest
  means not passed. Unfinished means the result stream shows the test or subtest started but has
  no passed, failed or skipped outcome for it (for example a panic or timeout ended the run). This applies to every result format: a result named `TestX/<subtest>` for a
  Go test counts toward the test `TestX`, whether it comes from the JSON stream or from JUnit XML.
- **FR-008**: Without configuration, Aprumo MUST read as Go results every `.json` file under a
  directory named `TestResults` whose content is a Go test result stream, and MUST ignore other
  JSON files there (as it does for non-JUnit XML files in spec 001). When the configuration names
  result files, Aprumo MUST read those instead, and every named file that is not excluded
  (FR-011) must be a supported result format.

**Several languages in one repository**

- **FR-009**: Aprumo MUST detect the test projects of every supported language (.NET and Go) in
  the same run, without configuration, and combine their tests and results into one audit and one
  report.
- **FR-010**: The configuration file MUST let the developer select test projects per language,
  each by patterns that match the language's project files: `.csproj` files for .NET, `go.mod`
  files for Go (a selected Go module contributes all its packages, except `testdata` and
  `vendor`). Without a setting, a language is detected automatically; an empty list turns that language
  off. A setting for one language MUST NOT turn off the automatic detection of the others.
  Unknown language keys are errors (could not run).

**Excluding paths**

- **FR-011**: The configuration file MUST accept a list of exclusion patterns (repository-relative,
  same pattern rules as spec 001's configuration). Nothing under an excluded path is read as a
  test source, test project or result file, even when another setting selects it (exclusion
  wins). Absolute patterns and patterns with `..` are errors.
- **FR-012**: Exclusions MUST NOT apply to the specs directory or to the configuration file
  itself, which are named explicitly.

**Determinism and safety (carried over)**

- **FR-013**: Every new input MUST keep spec 001's guarantees: identical reports for the same
  repository state, sorted findings, no file changed, and an input error (could not run) for
  unreadable or malformed input. The new input errors are: Go source that cannot be parsed, a
  `// Spec:` line on something that is not a test (FR-003), a module file without a `module`
  line, a Go result line that starts with `{` but is not valid JSON, a configured result file in
  no supported format (FR-008), an invalid exclusion pattern (FR-011), an unknown language key or
  the replaced `tests.projects` key (FR-010).

**Aprumo's own repository**

These obligations apply to the Aprumo repository, not to the product. They are not `FR-NNN`
requirements, so the self-audit does not ask for a linked test for them; the CI run itself
verifies them (SC-001, SC-003).

- **RO-001**: Aprumo's CI MUST, on every push and every pull request, on every operating system
  of its CI matrix, run Aprumo's tests with results written to a file, then run Aprumo on Aprumo's
  own repository. The pipeline MUST fail when a test fails or when the audit exits with any code
  other than 0, and the audit step MUST run even when the test step failed.
- **RO-002**: Aprumo's own repository MUST pass its audit with no findings: every requirement of
  every spec has a linked test with passing results, including spec 001's FR-012 (running from
  the current directory when no repository is given), which has no linked test today. The CI test
  run MUST NOT skip linked tests (no short mode), since a skipped test is not passed.
- **RO-003**: Aprumo's repository MUST keep its sample fixtures out of its own audit through the
  configuration file, not through special cases in Aprumo's code.

### Key Entities

- **Go test**: a test function in a Go module; has an identity (import path + function name), a
  source location and zero or more requirement links.
- **Go test result**: one outcome (passed, failed, skipped, unfinished) for a test or one of its
  subtests, from a JSON result stream; subtest results count toward their top-level test.
- **Language**: a supported audited language (.NET, Go), each with its own test detection, link
  syntax and result formats, and its own section of the configuration.
- **Exclusion**: a repository-relative path pattern whose matches are not read as test sources,
  test projects or result files.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Aprumo's own repository passes its audit with 0 findings, and every change to
  Aprumo runs that audit in CI.
- **SC-002**: On the Go fixture repositories of this feature's validation guide (planted drift and
  clean cases), Aprumo reports 100% of the planted findings and 0 findings in the clean fixtures.
- **SC-003**: Removing the only test link to any requirement of Aprumo's specs makes the CI audit
  step fail within the same pipeline run, naming that requirement.
- **SC-004**: A full audit of a repository with 50 features, 1,000 requirements and 5,000 Go tests
  completes in under 5 seconds on a typical developer laptop (same budget as spec 001, SC-004).
- **SC-005**: Running the audit 10 times on the same mixed .NET and Go repository yields 10
  identical reports.
- **SC-006**: A repository that has both .NET and Go tests is audited with no configuration file:
  0 configuration lines are needed for detection.

## Assumptions

- The link comment format (`// Spec: <feature key>/FR-NNN`) is the one Aprumo's own tests already
  use (spec 001, research R15), so the self-audit needs no change to existing test files except
  where a link is missing.
- Only top-level test functions carry links; subtests cannot carry their own links. Benchmarks,
  examples and fuzz targets are not tests for this feature.
- Producing the Go result file is the developer's or CI's job (for example by redirecting the
  JSON output of the Go test run to a file); Aprumo only reads it, and never builds or runs Go
  code (Constitution, Principle II).
- The configuration file contract from spec 001 changes (test project selection moves into
  per-language sections). Aprumo has no published release yet, so no compatibility shim for the
  old key is needed.
- Languages beyond .NET and Go are out of scope.
- Spec 001's contracts stay in force except where this feature replaces them: the configuration
  file (version 2) and the rule that turns a result entry into a test identity, which now also
  cuts at `/` (FR-007). .NET test names cannot contain `/`, so .NET identities only change for
  custom display names that contain `/` before any `(`; the pull request states this change, as
  the constitution requires for changes that alter existing findings.
- The exclusion list applies to the test and result side only; auditing only some Spec Kit
  features stays out of scope, as in spec 001.

## Clarifications

### Session 2026-12-14

- Q: Where does the default search look for Go JSON result files? → A: Every `.json` file under a
  `TestResults` directory whose content is a Go test result stream; other JSON files there are
  ignored, as non-JUnit XML files are.
- Q: Should the obligations about Aprumo's own repository (CI runs the audit, the repository
  passes it, fixtures excluded by configuration) be `FR-NNN` requirements with linked tests? →
  A: No. They become repository obligations RO-001 to RO-003, verified by the CI run itself
  (SC-001, SC-003); `FR-NNN` requirements describe only product behavior.
- Q: What does the Go section of the configuration select: Go modules or package folders? → A:
  Go modules, by patterns that match `go.mod` files; all packages of a selected module are
  audited (except `testdata` and `vendor`), as .NET selects `.csproj` files.
- Q: When Go results come as JUnit XML (for example from `gotestsum`), do subtest cases
  (`TestX/case`) count toward their parent test? → A: Yes; in every result format, a result named
  `TestX/…` for a Go test counts toward `TestX`.
