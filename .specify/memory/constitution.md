# Aprumo Constitution

## Core Principles

### I. Deterministic Verdicts

Aprumo's verdicts MUST come from deterministic code. Given the same repository contents,
configuration and tool version, every run MUST produce the same findings, in the same order,
with the same exit code.

- No AI/LLM, heuristic sampling, randomness or network call may influence a verdict.
- Rules that depend on history (for example "spec changed after code") MUST read it from Git
  deterministically and MUST document how they avoid false positives before shipping.

Rationale: Aprumo exists to be the non-AI referee of spec-driven work. A verdict that can change
between runs cannot gate a merge.

### II. Read-Only Auditing

Aprumo MUST only read files. It MUST NOT execute, build or test the audited project, and it MUST
NOT modify any file in the audited repository.

- Test evidence comes from result files the project already produced (for example JUnit XML).
- Any write (reports, caches) MUST go to an explicitly configured output location outside the
  audited artifacts.

Rationale: reading artifacts keeps Aprumo fast, safe to run in hooks and CI, and independent of
each audited language's toolchain.

### III. Hard Gate Through Exit Codes

When spec, tasks, tests and code drift apart, Aprumo MUST fail with a non-zero exit code and a
report that names each finding and the artifact it came from.

- The enforcing gate MUST live in the Git hook and in CI, driven by the exit code.
- The Spec Kit extension is a convenience layer: it MUST NOT be the only place a rule is
  enforced, because Spec Kit hooks are run by the agent and are not guaranteed to block.
- Exit codes MUST distinguish "drift found" from "Aprumo could not run" (bad input or
  configuration).

Rationale: a gate that an agent or a person can silently skip is not a gate.

### IV. Spec Kit Compatibility Without Forking

Aprumo MUST integrate with GitHub Spec Kit as an extension and MUST NOT fork Spec Kit or depend
on its private internals.

- The extension MUST declare the Spec Kit versions it supports (`requires.speckit_version`).
- Parsers MUST be covered by tests built from real Spec Kit artifacts of each supported version.
- Supporting a new Spec Kit version is a deliberate change with its own tests, never an
  automatic one.

Rationale: Spec Kit keeps evolving with its community. Pinned compatibility and real-artifact
tests make upgrades visible instead of silently breaking audits.

### V. Adapter-Based Extensibility

The core MUST stay independent of any single SDD framework or audited language. Each SDD input
(Spec Kit first) and each audited language (.NET first) MUST be an adapter behind a defined
interface.

- A language adapter answers only: where are the tests tagged with a requirement ID, in which
  syntax, and where is the run result.
- New audited languages are added in this same project. Integrations with other SDD frameworks
  live in thin repositories named `<sdd>-aprumo`.

Rationale: .NET is the first target, not the only one. Keeping the core neutral lets JS/TS,
Python, Go and other SDD frameworks be added without rewriting it.

### VI. Traceable Rules (Aprumo Holds Itself to Its Own Standard)

Every audit rule MUST trace to a requirement in a Spec Kit spec and MUST be covered by tests that
show both a detected violation and a clean case with no false positive.

- Once Aprumo can audit its own artifacts, its CI MUST run Aprumo on this repository.

Rationale: an alignment auditor whose own requirements, tasks and tests drift apart has no
credibility.

## Technical Constraints

- **Language of the project**: all code, identifiers, file names, configuration and code comments
  MUST be in English.
- **English is the source of truth**: every document is written in English, and agents and
  Spec Kit commands MUST read and edit only the English files.
- **pt-BR reading copies**: human-facing documents (files in `docs/`, the README and this
  constitution) MUST have a pt-BR copy next to the original, named with a `.pt-BR.md` suffix.
  The copy is a reading aid only: it MUST carry the same content and version as the English
  file, MUST be updated in the same commit as any change to the English file, and is never used
  as input. If the two disagree, the English file wins.
- **Implementation language**: the core MUST be written in Go.
- **Distribution**: Aprumo MUST ship as a single cross-platform executable that needs no language
  runtime in CI and can be called from a Git hook.
- **Test evidence format**: adapters SHOULD read a common result format (JUnit XML preferred);
  other native formats are added per adapter when justified.
- **Naming**: core `aprumo`; extension `spec-kit-aprumo` with extension id `aprumo` and commands
  `speckit.aprumo.<command>`.
- **Scripts**: project scripts that target PowerShell MUST require PowerShell 7 or later.
- **Third-party work**: ideas from other projects (for example spec-family, ONP Spec Driven) MAY
  inspire Aprumo, but their code and text MUST NOT be copied unless their license allows it and
  the attribution it requires is kept.
- **License**: Aprumo is released under the MIT License.

## Development Workflow & Quality Gates

- Features follow the Spec Kit flow: specify → (clarify) → plan → tasks → implement. Each plan
  MUST pass a Constitution Check against these principles before tasks are generated.
- Scope grows in small, shippable steps. The first version targets the three core rules:
  requirement without a test, orphan test, and task marked done without a passing test.
- Every change to a rule or parser MUST include tests with fixture artifacts; a change that alters
  existing findings MUST say so in its pull request.
- Determinism (Principle I) MUST be checked by tests that run the same audit more than once and
  compare the outputs.
- Changes reach `main` through pull requests; CI MUST be green before merge.

## Governance

This constitution supersedes other project practices. Where another document conflicts with it,
this document wins until it is amended.

- **Amendments** are made by pull request that edits this file, explains the reason, and updates
  the version and Last Amended date, together with its pt-BR copy. Changes that affect existing
  features MUST describe the migration.
- **Versioning** follows semantic versioning: MAJOR for removing or redefining a principle, MINOR
  for adding a principle or section or materially expanding guidance, PATCH for clarifications
  and wording.
- **Compliance**: every plan's Constitution Check and every pull request review MUST verify these
  principles. Any deviation MUST be written down with its justification in the plan's complexity
  tracking.

**Version**: 1.0.0 | **Ratified**: 2026-12-14 | **Last Amended**: 2026-12-14
