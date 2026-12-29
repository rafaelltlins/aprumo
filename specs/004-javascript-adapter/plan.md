# Implementation Plan: JavaScript and TypeScript Adapter

**Branch**: `004-javascript-adapter` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/004-javascript-adapter/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the
execution workflow.

## Summary

Aprumo gains a third audited language. A new adapter, `internal/javascript`, finds test calls in
JavaScript and TypeScript files with a hand-written scanner and reads links from `// Spec:` comments
and `[001/FR-003]` in titles. Results come from the JUnit XML of Node's runner, Vitest and Jest.
Because these reports name tests by free text, and some do not name the file, the adapter matches
them itself: the JUnit reader hands over its raw entries, and the adapter adds a result only when
the entry can mean exactly one test. When it cannot, the task finding says why. The .NET and Go
path is not touched.

## Technical Context

**Language/Version**: Go 1.27 (unchanged)

**Primary Dependencies**: Go standard library and `go.yaml.in/yaml/v3` v3.0.6 (unchanged). No new
module dependency (R2)

**Storage**: N/A. Reads files; the only write stays the optional `--json` report

**Testing**: Go `testing`; fixture repositories with result files from real runs; golden reports;
table test of hard source cases; determinism, read-only and performance tests extended (R12)

**Target Platform**: Windows, Linux, macOS (amd64, arm64), static reproducible binaries
(`CGO_ENABLED=0`, unchanged)

**Project Type**: CLI tool with an adapter-based core

**Performance Goals**: full audit of 50 features / 1,000 requirements / 5,000 JavaScript tests in
under 5 s (SC-006). The prototype read about 10 MB of test files in 0.6 s

**Constraints**: byte-identical output for the same input; no Node.js, npm package or network at
audit time; existing .NET and Go findings byte-identical (FR-018); no real project's code in the
repository (RO-005)

**Scale/Scope**: one adapter (scanner, source, matcher), two small core ports, raw entries from the
JUnit reader, one configuration key, reasons in one rule's message

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle / constraint | How this plan complies | Status |
|---|---|---|
| I. Deterministic Verdicts | Sorted walks, index and outputs; exact text comparison, no fuzzy match; an entry that could mean two tests proves nothing (R7, R8) | Pass |
| II. Read-Only Auditing | Source is scanned, never run; runner configuration files are code and are not read (R2, R5) | Pass |
| III. Hard Gate Through Exit Codes | New input errors exit 2 with file and line; findings exit 1; reasons go in the report (R4, R9) | Pass |
| IV. Spec Kit Compatibility Without Forking | Spec Kit adapter untouched | Pass |
| V. Adapter-Based Extensibility | A new adapter behind `core.TestSource`. The added ports, `ResultMatcher` and `EntrySource`, are language-neutral: a later language with the same problem can use them. The adapter writes the reasons; the rule only prints them (R1, R6, R9) | Pass |
| VI. Traceable Rules | Every FR gets linked tests, with violation and clean fixtures; the self-audit keeps running in CI (R12) | Pass |
| Technical constraints | Go, single binary, English, MIT; JUnit XML is the preferred format; README, roadmap and any other `docs/` change get their pt-BR copy in the same commit | Pass |
| Workflow & quality gates | Fixtures for every parser change. The pull request must state the one case that can change findings: link text already present in JavaScript test files (R11) | Pass |

No violations; Complexity Tracking is empty.

**Post-design re-check (after Phase 1)**: unchanged. The design adds no dependency, no write and no
toolchain call; the configuration only gains an optional key; the JSON schema does not change. Pass.

## Project Structure

### Documentation (this feature)

```text
specs/004-javascript-adapter/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output (/speckit-plan command)
├── data-model.md        # Phase 1 output (/speckit-plan command)
├── quickstart.md        # Phase 1 output (/speckit-plan command)
├── contracts/           # Phase 1 output (/speckit-plan command)
│   ├── config.md        # tests.javascript.files
│   └── conventions.md   # links, errors, identity, test files, runner reports, reasons
└── tasks.md             # Phase 2 output (/speckit-tasks command - NOT created by /speckit-plan)
```

### Source Code (repository root)

```text
cmd/aprumo/
└── run.go                     # wires the adapter as test source and matcher
internal/
├── core/
│   ├── ports.go               # + ResultMatcher, EntrySource
│   ├── model.go               # + ReportEntry, UnusedResult
│   └── audit.go               # calls the matchers, adds their results to the input
├── javascript/                # NEW language adapter
│   ├── lexer.go               # tokens: strings, templates, regular expressions, JSX, comments
│   ├── links.go               # link values, values close to a link, link text
│   ├── scanner.go             # calls, groups, titles, marks, errors
│   ├── source.go              # test files, index, core.TestSource
│   ├── match.go               # runner recognition, file resolution, core.ResultMatcher
│   └── testdata/              # report samples of every supported runner version
├── results/
│   ├── source.go              # + Entries()
│   └── junit/                 # + raw report entries; existing results unchanged
├── rules/
│   └── unproven_task.go       # + reasons in the message
├── config/                    # + tests.javascript.files
├── dotnet/ golang/ speckit/ report/   # unchanged
testdata/
├── fixtures/                  # + js-*, mixed-three-languages, js-README.md
└── golden/                    # + reports for the new fixtures; existing ones unchanged
README.md / README.pt-BR.md    # links, runner commands, configuration, limits (RO-003)
docs/roadmap.md / .pt-BR.md    # JavaScript next, first real use, Refinei later (RO-001)
CHANGELOG.md                   # 0.2.0 entries (RO-004)
.gitignore                     # keeps the dist/ folder of the js-compiled fixture
specs/003-release-distribution/tasks.md   # T037 done (RO-002)
```

**Structure Decision**: same single module. The adapter is a sibling of `dotnet/` and `golang/`. It
is the first adapter that also matches results, through a new neutral port, because only it knows
every JavaScript test of the repository (R1, R8).

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No violations.
