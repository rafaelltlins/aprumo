# Data Model: Release Distribution

Phase 1 output for [plan.md](plan.md). Aprumo's audit model (spec 001, spec 002) does not change.
This feature adds the release-side entities below and one value in the program: the resolved
version.

## Version

The text a release is named after and that the program reports.

| Field | Description |
|---|---|
| `Tag` | Git tag, `v` + `Version` (for example `v0.1.0`, `v0.1.0-rc.1`) |
| `Version` | SemVer 2.0.0 without build metadata: `MAJOR.MINOR.PATCH[-PRERELEASE]` (grammar in [research R2](research.md#r2-tag-grammar-and-the-main-rule)) |
| `Stable` | true when there is no pre-release part |
| `Base` | `MAJOR.MINOR.PATCH` (the version a pre-release prepares) |

Rules:

- A tag that does not match the grammar is not a version: nothing is published (RO-001).
- `Stable` versions are released only from commits on `main` (RO-003).
- `Version` order follows SemVer; "latest" on GitHub is the highest stable release (RO-009).

## Resolved program version

What `aprumo version` prints and the report header shows (FR-001 to FR-005). Computed once at
start-up by `resolveVersion` (research R6):

| Input | Result |
|---|---|
| `-X main.version=<v>` set (not `dev`) | `<v>` without a leading `v` |
| else build info main module version is a clean release version | that version without `v` |
| else | `dev` |

"Clean release version" = matches the `Version` grammar, has no `+` part, is not `(devel)` and is
not a Go pseudo-version.

## Release

One published version on GitHub Releases.

| Field | Description |
|---|---|
| `Tag` / `Title` | the version tag; the title equals the tag, plus a yank notice when yanked |
| `Assets` | see Asset; exactly 6 executables + 6 archives + `LICENSE` + `SHA256SUMS` = 14 files |
| `Notes` | the changelog entry of `Version` (or of `Base` for a pre-release without its own entry), plus a generated footer with the Go toolchain version and verification hints |
| `Prerelease` | true when the version is not `Stable` |
| `State` | `draft` → `published` → optionally `yanked` |

State transitions:

```text
(no release) --all uploads succeed--> draft --publish--> published --defect found--> yanked
            \--any failure--> nothing or draft (never published)
```

- `draft` is invisible to users; a run that fails leaves at most a draft (RO-007).
- `published` assets are never replaced or deleted (RO-008); a run for an existing tag fails.
- `yanked` changes only the title and notes (notice + pointer to the fix) and the changelog entry
  (`[YANKED]`); assets stay downloadable (RO-020).

## Asset

| Kind | Name | Content |
|---|---|---|
| Executable | `aprumo-<os>-<arch>` (`.exe` on Windows) | the program for that platform |
| Archive | `aprumo-<version>-<os>-<arch>.zip` (Windows) or `.tar.gz` (Linux, macOS) | the executable under its plain name, `LICENSE`, `README.md` |
| License | `LICENSE` | the MIT license text |
| Checksums | `SHA256SUMS` | one line per other asset: `<sha256 hex>  <name>`, sorted by name |

`<os>` ∈ {`windows`, `linux`, `darwin`}; `<arch>` ∈ {`amd64`, `arm64`}. The executable inside an
archive is byte-identical to the plain one (RO-004a). Executables are byte-identical when rebuilt
from the same tag with the same toolchain (RO-012).

## Changelog entry

A section of `CHANGELOG.md` in Keep a Changelog format.

| Field | Description |
|---|---|
| Heading | `## [<version>] - <YYYY-MM-DD>`, optionally followed by ` [YANKED]`; or `## [Unreleased]` |
| Groups | `### Added`, `### Changed`, `### Deprecated`, `### Removed`, `### Fixed`, `### Security`, and `### Breaking` (Aprumo's addition for RO-011) |
| Body | the text between this heading and the next `## ` heading |

Rules: a release needs a non-empty entry for its `Version` (or its `Base` when it is a
pre-release); `Unreleased` is never used as release notes; the entry is in English (RO-010).
