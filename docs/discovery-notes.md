# Aprumo — Discovery notes

> Living record of the discussion. Input for the spec phase. Portuguese version: `discovery-notes.pt-BR.md`.
> Legend: ✅ decided by the author · 💡 proposal accepted by default (no objection; may be revisited in the spec) · ❓ open · ⚠️ to verify

---

## 0. Language convention ✅

- **Open-source** project: code 100% in English (identifiers, files, configuration, everything); **comments in English**.
- Documentation in **English + a pt-BR copy** (like this pair of files).
- ✅ English is the **single source of truth**: agents and Spec Kit read only the English files. The pt-BR copy is a reading aid for the author, kept in sync in the same commit; if they disagree, English wins.

## 1. What it is

- ✅ A **spec-anchored** auditor: deterministic code (not AI) that continuously checks that **spec, tasks, tests and code** stay aligned and **fails** when they drift apart.
- ✅ Starts as a **GitHub Spec Kit extension**, without forking (Spec Kit keeps evolving with its community; Aprumo keeps compatibility).
- ✅ First audited language: **.NET**. Grows in the **same project** to other languages (JS/TS, Python, Go…).
- ✅ Future: integrations with other SDD frameworks (e.g. OpenSpec) in thin repositories with a consistent name (`<sdd>-aprumo`).
- ✅ Priority: built **before Refinei**; Refinei and the news portal will be its first users.
- Allowed inspirations (ideas, not reproduction): ONP Spec Driven (MIT), spec-family (MIT), spectest, reqnroll-bdd.

## 2. Name ✅

- **Aprumo** (Portuguese "aprumar" = to set plumb, to align).
- Availability check (2026-12-13): free in the Spec Kit catalog, NuGet, npm, PyPI; on GitHub only unrelated personal projects.
  - Rejected: **Plumb** and **Prumo** (AI coding-tool niche already taken by projects using the same metaphor); Plumbline (taken on npm/PyPI, AI projects); Plomada (free; second choice).
- Planned names: core `aprumo`; extension `spec-kit-aprumo` (initially inside the core repository); extension id `aprumo` → commands `/speckit.aprumo.<command>`.
- ⚠️ Not checked: trademarks and domains.

## 3. What to check (audit rules) 💡

- Requirement (FR-xxx / story / acceptance criterion) **without a test**.
- **Orphan** test (points to a requirement that doesn't exist).
- Task marked done **without a passing test** proving it.
- Spec changed **after** the code (possible staleness — via Git history).
- A new feature that changes an older one **without a reference note** in the older one (the heart of *spec-anchored*).
- Constitution **MUST** principles with **executable checks** (forbidden/required code patterns, architecture rules).
- Open assumptions and questions blocking completion (ONP idea) — ❓ evaluate how to map this onto Spec Kit artifacts (`/speckit.clarify`).
- 💡 Minimal first version: requirement without test, orphan test, task done without test.

## 4. Architecture 💡

```text
aprumo
├── core          → model (Requirement, Task, TestEvidence, Rule), rules, reports, exit code
├── sdd inputs    → Spec Kit reader (spec.md, tasks.md, constitution.md) [future: OpenSpec…]
├── languages     → .NET: test markers (xUnit/NUnit/MSTest) + results [future: JS/TS, Python, Go…]
└── outputs       → CLI, Git hook, CI templates, Spec Kit extension
```

- Each new language = an **adapter** answering: (1) where are the tests tagged with a requirement ID, and in which syntax; (2) where is the run result.
- 💡 Common result format: **JUnit XML** (almost every framework emits it; `dotnet test` via a logger). ❓ Also read .NET's native TRX?
- 💡 Test ↔ requirement link convention in .NET: attribute (e.g. `[Trait("Spec", "FR-003")]`) or ID in the test name — decide in the spec.
- The auditor **only reads** files; it does not run the audited language.

## 5. Implementation language ✅

- ✅ **Decided (2026-12-14): Go.** New to the author, who wants to learn it.
- Author: "whichever language fits best".
- Requirements: single executable, cross-platform, no runtime needed in CI, easy to run from a Git hook.
- 💡 Recommendation: **Go** (single static binary by nature, great for CLIs, trivial distribution; the author previously showed interest in learning Go).
- Alternative: **C# with Native AOT** (author's familiarity; also produces a single executable). Could additionally ship as a `dotnet tool` on NuGet.
- Ruled out for the core: Python/Node (need a runtime in CI).
- Note: a `dotnet tool` is only a **distribution format** for .NET CLIs; it is not needed to audit .NET projects.

## 6. Spec Kit — extension system (study of 2026-12-13, v1.5.0 released 2026-12-09)

- `extension.yml` manifest: `schema_version`, `extension` (id, name, version, description…), `requires.speckit_version` (compatibility range), `provides` (commands, scripts, templates, config), `hooks`, `events`.
- Extension commands follow `speckit.<id>.<command>`.
- `before_`/`after_` hooks for specify, plan, tasks, implement, analyze, checklist, clarify, constitution, converge. Registered in `.specify/extensions.yml`.
- ⚠️ Core hooks are **run by the agent** reading the template (prompt-based). `optional: false` exists ("Automatic Hook"), but **whether a failure blocks** the workflow is undocumented.
  - ✅ Consequence: the **hard gate** lives in the **Git hook and CI** (exit code). The extension is the thin convenience layer.
- Agent runtime events (`session_start`, `post_tool_use`, `stop`…) run scripts directly.
- Install: `specify extension add --dev <folder>` (development), `--from <url>` (release zip). A private catalog is possible.
- Community catalog publishing: via the "Extension Submission" issue (not a PR); public repo with `extension.yml`, README, LICENSE; download via tag zip or release asset (a monorepo works).
- ⚠️ Extension behavior on Spec Kit upgrade is undocumented → pin the version, parser tests with real artifacts, upgrade deliberately.
- ⚠️ v1.5.0 deprecates PowerShell 5.1; the next minor release will require PowerShell 7+.

## 7. Ecosystem (community extensions on the same theme)

- **spec-family** (spec-graph + spec-guard): the closest; deterministic, MIT, Node; `@spec-item` tags on requirements; `testPrefixes` for JS/Python/Go. No .NET.
- **gates** (Quality Gates): Bash gates (agent, Git, CI); `accept` blocks in tasks.md; exit code only.
- **checkwright**: test-run evidence per task; Rust/Bash; Apache-2.0.
- Other related: spectest, ci-guard, sync, reconcile, reqnroll-bdd (.NET/BDD), bdd, arch-governance, flow-forward, speckit-inventory, docguard.
- **Gap:** none verified to support .NET (`dotnet test`, xUnit, TRX). The community catalog is not audited; many extensions are young.

## 8. Decided after discovery ✅

- Implementation language: **Go** (2026-12-14).
- License: **MIT** (2026-12-14).
- Constitution v1.0.0 ratified: `.specify/memory/constitution.md` (pt-BR copy alongside).

## 9. Open ❓

- Exact .NET test tagging convention.
- JUnit XML, TRX or both.
- Configuration format (`aprumo.yml`?) and report format (text, JSON, CI annotations).
- How to detect "spec changed after code" and "feature that changes another" without false positives.
- v0 scope.
