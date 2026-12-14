# Data Model: Minimal Audit CLI

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

Entities live in `internal/core` and are neutral: no field names a framework, a file format or
Spec Kit. Adapters fill them. All paths are repository-relative with `/` separators.

## Location

A place in a file, used by every entity that points at an artifact.

| Field | Type | Rules |
|---|---|---|
| `Path` | string | Repository-relative, `/`-separated, never absolute |
| `Line` | int | 1-based; 0 when the artifact has no line (for example a whole file) |

## Feature

| Field | Type | Rules |
|---|---|---|
| `Key` | string | Directory prefix: `\d{3,}` or `\d{8}-\d{6}` (research R5); unique across the repository |
| `Dir` | string | Repository-relative directory, e.g. `specs/001-minimal-audit-cli` |
| `Requirements` | []Requirement | Sorted by ID |
| `Tasks` | []Task | Sorted by ID; empty if the feature has no task list |

## Requirement

| Field | Type | Rules |
|---|---|---|
| `Feature` | string | Feature key |
| `ID` | string | `FR-\d{3,}`; unique within its feature (duplicate → input error) |
| `Where` | Location | The definition line |

Identity: `Feature + "/" + ID` (the **requirement key**, e.g. `001/FR-003`).

## Task

| Field | Type | Rules |
|---|---|---|
| `Feature` | string | Feature key |
| `ID` | string | `T\d{3,}` |
| `Description` | string | Task line text after the ID, trimmed |
| `Done` | bool | Checkbox `x`/`X` |
| `Cites` | []string | Requirement IDs in `[FR-NNN]` markers, same feature, de-duplicated, sorted |
| `Where` | Location | The task line |

## Test

| Field | Type | Rules |
|---|---|---|
| `Name` | string | Test identity `Namespace.Type.Method`, nested types joined by `+` (R8) |
| `Links` | []Link | De-duplicated, sorted by raw value |
| `Where` | Location | The method declaration line |

### Link

| Field | Type | Rules |
|---|---|---|
| `Raw` | string | The attribute value as written |
| `Key` | string | Requirement key if `Raw` is well-formed, else empty |
| `Where` | Location | The attribute line |

A link is **resolved** when `Key` names an existing requirement; otherwise it is **dangling**
(malformed or pointing to a missing requirement).

## TestResult

| Field | Type | Rules |
|---|---|---|
| `Name` | string | Normalized test identity (same form as `Test.Name`) |
| `Outcome` | enum | `passed`, `failed`, `skipped`, `other` |
| `Source` | Location | Result file (line 0) |

A test's **aggregate outcome** is `passed` only if it has at least one result and **every**
result for its name is `passed` (FR-011). Results whose name matches no test are ignored.

## Finding

| Field | Type | Rules |
|---|---|---|
| `Rule` | enum | `requirement-without-test`, `orphan-test`, `task-done-without-passing-test` |
| `Where` | Location | The artifact the finding points to |
| `Subject` | string | Requirement key, test name or task key (`001/T012`) |
| `Related` | []string | Missing/unproven requirement keys or the malformed link value; sorted |
| `Description` | string | The subject's own text when its artifact has one: for a task, `Task.Description` without its leading `[P]`, `[USn]` and `[FR-NNN]` markers. Empty for requirement and test subjects |
| `Message` | string | One English sentence for people; built only from the fields above (no environment data). Tools that need another wording build it from the structured fields, never by parsing `Message` |

## Report

| Field | Type | Rules |
|---|---|---|
| `SchemaVersion` | int | `1`; bumped on breaking changes to the JSON report |
| `Tool` | string | `aprumo` |
| `Version` | string | Aprumo version |
| `SpecKit` | object | `supported` (`1.5.0`) and `detected` (from `.specify/init-options.json`, empty if absent) |
| `Findings` | []Finding | Sorted by rule order, then `Where.Path`, `Where.Line`, `Subject` |
| `Counts` | map rule → int | Every rule present, including zeros |
| `ExitCode` | int | 0 if no findings, 1 otherwise (exit 2 never produces a Report) |

## Rules (derived relations)

- **requirement-without-test** (FR-008): for each Requirement, no Test has a resolved Link to it.
  `Where` = requirement definition.
- **orphan-test** (FR-009): for each dangling Link, one finding. `Where` = attribute line,
  `Subject` = test name, `Related` = `[Raw]`.
- **task-done-without-passing-test** (FR-010): for each Task with `Done` and non-empty `Cites`,
  the set of cited requirements that are missing or have no linked Test with aggregate outcome
  `passed`. Non-empty set → one finding with `Related` = that set and `Description` = the
  task's description, so the finding names the task ID, its description and its file (FR-010).

## Ports (interfaces in `internal/core`)

| Port | Returns | First adapter |
|---|---|---|
| `SpecSource` | features (with requirements and tasks), detected SDD version | `speckit` |
| `TestSource` | tests with links | `dotnet` |
| `ResultSource` | test results | `results/trx`, `results/junit` (combined) |

Any port error (unreadable or malformed input) aborts the audit with exit 2.
