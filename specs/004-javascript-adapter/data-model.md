# Data Model: JavaScript and TypeScript Adapter

Changes to the models of specs [001](../001-minimal-audit-cli/data-model.md) and
[002](../002-go-adapter-self-audit/data-model.md). Entities not listed are unchanged. Decisions are
in [research.md](research.md).

## Core (`internal/core`)

### Test (new meaning of `Name`)

JavaScript: `<file> > <group> > … > <title>`, for example
`src/name.test.ts > name > rejects an empty name`. Titles are shown with line breaks turned into
spaces. `Where` is the line of the call. `Links` is unchanged.

### ReportEntry (new)

One JUnit element as written, before any identity rule (R6).

| Field | Type | Rule |
|---|---|---|
| `Class` | string | `classname` attribute |
| `Title` | string | `name` attribute, not cut |
| `File` | string | `file` attribute; empty when absent |
| `Suites` | []string | names of the enclosing `<testsuite>` elements, outermost first |
| `Group` | bool | true for a `<testsuite>`, false for a `<testcase>` |
| `PlainRoot` | bool | the root element has no attributes |
| `Outcome` | Outcome | as today; for a group, `other` |
| `Source` | Location | the report file |

### UnusedResult (new)

| Field | Type | Rule |
|---|---|---|
| `Test` | string | `Test.Name` of a linked test |
| `Reason` | string | one complete sentence, ready to print, built only from the repository's content; it names the test, its file and line, unless it is about all of them |

### ResultMatcher (new port)

`Match(entries []ReportEntry) ([]TestResult, []UnusedResult)`: ties entries to the adapter's own
tests. Called after `TestSource.Tests()`. Entries that belong to no test of the adapter are
ignored. Both lists are sorted, without repeats in the second.

### Auditor and Input (changed)

- `Auditor.Matchers []ResultMatcher` and `Auditor.Entries EntrySource`, a small port with the one
  method `Entries() []ReportEntry`, implemented by `results.Source`. `Run` calls it after
  `Results()`, since the entries exist only then; `nil` means no entries. Matched results are
  **added** to the results; the existing ones stay as they are.
- `Input.Unused []UnusedResult`.

## JavaScript adapter (`internal/javascript`)

### Source (implements `core.TestSource` and `core.ResultMatcher`)

| Field | Type | Rule |
|---|---|---|
| `Root` | string | Repository root |
| `Files` | []string | Globs from `tests.javascript.files`; `nil` = default names (R5); empty = none |
| `Exclude` | core exclusion | From `exclude` |

`Tests()` returns the linked tests, sorted by `Name`, and keeps an index of every test found.
`InputFiles()` lists the files read. Calling `Match` before `Tests` is a programming error.

### Scanned call (internal)

| Field | Type | Rule |
|---|---|---|
| kind | test, group, subtest | R3 |
| path | []string | group titles and own title, decoded; unset when any is built at run time |
| line | int | line of the callee |
| comment links, title links | []Link | compared as sets when both are present (FR-020) |
| no evidence | none, to-do or expected to fail | R3; inherited from the groups around the call |

### Index (internal)

Key: file and comparable joined path (R7). Value: the first test's location, its links (united when
the same path appears twice in one file) and whether any copy is to-do or expected to fail. A second
key, the comparable joined path alone, lists the files that have it. When a report without files
exists, it also covers the repository's other JavaScript and TypeScript files (R8); their links are
not read.

### How an entry becomes evidence

```text
entry → recognize the runner (R7) → unknown ............... ignored
      → Jest default settings → name = a linked test's titles
                                joined with spaces (R7)? .... unused: "jest-junit settings"
      → find the file (R8) → several candidates ........... unused: "ambiguous file" / "repeated title"
                           → not an audited test file ..... unused: "other file" if a linked test has
                                                            those titles; otherwise ignored
      → test in that file with those titles? no ........... ignored
      → entry is a group .................................. unused: "hidden by subtests"
      → test is to-do or expected to fail ................. unused: "to-do" / "expected to fail"
      → otherwise ......................................... result with the entry's outcome
```

A test passes when it has at least one result and all of its results passed
(`core.AggregateOutcomes`, unchanged). A linked test with neither a result nor an unused result gets
the unused result "to-do" or "expected to fail" when it is marked so, and "no result found"
otherwise. A test that passed in one result and was skipped in another also gets "partly skipped".
When no entry of a JavaScript runner exists, the matcher gives every such test the same sentence,
which names no test; the rule prints it once (see Rules). Unused results neither pass nor fail a
test.

## Results (`internal/results`, changed)

`junit.Read` also returns the entries. `Source.Entries()` gives those of the last `Results()` call,
in file and document order. TRX and Go JSON files have none.

## Rules (`internal/rules`, changed)

`UnprovenTask` appends the reasons (§J6 of the contract) for tests linked to the finding's unproven
requirements, in test order, printing equal sentences once. It knows no language and no runner:
every word of a reason comes from the adapter (constitution, Principle V). When a finding is
reported does not change.

## Configuration (`internal/config`, version 2, extended)

| Field | Type | Key | Default |
|---|---|---|---|
| `JavaScriptFiles` | []string | `tests.javascript.files` | `nil` = default names; empty = off |

## Requirement ↔ design map

| Requirement | Where |
|---|---|
| FR-001, FR-017 | `javascript.Source` file selection, `config` (R5) |
| FR-002, FR-006, FR-008 | scanner: calls, groups, titles (R2, R3) |
| FR-003, FR-004, FR-005, FR-007, FR-020 | scanner: links and errors (R4) |
| FR-009, FR-010 | matcher: runner recognition and comparison (R7) |
| FR-011, FR-013 | matcher: files, repeated titles, groups (R8, R10) |
| FR-012 | matcher (to-do, expected to fail) and `core.AggregateOutcomes` |
| FR-014 | `UnusedResult` and `rules.UnprovenTask` (R9) |
| FR-015 | link text check (R4), adoption fixture (R11) |
| FR-016 | wiring in `cmd/aprumo` |
| FR-018 | additive matching (R6), golden reports (R11) |
| FR-019 | sorting, determinism and read-only tests (R12) |
