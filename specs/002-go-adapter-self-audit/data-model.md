# Data Model: Go Adapter and Self-Audit

Changes to the model of spec 001 ([../001-minimal-audit-cli/data-model.md](../001-minimal-audit-cli/data-model.md)).
Entities not listed here are unchanged. Decisions are in [research.md](research.md).

## Core (`internal/core`)

### Test (changed meaning of `Name`)

| Field | Type | Rule |
|---|---|---|
| `Name` | string | Language-specific identity. .NET: `Namespace.Type.Method` (unchanged). Go: `<import path>.<function>`, e.g. `example.com/app/internal/name.TestRejectsEmpty` (R5) |
| `Links` | []Link | Unchanged: de-duplicated, sorted by `Raw` |
| `Where` | Location | .NET: the method. Go: the `func` line |

### Link (construction moves to core)

`core.ParseLink(raw string, where Location) Link` builds a link for every adapter: `Key` is the
requirement key when `raw` matches `^(\d{3,}|\d{8}-\d{6})/(FR-\d{3,})$`, empty otherwise (a malformed
link). `Raw` is the value as given; an adapter whose syntax allows surrounding spaces (Go) trims
them first, so .NET values keep spec 001's exact behavior. `core.DedupeLinks` removes repeated
values and sorts by `Raw`.

### TestResult (changed identity rule)

`core.ResultTestName(class, method)`: method cut at the first `(` or `/` (R8). The Go reader builds
names itself as `Package + "." + top-level test` and does not call it.

| Source | Example raw entry | `Name` |
|---|---|---|
| TRX / JUnit (.NET) | class `App.Tests.NameTests`, method `Rejects(name: "a/b")` | `App.Tests.NameTests.Rejects` |
| JUnit (Go tools) | classname `example.com/app/name`, name `TestParse/empty` | `example.com/app/name.TestParse` |
| Go JSON | `Package` `example.com/app/name`, `Test` `TestParse/empty` | `example.com/app/name.TestParse` |

`Outcome` for Go JSON: `pass` → passed, `fail` → failed, `skip` → skipped, `run` with no later
`pass`/`fail`/`skip` for the same `Package` + `Test` → other.

### TestSources (new)

`type TestSources []TestSource` implements `TestSource`. `Tests()` calls each source in order,
merges tests with the same `Name` (links united, de-duplicated, sorted; `Where` of the first), and
returns them sorted by `Name`. The first error stops it.

### Exclusion (new, used by the walk)

| Field | Type | Rule |
|---|---|---|
| patterns | []string | Validated with `ValidateGlob` (spec 001 rules) |

`Excluded(rel string) bool`: true when a pattern matches `rel` or one of its parent directories.
`WalkFiles` takes the exclusion and a start directory; excluded directories are not entered.

## Go adapter (`internal/golang`)

### Module

| Field | Type | Rule |
|---|---|---|
| `File` | string | Repository-relative path of the `go.mod` |
| `Path` | string | Value of the `module` directive; required (input error if absent) |
| `Dir` | string | Directory of `File` |

Validation: one `module` directive; quotes and `//` comments allowed around it.

### Package (derived, not stored)

A directory under a module's `Dir` that holds `_test.go` files, not inside `testdata`, `vendor`, a
`.`/`_` directory, another module, a spec 001 skipped directory or an excluded path. Import path =
`Module.Path` + `/` + directory relative to `Module.Dir` (module path alone for `Dir` itself).

### Source (implements `core.TestSource`)

| Field | Type | Rule |
|---|---|---|
| `Root` | string | Repository root |
| `Modules` | []string | `go.mod` paths to read, filled from `Configuration.GoProjects`; `nil` = every `go.mod` found; empty = none |
| `Exclude` | core exclusion | From `exclude` |

`Tests()` returns the tests (R3) that carry at least one link, sorted by `Name`. `InputFiles()`
lists the `go.mod` and `_test.go` files read. Errors: unparseable source (`path:line:col`), `Spec:`
on a non-test (`path:line`), `go.mod` without module directive.

## .NET adapter (`internal/dotnet`, changed)

`Source` gains `Exclude`; link values use `core.ParseLink`. Behavior otherwise unchanged.

## Results (`internal/results`, changed)

### Source

| Field | Type | Rule |
|---|---|---|
| `Globs` | []string | Unchanged meaning (`tests.results`); `nil` = default search (R7) |
| `Exclude` | core exclusion | Excluded files are never read, even when a glob selects them |

Format detection by content: XML root (`TestRun` in the TRX namespace → TRX; `testsuites` /
`testsuite` → JUnit) or Go stream (first `{` line decodes with a non-empty `Action`; a `.json`
file with no `{` line is an empty Go stream; a first `{` line that is not valid JSON is an input
error, unless the whole file is one JSON document, which is not a Go stream). Default search
adds `*.json` under a `TestResults` directory; JSON that is not a Go stream is ignored there and an
error when selected by `tests.results`.

### gotest event (`internal/results/gotest`, read only)

| Field | Type | Use |
|---|---|---|
| `Action` | string | `run`, `pass`, `fail`, `skip` used; every other value ignored |
| `Package` | string | Import path; events without it are ignored |
| `Test` | string | Empty → package/build event, ignored; `A/B/C` → top-level `A` |

Other fields (`Time`, `Elapsed`, `Output`, …) are not read, so outputs never depend on timing.

## Configuration (`internal/config`, version 2)

| Field | Type | Key | Default |
|---|---|---|---|
| `Specs` | string | `specs` | `specs` |
| `Exclude` | []string | `exclude` | none |
| `DotnetProjects` | []string | `tests.dotnet.projects` | `nil` = detect |
| `GoProjects` | []string | `tests.go.projects` | `nil` = every `go.mod` |
| `TestResults` | []string | `tests.results` | `nil` = default search |

`nil` (key absent) and an empty list (key present, `[]`) stay distinct, as in spec 001. Contract:
[contracts/config.md](contracts/config.md).

## Requirement ↔ design map

| Requirement | Where |
|---|---|
| FR-001, FR-003 | `golang` test detection and `Spec:` placement check (R3, R4) |
| FR-002 | `golang` doc-comment links + `core.ParseLink` (R4) |
| FR-004, FR-005 | `golang` modules, packages, identity (R5) |
| FR-006 | `results/gotest` reader (R6) |
| FR-007 | `gotest` subtest mapping + `core.ResultTestName` + `core.AggregateOutcomes` (R6, R8) |
| FR-008 | `results.Source` default search and sniffing (R7) |
| FR-009 | `core.TestSources` and wiring in `cmd/aprumo` (R9) |
| FR-010 | `config` per-language sections (R10) |
| FR-011, FR-012 | `config.Exclude` + `core.WalkFiles` exclusion; Spec Kit adapter unaffected (R11) |
| FR-013 | sorting in every new reader, determinism and read-only tests (R13) |
| RO-001 – RO-003 | `ci.yml`, `aprumo.yml`, `.gitignore`, new links (R12) |
