# Contract: Configuration File (`aprumo.yml`)

> Replaced by version 2 in [spec 002's contract](../../002-go-adapter-self-audit/contracts/config.md). This file stays as the record of spec 001.

Optional. Without it, Aprumo uses the defaults below (FR-017).

```yaml
# aprumo.yml — all keys optional
specs: specs                     # directory that holds the Spec Kit feature directories
tests:
  projects:                      # globs of .csproj files to treat as test projects
    - "tests/**/*.csproj"
  results:                       # globs of result files (TRX or JUnit XML)
    - "**/TestResults/*.trx"
    - "**/TestResults/*.xml"
```

| Key | Type | Default |
|---|---|---|
| `specs` | string (relative directory) | `specs` |
| `tests.projects` | list of globs | every `*.csproj` that qualifies as a test project ([conventions.md](conventions.md) §5) |
| `tests.results` | list of globs | every `*.trx`, plus every `*.xml` under a `TestResults` directory with a JUnit root element |

Rules:

- Paths and globs are relative to the repository root and use `/`. `**` matches any number of
  directories. Absolute paths and `..` are errors.
- When `tests.projects` is set, listed projects are used as given (the test-project detection is
  skipped).
- When `tests.results` is set, every matched file must be TRX or JUnit XML; anything else is an
  error.
- Unknown keys, wrong types and invalid globs are errors (exit 2).
- Directories `.git`, `bin`, `obj` and `node_modules` are never searched.
