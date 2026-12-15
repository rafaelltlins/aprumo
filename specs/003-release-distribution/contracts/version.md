# Contract: `aprumo version`

Extends [spec 001's CLI contract](../../001-minimal-audit-cli/contracts/cli.md), which already
says `aprumo version` prints `aprumo <version>` and exits 0. This feature fixes what `<version>` is.

## Output

```text
aprumo <version>
```

- Exactly one line on stdout, ending with `\n`; nothing on stderr; exit code 0 (FR-001).
- `<version>` has no leading `v` and is always a SemVer version: a release (`0.1.0`,
  `0.1.0-rc.1`) or a development version ending in `-dev` / `.dev` (`0.1.1-dev`).
- The audit report header (text: `Aprumo <version> — Spec Kit …`; JSON: `"version"`) shows the
  same `<version>` (FR-002).

## Which version

| How the binary was built | `<version>` | Requirement |
|---|---|---|
| By the release process from tag `v0.1.0` | `0.1.0` | FR-003 |
| `go install github.com/rafaelltlins/aprumo/cmd/aprumo@v0.1.0` | `0.1.0` | FR-004 |
| `go build` in a checkout exactly at a clean tag `v0.1.0` | `0.1.0` | FR-004 |
| `go build` in a checkout with commits after `v0.1.0` | `0.1.1-dev` | FR-005 |
| `go build` in a checkout at `v0.1.0` with uncommitted changes | `0.1.1-dev` | FR-005 |
| `go build` in a checkout with commits after `v0.1.0` and uncommitted changes | `0.1.1-dev` | FR-005 |
| `go build` in a checkout with commits after `v0.1.0-rc.1` | `0.1.0-rc.1.dev` | FR-005 |
| `go build` in a repository with no tag yet | `0.0.0-dev` | FR-005 |
| Source without Git information (for example a downloaded source archive) | `0.0.0-dev` | FR-005 |
| Go recorded `(devel)` or an empty version | `0.0.0-dev` | FR-005 |
| `scripts/build.sh` / `build.ps1` with no version argument (they pass `dev`, which counts as not set) | as the `go build` rows above | FR-004, FR-005 |

A released binary never reports a version ending in `-dev` or `.dev` (FR-003).

The resolution order is in [research R6](../research.md#r6-reporting-the-version).
