# Contract: Conventions Aprumo Reads

> Extended by [spec 002's conventions](../../002-go-adapter-self-audit/contracts/conventions.md) (Go tests and results; §6 identity rule replaced by G4).

These are the formats an audited repository must follow. They are part of Aprumo's public
contract: changing them is a breaking change.

## 1. Requirement definition (`specs/<feature>/spec.md`)

A requirement is defined by a list item whose bold label is the ID, as in Spec Kit 1.5.0:

```markdown
- **FR-003**: System MUST reject an empty name.
```

Pattern: `^\s*[-*]\s+\*\*(FR-\d{3,})\*\*\s*:`. Any other mention of `FR-NNN` is a reference.
An ID defined twice in the same spec is an error.

## 2. Feature key

The prefix of the feature directory name:

| Directory | Key |
|---|---|
| `specs/001-minimal-audit-cli` | `001` |
| `specs/20260319-143022-user-auth` | `20260319-143022` |

## 3. Task line (`specs/<feature>/tasks.md`)

Spec Kit 1.5.0 task format, plus `[FR-NNN]` markers for the requirements the task implements:

```markdown
- [X] T012 [P] [US1] [FR-003] Validate the name in src/App/Name.cs
- [ ] T013 [US1] [FR-003] [FR-004] Add the error message
- [X] T001 Create project structure          ← cites no requirement: outside the rule
```

- Done: `[x]` or `[X]`. Pending: `[ ]`.
- Markers refer to requirements of the **same** feature.
- A checkbox line without a `T`-ID is an error.

## 4. Test ↔ requirement link (.NET, C#)

A test method carries one attribute per requirement it covers. Key `Spec`, value
`<feature key>/<requirement ID>`, as a string literal:

```csharp
// xUnit
[Fact]
[Trait("Spec", "001/FR-003")]
public void Rejects_empty_name() { ... }

// NUnit
[Test]
[Property("Spec", "001/FR-003")]
public void Rejects_empty_name() { ... }

// MSTest
[TestMethod]
[TestProperty("Spec", "001/FR-003")]
[TestProperty("Spec", "001/FR-004")]
public void Rejects_empty_name() { ... }
```

- Attribute names may carry the `Attribute` suffix or a namespace prefix.
- Value pattern: `^(\d{3,}|\d{8}-\d{6})/(FR-\d{3,})$`. A value that does not match is a malformed
  link and is reported as an orphan test.
- Only method-level attributes count. A `Spec` attribute on a class, or a value that is not a
  string literal (constant, `nameof`, concatenation), is an error.

## 5. Test projects

A `*.csproj` is a test project if it sets `<IsTestProject>true</IsTestProject>`, uses
`Sdk="MSTest.Sdk"`, or references `Microsoft.NET.Test.Sdk`, `xunit`, `xunit.v3`, `NUnit`,
`MSTest.TestFramework` or `MSTest`. Its `*.cs` files outside `bin/` and `obj/` are scanned.

## 6. Test results

Produced by the developer or CI before running Aprumo, for example:

```text
dotnet test --logger trx                       # TRX, no extra package
dotnet test --logger "junit;LogFilePath=TestResults/junit.xml"   # needs JunitXml.TestLogger
```

Test identity in results: class name + `.` + method name, argument list `(…)` dropped. A test
counts as passed only if every result entry for it passed.
