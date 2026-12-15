# Research: Release Distribution

Phase 0 output for [plan.md](plan.md). Each entry records a decision, why it was taken and what
else was considered. The spec's clarifications (2026-12-14) are inputs here, not open questions.

## R1. One set of checks for CI and for releases

- **Decision**: `ci.yml` becomes callable (`on: workflow_call` in addition to `push` and
  `pull_request`). The release workflow's first job calls it on the tagged commit, on Ubuntu and
  Windows, and every later job `needs` it. Its `actions/checkout` and `actions/setup-go` are
  pinned by full commit hash, as in `release.yml` (RO-022), since the release runs them too.
- **Rationale**: RO-002 says the release runs "the same checks as CI". Calling the same workflow
  makes that true by construction; a copy of the steps would drift.
- **Alternatives**: copying the CI steps into the release workflow (drifts); relying on the CI run
  of the pushed commit (a tag can point at a commit whose CI never ran, for example on a branch).

## R2. Tag grammar and the `main` rule

- **Decision**: the release workflow triggers on tags `v*`, then a first step validates the tag
  against Semantic Versioning 2.0.0 without build metadata:
  `^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`.
  A tag that does not match ends the run successfully with a notice and publishes nothing
  (RO-001). A tag without `-` is stable; for a stable tag the workflow fetches `main` and runs
  `git merge-base --is-ancestor <tag commit> origin/main`; if the commit is not on `main`, the run
  fails before building (RO-003). Pre-release tags skip that check.
- **Rationale**: GitHub's tag filters are globs and cannot express SemVer; a shell regex can.
  Ending successfully on a non-version tag matches "other tags MUST NOT publish anything" without
  marking ordinary tags as failures. Build metadata (`+…`) is excluded because Go module versions
  and release asset names handle it badly.
- **Alternatives**: a narrower glob such as `v[0-9]+.[0-9]+.[0-9]+*` (globs cannot reject `v1.2.3.4`
  or leading zeros); failing on non-version tags (noisy).

## R3. Builds, archives and checksums

- **Decision**: one Ubuntu job cross-compiles all six executables with the existing
  `scripts/build.sh <version>` (CGO disabled, `-trimpath`, `-s -w`, `-X main.version=<version>`,
  where `<version>` is the tag without `v`). A new `scripts/package.sh <version> [dir]` (default
  `dir`: the repository's `dist/`; `LICENSE` and `README.md` are always read from the repository
  root) then:
  - creates one archive per platform in that folder, named `aprumo-<version>-<os>-<arch>.zip`
    (Windows) or `.tar.gz` (Linux, macOS), each holding the executable under its plain name,
    `LICENSE` and `README.md`;
  - copies `LICENSE` into the folder as a release asset (RO-006);
  - writes `SHA256SUMS` in the folder with `sha256sum` output (`<hex>  <file name>`, sorted by
    name) for every other file there (RO-005).
- **Rationale**: Go cross-compiles every target from one machine, so one job is enough and the
  executables are identical to what `build.sh` already produces. The `sha256sum` format is checked
  directly by `sha256sum -c` (Linux) and `shasum -a 256 -c` (macOS); on Windows the documented
  PowerShell compares `Get-FileHash` with the matching line (contracts/install.md). `package.sh` is
  POSIX shell like `build.sh` and runs on Linux and macOS.
- **Alternatives**: building each platform on its own runner (slower, no gain for a pure-Go
  binary); GoReleaser (a large third-party tool with its own configuration; Aprumo's needs are a
  few lines of shell); one checksum file per asset (more downloads for users).

## R4. Publishing whole or not at all, and never replacing

- **Decision**: a final job with `permissions: contents: write` uses the GitHub CLI (`gh`,
  preinstalled on GitHub runners):
  1. `gh release view <tag>`: if a release exists (draft or published), fail (RO-007, RO-008);
  2. `gh release create <tag> --draft --verify-tag --title <tag> --notes-file notes.md
     [--prerelease] [--latest=false]` with every file of `dist/`;
  3. `gh release edit <tag> --draft=false` only after all uploads succeeded.
  The build job does not hand files to the publishing job (that would need
  `actions/upload-artifact`, which RO-022 forbids). Instead it exposes the executables' lines of
  `SHA256SUMS` as a job output; the publishing job checks out the tag, rebuilds and repackages
  with the same scripts, and fails if its executables' lines differ from the build job's. The
  executables are byte-identical by RO-012, so the published files are the ones the build job
  checked, and the comparison is a third reproducibility check. The archives may differ in file
  times (R7), so the published `SHA256SUMS` is the one the publishing job wrote.
  Any failure before step 3 leaves at most a draft, which users cannot see (RO-007). Pre-releases
  get `--prerelease --latest=false` (RO-009).
  The `tag` job already runs `gh release view <tag>` with read access and fails before building
  when a published release exists; drafts are visible only with write access, so a draft is found
  by step 1, before anything is published; its error says to delete the draft
  (`gh release delete <tag>`) and run the release again; a published release is never deleted
  (RO-007, RO-008). Release runs share a `concurrency` group without `cancel-in-progress`, so
  two tags pushed together are released one after the other (RO-023). GitHub keeps one waiting
  run per group: a third tag pushed meanwhile cancels the waiting run, which publishes nothing and
  is run again by the maintainer; the versioning policy says to push tags one at a time.
  Step 2 passes `--latest` only when the tag is a stable version higher, by SemVer order, than every
  published stable release that is not yanked; otherwise `--latest=false`, so "latest" never moves
  backwards (RO-024). When a yanked release was latest, its fix is published first and becomes
  latest by the same rule.
  The publishing job declares `permissions: contents: write` and nothing else; the workflow's
  default is `contents: read`. In `release.yml` and `ci.yml`, `actions/checkout` and
  `actions/setup-go` are pinned by full commit hash with the version in a comment (RO-021,
  RO-022).
- **Rationale**: drafts are GitHub's way to stage a release; publishing is the single last step.
  The `gh` CLI avoids third-party actions with write access, and only this job holds the write
  token. A commit hash cannot be moved to other code, unlike a version tag. The jobs use only the
  run's own `GITHUB_TOKEN`; no personal token is stored as a secret (RO-021). Pinned hashes and Go
  dependencies are kept current by Dependabot (`.github/dependabot.yml`, weekly, for
  `github-actions` and `gomod`), whose pull requests go through review and CI like any other;
  Dependabot is a GitHub service, not an action run by the release, so RO-022 holds.
- **Alternatives**: `softprops/action-gh-release` and similar actions (third-party code with a
  write token); creating the release first and uploading after (users can see a partial release).

## R5. Release notes from `CHANGELOG.md`

- **Decision**: a small Go program `tools/releasenotes` (package `main`, tested with `go test`)
  reads `CHANGELOG.md` and prints the body of the section `## [<version>]`, where `<version>` is
  the tag without `v`. For a pre-release with no section of its own, it uses the section of the
  version it prepares (`0.1.0-rc.1` → `0.1.0`), as the spec's edge cases say. It exits non-zero
  with a message when no section matches or the section is empty (RO-010). The workflow appends a
  generated footer: the Go version used (`go version`, RO-012) and how to verify downloads.
- **Rationale**: Go keeps the logic testable on every OS with the project's own tools, and it stays
  out of `cmd/`, so `go install …/cmd/...` never installs it. The section grammar is Keep a
  Changelog's (`## [X.Y.Z] - YYYY-MM-DD`, with `[YANKED]` allowed after the date).
- **Alternatives**: `awk`/`sed` in the workflow (untested, fragile across platforms); a third-party
  changelog parser (dependency for twenty lines of code).

## R6. Reporting the version

- **Decision**: `cmd/aprumo` keeps `var version = "dev"` set by `-ldflags`, and adds a pure
  function `resolveVersion(set string, info *debug.BuildInfo, ok bool) string` called once at
  start-up; its result feeds both `aprumo version` and the report header (FR-002):
  1. if `set` is not empty and not `dev`, return it without a leading `v` (FR-003);
  2. else, if build info is available and `info.Main.Version` is a clean release version, return it
     without `v` (FR-004). Clean means: matches the SemVer grammar of R2, has no `+` metadata, and
     is not a Go pseudo-version;
  3. else, if `info.Main.Version` is a pseudo-version or has `+` metadata, reduce it to its release
     part and build the development version (FR-005):
     - drop the `+…` metadata (`v0.1.0+dirty` → `v0.1.0`; a pseudo-version with `+dirty` → the
       pseudo-version);
     - for a pseudo-version, drop the `-<14-digit timestamp>-<12 hex digits>` tail and the `0.`
       that Go inserts before it, then step the release back to what Go started from:
       `v0.1.1-0.20261214…-abcdef123456` → `0.1.0` (Go names commits after `v0.1.0` after the
       next patch), `v0.1.0-rc.1.0.20261214…-abcdef123456` → `0.1.0-rc.1`,
       `v0.0.0-20261214…-abcdef123456` → no release (go to step 4);
     - a stable release part `X.Y.Z` gives `X.Y.(Z+1)-dev`; a pre-release part gives `<part>.dev`
       (`v0.1.0+dirty` → `0.1.1-dev`; after `v0.1.0` → `0.1.1-dev`; after `v0.1.0-rc.1` →
       `0.1.0-rc.1.dev`);
  4. else (no build info, `(devel)`, an empty version, or a pseudo-version with no tag before
     it) return `0.0.0-dev` (FR-005).
  In every case the result sorts after the release the build started from and before the next
  one: `0.1.0` < `0.1.1-dev` < `0.1.1`, and `0.1.0-rc.1` < `0.1.0-rc.1.dev` < `0.1.0-rc.2`.
- **Rationale**: `go install module@vX.Y.Z` records `vX.Y.Z` as the main module version. Since
  Go 1.24, `go build` in a checkout also stamps a version from Git: the tag when the checkout is
  exactly at a clean tag, `+dirty` when there are local changes, and a pseudo-version for commits
  after a tag (Go names those after the *next* patch, `v0.1.1-0.…` after `v0.1.0`). Reporting the
  next patch plus `-dev` for both commits after a tag and uncommitted changes keeps one rule, a
  SemVer-valid version, and the right order (a bare `0.1.0-dev` would sort *before* `0.1.0`
  although the code is newer); it can never be mistaken for a release. A
  pure function is testable without building binaries.
- **Alternatives**: a bare `dev` for every local build (loses where the build came from, and is not
  a SemVer version); showing Go's full pseudo-version (long and hard to read, and it would make
  the report header differ for every commit); `-buildvcs=false` for local builds (users run
  plain `go build`).

## R7. Reproducible executables

- **Decision**: pin the toolchain with a `toolchain go1.27.N` line in `go.mod` (the version CI
  already uses), which `actions/setup-go` reads through `go-version-file` (if a setup-go version
  ignores the `toolchain` line, the workflows pass the same version explicitly); keep
  `CGO_ENABLED=0`, `-trimpath`, `-ldflags "-s -w -X main.version=…"` and the default VCS stamping.
  The release job builds, copies the executables aside (outside the checkout: Go records in
  each executable whether the checkout has changes, so a scratch folder inside it would change
  the second build), builds again and fails if any executable differs; the toolchain
  version goes in the notes footer (RO-012). The validation guide checks that the release run used
  the pinned version (its `go version` line matches `go.mod`). The build runs with `-mod=readonly`,
  so it uses only the versions in `go.mod`/`go.sum`, checked by the Go tool against its checksum
  database, and fails instead of updating a dependency (RO-012). The archives are not required to be
  byte-identical (they hold file times), only their executables are.
- **Rationale**: Go builds are reproducible given the same toolchain, flags and source; `-trimpath`
  removes local paths, and VCS stamping depends only on the commit. The double build catches a
  regression (for example a timestamp slipping into `-ldflags`) at release time; a cross-machine
  rebuild in the validation guide covers SC-006.
- **Alternatives**: no pin (setup-go would pick the newest 1.27.x, so a rebuild months later could
  differ); a separate verification workflow (more moving parts for the same check).

## R8. Installing in CI without third-party actions

- **Decision**: the README gives two copyable steps (contracts/install.md): a `bash` step for
  Ubuntu using `curl` and `sha256sum -c --ignore-missing`, and a `pwsh` step for Windows using
  `Invoke-WebRequest` and `Get-FileHash`. Both download the pinned plain executable and
  `SHA256SUMS` from `https://github.com/rafaelltlins/aprumo/releases/download/v<version>/`,
  verify, and append the folder to `$GITHUB_PATH`. The version lives in one `env` variable.
- **Rationale**: RO-016 forbids tools beyond what the runner provides; both runners have these.
  A pinned URL needs no GitHub API call or token.
- **Alternatives**: a dedicated install action (later feature, recorded in the roadmap); `go
  install` in CI (needs a Go toolchain, which .NET projects such as Refinei do not have).

## R9. Pre-push hooks

- **Decision**: the README gives two POSIX `sh` scripts for `.git/hooks/pre-push`, which Git runs
  with its own `sh` on Windows (Git for Windows), Linux and macOS: the quick one runs
  `aprumo audit`; the full one first runs the project's tests to write results (for .NET,
  `dotnet test --logger trx --results-directory TestResults`; for Go,
  `mkdir -p TestResults && go test -json ./... > TestResults/go-test.json`) and then the audit.
  Each exits with the audit's exit code, so a non-zero code stops the push. The README says the
  quick hook is recommended for daily work and CI is the enforcing gate (RO-017).
- **Rationale**: `sh` is the one shell Git guarantees for hooks on every platform. Separate scripts
  are easier to copy than one script with options.
- **Alternatives**: a hook manager such as Husky or pre-commit (an extra tool for one script);
  `core.hooksPath` with a committed hooks folder (a good practice the README mentions, but each
  project decides).

## R10. Versioning policy and changelog documents

- **Decision**: new `docs/versioning.md` and `docs/versioning.pt-BR.md` hold the policy: SemVer
  2.0.0, the public contract (RO-013), the breaking-change definition and the opt-in rule for new
  rules (RO-014, RO-019), how numbers move before and after `1.0.0`, pre-releases, and the yank
  procedure (RO-020), with a table of classified examples (SC-007). New `CHANGELOG.md` (English
  only) starts with `## [Unreleased]` and gets its `## [0.1.0] - <date>` section when the first
  release is cut. The README links both.
- **Rationale**: the constitution requires pt-BR copies for files in `docs/`; the changelog stays
  English only as clarified (RO-010).
- **Alternatives**: the policy inside the README (too long for it); a `RELEASING.md` (the
  maintainer steps go in the policy's last section instead, one fewer file).

## R11. macOS and unsigned executables

- **Decision**: the README notes that downloads made with `curl` are not quarantined by macOS;
  a file downloaded with a browser may be blocked as unsigned, and
  `xattr -d com.apple.quarantine ./aprumo` allows it.
- **Rationale**: code signing and notarization are out of scope; the note removes the most common
  obstacle.
- **Alternatives**: signing (out of scope).

## R12. How the feature is verified

- **Decision**: FR-001 to FR-005 get tests in `cmd/aprumo` with `// Spec: 003/FR-NNN` links
  (`resolveVersion` cases and the `version` command output), so the self-audit keeps passing.
  `tools/releasenotes` and `scripts/package.sh` get tests of their own (a Go test for the notes,
  and `scripts/package_test.go`, a test-only Go package that runs the shell script on dummy
  builds and is skipped where `sh` is not available). Repository obligations
  RO-001 to RO-025 are verified by the validation guide: a pre-release tag pushed from this
  branch (`v0.1.0-rc.1`), negative runs (non-version tag, stable tag off `main`, missing notes,
  existing release) and install checks on Windows and Linux (quickstart.md).
- **Rationale**: same split as spec 002: `FR` requirements have linked tests; repository
  obligations are checked by running the process they describe.
- **Alternatives**: testing the workflow with a local runner such as `act` (does not reproduce
  GitHub's release API; a real pre-release is the honest test).
