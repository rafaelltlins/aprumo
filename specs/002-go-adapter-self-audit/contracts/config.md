# Contract: Configuration File (`aprumo.yml`), version 2

> Spec 004 adds the `tests.javascript` key: [config.md](../../004-javascript-adapter/contracts/config.md).

Replaces [spec 001's contract](../../001-minimal-audit-cli/contracts/config.md). Optional: without
the file, every default below applies and both languages are detected (spec 001 FR-017; this
feature's FR-009).

```yaml
# aprumo.yml — all keys optional
specs: specs                      # directory that holds the Spec Kit feature directories
exclude:                          # paths never read as test sources, test projects or results
  - "**/testdata"
tests:
  dotnet:
    projects:                     # globs of .csproj files to treat as test projects
      - "tests/**/*.csproj"
  go:
    projects:                     # globs of go.mod files whose modules are audited
      - "go.mod"
  results:                        # globs of result files (TRX, JUnit XML or Go JSON stream)
    - "TestResults/*.json"
    - "**/TestResults/*.trx"
```

| Key | Type | Default |
|---|---|---|
| `specs` | string (relative directory) | `specs` |
| `exclude` | list of globs | nothing excluded |
| `tests.dotnet.projects` | list of globs | every `*.csproj` that qualifies as a test project (spec 001 [conventions.md](../../001-minimal-audit-cli/contracts/conventions.md) §5) |
| `tests.go.projects` | list of globs | every `go.mod` ([conventions.md](conventions.md) §G2) |
| `tests.results` | list of globs | every `*.trx`; every `*.xml` with a JUnit root and every `*.json` Go stream under a `TestResults` directory |

Rules:

- Paths and globs are relative to the repository root and use `/`. `**` matches any number of
  directories. Absolute paths and `..` are errors.
- **Per language**: key absent → detect; a list → exactly the matching files are used (detection
  skipped); an empty list → that language is not audited. A setting for one language never
  changes another.
- **Exclusion**: a path is excluded when a pattern matches it or one of its parent directories
  (`**/testdata` excludes every `testdata` directory and its content). Excluded paths are never
  read as test projects, test sources or result files, even when another key selects them. The
  `specs` directory and the configuration file are never excluded. A pattern that matches nothing
  is not an error.
- When `tests.results` is set, every matched file that is not excluded must be TRX, JUnit XML or a
  Go JSON stream; anything else is an error.
- Directories `.git`, `bin`, `obj` and `node_modules` are never searched. For Go, `testdata`,
  `vendor` and directories starting with `.` or `_` are never searched either.
- Unknown keys (a language Aprumo does not support included), wrong types and invalid globs are
  errors (exit 2), reported as `aprumo.yml:<line>: <message>`.

## Migration from version 1

| Version 1 | Version 2 |
|---|---|
| `tests.projects: [...]` | `tests.dotnet.projects: [...]` |

A version 1 file stops with exit 2 and:

```text
aprumo: error: aprumo.yml:3: unknown key "projects"; test projects are set per language, for example tests.dotnet.projects
```
