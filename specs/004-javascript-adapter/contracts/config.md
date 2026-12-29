# Contract: Configuration File (`aprumo.yml`), JavaScript addition

Adds one key to [version 2](../../002-go-adapter-self-audit/contracts/config.md), which stays in
force. Existing files keep working unchanged.

```yaml
tests:
  javascript:
    files:                        # globs of test files; replaces the default names
      - "interface/tests/**/*.mjs"
      - "packages/*/src/**/*.test.ts"
```

| Key | Type | Default |
|---|---|---|
| `tests.javascript.files` | list of globs | files named `*.test.<ext>` or `*.spec.<ext>`, and every file with a supported extension under a `__tests__` folder ([conventions.md](conventions.md) §J4) |

- Absent → default names. A list → exactly the matching files with a supported extension. An empty
  list → JavaScript and TypeScript are not audited. It never changes another language.
- `exclude` wins over it. Folders that are never searched (§J4) stay unsearched.
- The key covers TypeScript too. There is no `tests.typescript`.
- `tests.javascript.projects` is an unknown key (exit 2): these languages select files, not
  projects.
- Matching files with other extensions are ignored, and a glob that matches nothing is not an error.
- For reports that do not name files, repeated titles are also looked for in files this key does not
  select ([conventions.md](conventions.md) §J5). Exclude compiled copies to avoid false repeats.
- Invalid globs are errors, as for every other list.
