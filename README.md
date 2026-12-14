# Aprumo

> Portuguese reading copy: [README.pt-BR.md](README.pt-BR.md). This English file is the source of truth.

Aprumo is a deterministic auditor for repositories that use
[GitHub Spec Kit](https://github.com/github/spec-kit). It checks that the spec, the task list, the
tests and the test results stay aligned, and it **fails** when they drift apart. It uses no AI:
the same repository always gives the same report.

The first audited language is .NET (C#, with xUnit, NUnit or MSTest).

## What it checks

| Rule | Finding |
|---|---|
| `requirement-without-test` | A requirement (`FR-NNN`) that no test links to. |
| `orphan-test` | A test that links to a requirement no spec defines, or whose link is malformed. |
| `task-done-without-passing-test` | A task marked done that cites a requirement with no passing test in the latest results. |

A test counts as passed only if every result entry for it passed, including each case of a
data-driven test and each result file that mentions it.

Aprumo reads files only. It never builds, runs or tests your project, and it never changes a file
in it. The only file it can write is the JSON report you ask for with `--json`.

## Build

Aprumo is a single binary with no runtime dependencies. You need [Go](https://go.dev/dl/) 1.27 or
later.

```powershell
go build -o bin/aprumo.exe ./cmd/aprumo     # Windows
go build -o bin/aprumo ./cmd/aprumo         # Linux and macOS
```

Release binaries for Windows, Linux and macOS (amd64 and arm64):

```powershell
pwsh scripts/build.ps1 -Version 0.1.0       # or: scripts/build.sh 0.1.0
```

## Use

```text
aprumo audit [--config <file>] [--json <file>] [<repository>]
aprumo version
aprumo help
```

```text
Aprumo 0.1.0 — Spec Kit 1.5.0 (detected: 1.5.0)

requirement-without-test (1)
  specs/001-sample/spec.md:9  001/FR-003  Requirement 001/FR-003 has no linked test.

orphan-test (0)

task-done-without-passing-test (1)
  specs/001-sample/tasks.md:4  001/T002  Task 001/T002 "Accept valid names in src/Name.cs" is done, but 001/FR-002 has no passing test.

Result: 2 findings (requirement-without-test: 1, orphan-test: 0, task-done-without-passing-test: 1)
```

### Exit codes

| Code | Meaning | stdout | stderr |
|---|---|---|---|
| 0 | Audit completed, no findings | Text report | Empty |
| 1 | Audit completed, at least one finding | Text report | Empty |
| 2 | Audit could not complete (bad input, bad configuration, bad flag) | Nothing | `aprumo: error: …` |

The exit code alone decides whether a hook or pipeline passes. The full contract is in
[contracts/cli.md](specs/001-minimal-audit-cli/contracts/cli.md).

### JSON report

`--json report.json` also writes the report as JSON, following
[report.schema.json](specs/001-minimal-audit-cli/contracts/report.schema.json). Each finding has
`rule`, `path`, `line`, `subject`, `related`, `description` and `message`. The `message` is meant
for people. To word a finding your own way, build it from the other fields.

## Conventions

Aprumo reads what Spec Kit 1.5.0 writes, plus two small conventions. See
[contracts/conventions.md](specs/001-minimal-audit-cli/contracts/conventions.md) for the exact
formats.

1. **Tasks cite requirements** with `[FR-NNN]` markers, from the same feature:

   ```markdown
   - [X] T012 [P] [US1] [FR-003] Validate the name in src/App/Name.cs
   ```

   Done tasks that cite no requirement (setup, docs) are outside the task rule.

2. **Tests link to requirements** with one attribute per requirement. The value is
   `<feature key>/<requirement ID>`, where the feature key is the numeric prefix of the feature
   directory (`001` for `specs/001-minimal-audit-cli`):

   ```csharp
   [Fact]
   [Trait("Spec", "001/FR-003")]               // xUnit
   public void Rejects_empty_name() { }

   [Test]
   [Property("Spec", "001/FR-003")]            // NUnit
   public void Rejects_empty_name() { }

   [TestMethod]
   [TestProperty("Spec", "001/FR-003")]        // MSTest
   public void Rejects_empty_name() { }
   ```

Test results come from files your test run already produced: TRX (`dotnet test --logger trx`) or
JUnit XML. By default Aprumo reads every `*.trx` file and every JUnit `*.xml` file under a
`TestResults` directory.

## Configuration (optional)

An `aprumo.yml` at the repository root overrides the defaults. Every key is optional. Unknown keys
are an error.

```yaml
specs: specs                     # directory with the Spec Kit feature directories
tests:
  projects:                      # .csproj globs; skips the test-project detection
    - "tests/**/*.csproj"
  results:                       # TRX or JUnit XML result files
    - "**/TestResults/*.trx"
```

Use `--config <file>` to point to another file. See
[contracts/config.md](specs/001-minimal-audit-cli/contracts/config.md).

## Git hook

`.git/hooks/pre-push` (make it executable on Linux and macOS):

```sh
#!/bin/sh
dotnet test --logger trx || exit 1
aprumo audit
```

The push is blocked when the tests fail, when Aprumo finds drift (exit 1), or when the audit
cannot run (exit 2).

## CI (GitHub Actions)

```yaml
- name: Test
  run: dotnet test --logger trx
  continue-on-error: true          # let Aprumo report which tasks lost their evidence
- name: Audit
  run: aprumo audit --json aprumo-report.json
- name: Keep the report
  if: always()
  uses: actions/upload-artifact@v7
  with:
    name: aprumo-report
    path: aprumo-report.json
```

## Project status

Early development: the first version covers .NET and Spec Kit 1.5.0. When Aprumo detects another
Spec Kit version, it prints a notice and still runs.

## License

[MIT](LICENSE)
