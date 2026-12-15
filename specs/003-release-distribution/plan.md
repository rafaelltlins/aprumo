# Implementation Plan: Release Distribution

**Branch**: `003-release-distribution` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/003-release-distribution/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

Aprumo becomes installable without building it. Pushing a `vX.Y.Z[-pre]` tag starts a new
release workflow that reuses CI as a callable workflow (same checks on Ubuntu and Windows),
refuses stable tags whose commit is not on `main`, cross-compiles the six executables with the
existing build script, packages per-platform archives with `LICENSE` and `README.md`, writes a
`SHA256SUMS` file, and publishes through the GitHub CLI as a draft that only becomes public after
every upload succeeded. Release notes come from `CHANGELOG.md` (Keep a Changelog) through a small
tested Go tool. In the program, a pure `resolveVersion` makes `aprumo version` and the report
header show the tag's version for release builds and `go install`, and a development version
(`0.1.1-dev`, `0.1.0-rc.1.dev` or `0.0.0-dev`) for other builds (FR-005).
The README gains install instructions (machine, CI step, quick and full pre-push hooks), and
`docs/versioning.md` defines the public contract, breaking changes, opt-in rules and yanking.

## Technical Context

**Language/Version**: Go 1.27, pinned with a `toolchain go1.27.N` line in `go.mod` (R7); POSIX
`sh` for build and package scripts; GitHub Actions YAML

**Primary Dependencies**: Go standard library only (`runtime/debug` is a new use); on the release
runner, tools GitHub provides (`gh`, `zip`, `tar`, `sha256sum`); actions limited to
`actions/checkout` and `actions/setup-go`, already used by CI (R3, R4)

**Storage**: N/A. Release assets live on GitHub Releases; `dist/` is a local build output
(ignored by Git)

**Testing**: Go `testing` for `resolveVersion`, the `version` command (FR-001 to FR-005, linked with
`// Spec: 003/FR-NNN`) and `tools/releasenotes`; a Go test that runs `scripts/package.sh` where
`sh` is available; the release process itself verified by a real pre-release and negative runs
(quickstart.md, R12)

**Target Platform**: release assets for Windows, Linux, macOS on amd64 and arm64; install
instructions for those systems and for GitHub's Ubuntu and Windows runners

**Project Type**: CLI tool (unchanged) plus release automation and documentation

**Performance Goals**: release jobs finish under 15 min, queue time not counted (SC-001);
install from README under 5 min by hand (SC-002) and under 30 s as a CI step (SC-003)

**Constraints**: no partial or replaced release (RO-007, RO-008); executables byte-identical when
rebuilt (RO-012); write permission (`contents: write` only) in the publishing job and no action
beyond `actions/checkout` and `actions/setup-go`, pinned by commit hash in the release and CI
workflows (RO-021, RO-022); release runs serialized and "latest" the highest non-yanked stable
version (RO-023, RO-024); the CI install step uses only runner tools (RO-016); local builds report
`<release>-dev` versions (FR-005); audit behavior, configuration and report formats unchanged

**Scale/Scope**: one release workflow, CI made callable, two scripts (`package.sh` new,
`build.sh` reused), one Go tool, one function in `cmd/aprumo`, `CHANGELOG.md`, `docs/versioning`
(+ pt-BR), README install section (+ pt-BR)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle / constraint | How this plan complies | Status |
|---|---|---|
| I. Deterministic Verdicts | Audit logic untouched. The version string is fixed per binary (build flag or module version), never read from the network or clock, so reports stay byte-identical for one binary (R6) | Pass |
| II. Read-Only Auditing | The program still only reads; installing and releasing are separate processes outside the audited repository | Pass |
| III. Hard Gate Through Exit Codes | Exit codes unchanged; the documented CI step and hooks stop on any non-zero audit exit; the README states CI is the enforcing gate (R8, R9) | Pass |
| IV. Spec Kit Compatibility Without Forking | Spec Kit adapter untouched | Pass |
| V. Adapter-Based Extensibility | No adapter change; the versioning policy keeps new languages non-breaking (RO-014) | Pass |
| VI. Traceable Rules | FR-001 to FR-005 get linked tests, so the self-audit keeps passing; the release re-runs the self-audit before publishing (R1, R12) | Pass |
| Technical constraints | Go core; single cross-platform executable with no runtime, now published (Distribution); English sources; `docs/versioning.md` gets its pt-BR copy and the README's pt-BR copy is updated; `CHANGELOG.md` is English only, as clarified (not a `docs/` file); MIT license shipped in every release; no PowerShell project script added (the PowerShell snippets are user documentation and also run on 5.1) | Pass |
| Workflow & quality gates | No rule or parser change, so no findings change; lands on `main` through a PR with CI green. The release workflow adds a gate (checks before publishing) and does not weaken CI | Pass |

No violations; Complexity Tracking is empty.

**Post-design re-check (after Phase 1)**: unchanged. The contracts add public names (asset names,
`SHA256SUMS` format, version output) that the versioning policy now protects; the data model adds
no audit entity; the quickstart verifies obligations by running the real process. Pass.

## Project Structure

### Documentation (this feature)

```text
specs/003-release-distribution/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output (/speckit-plan command)
├── data-model.md        # Phase 1 output (/speckit-plan command)
├── quickstart.md        # Phase 1 output (/speckit-plan command)
├── contracts/           # Phase 1 output (/speckit-plan command)
│   ├── release.md       # tags, assets, checksums, notes, guarantees
│   ├── version.md       # `aprumo version` output and which version a build reports (incl. -dev)
│   └── install.md       # machine install, CI step, pre-push hooks
└── tasks.md             # Phase 2 output (/speckit-tasks command - NOT created by /speckit-plan)
```

### Source Code (repository root)

```text
.github/workflows/
├── ci.yml               # + on: workflow_call; actions pinned by commit hash (R1, RO-022)
├── dependabot.yml       # new (in .github/): weekly updates for actions and Go modules (R4)
└── release.yml          # new: validate tag → call CI → main check → build ×2 → package →
                         #      notes → publish (rebuild, compare checksums, draft) →
                         #      make public (R2–R5, R7)
cmd/aprumo/
├── run.go               # version resolved once via resolveVersion (R6)
├── version.go           # new: resolveVersion and the clean-version check
└── version_test.go      # new: FR-001..FR-005 tests (// Spec: 003/FR-NNN)
tools/releasenotes/
├── main.go              # new: prints a CHANGELOG.md section (R5)
└── main_test.go         # new
scripts/
├── build.sh, build.ps1  # unchanged (build.ps1 for local Windows rebuilds)
├── package.sh           # new: archives, LICENSE copy, SHA256SUMS (R3)
└── package_test.go      # new: test-only Go package that runs package.sh on dummy builds
                         #      (skipped where no `sh` is found)
go.mod                   # + toolchain go1.27.N (R7)
CHANGELOG.md             # new, Keep a Changelog, English only (R10)
docs/
├── versioning.md        # new: policy, public contract, breaking changes, yank (R10)
├── versioning.pt-BR.md  # new: reading copy
├── roadmap.md (+pt-BR)  # distribution item marked done when released
SECURITY.md              # new: private vulnerability reporting (RO-025)
README.md                # + Install, CI, hooks, versioning links, rule table with defaults,
                         #   official download address, link to SECURITY.md
README.pt-BR.md          # same, in Portuguese
```

**Structure Decision**: the program change stays in `cmd/aprumo` (no new package for one
function). Release tooling that needs tests is Go under `tools/` (outside `cmd/`, so
`go install …/cmd/...` never installs it); shell stays for packaging, next to the existing build
scripts. Workflows live with CI in `.github/workflows/`.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

None.
