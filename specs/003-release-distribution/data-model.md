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
- `Version` order follows SemVer; "latest" on GitHub is the highest stable release that is not
  yanked (RO-024).

## Resolved program version

What `aprumo version` prints and the report header shows (FR-001 to FR-005). Computed once at
start-up by `resolveVersion` (research R6):

| Input | Result |
|---|---|
| `-X main.version=<v>` set (not `dev`) | `<v>` without a leading `v` |
| else Go recorded a clean release version (`go install …@v0.1.0`, clean checkout at `v0.1.0`) | that version without `v` (`0.1.0`) |
| else Go recorded a pseudo-version or a `+dirty` version after a stable release `X.Y.Z` | `X.Y.(Z+1)-dev` (`0.1.1-dev` after `v0.1.0`, with or without uncommitted changes) |
| else Go recorded such a version after a pre-release | the pre-release + `.dev` (`0.1.0-rc.1.dev`) |
| else (no Git information, `(devel)`, empty, or no tag yet) | `0.0.0-dev` |

"Clean release version" = matches the `Version` grammar, has no `+` part, is not `(devel)` and is
not a Go pseudo-version. "Not set" means empty or the placeholder `dev`. Every result is a valid
SemVer version; a development version sorts after the release it started from and before the next
one, and a released binary never has a `-dev` or `.dev` suffix.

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

- `draft` is invisible to users; a run that fails leaves at most a draft (RO-007), which the
  maintainer deletes before running the release again.
- `published` assets are never replaced or deleted (RO-008); a run for an existing tag fails.
- `yanked` (stable or pre-release) happens only after the fix is published, and changes only the
  title (` [YANKED]` appended) and notes (notice + pointer to the fix)
  and the changelog entry (`[YANKED]`); assets stay downloadable (RO-020).
- Release runs are serialized (RO-023); a waiting run cancelled by a third tag publishes nothing.
- "Latest" is always the highest stable version that is not yanked (RO-024).
- A run that finds a draft for its tag fails before publishing anything and says to delete the
  draft.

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
Every user-visible pull request adds a line under `Unreleased`; cutting a release turns
`Unreleased` into the version's section. A fix that may add findings says so in its `Fixed` line
(RO-013).
