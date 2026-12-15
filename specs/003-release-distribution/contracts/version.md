# Contract: `aprumo version`

Extends [spec 001's CLI contract](../../001-minimal-audit-cli/contracts/cli.md), which already
says `aprumo version` prints `aprumo <version>` and exits 0. This feature fixes what `<version>` is.

## Output

```text
aprumo <version>
```

- Exactly one line on stdout, ending with `\n`; nothing on stderr; exit code 0 (FR-001).
- `<version>` has no leading `v`: `0.1.0`, `0.1.0-rc.1`, or `dev`.
- The audit report header (text: `Aprumo <version> — Spec Kit …`; JSON: `"version"`) shows the
  same `<version>` (FR-002).

## Which version

| How the binary was built | `<version>` | Requirement |
|---|---|---|
| By the release process from tag `v0.1.0` | `0.1.0` | FR-003 |
| `go install github.com/rafaelltlins/aprumo/cmd/aprumo@v0.1.0` | `0.1.0` | FR-004 |
| `go build` in a checkout exactly at a clean tag `v0.1.0` | `0.1.0` | FR-004 |
| `go build` in any other checkout (untagged, ahead of a tag, uncommitted changes) | `dev` | FR-005 |
| `scripts/build.sh` / `build.ps1` with no version argument | `dev` | FR-005 |

The resolution order is in [research R6](../research.md#r6-reporting-the-version).
