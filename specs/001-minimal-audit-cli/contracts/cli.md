# Contract: Command-Line Interface

## Synopsis

```text
aprumo audit [--config <file>] [--json <file>] [<repository>]
aprumo version
aprumo help
```

- `<repository>`: root of the audited repository. Default: current directory.
- `--config <file>`: configuration file. Default: `<repository>/aprumo.yml` if it exists; no file
  is fine. See [config.md](config.md).
- `--json <file>`: also write the report as JSON to `<file>` (schema:
  [report.schema.json](report.schema.json)). The path is resolved against the current directory.
  This is the only file Aprumo writes.
- The command never prompts and never reads standard input.

## Exit codes

| Code | Meaning | stdout | stderr |
|---|---|---|---|
| 0 | Audit completed, no findings | Text report | Empty |
| 1 | Audit completed, at least one finding | Text report | Empty |
| 2 | Audit could not complete | Nothing | `aprumo: error: <message>` lines |

Exit 2 cases (non-exhaustive): unknown command or flag; invalid or unknown keys in the config
file; missing specs directory; duplicate feature keys; duplicate requirement IDs in a spec;
unreadable task line; `Spec` attribute on a class or with a non-literal value; result file that
cannot be parsed; `--json` path that cannot be written; `--json` path that resolves to a file
Aprumo reads as input (spec, task list, test source, result file or config). On exit 2 no JSON file is written.

`aprumo version` prints `aprumo <version>` and exits 0. `aprumo help` (or no arguments) prints
usage and exits 0; an unknown command prints usage to stderr and exits 2.

## Text report format

Deterministic, UTF-8, `\n` line endings, no colors, no timestamps:

```text
Aprumo <version> — Spec Kit 1.5.0 (detected: <version or "unknown">)

requirement-without-test (1)
  specs/001-minimal-audit-cli/spec.md:97  001/FR-003  Requirement 001/FR-003 has no linked test.

orphan-test (1)
  tests/App.Tests/NameTests.cs:14  App.Tests.NameTests.Rejects_empty  Test links to 001/FR-099, which does not exist.

task-done-without-passing-test (0)

Result: 2 findings (requirement-without-test: 1, orphan-test: 1, task-done-without-passing-test: 0)
```

- Rules always appear, in this order, with their count.
- When the detected Spec Kit version differs from the supported one, a line
  `Notice: Spec Kit <detected> is not verified; supported version is 1.5.0.` follows the header.
  It does not change the exit code.
- With no findings the last line is `Result: no findings`.
- The message is for people. For another wording, read the JSON report's structured fields
  (`subject`, `related`, `description`); the message text is not a stable interface.
