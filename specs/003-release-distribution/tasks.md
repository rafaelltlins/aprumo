---

description: "Task list for 003-release-distribution"
---

# Tasks: Release Distribution

**Input**: Design documents from `/specs/003-release-distribution/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included where the plan asks for them (research R12): linked tests for FR-001 to
FR-005, and Go tests for `tools/releasenotes` and `scripts/package.sh`. Write each test first and
see it fail before implementing. Repository obligations (RO-001 to RO-025) are verified by the
validation phase, which runs the real release process (quickstart.md).

**Organization**: Tasks are grouped by user story so each story can be implemented and tested on
its own. The real pre-release that validates every story runs once, in the last phase.

## Format: `[ID] [P?] [Story] [FR-NNN…] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: Which user story the task belongs to (US1–US4)
- **[FR-NNN]**: Requirements of **this** feature (003) that the task implements or tests. Only
  FR-001 to FR-005 carry markers; tasks for repository obligations, setup and docs carry none,
  since they are outside the "task done without a passing test" rule (spec 002's pattern).
- Every Go test that verifies a requirement of this feature carries `// Spec: 003/FR-NNN` lines in
  its doc comment, so the self-audit links it.

## Path Conventions

Single Go module at the repository root (plan.md → Project Structure): `cmd/aprumo/`,
`tools/releasenotes/`, `scripts/`, `.github/`, `docs/`, tests next to code as `*_test.go`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Toolchain pin, dependency updates and the changelog every later phase relies on

- [X] T001 Add a `toolchain go1.27.N` line to go.mod, with N the version CI uses today (`go version` in a CI log), and run `go mod tidy` to confirm nothing else changes (research R7)
- [X] T002 [P] Create .github/dependabot.yml with weekly updates for `github-actions` and `gomod` (research R4)
- [X] T003 [P] Create CHANGELOG.md in Keep a Changelog format with an `## [Unreleased]` section listing this feature's user-visible changes under Added (releases, install docs, versioning policy, `-dev` versions), and a header note listing the change groups, including `### Breaking`, whose entries each give migration steps (data-model.md → Changelog entry.Heading, Changelog entry.Groups; RO-010, RO-011)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: CI becomes the callable, pinned workflow the release reuses

**⚠️ CRITICAL**: The release workflow (US1) cannot be written until this phase is complete

- [X] T004 In .github/workflows/ci.yml add `workflow_call` to `on:` (keeping `push` and `pull_request`) and pin `actions/checkout` and `actions/setup-go` to full commit hashes with the version in a comment; restrict `push` to `branches: ['**']` so a tag push runs CI only through the release (research R1, R4; RO-002, RO-022)
- [X] T005 Push the branch and check that CI runs on Ubuntu and Windows with the pinned actions and the toolchain line: formatting, vet and tests pass; the self-audit still reports only the 5 `requirement-without-test` findings for 003/FR-001 to FR-005, which Phase 3 removes (quickstart.md §1)

**Checkpoint**: CI runs with pinned actions; `go test ./...` unchanged

---

## Phase 3: User Story 4 - Version shown by builds that do not come from a release (Priority: P3)

**Why first**: spec 003's FR-001 to FR-005 have no linked tests yet, so the self-audit in CI
reports 5 `requirement-without-test` findings and CI is red on this branch until this phase
lands. Doing it first turns CI green for every later phase.

**Goal**: `aprumo version` and the report header show the release version, or a `-dev` version
for other builds

**Independent Test**: quickstart.md §2 — unit tests pass and a local `go build` prints a `-dev`
version; `go install` at a tag is checked in Phase 7

### Tests for User Story 4 (write first, see them fail)

- [X] T006 [P] [US4] [FR-003] [FR-004] [FR-005] Write failing table tests for `resolveVersion` in cmd/aprumo/version_test.go covering every row of contracts/version.md: version set by flag (with and without `v`), `dev` and empty treated as not set, clean tag, `+dirty` at a tag, pseudo-version after a stable tag and after a pre-release (with and without `+dirty`), pseudo-version with no tag, `(devel)`, empty, no build info; and that a set version never gets a `-dev`/`.dev` suffix (data-model.md → Resolved program version)
- [X] T007 [P] [US4] [FR-001] [FR-002] Write failing tests in cmd/aprumo/version_test.go that `aprumo version` prints exactly one line `aprumo <version>` with nothing on stderr and exit 0, and that the text header and the JSON `version` field show the same version (contracts/version.md → Output)

### Implementation for User Story 4

- [X] T008 [US4] [FR-003] [FR-004] [FR-005] Implement `resolveVersion(set string, info *debug.BuildInfo, ok bool) string` and the clean-version and pseudo-version helpers in cmd/aprumo/version.go (research R6)
- [X] T009 [US4] [FR-001] [FR-002] In cmd/aprumo/run.go resolve the version once at start-up with `debug.ReadBuildInfo` and use it for `aprumo version` and the report; keep the existing tests' `version = "test"` override working
- [X] T010 [US4] Run quickstart.md §2: `go test ./cmd/aprumo/`, a local `go build` reporting a `-dev` version, and `scripts/build.sh 0.1.0-rc.1` reporting `0.1.0-rc.1`

**Checkpoint**: quickstart.md §2 passes; the self-audit links FR-001 to FR-005 and CI is green

---

## Phase 4: User Story 1 - Publish a version by pushing a tag (Priority: P1) 🎯 MVP

**Goal**: pushing a `vX.Y.Z[-pre]` tag runs the checks, builds the six executables, packages
archives and checksums, and publishes the release whole or not at all

**Independent Test**: quickstart.md §3 (local packaging dry run) and §4 (notes extraction) pass
locally; the real tag push is validated in Phase 7

### Tests for User Story 1 (write first, see them fail)

- [X] T011 [P] [US1] Write failing tests for tools/releasenotes in tools/releasenotes/main_test.go: section found by exact version, pre-release falling back to its base version (`0.1.0-rc.1` → `0.1.0`), heading with `[YANKED]` after the date, `Unreleased` never used, missing or empty section exits non-zero with a message (research R5; data-model.md → Changelog entry.Heading, Changelog entry.Body; RO-010)
- [X] T012 [P] [US1] Write a failing test in scripts/package_test.go that writes dummy executables into `t.TempDir()`, runs `scripts/package.sh 1.2.3 <tempdir>`, and checks the 6 archive names (no leading `v`), each archive's contents (executable under its plain name, LICENSE, README.md), the archived executable byte-identical to the plain one, `LICENSE` in the folder, and `SHA256SUMS` in `sha256sum` format listing every other file sorted by name; skipped where no `sh` is found (contracts/release.md; data-model.md → Asset.Name, Asset.Content; RO-004 to RO-006)

### Implementation for User Story 1

- [X] T013 [P] [US1] Implement tools/releasenotes/main.go: `releasenotes <version> [CHANGELOG.md]` prints the section body to stdout (research R5)
- [X] T014 [P] [US1] Implement scripts/package.sh `<version> [dir]` (default the repository's `dist/`; LICENSE and README.md read from the repository root): archives, LICENSE copy and `SHA256SUMS` in that folder, POSIX `sh`, failing on the first error (research R3)
- [X] T015 [US1] Create .github/workflows/release.yml, part 1: trigger on `v*` tags; workflow `permissions: contents: read`; `concurrency` group for releases without `cancel-in-progress` (RO-023); job `tag` validates the tag with the regex of research R2 (data-model.md → Version.Version, Version.Stable) and ends successfully with a notice for non-version tags (RO-001), outputs the version without `v` and whether it is a pre-release; for a stable tag runs `git merge-base --is-ancestor` against `origin/main` and fails off `main` (RO-003); fails before building when `gh release view` finds a published release (RO-008); drafts are not visible with read access and are caught by the publishing job (research R4)
- [X] T016 [US1] In .github/workflows/release.yml, part 2: job `checks` calls ci.yml through `uses: ./.github/workflows/ci.yml` on the tagged commit (RO-002); job `build` (needs `tag`, `checks`) pins checkout and setup-go by hash (RO-022), sets up Go from go.mod, with `GOFLAGS=-mod=readonly` set for the job, runs scripts/build.sh, copies `dist/aprumo-*` aside, runs it again and fails if `cmp` finds any executable different (quickstart.md §3; RO-012), runs scripts/package.sh, runs tools/releasenotes and appends the footer with `go version` (contracts/release.md → notes), and exposes the executables' lines of `SHA256SUMS` as a job output (no artifact upload: RO-022)
- [X] T017 [US1] In .github/workflows/release.yml, part 3: job `publish` (needs `build`) with `permissions: contents: write` only (RO-021), using only `GITHUB_TOKEN`; first runs `gh release view <tag>` again (with `GH_REPO` set, since nothing is checked out yet) and fails if a draft or release exists, with the "delete the draft" message for a draft (RO-007, RO-008); checks out the tag and sets up Go with the same hash-pinned actions (RO-022), rebuilds with scripts/build.sh, runs scripts/package.sh and tools/releasenotes (same footer), and fails if its executables' checksum lines differ from the build job's output (research R4); computes `--latest` by comparing the tag with published stable releases whose title has no `[YANKED]` (RO-024) and passes `--prerelease --latest=false` for pre-releases (RO-009); runs `gh release create --draft --verify-tag --title <tag> --notes-file` with every file of `dist/`, then `gh release edit --draft=false` (research R4; RO-007)
- [X] T018 [US1] Run quickstart.md §3 (local packaging dry run with scripts/build.sh and scripts/package.sh, `sha256sum -c`, rebuild comparison) and §4 (notes extraction for `0.1.0` and `0.1.0-rc.1`, failure for a missing version)

**Checkpoint**: release.yml complete and reviewed; local dry runs pass; nothing published yet

---

## Phase 5: User Story 2 - Install a pinned version on a machine and in CI (Priority: P2)

**Goal**: the README tells users how to install, verify, run in CI and use pre-push hooks

**Independent Test**: the README's install section matches contracts/install.md and its pt-BR
copy has identical commands; the commands themselves are run in Phase 7

- [X] T019 [US2] Add the Install section to README.md right after the opening description, from contracts/install.md: official download address and what checksums protect; Linux/macOS and Windows commands (temporary folder, chained steps, PATH, check with `aprumo version`, upgrade, removal, blocked network, macOS quarantine, tool versions, pin over "latest", optional `go install`) (RO-015, RO-018)
- [X] T020 [US2] Add the CI subsection to README.md from contracts/install.md: the unsupported-runner guard and the Linux and Windows steps, test results before the audit, one value to change the version, same version as machines, arm64 and macOS values, other CI systems (RO-016)
- [X] T021 [US2] Add the pre-push hooks subsection to README.md from contracts/install.md: quick and full hooks, deleting only result files, recommended `tests.results`, `chmod +x` and LF line endings with the check and fix commands, adding to an existing hook, repository root, `--no-verify`, trade-off and CI as the gate (RO-017)
- [X] T022 [P] [US2] Create SECURITY.md (how to report privately through GitHub's private vulnerability reporting, what to include, which versions get fixes) and link it from README.md (RO-025)
- [X] T023 [US2] Mirror T019–T022 in README.pt-BR.md: translated prose, every command and snippet identical to the English one, messages inside commands in English (RO-017a)

**Checkpoint**: README and README.pt-BR.md install sections complete; code blocks identical

---

## Phase 6: User Story 3 - Know what a new version may change (Priority: P2)

**Goal**: a versioning policy users can classify changes with, and the README pointing to it

**Independent Test**: quickstart.md §11 — the policy alone classifies its examples; the pt-BR
copy matches

- [X] T024 [US3] Write docs/versioning.md (research R10): SemVer 2.0.0 and how numbers move before and after `1.0.0`; the public contract (RO-013); breaking changes and fixes that are patches, with "may add findings" and "may stop with exit 2" (RO-013, RO-014); opt-in rules only in minor releases and how they are announced (RO-014, RO-019); `schemaVersion`; deprecation; tags never moved and pushed one at a time, tag protection recommended (RO-013, RO-023); the changelog workflow (RO-010); breaking changes listed under `### Breaking`, each with migration steps (RO-011); the yank procedure with the security exception and "latest" (RO-020, RO-024); a table of at least 10 classified examples covering every part of the contract, with at least 2 patch, 2 minor and 2 breaking (SC-007); maintainer steps to cut a release
- [X] T025 [US3] Write docs/versioning.pt-BR.md as the reading copy of docs/versioning.md
- [X] T026 [US3] In README.md and README.pt-BR.md link the versioning policy and CHANGELOG.md, and show the rule table with whether each rule is on or off by default (RO-019)

**Checkpoint**: quickstart.md §11 passes

---

## Phase 7: Validation with a real pre-release

**Purpose**: run the release process for real and check every repository obligation
(quickstart.md §5–§10 and the verification map). **Ask the maintainer before pushing any tag.**

- [X] T027 Run quickstart.md §1 on the whole branch: `gofmt -l .` prints nothing, `go vet ./...`, `go test ./...`, and the self-audit reports no findings
- [X] T028 Move the Unreleased entries into a `## [0.1.0] - <today>` section of CHANGELOG.md (leaving an empty `## [Unreleased]`), commit and push; ask the maintainer, then push `v0.1.0-rc.1` from this branch and run quickstart.md §5: checks on both systems, 14 assets, pre-release not latest, notes with the toolchain footer matching go.mod, only the publishing job with write permission, only pinned `actions/checkout` and `actions/setup-go` (the verification map's `grep`), duration under 15 min (SC-001, SC-004) — v0.1.0-rc.1 failed the reproducibility check before publishing anything (scratch copy inside the checkout made the second build `+dirty`; fixed in 26ea955); published as v0.1.0-rc.2: 14 assets, pre-release, no "latest", notes with the go1.27.4 footer, executables matched between build and publish jobs, jobs ~3 min
- [X] T029 Ask the maintainer, then run the negative runs of quickstart.md §6 (non-version tag, stable tag off `main`, pre-release without a changelog entry, re-run of an existing tag, a failed publish leaving a draft, two tags together) and delete the test tags and drafts afterwards — done 2026-12-15: test-tag (no run), v1.2 (notice, nothing published), v0.0.1 (not on main), v0.9.0-rc.1 (no notes), re-run of v0.1.0-rc.2 (release exists), two tags at once (second waited), leftover draft for v0.1.0-rc.4 (publish job stopped, nothing uploaded); test tags and the draft deleted. A first draft attempt failed and v0.1.0-rc.3 was published by mistake; it was yanked
- [X] T030 Run quickstart.md §7 on Windows and Linux (install, corrupt check, failed upgrade, no-sudo install, PATH) and the scratch CI workflow on `ubuntu-latest`, `windows-latest` and `macos-latest` (SC-002, SC-003) — done 2026-12-15 with v0.1.0-rc.2 in a scratch workflow built from the README blocks unchanged (branch deleted): Linux (ubuntu-latest, no sudo, ~/.local/bin), macOS arm64 and Windows (PowerShell 5.1 and 7) installs work, a one-byte-corrupt download fails with the README message and leaves the installed version, an upgrade to a missing version fails and leaves it, a new version replaces it, the Windows user PATH gets the folder; the README CI steps pass on ubuntu-latest and windows-latest in under 5 s each and fail on macos-latest with a message naming macOS ARM64; on this Windows machine the README commands installed and ran rc.2. Not run on a personal Linux machine
- [X] T031 Run quickstart.md §8 (quick and full hooks, old results deleted, CRLF check, existing hook) and §9 (`go install …@v0.1.0-rc.1` prints `aprumo 0.1.0-rc.1`) — run on Windows (Git for Windows): quick hook blocks drift, full hook deletes old results, existing hook plus the Aprumo line both run; a CRLF hook works under Git for Windows, so the README now says it fails on Linux and macOS; `go install …@v0.1.0-rc.2` prints `aprumo 0.1.0-rc.2`
- [X] T032 Run quickstart.md §10 (rebuild on another machine, byte-identical executables; SC-006) — rebuilt v0.1.0-rc.2 on Windows from a clean worktree: all 6 executables match the published SHA256SUMS

**Checkpoint**: every row of the quickstart verification map is checked

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Repository settings, documents kept in step, and the pull request

- [X] T033 Ask the maintainer to turn on GitHub's private vulnerability reporting (RO-025), and to check whether immutable releases still allow editing a release's title and notes; turn them on only if so (spec Assumptions) — done 2026-12-15: private vulnerability reporting and release immutability on (API confirms both); GitHub's docs say the title, notes, pre-release and latest flags of an immutable release stay editable (only assets and tag lock), so the yank procedure still works
- [X] T034 [P] Ask the maintainer to add a repository rule protecting `v*` tags from being moved or deleted (spec Assumptions; recommended by the policy) — done 2026-12-15: tag ruleset "Protect release tags (v*)", active, refs/tags/v*, rules deletion + update + non_fast_forward, no bypass, creation allowed
- [X] T035 [P] Fix the plan.md summary, which still says local builds report `dev` (now the `-dev` scheme of FR-005), the plan.md structure comment for release.yml (the publishing job rebuilds, compares checksums, then creates the draft), and the data-model.md Version rule about "latest" (RO-024: the highest stable version not yanked, not RO-009)
- [X] T036 [P] Mark the distribution item in docs/roadmap.md and docs/roadmap.pt-BR.md as done in spec 003, effective with the first stable release
- [X] T037 Run the full quickstart.md once more on the final branch state and open the pull request to `main`; before merging, set the `## [0.1.0]` date to the merge day in this PR; after the merge, the maintainer pushes `v0.1.0` from `main` (v0.1.0 published on 2026-12-15)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: no dependencies
- **Foundational (Phase 2)**: depends on Setup (T001 for the toolchain line); blocks US1
- **US4 (Phase 3)**: no dependency on other stories; first because it turns CI green (the
  self-audit needs FR-001 to FR-005 linked)
- **US1 (Phase 4)**: depends on Foundational
- **US2 (Phase 5)** and **US3 (Phase 6)**: depend on Setup only (documents); can run in parallel
  with US1
- **Validation (Phase 7)**: depends on US1–US4, so one pre-release checks the workflow, the
  documented install and the version reporting together
- **Polish (Phase 8)**: T033–T036 any time; T037 last

### User Story Dependencies

- **US1**: needs ci.yml callable (T004) and CHANGELOG.md (T003)
- **US2**: needs a published pre-release only to be validated (Phase 7), not to be written
- **US3**: independent; T026 edits the same README files as US2, so run it after T023
- **US4**: independent

### Within Each User Story

- Tests before implementation (T011–T012 before T013–T014; T006–T007 before T008–T009)
- release.yml parts in order (T015 → T016 → T017)
- English README before its pt-BR copy (T019–T022 before T023)

### Parallel Opportunities

- Setup: T002, T003
- US1: T011, T012 together; then T013, T014 together
- US4: T006, T007 together
- US2 and US3 documents can be written while US1's workflow is reviewed
- Polish: T034, T035, T036

---

## Parallel Example: User Story 1

```text
# Failing tests together:
Task: "T011 Write failing tests for tools/releasenotes in tools/releasenotes/main_test.go"
Task: "T012 Write a failing test in scripts/package_test.go"

# Implementations together:
Task: "T013 Implement tools/releasenotes/main.go"
Task: "T014 Implement scripts/package.sh"
```

---

## Implementation Strategy

### MVP First (User Story 1, after the CI fix)

1. Phase 1: Setup
2. Phase 2: Foundational
3. Phase 3: User Story 4 (small; turns CI green)
4. Phase 4: User Story 1
5. **Stop and validate**: quickstart.md §3 and §4 locally
6. With the maintainer's approval, a first pre-release can already be published

### Incremental Delivery

1. Setup + Foundational → pinned CI, toolchain, changelog
2. US4 → `aprumo version` with `-dev` versions; CI green again
3. US1 → release workflow (MVP)
4. US2 → install docs (README + pt-BR, SECURITY.md)
5. US3 → versioning policy (+ pt-BR)
6. Validation → one real pre-release checks everything
7. Polish → repository settings, roadmap, PR, then `v0.1.0` from `main`

---

## Notes

- [P] tasks = different files, no dependencies on incomplete tasks
- `[FR-NNN]` markers refer to spec 003; the self-audit checks them on every CI run
- One commit per phase on branch `003-release-distribution`, pushed after each phase
- Pushing any tag (T028, T029) and changing repository settings (T033, T034) needs the
  maintainer's approval first
- Go is new to the author: implementation should explain new Go idioms briefly where they first
  appear (`runtime/debug.ReadBuildInfo`, table-driven tests, `os/exec` in tests, `archive/zip` and
  `archive/tar` to read archives in tests)
