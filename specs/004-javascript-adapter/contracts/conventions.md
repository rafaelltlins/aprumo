# Contract: Conventions Aprumo Reads — JavaScript and TypeScript

Adds to the conventions of specs [001](../../001-minimal-audit-cli/contracts/conventions.md) and
[002](../../002-go-adapter-self-audit/contracts/conventions.md), which stay in force. Section
numbers start with **J**. Changing them is a breaking change.

## J1. Test ↔ requirement link

Two forms. Either one is enough:

```js
// Spec: 001/FR-003
// Spec: 001/FR-004
test('rejects an empty name', () => {});

test('[001/FR-003] [001/FR-004] rejects an empty name', () => {});
```

- **Comment**: `// Spec: <value>` lines in the `//` block that ends on the line right above the
  statement with the call. One value per line, trimmed; `Spec:` is case-sensitive. Other `//` lines
  in the block are allowed. If one of them is a commented-out call of a name in §J3 (`// test(`,
  `// it.only(`, `// describe(`), only the lines below it count.
- **Title**: `[<value>]` anywhere in the test's own title, with no spaces inside the brackets.
  `Spec:`, the feature key and `FR` are case-sensitive in both forms.
- **Value**: `^(\d{3,}|\d{8}-\d{6})/(FR-\d{3,})$`, as in every language.
- **Malformed links** (orphan test, exit 1) are values close to a link that do not match it:
  - in a comment above a test, a value with a word that starts with `FR`, an optional `-` and a
    digit (`\bFR-?\d`), or that starts with a feature key followed by nothing, `/`, or `-` and a
    letter (`^(\d{3,}|\d{8}-\d{6})($|/|-[A-Za-z])`): `FR-003`, `003`, `001/`, `001-user-login`;
  - in a title, bracketed text matching `^\s*(.*/)?FR-?\d+\s*$`: `[FR-003]`, `[001/FR3]`,
    `[ 001/FR-003 ]`.
  - in both, text that matches the link form only when letter case is ignored:
    `// spec: 001/FR-003`, `[001/fr-003]`.
- **Ignored text**: anything else, such as `// Spec: see the RFC`, `[slow]` or `[EN/FR]`. This is
  more tolerant than .NET and Go, where every value after `Spec:` must be a link.
- **Both forms on one test** must hold the same set of values, in any order (malformed values
  included, ignored text not). Letter case is ignored in this comparison: a form that is wrong only
  in its case is a malformed link, not an error, and the correct form still counts. Two calls with
  the same identity are not compared with each other.
- **Not links**: block comments, a comment with a blank line below it, a comment above an ordinary
  statement inside a test's body, text inside strings, files that are not test files (§J4).

## J2. Errors (exit 2)

Each stops the audit with `aprumo: error: <file>:<line>: <message>`. With several, the first in path
and line order is reported, after any configuration, spec, .NET or Go error. The wording may change;
file, line, cause and way out are always there.

| Situation | Message |
|---|---|
| Both forms with different values | `the comment links to 001/FR-003 but the title links to 001/FR-004; make both equal or keep only one` |
| Linked test, title or group title built at run time | `a linked test needs a fixed title; this title is built at run time` |
| Well-formed link on a group, a hook, a helper or another statement outside a test's body | `"// Spec:" is on describe, which is not a test` |
| Well-formed link on a subtest | `"// Spec:" is on a subtest; link the test that contains it, or use a group of tests` |
| File with link text that cannot be parsed | what was left open, such as `unterminated string`, or nesting deeper than 1,000 levels |

**Link text** is a `//` comment or bracketed text whose value is a link or a malformed link (§J1),
anywhere in the file. A file without it never causes an error. Malformed links on something that is
not a test are ignored.

## J3. Tests, groups and titles

- **Tests**: `test`, `it`, `xit`, `xtest`, `fit`. **Groups**: `describe`, `suite`, `xdescribe`,
  `fdescribe`. With any of `.skip`, `.only`, `.todo`, `.concurrent`, `.sequential`, `.shuffle`,
  `.fails`, `.failing`, `.expectFailure`, `.each`, `.for`, `.skipIf`, `.runIf`.
- **Fixed title**: a string, a template without `${}`, or these joined with `+`. With `.each` and
  `.for`, a title with a placeholder (`%s`, `$name`, …) is not fixed.
- **Subtests** (`t.test(...)`, or a test inside a test's body) cannot carry links.
- **Identity**: file, group titles and title, shown as `src/name.test.ts > name > rejects an empty
  name`. Two tests with the same identity are one test, with the links of both.

## J4. Test files

Extensions `.js .jsx .mjs .cjs .ts .tsx .mts .cts`. By default, files named `*.test.<ext>` or
`*.spec.<ext>` and files under `__tests__`, with exact case on every system; [config.md](config.md)
changes this. Never searched: `node_modules`, `bin`, `obj` and folders starting with `.`. Links in
other files are ignored without a warning. Compiled copies (for example `dist`) should be excluded.

## J5. Results

JUnit XML, in the places Aprumo already reads (by default `*.xml` under `TestResults`).

**Node 20, 22, 24, 26** (`node:test`):

```sh
mkdir -p TestResults
node --test --test-reporter=junit --test-reporter-destination=TestResults/node.xml "tests/**/*.test.mjs"
```

**Vitest 3 to 5**:

```sh
npx vitest run --reporter=junit --outputFile=TestResults/vitest.xml
```

**Jest 29 and 30** with `jest-junit` 16 or 17. All four settings are required:

```js
// jest.config.js
module.exports = {
  reporters: ['default', ['jest-junit', {
    outputDirectory: 'TestResults', outputName: 'jest.xml',
    classNameTemplate: '{classname}', titleTemplate: '{title}',
    ancestorSeparator: ' > ', addFileAttribute: 'true',
  }]],
};
```

- **Match**: same file, and the same group titles and title, compared whole. Only quotes and line
  breaks that a runner writes imperfectly are forgiven.
- **File**: an absolute path inside the repository means that file. Any other path must have one
  file it can mean. All repository files that end with that path are considered, audited or not
  (never-searched folders aside). With several, the result is used only if Aprumo can read all of
  them and one alone has those titles. A report without files (Node before 24.11.1) is used only for
  titles that a single file has, among all the repository's files with the extensions of §J4,
  whatever their names (except excluded files and folders never searched).
- **Passed**: at least one usable result, and every usable result passed. Failed and skipped are not
  passed. A test marked in the source as to-do (`.todo`, or `todo` in its options) or as expected to
  fail (`.fails`, `.failing`, `.expectFailure`, or `fails` or `expectFailure` in its options) is
  never passed. An option written as `false` does not count; any other value does, including a
  condition. A mark on a group applies to every test inside it.
- **TypeScript compiled before testing**: with Node 24.11.1 and later, add `--enable-source-maps` to the
  Node command and compile with source maps, so the report names the `.ts` file. Exclude the output
  folder.
- **Unknown reports**: entries whose runner cannot be recognized are not used. Runner versions not
  listed above are neither refused nor warned about, and not promised.

## J6. Unused results

They prove nothing. When a done task has no passing evidence, its message gets one sentence per
linked test and reason, in test order:

```text
Task 001/T002 "Accept valid names" is done, but 001/FR-002 has no passing test. Result of "a.test.mjs > accepts a name" (a.test.mjs:4) not used: b.test.mjs:9 has a test with the same titles and the report does not name files; rename one of them or use Node 24.11.1 or later.
```

| Reason | When |
|---|---|
| Repeated titles | no file in the report, and other files have the same titles (names the first of them) |
| Ambiguous file | the reported path can mean several files (names the first two); suggests a report with absolute paths or different titles |
| Other file | an entry has the test's titles but names a file that is not read as a test file (names it); points to source maps in §J5 |
| Partly skipped | the test passed in one run and was skipped in another |
| Hidden by subtests | Node's report shows only the test's subtests; suggests a group whose tests carry the links |
| Jest settings | the entry was written with `jest-junit`'s default settings; points to §J5 |
| To-do or expected to fail | the test is marked so in the source, with or without a result |
| No JavaScript results | no report has an entry of a JavaScript runner; the same sentence for every test, so it is printed once per finding, instead of "No result" |
| No result | no usable or unused entry of any report is for this test; points to §J5 (renamed test, old report, or a report that cannot be recognized) |

A linked test whose usable results failed, or were all skipped, has no reason: the finding's usual
text already covers it.

The wording may change; that a reason is given is part of the contract. The JSON report has it in
`message`; its schema does not change.
