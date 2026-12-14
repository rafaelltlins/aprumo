# Implementation Plan: Go Adapter and Self-Audit

**Branch**: `002-go-adapter-self-audit` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/002-go-adapter-self-audit/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

Aprumo gains a second audited language, Go, so it can audit its own repository in CI. A new
adapter `internal/golang` finds Go tests with the standard `go/parser` and reads their links from
`// Spec: <feature>/FR-NNN` doc-comment lines; a new reader `internal/results/gotest` reads the
native `go test -json` stream, with subtests counted toward their top-level test in every result
format. A neutral `core.TestSources` combines .NET and Go, both detected without configuration.
The configuration moves to version 2 (per-language `tests.<language>.projects` and a new
`exclude` list that keeps sample fixtures out of the audit). Finally, Aprumo's CI writes its own
Go results and runs `aprumo audit` on the repository, which must pass with no findings.

## Technical Context

**Language/Version**: Go 1.27 (unchanged)

**Primary Dependencies**: Go standard library (`go/parser`, `go/ast`, `go/token`,
`encoding/json`, `unicode/utf16` are new uses); `go.yaml.in/yaml/v3` v3.0.6 (unchanged). No new
module dependency (R2, R5)

**Storage**: N/A. Reads files; the only write stays the optional `--json` report

**Testing**: Go `testing`; fixture Go modules and JSON streams under `testdata/`; golden reports;
determinism and read-only tests extended; Go-adapter performance test (R13)

**Target Platform**: Windows, Linux, macOS (amd64, arm64), static binaries (unchanged)

**Project Type**: CLI tool with an adapter-based core

**Performance Goals**: full audit of 50 features / 1,000 requirements / 5,000 Go tests in under 5 s
(SC-004)

**Constraints**: byte-identical output for the same input (FR-013); read-only; no Go toolchain
call at audit time (Principle II); build constraints not evaluated, so results do not depend on the
OS running Aprumo (R2)

**Scale/Scope**: one new language adapter (Go), one new result format (Go JSON), configuration
v2 (`exclude`, per-language projects), result identity rule extended to `/`, CI self-audit

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle / constraint | How this plan complies | Status |
|---|---|---|
| I. Deterministic Verdicts | Sorted walks and outputs; Go JSON fields `Time`/`Elapsed`/`Output` never read; build constraints not evaluated (OS-independent); determinism test gains a mixed fixture (R2, R6, R13) | Pass |
| II. Read-Only Auditing | Go sources parsed, never built or run; no `go list`/`go/packages`; results come from files the developer or CI produced (R2, R6) | Pass |
| III. Hard Gate Through Exit Codes | New input errors (unparseable Go, misplaced `Spec:`, corrupt stream, invalid `exclude`, old config key) exit 2 with empty stdout; CI fails on any non-zero audit exit (R4, R10, R12) | Pass |
| IV. Spec Kit Compatibility Without Forking | Spec Kit adapter untouched; still pinned to 1.5.0 | Pass |
| V. Adapter-Based Extensibility | Go is a new adapter behind `core.TestSource`; the JSON reader sits beside TRX/JUnit; core additions (`TestSources`, `ParseLink`, exclusion, the `/` case separator) are language-neutral (R1, R8, R9) | Pass |
| VI. Traceable Rules | Rules unchanged; every new FR gets tests with `// Spec: 002/FR-NNN`; spec 001 FR-012 gets its missing test; **CI now runs Aprumo on this repository**, fulfilling the principle's second bullet (R12) | Pass |
| Technical constraints | Go core, single binary, English, MIT. "Result format: JUnit preferred, native formats when justified": Go JSON is justified as the only format the Go toolchain writes itself, and JUnit for Go keeps working (R6) | Pass |
| Workflow & quality gates | Fixtures for every parser change; determinism test extended. R8 can change identities of result names that contained `/` before `(` (custom display names only): the pull request must state it. Configuration v2 is a breaking change with a migration hint (R10). Lands on `main` through a PR from this branch with CI green | Pass |

No violations; Complexity Tracking is empty.

**Post-design re-check (after Phase 1)**: unchanged — the data model, contracts and quickstart
add no dependency, no write and no toolchain call; the only contract break (configuration v2) is
documented with its migration in [contracts/config.md](contracts/config.md). Pass.

## Project Structure

### Documentation (this feature)

```text
specs/002-go-adapter-self-audit/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output (/speckit-plan command)
├── data-model.md        # Phase 1 output (/speckit-plan command)
├── quickstart.md        # Phase 1 output (/speckit-plan command)
├── contracts/           # Phase 1 output (/speckit-plan command)
│   ├── config.md        # aprumo.yml version 2 (replaces spec 001's)
│   └── conventions.md   # Go links, Go test identity, Go results, result identity rule
└── tasks.md             # Phase 2 output (/speckit-tasks command - NOT created by /speckit-plan)
```

Spec 001's `contracts/cli.md` and `contracts/report.schema.json` do not change: no new flag, no
new report field.

### Source Code (repository root)

```text
aprumo.yml                     # NEW: exclude "**/testdata" for the self-audit (RO-003)
.gitignore                     # + /TestResults/ (root only; fixtures keep theirs)
.github/workflows/ci.yml       # + go test -json → TestResults/go-test.json, + aprumo audit (RO-001)
cmd/aprumo/
└── run.go                     # wires config v2, exclusion, core.TestSources(dotnet, golang)
internal/
├── core/
│   ├── ports.go               # + TestSources (composite TestSource)
│   ├── link.go                # NEW: ParseLink + link pattern (moved from dotnet)
│   ├── walk.go                # WalkFiles with exclusion and start directory
│   └── outcome.go             # ResultTestName cuts at "(" or "/"
├── golang/                    # NEW language adapter
│   ├── module.go              # go.mod discovery and module directive
│   ├── scanner.go             # go/parser scan: tests, // Spec: links, misplaced Spec errors
│   └── source.go              # core.TestSource: packages, identities, InputFiles
├── dotnet/                    # uses core.ParseLink; honors exclusion
├── results/
│   ├── source.go              # default *.json under TestResults; content sniffing; exclusion
│   ├── gotest/                # NEW: go test -json reader
│   ├── trx/
│   └── junit/
├── config/                    # version 2: exclude, tests.dotnet/go.projects, migration hint
├── rules/                     # unchanged
├── speckit/                   # unchanged
└── report/                    # unchanged
testdata/
├── fixtures/                  # + go-*, exclude-*, mixed-dotnet-go, invalid-config-language/-v1
└── golden/                    # + reports for the new fixtures
README.md / README.pt-BR.md    # Go usage, exclude, configuration v2 + migration (same commit)
```

**Structure Decision**: same single module as spec 001. Go becomes a sibling of `dotnet/` and
its result reader a sibling of `trx/` and `junit/`, as the spec 001 plan anticipated. Core changes
are limited to neutral helpers shared by both adapters. Existing tests and fixtures that use the
version 1 key `tests.projects` move to `tests.dotnet.projects`.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No violations.
