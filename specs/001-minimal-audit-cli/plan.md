# Implementation Plan: Minimal Audit CLI

**Branch**: `001-minimal-audit-cli` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/001-minimal-audit-cli/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

Build `aprumo`, a single static Go binary that audits a repository using GitHub Spec Kit 1.5.0
and .NET test projects. It reads requirements (`FR-NNN`) from each feature's `spec.md`, tasks and
their cited requirements from `tasks.md`, `Spec` attributes (`"001/FR-003"`) from C# test sources,
and test outcomes from existing TRX and JUnit XML files. It then applies three rules
(requirement without a test, orphan test, task done without a passing test), prints a
deterministic report (text, optionally JSON) and exits 0/1/2. Aprumo only reads files: it never
runs `dotnet` or modifies the audited repository. Design decisions are in
[research.md](research.md).

## Technical Context

**Language/Version**: Go 1.27 (R1)

**Primary Dependencies**: Go standard library; `go.yaml.in/yaml/v3` v3.0.6 for the optional
config file (R2)

**Storage**: N/A. Reads files from the audited repository; writes only the optional JSON report to
a user-chosen path

**Testing**: Go `testing`, fixture repositories in `testdata/`, golden files, determinism test,
one benchmark (R15, R17)

**Target Platform**: Windows, Linux and macOS on amd64 and arm64, as static binaries
(`CGO_ENABLED=0`) (R16)

**Project Type**: CLI tool with an adapter-based core

**Performance Goals**: full audit of 50 features / 1,000 requirements / 5,000 tests in under 5 s
on a developer laptop (SC-004)

**Constraints**: deterministic byte-identical output (FR-016); read-only on the audited repository
(FR-007); no network; no language runtime needed to run the binary

**Scale/Scope**: one command (`aprumo audit`), three rules, one SDD input (Spec Kit 1.5.0), one
language adapter (.NET: xUnit, NUnit, MSTest, C# sources), two result readers (TRX, JUnit XML)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle / constraint | How this plan complies | Status |
|---|---|---|
| I. Deterministic Verdicts | No AI, network or randomness; sorted walks and findings; no timestamps or absolute paths in output; determinism test runs the audit 10× (R13, R15) | Pass |
| II. Read-Only Auditing | Reads sources and existing result files; never invokes `dotnet`/MSBuild; only write is the JSON report at the path the user passes (R6, R7, R11) | Pass |
| III. Hard Gate Through Exit Codes | Exit 0/1/2 with "drift" and "could not run" kept apart; errors on stderr, no partial verdict on 2 (R14, [contracts/cli.md](contracts/cli.md)) | Pass |
| IV. Spec Kit Compatibility Without Forking | Reads only Spec Kit's public artifacts; supported version pinned to 1.5.0 and shown in the report; parser tests use real 1.5.0 artifacts (R3–R5) | Pass |
| V. Adapter-Based Extensibility | Core model and rules know nothing about Spec Kit or .NET; `speckit`, `dotnet`, `trx` and `junit` are adapters behind interfaces in `internal/core` (see Project Structure) | Pass |
| VI. Traceable Rules | Every rule maps to FR-008/009/010; each rule has violation and clean-case tests; Go tests carry `// Spec: 001/FR-NNN` (R15). Self-audit waits for a Go adapter (future feature) | Pass |
| Technical constraints | Go core, single static binary, English code and docs, MIT, JUnit XML supported; `scripts/build.ps1` declares `#Requires -Version 7` | Pass |
| Workflow & quality gates | Rule and parser changes ship with fixtures; determinism test present; v0 scope = the three core rules; CI workflow (T006) runs gofmt/vet/test; implementation lands on `main` through a pull request from branch `001-minimal-audit-cli`, merged only with CI green | Pass |

No violations; Complexity Tracking is empty.

## Project Structure

### Documentation (this feature)

```text
specs/001-minimal-audit-cli/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output (/speckit-plan command)
├── data-model.md        # Phase 1 output (/speckit-plan command)
├── quickstart.md        # Phase 1 output (/speckit-plan command)
├── contracts/           # Phase 1 output (/speckit-plan command)
│   ├── cli.md
│   ├── conventions.md
│   ├── config.md
│   └── report.schema.json
└── tasks.md             # Phase 2 output (/speckit-tasks command - NOT created by /speckit-plan)
```

### Source Code (repository root)

```text
go.mod                         # module github.com/rafaelltlins/aprumo, go 1.27
cmd/
└── aprumo/
    ├── main.go                # os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
    └── run.go                 # flag parsing, wiring, exit codes (testable entry point)
internal/
├── core/                      # language- and SDD-neutral heart
│   ├── model.go               # Feature, Requirement, Task, Test, TestResult, Finding, Report
│   ├── ports.go               # SpecSource, TestSource, ResultSource interfaces
│   └── audit.go               # loads via ports, runs rules, sorts findings
├── rules/
│   ├── uncovered_requirement.go   # requirement-without-test (file names avoid the _test.go suffix,
│   ├── orphan_link.go             # orphan-test                which Go reserves for test files)
│   └── unproven_task.go           # task-done-without-passing-test
├── speckit/                   # SDD adapter: specs/<feature>/spec.md + tasks.md
├── dotnet/                    # language adapter: .csproj detection + C# Spec-attribute scanner
├── results/
│   ├── trx/                   # TRX reader
│   └── junit/                 # JUnit XML reader (reusable by future language adapters)
├── config/                    # aprumo.yml loading and validation
└── report/                    # text and JSON writers
testdata/
├── fixtures/                  # small Spec Kit + .NET repositories, one per scenario
└── golden/                    # expected text/JSON reports
scripts/
└── build.ps1 / build.sh       # cross-compilation commands (R16)
```

Unit tests live next to each package (`*_test.go`, Go convention); end-to-end tests call
`run(...)` in `cmd/aprumo` against `testdata/fixtures`.

**Structure Decision**: single Go module with one binary under `cmd/aprumo` and all logic in
`internal/` (not importable by other modules, so the internal API can change freely during v0).
`internal/core` holds the model, the ports and the audit flow; adapters (`speckit`, `dotnet`,
`results/*`) implement the ports; `rules` depend only on `core`. A future language (for example Go
or Python) adds a sibling of `dotnet/`; a future SDD adds a sibling of `speckit/`.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No violations.

## Post-Design Constitution Check

Re-checked after Phase 1 ([data-model.md](data-model.md), [contracts/](contracts/),
[quickstart.md](quickstart.md)):

- The JSON report schema has no timestamp, duration or absolute path (Principle I).
- The CLI contract writes only to stdout, stderr and the `--json` path (Principle II).
- Exit codes and the "no partial verdict on 2" rule are part of the CLI contract (Principle III).
- The conventions contract documents Spec Kit 1.5.0 formats only (Principle IV).
- The data model has no Spec Kit- or .NET-specific fields in core entities; framework names and
  file formats appear only in adapters (Principle V).

Result: **Pass**, no new violations.
