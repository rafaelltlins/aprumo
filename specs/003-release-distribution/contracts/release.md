# Contract: Releases

What a published Aprumo release contains and how it is made. Users and scripts may rely on every
name and format here; changing one is a breaking change under the versioning policy
([research R10](../research.md#r10-versioning-policy-and-changelog-documents)).

## Tags

- A release is made by pushing a tag `v<version>`, where `<version>` is SemVer 2.0.0 without build
  metadata (grammar in [research R2](../research.md#r2-tag-grammar-and-the-main-rule)).
- Other tags publish nothing; the run ends successfully with a notice.
- A **stable** tag (no `-`) is published only if its commit is on `main`; a **pre-release** tag
  (`-rc.1`, `-beta.2`, …) may be on any branch.
- Before building, the tagged commit passes the same checks as CI, on Ubuntu and Windows:
  `gofmt`, `go vet`, `go test ./...` and Aprumo's self-audit.

## Assets

Download base: `https://github.com/rafaelltlins/aprumo/releases/download/v<version>/`

| Platform | Executable | Archive |
|---|---|---|
| Windows amd64 | `aprumo-windows-amd64.exe` | `aprumo-<version>-windows-amd64.zip` |
| Windows arm64 | `aprumo-windows-arm64.exe` | `aprumo-<version>-windows-arm64.zip` |
| Linux amd64 | `aprumo-linux-amd64` | `aprumo-<version>-linux-amd64.tar.gz` |
| Linux arm64 | `aprumo-linux-arm64` | `aprumo-<version>-linux-arm64.tar.gz` |
| macOS amd64 | `aprumo-darwin-amd64` | `aprumo-<version>-darwin-amd64.tar.gz` |
| macOS arm64 | `aprumo-darwin-arm64` | `aprumo-<version>-darwin-arm64.tar.gz` |

Also in every release: `LICENSE` and `SHA256SUMS`.

- Each archive holds, at its top level, the executable under its plain name above, `LICENSE` and
  `README.md`. That executable is byte-identical to the plain one.
- `SHA256SUMS` has one line per other asset, sorted by file name, in `sha256sum` format:
  `<64 lowercase hex digits><two spaces><file name>`, LF line endings.
- Every executable reports `aprumo <version>` ([contracts/version.md](version.md)).
- Rebuilding a tag with the Go version named in its notes gives byte-identical executables.

## Release page

- Title: the tag (`v0.1.0`); a yanked release's title gets ` [YANKED]` appended.
- Pre-release tags are marked as pre-releases and never become "latest". "Latest" is always the
  highest stable version, by SemVer order, that is not yanked; a stable release lower than the
  current latest does not change it (RO-024).
- Notes: the `CHANGELOG.md` section `## [<version>]` (for a pre-release without its own section,
  the section of the version it prepares), followed by a footer:

  ```text
  ---
  Built with go1.27.N. Verify downloads against SHA256SUMS; see the README's Install section.
  ```

- A release with breaking changes has a `### Breaking` group in its notes, each item with its
  migration. A fix that may add findings says "may add findings", and one that may stop with exit 2
  on input the contract already called invalid says "may stop with exit 2", in the `### Fixed`
  group.

## Guarantees

- **Whole or nothing**: a failed run leaves no published release; at most an invisible draft. A
  later run that finds the draft fails before publishing anything and says to delete it
  (`gh release delete <tag>`).
- **One at a time**: release runs are serialized (RO-023). Push release tags one at a time: with
  three or more at once, GitHub cancels a waiting run, which publishes nothing and must be run
  again.
- **Least privilege**: only the publishing job can write to the repository, with
  `contents: write` and no other permission; the process uses no third-party action other than
  `actions/checkout` and `actions/setup-go`, pinned by full commit hash in both the release and the
  CI workflow (RO-021, RO-022).
- **Immutable**: a published release's files are never replaced or deleted. A run for a tag that
  already has a release (draft or published) fails. Release tags are never moved or reused.
- **Yank**: the fix is published first; then the defective release (stable or pre-release) stays
  downloadable, and its title, notes and changelog entry are marked `[YANKED]` with a pointer to
  the fixed version.
