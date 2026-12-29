# Feature Specification: JavaScript and TypeScript Adapter

**Feature Branch**: `004-javascript-adapter`

**Created**: 2026-12-28

**Status**: Draft

**Input**: User description: "JavaScript/TypeScript test adapter: audit repositories whose tests are written in JS or TS, next to .NET and Go. Files .js .jsx .mjs .cjs .ts .tsx .mts .cts. Runners: node:test first (the first real project uses it), plus Vitest and Jest. Links in two forms: a `// Spec: 001/FR-003` comment directly above the test call, and `[001/FR-003]` in the title. A linked test whose title is built at run time stops the audit with exit 2. Results from JUnit XML. Adopting Aprumo in a project with many old unlinked tests must add no findings. Repositories that already use Aprumo must not change verdict."

## User Scenarios & Testing *(mandatory)*

The primary user is a **developer** (or an AI coding agent working for one) who evolves an existing
JavaScript or TypeScript project with GitHub Spec Kit. The secondary user is the **CI pipeline /
Git hook** that runs Aprumo unattended.

The first real project is a JavaScript fork with about 150 older tests and no specs yet. Its tests
use the runner built into Node.js (`node:test`), as flat `test(...)` calls with no `describe`, in
`*.test.mjs` files. Many titles are written in Portuguese and contain accents, commas, parentheses
and slashes. Several tests skip themselves when a browser or a downloaded model is missing.

The three audit rules, the report formats and the exit codes are those of
[spec 001](../001-minimal-audit-cli/spec.md); several languages in one repository and exclusions
are those of [spec 002](../002-go-adapter-self-audit/spec.md). This feature adds a third audited
language.

### User Story 1 - Audit a project tested with Node's own runner (Priority: P1)

A developer links tests to requirements, runs the tests with Node's own runner so that it writes a
JUnit XML file, and runs Aprumo. Aprumo finds the linked tests, matches them to their results and
applies the same three rules it applies to .NET and Go.

**Why this priority**: it is what the first real project needs, and it is useful on its own.

**Independent Test**: Run Aprumo on a fixture repository with three requirements, tests linked to
two of them, one link to a requirement that does not exist and one failing test that backs a done
task; it reports exactly those three findings and fails.

**Acceptance Scenarios**:

1. **Given** a test call with `// Spec: 001/FR-003` on the line directly above it, **When** the
   audit runs, **Then** that test covers requirement FR-003 of feature 001.
2. **Given** a test titled `[001/FR-003] rejects an empty name`, **When** the audit runs, **Then**
   that test covers the same requirement.
3. **Given** a test with a comment link to `001/FR-003` and a title link to `001/FR-004`, **When**
   the audit runs, **Then** Aprumo stops with the "could not run" code, names the file and line,
   and shows both values.
4. **Given** a test linked to `001/FR-099`, which no spec defines, **When** the audit runs,
   **Then** Aprumo reports an orphan test, naming the test, its file and the line of the link.
5. **Given** a linked test titled `saves, reopens (twice) and keeps a/b`, with a passing result,
   **When** the audit runs, **Then** the result is matched to that test by its whole title.
6. **Given** a done task whose only linked test was skipped because a browser was missing,
   **When** the audit runs, **Then** Aprumo reports the task as done without a passing test.
7. **Given** a test titled `[FR-003] rejects an empty name`, without the feature key, **When** the
   audit runs, **Then** Aprumo reports a malformed link and shows the expected form.
8. **Given** a linked test inside nested `describe` groups, **When** the audit runs, **Then** its
   result is matched by the group titles and its own title together.

---

### User Story 2 - Adopt Aprumo in a project full of older tests (Priority: P1)

A developer adds Spec Kit and Aprumo to a project that has many tests and no specs for its old
behavior. Aprumo reports only on what the new specs define. Old tests can stay as they are and be
linked little by little, or never.

**Why this priority**: the first real project is in this situation. If the first run produced a
wall of findings about old code, Aprumo would be turned off.

**Independent Test**: Run Aprumo on a fixture repository with 150 unlinked tests in varied styles
(including titles built at run time and one file that is not valid code) and one new feature whose
requirement has a passing linked test, and one old test below a prose `// Spec:` comment; it
reports 0 findings and passes.

**Acceptance Scenarios**:

1. **Given** 150 tests with no link and one fully covered new feature, **When** the audit runs,
   **Then** there are no findings.
2. **Given** an unlinked test whose title is built at run time, **When** the audit runs, **Then**
   it causes neither a finding nor an error.
3. **Given** a test file with no link that Aprumo cannot parse, **When** the audit runs, **Then**
   the audit completes and its verdict is not affected.
4. **Given** old unlinked tests that fail in the latest results, **When** the audit runs, **Then**
   they cause no finding, because no requirement or task depends on them.
5. **Given** an old test below the comment `// Spec: see the RFC`, **When** the audit runs, **Then**
   it causes no finding.

---

### User Story 3 - Know why a test's result could not be used (Priority: P1)

When Aprumo can see that a result may belong to more than one test, it does not choose one. It
either stops and names the line to fix, or treats the test as not proven and says why. What it
cannot see in the source is listed in "Known limits".

**Why this priority**: JavaScript tests are calls, not named functions, and the result files of its
runners name them in different and sometimes incomplete ways. A wrong match would turn a failing
requirement into a passing one.

**Independent Test**: Run Aprumo on fixture repositories with a linked run-time title, with the same
title in two files (one of them not a test file) whose results do not name the file, with a parent
test that has subtests, and with no result for the linked test; the first stops with the "could not
run" code, and the others report the done task with a reason.

**Acceptance Scenarios**:

1. **Given** a linked test whose title is assembled from a variable, **When** the audit runs,
   **Then** Aprumo stops with the "could not run" code, names the file and line, and asks for a
   fixed title.
2. **Given** a linked test and another test with the same titles in another file, and a result
   file that does not name source files, **When** the audit runs, **Then** neither counts as
   passed and the finding on the done task says the result is ambiguous.
3. **Given** the same two tests and a result file that names source files, **When** the audit
   runs, **Then** each test gets its own result.
4. **Given** a linked test that did not run and a passing test with the same titles in a file whose
   name is not a test name, and a report that does not name files, **When** the audit runs,
   **Then** the linked test does not count as passed.
5. **Given** a done task whose linked test has no result in any report, **When** the audit runs,
   **Then** the finding says that no result was found for that test.
6. **Given** two packages with a file of the same relative path and the same titles, one of them
   excluded, and a report with paths relative to a package, **When** the audit runs, **Then** the
   result is not used and the finding names both files.
7. **Given** a report that names a file Aprumo does not read as a test file, such as a compiled
   copy, **When** the audit runs, **Then** the finding names that file and says how to make the
   report name the source.
8. **Given** a link comment above a helper function or a `describe` group, **When** the audit
   runs, **Then** Aprumo stops with the "could not run" code and names the file and line.

---

### User Story 4 - Audit projects tested with Vitest or Jest (Priority: P2)

A developer whose project uses Vitest or Jest links tests the same way and gets the same audit.
Vitest works with its own JUnit report. Jest needs its common JUnit reporter with a few settings
that Aprumo's documentation gives.

**Why this priority**: they are the most common runners, and the link conventions are the same, but
the first real project does not use them.

**Independent Test**: Run Aprumo on one fixture repository per runner, with result files written
by the real runner; each reports exactly the planted findings.

**Acceptance Scenarios**:

1. **Given** a Vitest project and its JUnit report, **When** the audit runs, **Then** linked tests
   are matched by file, group titles and title.
2. **Given** a Jest project whose report uses the documented settings, **When** the audit runs,
   **Then** linked tests are matched in the same way.
3. **Given** a Jest project whose report uses the reporter's default settings, **When** the audit
   runs, **Then** its results prove nothing, and the finding on a done task points to the
   documented settings.
4. **Given** a linked `test.todo` that a report shows as an ordinary entry without failure,
   **When** the audit runs, **Then** it does not count as passed.
5. **Given** a linked test marked as expected to fail, which its runner reports as passed, **When**
   the audit runs, **Then** it does not count as passed and the finding gives the reason.
6. **Given** a linked `test.each` whose title is fixed text without placeholders, **When** the
   audit runs, **Then** it passes only if every case passed.

---

### User Story 5 - Mix JavaScript with other languages, or leave it out (Priority: P2)

A repository with .NET or Go tests and a JavaScript front end gets one report for all of them. The
developer can choose which JavaScript test files are read, or turn the language off.

**Why this priority**: mixed repositories are common, and those that already use Aprumo must be
able to upgrade safely. Neither is needed by the first real project.

**Independent Test**: Audit a fixture repository with .NET, Go and JavaScript tests, each covering
a different requirement; none is reported. Audit existing .NET and Go fixtures with the previous
version and this one; the findings are identical.

**Acceptance Scenarios**:

1. **Given** three requirements, each covered only by a test in a different language, **When** the
   audit runs without configuration, **Then** none is reported.
2. **Given** a configuration that turns JavaScript off, **When** the audit runs, **Then** no
   JavaScript test is read and the other languages are unaffected.
3. **Given** a .NET repository with an unlinked JavaScript front end, **When** it moves to the
   version with this feature, **Then** its findings and exit code do not change, even if a
   JavaScript report was already in `TestResults`.
4. **Given** a configuration that lists test files with other names, **When** the audit runs,
   **Then** exactly those files are read as tests.

---

### Edge Cases

**Links**

- The same requirement in both the comment and the title of one test: one link.
- Several links in both forms: the two sets must be equal, in any order. A comment with FR-003 and
  FR-004 above a title with only FR-003 is a mismatch (FR-020).
- Several bracketed links in one title: each one counts.
- Bracketed text that is not a link, such as `[slow]`, `[1/2]` or `[EN/FR]`: ignored.
- A title with `[FR-003]`, the form tasks use, without the feature key: a malformed link (orphan
  test). It covers nothing.
- A malformed value in one form and a valid one in the other: a mismatch (FR-020).
- A comment value close to a link, directly above a test: a malformed link (orphan test). Unlike in
  Go, prose is ignored, because older projects may already use such comments (FR-005).
- A value only close to a link above something that is not a test: ignored on purpose; only
  well-formed values there are errors (FR-007). The requirement is still reported as untested.
- A link comment separated from the test by a blank line, above an ordinary statement inside a
  test's body, or in a block comment (`/* */`): not a link.
- Text that looks like a link or a test call inside a string, a template or a regular expression:
  neither a link nor a test.
- A link on a subtest created inside another test's body: an error, as for any misplaced link.
- A link that only appears in a title at run time (for example inside a variable's value): it
  cannot be seen by reading the source, so it does not exist for Aprumo.

**Titles and identity**

- Two tests with the same file, group titles and title: one test, with both tests' links; it
  passes only if every matching result passed. FR-020 compares the two forms of each call, never
  one call with the other.
- Fixed text split over several literals joined with `+`, or a template with no variable part: a
  fixed title. A title that comes from a constant's name counts as built at run time.
- A linked test inside a `describe` whose title is built at run time, or inside `describe.each`
  with placeholders: the whole path must be fixed, so it is the same error as for the test title.
- Quotes, `&` and line breaks in titles, which some runner versions write imperfectly in the
  report: still matched, for every supported version.
- Accented text: compared as written, without changing letters or case.

**Results**

- The source file in a report given as an absolute path, or with `\` separators: matched to the
  repository's file. A path from another machine or package folder may mean several files; then the
  titles decide, as FR-011 says, and if they cannot, the result is not used.
- The same tests run more than once (several browsers or runner projects, repeated report files):
  every usable result must have passed.
- A report whose options were changed so that its runner cannot be recognized: its entries are not
  used, and the finding says that no result was found and points to the documented commands.
- A test left out of the run (`only`, a name filter): it has no result, so it is not passed.
- A test file that failed to load: its tests have no passing result.
- A Node test with subtests: Node's report shows only the subtests and loses a failure of the
  parent itself. Such a test cannot be proven by that report, so it is not passed.
- A front-end report in `TestResults` next to .NET or Go results: names are never mixed between
  languages.

**Files**

- A link in a JavaScript or TypeScript file that is not a test file (FR-001): not read, with no
  warning. Its requirement is reported as having no linked test.
- Compiled copies of tests (for example in `dist`): read like any other test file unless excluded;
  the documentation says to exclude them. Copies repeat the titles of the originals, so a report
  without file names would not be used (FR-011), and a compiler may rewrite a test call into a form
  that is not a test for Aprumo, so a link above it stops the audit (FR-007).
- A TypeScript project that compiles before testing: the report must name the source file. Node.js
  24.11.1 and later does so with source maps turned on (`--enable-source-maps`); with older versions
  the titles are enough. The documentation shows the command.
- Installed packages and folders whose name starts with `.` (for example copies of the repository
  in tool folders): never searched.
- A Vue, Svelte or Astro project whose tests are in ordinary `.js` or `.ts` files: covered. Tests
  written inside component files: not read.

## Requirements *(mandatory)*

### Functional Requirements

**Finding tests and their links**

- **FR-001**: Aprumo MUST read JavaScript and TypeScript test files with the extensions `.js`,
  `.jsx`, `.mjs`, `.cjs`, `.ts`, `.tsx`, `.mts` and `.cts`. Without configuration, a test file is
  one whose name ends in `.test` or `.spec` before the extension, or that is inside a folder named
  `__tests__`. Names and extensions are matched with their exact case on every operating system.
  Installed packages (`node_modules`), folders named `bin` or `obj` (never searched for any
  language) and folders whose name starts with `.` MUST NOT be searched.
- **FR-002**: Aprumo MUST treat as tests the calls `test(...)` and `it(...)`, alone or inside
  `describe(...)` or `suite(...)` groups, including the runners' variants that skip, focus, mark
  as to-do, mark as expected to fail, run concurrently or repeat a test over a table of cases, and
  Jest's short names for skipped and focused tests. The contract lists every accepted name. Tests
  created inside another test's body (subtests) cannot carry links. A test may be inside a loop, a
  condition or a helper function; all the results it produces count (FR-012).
- **FR-003**: Aprumo MUST read a requirement link from each line of the form `// Spec: <feature
  key>/<requirement ID>` in the `//` comment lines directly above the test call, with no blank line
  between. When one of those lines is a commented-out test or group call, only the lines below it
  count, so a disabled test's link never moves to the next test. `Spec:`, the feature key and the
  requirement ID are case-sensitive in both link forms.
- **FR-004**: Aprumo MUST also read a requirement link from each `[<feature key>/<requirement ID>]`
  in the test's own title. Either form is enough on its own. The title, including the bracketed
  text, stays part of the test's identity.
- **FR-005**: A value that is close to a link but does not match the link pattern of spec 001 MUST
  be reported as a malformed link (orphan test), and the finding MUST show the expected form. Any
  other text MUST be ignored.
  - In a comment directly above a test, a value is close to a link when it contains a word that
    starts with `FR`, an optional hyphen and a digit (`FR-003`, `001/FR3`), or when it starts with a
    feature key that is followed by nothing, by `/`, or by `-` and a letter (`003`, `001/`,
    `001-user-login`). Prose such as `see the RFC`, `404 page` or `2026-12-28` is not. A lone
    number of three or more digits is always reported, even in an old comment, because it may be a
    feature key.
  - In a title, bracketed text is close to a link when, without surrounding spaces, it is, or ends
    after a `/` with, `FR`, an optional hyphen and digits (`[FR-003]`, `[001/FR3]`,
    `[ 001/FR-003 ]`). Text such as `[slow]` or `[EN/FR]` is not.
  - In both forms, text that would be a link except for the case of its letters is close to a link
    (`// spec: 001/FR-003`, `[001/fr-003]`).
- **FR-006**: Aprumo MUST stop with the "could not run" code, naming the file and line, when a
  linked test's title or the title of a group around it is not fixed text in the source. Fixed text
  is a string, a template with no variable part, or these joined with `+`; in a test repeated over
  a table, a title with a placeholder is not fixed. The message MUST ask for a fixed title.
- **FR-007**: Aprumo MUST stop with the "could not run" code, naming the file and line, when a
  well-formed link, in either form, is on something that is not a test able to carry links: a
  comment directly above a group, a helper, a hook, a subtest or another statement outside a test's
  body, or a link in a group's or subtest's title. The message MUST say what the link is on and
  where links are allowed. A value that is only close to a link (FR-005) is ignored there.
- **FR-020**: When one test call has links in both forms, the two sets of values MUST be the same,
  in any order; values that are close to a link count, ignored text does not. Values are compared
  without regard to letter case, so a form that is wrong only in its case is reported as a malformed
  link (FR-005) and does not stop the audit. Otherwise Aprumo MUST stop with the "could not run"
  code, naming the file, the line and the values of each form. The message MUST say how to fix it:
  make both forms equal, or keep only one.

**Identity and results**

- **FR-008**: Aprumo MUST identify each JavaScript or TypeScript test by its repository-relative
  file, the titles of the groups around it and its own title, and show all of them in findings.
- **FR-009**: Aprumo MUST match results from the JUnit XML reports of Node's own runner, of Vitest,
  and of Jest through the `jest-junit` reporter with the settings given in Aprumo's documentation.
- **FR-010**: Titles MUST be compared whole. Text after `(`, `/` or `,` MUST NOT be cut, and
  characters that a supported runner version is known to write imperfectly in its report (quotes,
  line breaks) MUST NOT prevent a match.
- **FR-011**: When a result names its source file, Aprumo MUST use it only for tests of that file.
  An absolute path inside the audited repository means exactly that file. When any other path can
  mean several files of the repository, whether or not they are audited, the result MUST NOT be used
  unless Aprumo can read all of them and only one has a test with those group titles and title.
  Among those, no candidate is preferred because its path is shorter or matches from the
  repository's root. When a result does not name its source file, Aprumo MUST use it only if one
  file has a test with those group titles and title, among all the repository's JavaScript and
  TypeScript files, whatever their names, except those excluded or never searched.
- **FR-012**: A JavaScript or TypeScript test MUST count as passed only if it has at least one
  usable result and every matching result passed. Failed, skipped, to-do and missing results are not
  passed, also when the same test passed in another run or browser. A test marked in the source as
  to-do or as expected to fail is not passed, whatever the report says; a mark that depends on a
  condition counts as marked, and a mark on a group applies to every test inside it.
- **FR-013**: A result that cannot be attributed to exactly one test, or that comes from a report
  that hides the test's own outcome (a parent test shown only through its subtests), MUST NOT
  prove anything: it makes the test neither passed nor failed, and other usable results still
  count.
- **FR-014**: When a done task lacks passing evidence because a linked test's results could not be
  used (FR-011, FR-013, or a Jest report without the documented settings), because the test is
  marked to-do or expected to fail, or because no report has a result for it, the finding MUST say
  so and give the reason, instead of only saying that no test passed. The same applies when the test
  passed in one run and was skipped in another, and when the report names a file that Aprumo does
  not read as a test file. A mark in the source is the reason given even when there is no result.
  The reason MUST name the test, its file and line, and a way out. When no report has any JavaScript
  or TypeScript result, one sentence per finding MUST say so, instead of one per test. Reasons are
  given only for JavaScript and TypeScript tests, also when the requirement has tests in other
  languages. For repeated titles, it MUST name the file and line of another test with the same
  titles. For a test with subtests, it MUST suggest a group of tests, each with its own link.

**Adoption and upgrade**

- **FR-015**: Tests without link text MUST NOT cause any finding or error, whatever their style,
  title or result. A test file that contains no link text and cannot be parsed MUST NOT stop the
  audit. A file that contains link text and cannot be parsed MUST stop it with the "could not run"
  code, naming the file, the line and what was wrong. **Link text** is a `//` comment or bracketed
  text whose value is a link or close to one (FR-005), anywhere in the file. Valid JavaScript and
  TypeScript nested up to 1,000 levels deep MUST be accepted: stopping on it is a defect. Deeper
  source counts as a file that cannot be parsed. Whatever its content, a file of 10 MB MUST be read
  or refused in under 5 seconds, without a crash.
- **FR-016**: Aprumo MUST detect JavaScript and TypeScript tests in the same run as .NET and Go,
  without configuration, and combine them into one audit and one report.
- **FR-017**: The configuration file MUST let the developer choose the JavaScript and TypeScript
  test files by patterns, which replace the default names of FR-001. An empty list turns the
  language off. Matching files with other extensions are ignored, and a pattern that matches nothing
  is not an error. The setting MUST NOT change other languages, and exclusions win over it
  (spec 002, FR-011).
- **FR-018**: The findings and exit code for .NET and Go tests MUST NOT change with this feature,
  including how their JUnit XML results are matched. A repository with no link text in its
  JavaScript and TypeScript test files MUST get the same verdict as with the previous version.

**Determinism and safety (carried over)**

- **FR-019**: This feature MUST keep the guarantees of specs 001 and 002: identical reports for the
  same repository state, sorted findings, no file changed, and nothing executed. When several files
  have errors, Aprumo MUST report the first one in path and line order. Errors that Aprumo already
  reports (configuration, specs, .NET and Go tests) come before those of JavaScript and TypeScript
  files. Aprumo MUST NOT
  need Node.js or any installed package to read the tests.

### Repository Obligations

These apply to the Aprumo repository, not to the product. As in spec 002, they are not `FR-NNN`
requirements, so the self-audit does not ask for linked tests; the pull request review verifies
them.

- **RO-001**: `docs/roadmap.md` and its pt-BR copy MUST say that JavaScript/TypeScript is the next
  adapter instead of the last, that the first real use is an existing JavaScript project, and
  that Refinei comes later as the project built from scratch. The roadmap MUST also note that the
  future "unlinked test" rule would flood an existing project unless old tests can be left out.
- **RO-002**: T037 in `specs/003-release-distribution/tasks.md` MUST be marked done (v0.1.0 was
  published on 2026-12-15).
- **RO-003**: The README and its pt-BR copy MUST document both link forms, how to produce results
  with each runner (including Jest's settings), the configuration and the unsupported cases. They
  MUST list the default test file names and say that links in other files are ignored. They MUST say
  that prose after `Spec:` is ignored here but reported in .NET and Go, and that a lone number is
  reported. They MUST also cover: TypeScript that is compiled before testing; the first steps in an
  existing project (write a first spec, leave old tests unlinked, what the first run shows);
  JavaScript commands in the CI step and in both pre-push hooks; keeping titles unique across files
  with Node.js versions before 24.11.1; and auditing where tests that skip themselves really run.
- **RO-004**: The changelog MUST announce the new language, say that a JavaScript or TypeScript test
  file that already contained link text (including titles with `[FR-NNN]`) may now add findings or
  stop with exit 2, and explain how to turn the language off. The language goes under `Added`; that
  one case goes under `Breaking`, because the versioning policy calls breaking whatever can make an
  unchanged repository fail. The new public contract is: both link forms and their errors, the
  accepted test and group names, test identity, the default test files, the configuration key, and
  the runner reports and settings. The release is `0.2.0` under the [versioning
  policy](../../docs/versioning.md).
- **RO-005**: Fixtures MUST be small, invented examples. Result fixtures MUST come from real runs of
  the supported runners, each with its runner and version noted. Nothing may be copied from the
  first real project or any private project.
- **RO-006**: Before release, Aprumo MUST be run on the first real project with at least one real
  linked requirement, and every surprise recorded as an issue or fixed here. The trial succeeds when
  the audit completes, reports nothing about old tests, and gives the right verdict for the linked
  requirement both when its test passes and when it is made to fail. A wrong verdict, a crash or a
  stop on valid code blocks the release; wording and convenience do not.

### Key Entities

- **JavaScript test**: a test call in a test file; has an identity (file, group titles, title), a
  source line, zero or more links, and whether it is marked to-do or expected to fail.
- **Link**: a requirement ID on a test, from a comment above it or from its title.
- **JavaScript test result**: one report entry, with an outcome, titles and, depending on the
  runner and its version, the source file.
- **Unusable result**: an entry that cannot be tied to exactly one test, with the reason.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On this feature's fixture repositories, Aprumo reports 100% of the planted findings
  and 0 findings in the clean ones, for each supported runner.
- **SC-002**: Adding Aprumo to a project with 150 or more older unlinked tests and one fully
  covered new requirement gives 0 findings, with 0 changes to the old tests.
- **SC-003**: In every fixture where a result cannot be tied to one test, 0 tests are counted as
  passed by mistake, and every resulting finding or error states the reason. The only accepted
  exceptions are those in "Known limits".
- **SC-004**: All existing .NET and Go fixtures give the same findings and exit codes before and
  after this feature.
- **SC-005**: A developer of a project tested with Node's own runner can link a first test and get
  a passing audit in under 15 minutes by following the documentation. It is timed once, during the
  trial of RO-006.
- **SC-006**: A full audit of a repository with 50 features, 1,000 requirements and 5,000
  JavaScript or TypeScript tests, in about 10 MB of source, completes in under 5 seconds on a
  typical developer laptop (same budget as spec 001, SC-004).
- **SC-007**: Running the audit 10 times on the same repository with .NET, Go and JavaScript tests
  gives 10 identical reports.

## Assumptions

**Scope**

- Supported runners: Node's own runner on Node.js 20, 22, 24 and 26, Vitest 3 to 5, and Jest 29
  and 30 with `jest-junit` 16 or 17. Other versions are neither refused nor warned about; their
  reports are used when they have the same form, without a promise.
- Out of scope: Mocha, Jasmine, Playwright, Cypress, Bun and Deno. Their tests may look the same in
  source, so their links may be read, but matching their results is not promised.
- "Valid JavaScript and TypeScript" means standard ECMAScript up to the 2026 edition, JSX, and
  TypeScript up to version 5, including decorators. Flow types and other proposals that are not
  standard are out of scope: such a file is handled like any file that cannot be parsed.
- Out of scope: tests inside `.vue`, `.svelte` and `.astro` files; links on groups or subtests;
  tests created through a project's own wrapper functions; matching titles with placeholders.
  Accepting more later would not break the contract; accepting too much now would.
- Producing the report is the developer's or CI's job, in a place Aprumo already reads (by default
  a `TestResults` folder). Node's own runner can do it without extra packages.

**Behavior of the current rules, checked on 2026-12-28**

- Aprumo 0.1.0 already ignores unlinked tests: the coverage rule starts from requirements, the
  orphan rule from links, and the task rule from done tasks that cite requirements. No rule needs
  to change for adoption; FR-015 keeps the new reader from adding noise of its own.
- A project without a `specs` folder still stops with exit 2 ("specs directory not found"), so
  the first spec must exist before Aprumo is added to its CI. This feature does not change that.
- Today's result matching cuts names at the first `(` or `/`, which would merge different
  JavaScript titles. FR-010 forbids it for this language and FR-018 keeps it for the others.

**Runner reports, from real output or the runner's own source on 2026-12-28**

- Node 22.21.1 (the version used with the first real project) does not name the source file; reports
  of Node 24.11.1 and later do, confirmed by real runs on 2026-12-29 (24.11.0 still does not). FR-011's
  rule for reports without files applies to every older version, 24.0 to 24.11.0 included. This is
  why FR-011 accepts results without a file when the titles are unique.
- In Node 22.21.1's report a parent test that fails after its subtests pass shows no failure; double
  quotes in titles are escaped twice, and line breaks are dropped.
- Vitest 5.1.2 names the file and joins group titles with ` > `.
- `jest-junit` 17.0.0 (with Jest 30.5.2) by default gives no file and joins group titles and title
  with spaces, so a group boundary cannot be recovered; with settings it can give all three
  separately. It writes a to-do test as an ordinary entry without failure.

**Known limits**

- A to-do or expected-to-fail mark inside options that are held in a variable cannot be seen. A
  runner that reports such a test as passed would prove it.
- For results that do not name the file, an unlinked test whose title is built at run time, or that
  is in a file that is excluded or cannot be parsed, could produce the same titles as a linked test.
  Aprumo cannot see this in the source. Every matching result must still pass, so it can hide a
  linked test that did not run, but not one that failed. Reports that name the file reduce this to
  tests in the same file.
- A test that skips itself on machines without a browser proves nothing there. Projects should
  audit where those tests really run.

**Delivery**

- Aprumo's CI audits this repository, so it fails while a requirement above has no linked test.
  The task list should have an early phase that links every `FR` to a test.

## Clarifications

### Session 2026-12-28

- Q: How does a JavaScript or TypeScript test declare its requirement: a comment above the call, or
  the ID in the title? → A: Both forms are accepted (FR-003, FR-004).
- Q: What if one test has both forms and they name different requirements? → A: It is an error: the
  audit stops with exit 2 and shows both values (FR-020).
- Q: Which runners are in the first version? → A: Node's own runner first, then Vitest and Jest.
- Q: What happens when a linked test's title is built at run time? → A: The audit stops with exit 2
  and names the file and line (FR-006). Unlinked tests never cause this error.
- Q: What happens to a link in a file that is not recognized as a test file? → A: It is ignored
  without a warning, as for .NET and Go; the documentation gives the default names and how to
  choose others (FR-001, FR-017, RO-003).
- Q: Does a link on a `describe` group apply to every test in it? → A: No. It is an error (exit 2)
  that names the file and line; links go on each test (FR-007).
- Q: Are Jest reports written with the `jest-junit` default settings accepted? → A: No. They prove
  nothing, and the finding on a done task points to the documented settings (FR-009, FR-014).
- Q: When a report does not name source files and tests in different files share the same titles,
  do their results count? → A: No. They prove nothing, even if all of them passed, and the finding
  names the other test (FR-011, FR-014).
- Q: What happens when a title has only `[FR-003]`, without the feature key? → A: It is a malformed
  link, reported as an orphan test with the expected form (FR-005).
- Q: Can a linked test with subtests prove a task from Node's report, which hides the parent's own
  failure? → A: No. The finding gives the reason and suggests a group whose tests carry the links
  (FR-013, FR-014).

### Session 2026-12-29

- Q: Does a linked test marked as expected to fail prove a task when its runner reports it as
  passed? → A: No. It is treated like a to-do test, and the finding gives the reason (FR-012,
  FR-014).
- Q: Is a prose comment such as `// Spec: see the RFC` above a test a malformed link? → A: No. Only
  values close to a link are reported: those with `FR` and a number, or that start like a feature
  key, such as `003` (FR-005).
- Q: For reports without file names, how is a wrong pass from a file that is not a test file
  avoided? → A: Repeated titles are looked for in all the repository's JavaScript and TypeScript
  files (FR-011).
- Q: Does a linked test that passes in one browser and is skipped in another prove a task? → A: No.
  Every result must pass, as in the other languages, and the finding gives the reason (FR-012,
  FR-014).
- Q: Does a to-do or expected-to-fail mark on a group apply to the tests inside it? → A: Yes
  (FR-012).
- Q: What if both forms name the same requirement but one has the wrong letter case, such as
  `// spec: 001/FR-003` above `[001/FR-003]`? → A: A malformed link is reported; the audit does not
  stop, and the correct form still counts (FR-005, FR-020).
