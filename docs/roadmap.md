# Aprumo — Roadmap

> Portuguese reading copy: [roadmap.pt-BR.md](roadmap.pt-BR.md). This English file is the source of truth.
> Input for future specs. Nothing here is decided until a spec says so. Last reviewed: 2026-12-29.

## Guiding decisions

- **Deterministic, always.** Aprumo can tell *when* a file changed and *what links to what*. It
  cannot tell whether a change altered *meaning*; that needs judgment (AI), which Aprumo never
  uses. Where a deterministic check is possible, we build it; where it is not, we say so.
- **Validate the core in real projects.** The first real use is an existing JavaScript project that
  already has many tests, so JavaScript/TypeScript is the adapter after Go. **Refinei** comes later,
  as the project built from scratch with Aprumo, and is the first real .NET user. In both, run a
  feature with Aprumo in the Git hook and in CI, and turn every surprise into an issue.
- **Adapters on demand.** Each adapter's link convention becomes a public contract. Build one when
  a real project needs it, not ahead of time.
- **Warnings people can acknowledge.** History-based rules (below) are noisy by nature. They need an
  explicit way to say "reviewed, the spec is still right" (for example a commit trailer or a
  marker), or teams will turn them off.

## Next specs, in suggested order

1. **Distribution**: release binaries (Windows, Linux, macOS; amd64 and arm64) published on
   GitHub, so a CI job can download Aprumo without building it. Needed before Refinei's CI.
   Done in spec 003 (`specs/003-release-distribution`), effective with the first stable release.
2. **Spec Kit extension** (`spec-kit-aprumo`, commands `/speckit.aprumo.*`): a thin wrapper over
   the CLI — an audit command, hooks after `/speckit-tasks` and `/speckit-implement`, a CI
   template. Hard blocking stays in the Git hook and CI (exit code). See
   [discovery-notes.md](discovery-notes.md) §1–§2.
3. **Install action** (any time after distribution): a GitHub Action
   (`uses: rafaelltlins/aprumo@vX.Y.Z`) that installs a pinned, checksum-verified Aprumo. Until
   then, the README's copyable CI step from spec 003 is the way. CI systems other than GitHub
   Actions (for example Azure Pipelines) use the README's machine commands in a script step; a
   ready-made step for them waits until a project needs it.
4. **JavaScript/TypeScript adapter**: spec 004 (`specs/004-javascript-adapter`), done before the
   extension and the action because the first real project needs it. Effective with version 0.2.0.
5. **First real use in an existing JavaScript project** (not an Aprumo spec), then in **Refinei**:
   issues found there drive fixes.
6. **New rules** (below), chosen by what those projects show is missing.
7. **Other language adapters** (below), when a project needs them.

## Future rules

From the discovery list ([discovery-notes.md](discovery-notes.md) §3) and later discussion.

| Rule | What it catches | How (deterministic) | Noise | Order |
|---|---|---|---|---|
| **Unlinked test** | A test with no `Spec` link: behavior tested but not specified | Adapters already find tests; report those without links | Low | 1st |
| **Spec changed after its tests** | A requirement's text changed in a commit later than the last change to the tests linked to it | Git history of the requirement line vs. the linked test functions | Medium | 2nd |
| **File without task** | A source file changed in the branch that no task cites | Task lines cite paths (`in src/Name.cs`); compare with changed files; needs an exclusion list (config, infrastructure) | Medium | 3rd |
| **Test changed, requirement did not** | What a test checks changed while its requirement stayed the same | Git history of the test vs. the requirement | Medium | later |
| **Cross-feature reference** | A new feature changes an older one without a reference note in the older one (the heart of *spec-anchored*) | Needs a convention for "feature B changes feature A" and for the note | To define | later |
| **Executable constitution** | Constitution MUST principles with checks (forbidden or required code patterns, architecture rules) | Needs a declarative format for checks; scope to define | To define | later |

The "unlinked test" rule would flood an existing project, where most tests were written before any
spec. It needs a way to leave old tests out before it is built.

Already covered today: a test that starts failing is reported by `task-done-without-passing-test`.

Out of reach without AI: a behavior change that alters no test and breaks no test. The defense is
the test discipline Aprumo already enforces (a requirement without a linked test is a finding).

## Future language adapters

Every language below can write JUnit XML, which Aprumo already reads. The work is in finding tests
and links in source, and making the test identity match the JUnit name.

| Language | Link convention (to decide in its spec) | Results | Effort | Note |
|---|---|---|---|---|
| **Razor** | Not a test language: components are tested with bUnit, pages with integration tests, both in C# | Already covered | — | Document only. bUnit tests written in `.razor` files are a possible later detail |
| **F#** | `[<Trait("Spec", "001/FR-003")>]` in `.fsproj` projects | TRX, already read | Small | With the .NET adapter, when someone uses F# |
| **Python** | `@pytest.mark.spec("001/FR-003")` | `pytest --junitxml` | Medium (own decorator reader; parametrized `test_x[case]` counts toward `test_x`) | First if Refinei's scraping or AI workers are in Python |
| **Java + Kotlin** | `@Tag("001/FR-003")` (JUnit 5) | Surefire or Gradle XML | Medium (JUnit's class + method already fits Aprumo's identity; Kotlin backtick names with spaces) | One spec for both |

## Distribution hardening

Left out of spec 003 on purpose; each is worth a spec when users ask for stronger guarantees than
checksums and reproducible builds:

- signing the binaries (and notarizing them for macOS);
- build provenance: GitHub attestations users check with `gh attestation verify` (needs one more
  action and the `id-token` and `attestations` permissions in the release workflow).

## Other spec-driven frameworks

`internal/core` reads specs through a port (`SpecSource`); `internal/speckit` is one adapter, as
.NET and Go are for tests. A second framework (for example OpenSpec, in a thin `<sdd>-aprumo`
repository) would plug in there. These Spec Kit shapes still live in the core and would become
configurable then — not before, without a real second framework to guide the design:

- the link value pattern (`<numeric feature key>/FR-NNN`);
- the task rule's `[FR-NNN]` markers on task lines;
- the report header naming Spec Kit and its version.
