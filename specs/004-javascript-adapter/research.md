# Research: JavaScript and TypeScript Adapter

Decisions for [spec.md](spec.md). Decisions of specs 001 and 002
([001](../001-minimal-audit-cli/research.md), [002](../002-go-adapter-self-audit/research.md)) still
hold unless a decision below replaces them. Facts about runners and libraries were checked on
2026-12-28 and 2026-12-29.

## R1. Where the new code lives

- **Decision**: one package, `internal/javascript`, holds the scanner (source → tests), the
  `core.TestSource` and the matcher that ties report entries to tests (R7). The JUnit reader stays
  in `internal/results/junit` and only gains the raw entries the matcher needs (R6).
- **Rationale**: Constitution V. Matching needs every JavaScript test of the repository, linked or
  not (R8), which only the adapter knows. The report format stays language-neutral.
- **Alternatives considered**: matching inside the JUnit reader (it would need to know the audited
  language); a second JUnit reader for JavaScript (reads every file twice).

## R2. Reading JavaScript and TypeScript source

- **Decision**: a hand-written scanner in Go, as `internal/dotnet` has for C#. It splits a file into
  tokens (comments kept with their lines), tracks brackets, and recognizes test and group calls in
  the tokens. It does not build a syntax tree. No new module dependency.
- **What it must get right**: strings, templates with nested `${}`, `/` as division or regular
  expression, JSX text and attributes, `<T>` as type arguments or JSX, comments, `#!` lines, a
  missing `;` before a block.
- **JSX**: accepted in every extension except `.ts`, `.mts` and `.cts`, where `<T>x` is a type
  assertion. In `.tsx`, `<T,>` and `<T extends U>` start a generic function.
- **Evidence**: a prototype of about 500 lines was compared with the TypeScript 5 parser on public
  test files: undici (`node:test`), Vue core (Vitest, TypeScript), Redux Toolkit (`.tsx`), React
  Testing Library (JSX) and the first real project. For each call it compared the kind, the line,
  and the title or "built at run time". The first version found 9,909 of 9,917 calls and nothing
  false. The 8 misses had two causes, `test.each<T>(...)` and a call followed by a bare block; with
  both fixed, it found **9,917 of 9,917, with nothing false, in 965 files**. With a warm file
  cache, about 10 MB took 0.6 s in total.
- **Finished scanner** (2026-12-29): compared again with TypeScript 5 by kind, line and decoded title,
  on 827 files of the four public projects: **9,758 of 9,758 calls, with nothing false** (2 more files
  are not valid for TypeScript itself). The first real project gave 152 of 152 in 138 files. There
  was no difference to turn into a new unit test.
- **Alternatives considered**:

| Option | Why not |
|---|---|
| `microsoft/typescript-go` | The parser is under `internal/`, so other modules cannot import it |
| `evanw/esbuild` | Same: the public API bundles and transforms, and gives no syntax tree |
| `dop251/goja`, `tdewolff/parse` | JavaScript only: no TypeScript, no JSX |
| `tree-sitter/go-tree-sitter` | Needs CGO; builds use `CGO_ENABLED=0` |
| `odvcencio/gotreesitter` | Pure Go, but a young re-implementation with large grammars: a big dependency in a gate, for a small part of its use |
| Regular expressions | Wrong on strings, templates and comments |
| Running Node.js | Forbidden by Principle II and FR-019 |

- **Risk left**: source the scanner misreads. It never fails silently on a linked file: unbalanced
  brackets, or an unterminated string, template, comment, regular expression or JSX element, is an
  error (R4). The unit tests keep a table of the hard cases above.

## R3. What counts as a test, a group and a title (FR-002, FR-006, FR-008)

- **Decision**:
  - Tests: `test`, `it`, and Jest's `xit`, `xtest`, `fit`. Groups: `describe`, `suite`, `xdescribe`,
    `fdescribe`. The name must start the call's callee: `x.test(...)` is not a test.
  - Allowed after the name, in any number: `.skip`, `.only`, `.todo`, `.concurrent`, `.sequential`,
    `.shuffle`, `.fails`, `.failing`, `.expectFailure`, and, with their own arguments, `.each`,
    `.for`, `.skipIf`, `.runIf`. Any other member (`test.after`, `test.extend`) is not a test.
  - Imports are not checked: Jest and Vitest can provide these names as globals.
  - The title is the first argument. **Fixed text** is a string, a template without `${}`, or such
    pieces joined with `+`. Escapes are decoded. Everything else is built at run time.
  - With `.each` and `.for`, a title with a placeholder is built at run time: `%` followed by one of
    `s d i f j o O c p # $`, or `$` followed by a letter, `_` or `#`. `%%` is a placeholder too,
    since the runner rewrites it.
  - The group path is where the call is written. Loops, conditions and helper functions around a
    test are allowed; every result of the test counts.
  - A test inside another test's callback is a subtest.
  - To-do: `.todo`, or `todo` in an options object, unless its value is `false`.
  - Expected to fail: `.fails` and `fails` (Vitest), `.failing` (Jest), `.expectFailure` and
    `expectFailure` (recent Node versions), read like to-do. Runners report such a test as passed
    exactly while the code is wrong, so it proves nothing (FR-012). Both kinds of mark on a group
    apply to the tests inside it.
- **Rationale**: the narrowest set that covers the three runners. Adding names later is not a
  breaking change.
- **Alternatives considered**: following imports and aliases (needs module resolution for little
  gain); a renamed `test` with a link above it is reported by FR-007, so it is never silent.

## R4. Links and errors (FR-003 – FR-007, FR-015, FR-020)

- **Decision**: rules in [contracts/conventions.md](contracts/conventions.md) §J1–§J3. "Directly
  above" means the last line of the `//` block is the line before the statement that holds the
  call, so `await test(...)` works.
- Inside a test's body, a link comment is an error only above a subtest. Above any other statement
  it is ignored, as Go ignores comments inside functions.
- **Values close to a link** (FR-005) are reported; prose after `Spec:` is ignored, because older
  projects may already use such comments. The two patterns are in the contract, §J1.
- **Link text** decides whether a file that cannot be parsed stops the audit: a `//` comment or
  brackets with a link or a value close to one, looked for in the raw text. Without it the file is
  skipped.
- **Hostile input**: the scanner keeps its own stack, limited to 1,000 levels, instead of
  recursing; reading time grows linearly with the file. A fuzz test and a 10 MB worst-case file
  cover both.
- **Commented-out tests**: a `//` line that starts with a test or group name and `(` or `.` cuts the
  comment block, or its link would move to the next test.
- **Rationale**: an existing repository with an odd JavaScript file must not start to fail (FR-018),
  but a file that may hold a link must not be skipped silently.

## R5. Which files are read (FR-001, FR-017)

- **Decision**: `*.test.<ext>`, `*.spec.<ext>`, and every supported extension under `__tests__`. The
  setting is `tests.javascript.files`, a list of globs of test files.
- **Rationale**: .NET and Go select project files because those define what a test is part of.
  JavaScript has no such file: `package.json` does not list tests. The key is called `files` so it
  does not promise what `projects` means elsewhere.
- **Not searched**: `node_modules`, folders starting with `.`, and the core walk's `.git`, `bin` and
  `obj`. JavaScript tests in a folder named `bin` or `obj` are therefore not found; documented.
- **Alternatives considered**: `tests.javascript.projects` with `package.json` globs (would still
  need file name rules); reading the runners' own configuration (it is code, and running it is
  forbidden).

## R6. What the JUnit reader hands over

- **Decision**: `junit.Read` keeps returning exactly what it returns today. It also returns the raw
  **report entries**: titles before any cut, class name, `file` attribute, the names of the nested
  suites, whether the entry is a group, and whether the root element has attributes.
  `results.Source` keeps them for the matcher.
- **Rationale**: FR-018. The .NET and Go path is not touched, so its findings cannot change. The
  JavaScript results are added next to it, under names the other languages cannot have (a file
  path, ` > ` and titles).

## R7. How each runner's report is read (FR-009, FR-010)

Real reports were generated with invented tests by Node 20.20.2, 22.24.0, 24.24.0 and 26.15.1 (and
several older 24 and 26 versions, to find where the format changed); Vitest 3.2.7, 4.1.12 and 5.1.2;
and Jest 29.7.0 with jest-junit 16.0.0 and Jest 30.5.2 with 17.0.0. They are kept in
`internal/javascript/testdata/reports/`.

| Report | Recognized by | File | Titles |
|---|---|---|---|
| Vitest | `classname` is a path with a supported extension | `classname`, relative to Vitest's root | `name`, already joined with ` > ` |
| Node | root element has no attributes, and either `classname="test"` or there is a `file` and `classname` is the names of the enclosing `<testsuite>` elements joined with `.` | `file` (absolute) from Node 24.11.1; none before | nested `<testsuite>` names, then `name` |
| Jest, documented settings | `file` attribute, root has attributes | `file`, relative to Jest's root | `classname` (may be empty), then `name` |
| Jest, default settings | `classname` equals `name`, no `file`, root has attributes | none | joined with spaces: cannot be split |

- **Decision**: join every source path (groups and title) and every reported path with ` > ` and
  compare the joined text. Splitting is never needed, so a title that contains ` > ` works.
- **Comparison**: before comparing, both sides turn `&quot;` into `"` and drop line breaks. Older Node
  versions escape quotes twice and lose line breaks; recent ones do neither. Nothing else is
  changed: no trimming, no case or accent folding.
- **Jest settings**: `classNameTemplate: "{classname}"`, `titleTemplate: "{title}"`,
  `ancestorSeparator: " > "`, `addFileAttribute: "true"`. All four are needed.
- **Default Jest entries** cannot be split, but a linked test is recognized as their likely subject
  when its group titles and title, joined with one space, equal the entry's `name`. A test outside
  any group has a leading space in the report, which is ignored here. That only gives
  the reason; it never proves or disproves.
- **Supported versions**: Node 20, 22, 24 and 26; Vitest 3 to 5; Jest 29 and 30 with jest-junit 16
  and 17. Others may work but are not promised.
- **Confirmed by real runs on 2026-12-29** (T003):

  | Fact | Result |
  |---|---|
  | `file` attribute | absent in 20.20.2, 22.24.0, 24.0.0 and 24.11.0; present from 24.11.1 and in 26.0.0 |
  | `classname` | `test` in every tested version up to 24.13.0 and in 26.0.0; the group titles joined with `.` in 24.24.0 and 26.15.1, and still `test` outside any group |
  | Quotes escaped twice, line breaks lost | every tested version up to 24.13.0 and 26.0.0; correct in 24.24.0 and 26.15.1 |
  | `expectFailure` | the report shows the test as passed in 24.24.0 and 26; older versions ignore the option and report the failure |
  | To-do test that fails | has both `<skipped type="todo">` and `<failure>`, in the five saved reports |

  The first two differ from what reading the code had suggested. The matcher never asks for the
  version: it looks at what each entry has.

## R8. From a reported file to a test file (FR-011, FR-013)

- **Decision**, with `\` turned into `/`:
  1. An absolute path inside the audited repository is that file. The drive letter of a Windows path
     is compared without regard to case. A path that reaches the repository another way (a link,
     another mount) is not resolved and falls under rule 2.
  2. Otherwise the candidates are all JavaScript and TypeScript files of the repository, also
     excluded or unselected ones, that end with the reported path, or, for an absolute path, that
     the reported path ends with, at a folder boundary. Exactly one candidate: that file. Several:
     if all may be read and could be parsed, the one that has a test with the reported titles;
     otherwise, or if several have it, unusable. None: not ours.
  3. No file at all (Node before 24.11.1): the tests with the same joined titles in every JavaScript and
     TypeScript file of the repository, whatever its name. All in one file: that test. In several
     files: unusable. The extra files are read only when such a report exists, and only for this.
- A result whose file is not an audited test file proves nothing. If its titles are those of a
  linked test, that test gets the reason "other file".
- **Rationale**: Vitest and Jest write paths relative to their own root, which in a monorepo is the
  package folder. Except for rule 1, an exact path is not preferred: `src/x.test.ts` may exist at
  the root and be reported by a package. Excluded files count as candidates by name only, without
  being read, or a result of an excluded package could prove a test of another one.
- **Compiled TypeScript**: Node's runner replaces the compiled location with the source one when
  source maps are on (confirmed by real runs of 24.11.1, 24.24.0, 26.0.0 and 26.15.1). Without
  `--enable-source-maps` the report names the compiled file. Auditing the output folder
  instead does not work: `tsc` 5 keeps the link comments but, for CommonJS, turns `test(...)` into
  `(0, node_test_1.default)(...)`.
- **Consequence**: unlinked tests must be indexed too, or a repeated title would be missed. Without
  the extra files, a test in a file with another name could prove a linked test that did not run.
  Tests whose titles are built at run time, and files that are excluded or cannot be parsed, are not
  in the index (the spec's known limit).
- **Alternatives considered**: refusing reports without files (users of Node before 24.11.1 could prove nothing); only documenting the risk (a wrong pass is the worst error of a gate).

## R9. Explaining an unusable result (FR-014)

- **Decision**: the matcher returns, next to the results, one **unused result** per test and reason,
  including "no result found" for a linked test that no report mentions.
  `core.Input` carries them, and the task rule adds a sentence to its message for each linked test
  of the unproven requirements. The text is in [conventions.md](contracts/conventions.md) §J6.
- **The rule stays neutral** (Principle V): the adapter writes the whole sentence, and the rule only
  appends it and drops repeats. "No report has JavaScript results" is thus one sentence the adapter
  gives to each test, printed once.
- **The JSON report does not change**: `message` already exists and its wording is not part of the
  contract (versioning policy). `schemaVersion` stays 1. Without unused results the message is
  byte-identical to today's.
- **Alternatives considered**: a new `reason` field (allowed as an addition, but nothing needs it
  yet); a warning on stderr (exit 1 promises an empty stderr).

## R10. Node's hidden parent failures (FR-013)

- **Observed**: when a test has subtests, Node writes it as a `<testsuite>`. If the parent fails
  after its subtests passed, the element says `failures="0"` and the failure appears nowhere.
- **Decision**: a group entry whose path is a linked **test** is an unused result with its own
  reason. Its children are other paths and never count toward the parent.

## R11. Adoption and upgrade checks (FR-015, FR-018)

- **Observed with Aprumo 0.1.0**: a repository with unlinked JavaScript tests and a Node report in
  `TestResults` gets findings only about its own spec. No rule looks at unlinked tests.
- **Decision**: no rule changes its verdict logic. Tests: a fixture with old tests in many styles,
  and the existing golden reports, which must stay byte-identical.
- **Version**: `0.2.0`. A new language is an addition, and the one case that can change a verdict
  (link text already present) goes in the changelog under `Breaking`, with the way out:
  `tests.javascript.files: []`.

## R12. Testing

- Fixtures live in `testdata/fixtures/js-*`, already out of the self-audit through `aprumo.yml`.
- Result files come from real runs and are committed. `testdata/fixtures/js-README.md` lists, per
  file, the runner, its version and the command. Aprumo's CI needs neither Node nor npm.
- Absolute paths in Node's reports hold the machine's folder. They are replaced with
  `/repo/...` before committing, and the README says so. This also covers rule 2 of R8.
- The scanner has a table test of hard source cases, a determinism case and a performance test
  (5,000 tests, 5 s budget).
- **CI early**: Aprumo's CI fails while a requirement has no linked test. The first phase of
  `tasks.md` adds one linked test per requirement. A linked test that fails or is skipped is fine
  for the coverage rule, but `go test` must pass, so each starts as a skipped test
  (`t.Skip("spec 004: not implemented")`) and no task that cites the requirement is marked done
  before its test passes.
