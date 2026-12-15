# Feature Specification: Release Distribution

**Feature Branch**: `003-release-distribution`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "Distribuição do Aprumo. Publicar versões do Aprumo para que outros projetos (o primeiro é o Refinei, .NET) o instalem sem compilar, na máquina do desenvolvedor e no CI. Escopo: (1) releases versionadas no GitHub Releases do repositório público rafaelltlins/aprumo, criadas por um workflow quando uma tag de versão (vX.Y.Z) é enviada, com binários para Windows, Linux e macOS (amd64 e arm64), usando os scripts de build existentes; (2) checksums SHA-256 publicados junto, para conferir o download; (3) `aprumo version` mostra a versão da release; (4) instalação documentada no README (e cópia pt-BR): baixar o binário certo na máquina e em CI (GitHub Actions no Ubuntu e no Windows), com exemplo de hook pre-push e de passo de CI fixando uma versão; (5) política de versionamento semântico e notas de release, incluindo o que conta como mudança que quebra (convenções, configuração, regras). Fora do escopo: extensão do Spec Kit, gerenciadores de pacote (winget, Homebrew, Scoop, go install documentado é opcional), assinatura de código. Ver docs/roadmap.md e a constituição."

## User Scenarios & Testing *(mandatory)*

The primary user is a **developer of another project** (the first one is Refinei, a .NET project)
who wants to run Aprumo on their machine, in a Git hook and in CI without building it. The second
user is the **CI pipeline** of that project, which downloads a pinned Aprumo version unattended.
The third user is the **Aprumo maintainer**, who publishes versions.

Aprumo's behavior as an auditor does not change in this feature. It adds versioned releases, a way
to install them, and the rules that say what a new version may change. The constitution already
requires a single cross-platform executable with no language runtime (Technical Constraints,
Distribution); this feature makes that executable available to others.

Most obligations here concern Aprumo's own repository (how a release is made and what the
documentation says), not the behavior of the `aprumo` program. As in spec 002, they are written as
repository obligations `RO-NNN`, verified by the release run and the validation guide; functional
requirements `FR-NNN` describe only the program's behavior.

### User Story 1 - Publish a version by pushing a tag (Priority: P1)

The maintainer pushes a version tag such as `v0.1.0`. The repository's automation checks that
commit the same way CI does, builds Aprumo for every supported platform, and publishes a release
with the binaries, a checksums file and release notes. If any check fails, nothing is published.

**Why this priority**: without a published release there is nothing to install; every other story
depends on it.

**Independent Test**: Push a pre-release tag (for example `v0.1.0-rc.1`) on a commit of `main`;
the release page shows six executables, six archives, a checksums file and the notes for that
version, and each downloaded executable prints that version.

**Acceptance Scenarios**:

1. **Given** a commit of `main` whose checks pass and a release-notes entry for `0.1.0`, **When**
   the maintainer pushes the tag `v0.1.0`, **Then** a release named `v0.1.0` is published with
   one plain executable and one archive for each supported platform, a checksums file and those
   notes.
2. **Given** the same tag, **When** the checks (formatting, static analysis, tests or the
   self-audit) fail on that commit, **Then** no release is published and the run reports which
   check failed.
3. **Given** a tag `v0.1.0`, **When** there is no release-notes entry for `0.1.0`, **Then** no
   release is published and the run says the notes are missing.
4. **Given** a tag such as `v0.1.0-rc.1`, **When** the release is published, **Then** it is marked
   as a pre-release, so "latest" keeps pointing at the last stable version.
5. **Given** a release `v0.1.0` already exists, **When** the same tag is pushed again (moved to
   another commit), **Then** the published files are not replaced and the run fails.
6. **Given** a tag that is not a version (for example `v1.2` or `test`), **When** it is pushed,
   **Then** no release is made.

---

### User Story 2 - Install a pinned version on a machine and in CI (Priority: P2)

A developer follows the README to download the Aprumo binary for their system, checks it against
the published checksum, and runs it. In CI, a documented step downloads the same pinned version on
Ubuntu or Windows runners, and a documented Git hook runs the audit before each push, either on
the existing results or after running the tests.

**Why this priority**: this is what Refinei needs to adopt Aprumo; it only becomes possible once a
release exists.

**Independent Test**: On a clean Windows machine and on a clean Linux machine, follow only the
README's install section for a published version; `aprumo version` prints that version, and a
copy of the documented CI step passes on both runner systems. macOS is checked by running the
README's macOS commands on a GitHub `macos-latest` runner, which stands in for a clean Mac.

**Acceptance Scenarios**:

1. **Given** a published version, **When** a developer runs the documented install commands for
   their system, **Then** they get the binary for their operating system and processor, verified
   against the checksums file, and `aprumo version` prints that version.
2. **Given** a downloaded binary whose content differs from the published one, **When** the
   documented verification runs, **Then** it fails and the binary is not used.
3. **Given** the documented CI step with a pinned version, **When** it runs on an Ubuntu or a
   Windows runner, **Then** it installs that exact version and the audit step after it can run
   `aprumo audit`.
4. **Given** either documented pre-push hook (quick or full), **When** the developer pushes and
   the audit finds drift, **Then** the push is stopped and the report is shown.
5. **Given** the full pre-push hook, **When** the developer pushes, **Then** the project's tests run
   first and the audit uses their fresh results.

---

### User Story 3 - Know what a new version may change (Priority: P2)

Before upgrading, a user reads the versioning policy and the release notes to learn whether the new
version can turn a passing audit into a failing one, and how to migrate.

**Why this priority**: Aprumo is a gate in other projects' CI. An upgrade that silently starts
failing their builds would make them pin old versions forever or drop Aprumo.

**Independent Test**: Read the policy and classify three example changes (a renamed configuration
key, a new rule shipped off by default, a new optional field in the JSON report); the policy gives
one unambiguous answer for each.

**Acceptance Scenarios**:

1. **Given** the versioning policy, **When** a change renames a configuration key, changes a link
   convention, changes how a test is matched to its results, turns a rule on by default, changes
   an exit code or removes a JSON report field, **Then** the policy classifies it as breaking.
2. **Given** a release that contains a breaking change, **When** a user reads its notes, **Then**
   the notes have a breaking-changes section that states each change and how to migrate.
3. **Given** the version number of a breaking release, **When** a user compares it with the
   previous one, **Then** the number shows the break as the policy says (before `1.0.0`, the
   minor number increases; from `1.0.0` on, the major number does).
4. **Given** a release that adds a new rule, **When** a user reads its notes and the README's rule
   table, **Then** the rule is listed as off by default, with how to turn it on.
5. **Given** a published version found to have a serious defect, **When** a user opens its release
   page or its changelog entry, **Then** both are marked `[YANKED]` and point to the version that
   fixes it, and its files can still be downloaded.

---

### User Story 4 - Version shown by builds that do not come from a release (Priority: P3)

A Go developer installs Aprumo with the Go tool at a version tag instead of downloading a binary;
`aprumo version` still prints that version. A local build of a checkout shows a development
version, so it is never mistaken for a release.

**Why this priority**: optional install path; Go developers expect it, and it costs little, but
the downloaded binaries are the supported route.

**Independent Test**: Install Aprumo with the Go tool at a published tag; `aprumo version` prints
that tag's version, not a development version.

**Acceptance Scenarios**:

1. **Given** Aprumo installed with the Go tool at `v0.1.0`, **When** the user runs
   `aprumo version`, **Then** it prints `aprumo 0.1.0`.
2. **Given** Aprumo built from a local checkout with commits after `v0.1.0`, or at `v0.1.0`
   with uncommitted changes, and no version given, **When** the user runs `aprumo version`,
   **Then** it prints `aprumo 0.1.1-dev`.
3. **Given** Aprumo built from source with no Git information, **When** the user runs
   `aprumo version`, **Then** it prints `aprumo 0.0.0-dev`.

---

### Edge Cases

- A stable tag (for example `v0.1.0`) points at a commit that is not on `main`: no release is
  published. A pre-release tag (for example `v0.1.0-rc.1`) on a feature branch is published as a
  pre-release once the checks pass.
- The tag has a pre-release suffix (`-rc.1`, `-beta.2`): the release is a pre-release; its notes
  entry uses the full version (`0.1.0-rc.1`), or the entry of the version it prepares (`0.1.0`)
  when there is none for the suffix.
- The build fails for one platform only: nothing is published (no partial release).
- The release step itself fails after some files were uploaded: the run fails and the incomplete
  release is left as a draft, never as a published release. The maintainer deletes that draft
  before running the release again; deleting a draft does not touch any published file (RO-007,
  RO-008).
- A tag is moved or deleted and re-created after its release was published, even onto a different
  commit: the published release and its files do not change, and the new run fails because the
  version is already published (RO-008). The versioning policy forbids moving release tags.
- A stable version lower than the latest is tagged later (for example `v0.1.2` after `v0.2.0`):
  maintenance series are not supported, since stable releases come only from `main`; if such a
  release is published, "latest" does not change (RO-024).
- Two version tags are pushed at about the same time: their release runs happen one after the
  other, and "latest" always points at the highest stable version by SemVer order; with three or
  more tags at once, a waiting run can be cancelled and must be run again (RO-023).
- Pre-release order follows SemVer precedence: `-rc.10` comes after `-rc.2`, because numeric
  identifiers compare as numbers. This order is the one RO-024 uses for "latest"; pre-release notes
  use RO-010's fallback, which does not depend on order.
- A user's system is not one of the six supported (for example 32-bit Windows): the README says
  which systems are supported and that others must build from source.
- The checksums file is missing or does not list the downloaded file: the documented verification
  fails.
- GitHub cannot be reached, or a download is cut short: the documented install commands and CI
  step stop with an error, and a truncated file fails the checksum check, so no partial binary is
  used.
- A CI job runs on an arm64 or a macOS runner: the README's CI step is written for Ubuntu and
  Windows on x64 and says which values to change (system and processor) for other runners.
- A user asks for "latest" in CI: the README recommends pinning a version and explains why (a new
  version may add findings); "latest" is documented only for trying Aprumo on a machine.
- Git for Windows runs hooks with its own shell: the documented hook works there as well as on
  Linux and macOS.
- A published version turns out to have a serious defect: it stays downloadable, so pinned CI jobs
  keep working, and is marked as yanked with a pointer to the fixed version (RO-020).
- The `version` output is used by scripts: it stays one line, `aprumo <version>`.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `aprumo version` MUST print exactly one line, `aprumo <version>`, where `<version>`
  is the release version without the leading `v` (for example `0.1.0` or `0.1.0-rc.1`), and MUST
  exit with code 0.
- **FR-002**: The version printed by `aprumo version` MUST be the same one shown in the audit
  report header (text and JSON) of that binary.
- **FR-003**: A binary built by the release process MUST report the version of the tag it was
  built from; a released binary never reports a development version (one ending in `-dev` or
  `.dev`).
- **FR-004**: When no version was set at build time (none given, or the placeholder `dev` that
  the build scripts pass by default) and the Go tool recorded a clean release
  version for the build (installing with the Go tool at a version tag, or building a checkout that
  is exactly at a release tag with no local changes), Aprumo MUST report that version.
- **FR-005**: Any other build MUST report a development version, derived from the release tag the
  Go tool picks for the build's commit (the highest version among the tags the commit descends
  from), as the Go tool recorded it for the build (a
  version with `+` metadata for uncommitted changes, or a pseudo-version for commits after a tag):
  - after a stable release `X.Y.Z`, with commits after it, uncommitted changes, or both, Aprumo
    MUST report the next patch followed by `-dev`: `X.Y.(Z+1)-dev`, for example `0.1.1-dev` after
    `v0.1.0`;
  - after a pre-release, Aprumo MUST report that pre-release followed by `.dev`, for example
    `0.1.0-rc.1.dev` after `v0.1.0-rc.1`;
  - when there is no release tag before the commit, or the Go tool recorded no version from Git,
    Aprumo MUST report `0.0.0-dev`.

  A development version therefore always sorts after the release it started from and before the
  next one (`0.1.0` < `0.1.1-dev` < `0.1.1`; `0.1.0-rc.1` < `0.1.0-rc.1.dev` < `0.1.0-rc.2`).

### Repository Obligations

- **RO-001**: Pushing a tag of the form `v<MAJOR>.<MINOR>.<PATCH>`, optionally followed by a
  pre-release suffix `-<identifiers>` as defined by Semantic Versioning 2.0.0, MUST start the
  release process; other tags MUST NOT publish anything, and the run they start MUST end
  successfully with a notice saying the tag is not a version.
- **RO-002**: Before building, the release process MUST run on the tagged commit the CI workflow
  itself (not a copy of its steps), on Ubuntu and Windows as CI does — today formatting, static
  analysis, the full test suite and Aprumo's self-audit — and MUST stop without publishing if any
  check fails.
- **RO-003**: The release process MUST publish a stable release (no pre-release suffix) only
  when the tagged commit is on the `main` branch. A pre-release MAY be published from a commit on
  any branch, after the same checks (RO-002).
- **RO-004**: A release MUST contain one executable for each supported platform — Windows, Linux
  and macOS, each on amd64 and arm64 — as a plain file with a predictable name
  `aprumo-<os>-<arch>` (`.exe` on Windows), so a download address can be written from the
  version, system and processor alone.
- **RO-004a**: A release MUST also contain, for each supported platform, one archive
  (`.zip` for Windows, `.tar.gz` for Linux and macOS) named `aprumo-<version>-<os>-<arch>`, where
  `<version>` has no leading `v`, that holds that platform's executable, the license and the
  README, both taken from the tagged commit. The archived executable MUST be byte-identical to the
  plain one.
- **RO-005**: A release MUST contain a checksums file listing the SHA-256 digest of every other
  file in the release, in the `sha256sum` output format, so it can be checked with `sha256sum` on
  Linux, `shasum` on macOS and the PowerShell commands the README gives for Windows.
- **RO-006**: A release MUST contain a copy of the license.
- **RO-007**: A release MUST be published whole or not at all: if any build, check or upload
  fails, no published release may contain a partial set of files. A failed run MAY leave an
  unpublished draft. A later run for the same tag that finds that draft MUST fail before
  publishing anything, with a message saying the draft must be deleted before the release is run
  again.
- **RO-008**: Published release files MUST NOT be replaced or deleted by the release process; a
  run for a version that is already published MUST fail, and so MUST a run that finds a draft for
  it (RO-007).
- **RO-009**: A release whose tag has a pre-release suffix MUST be marked as a pre-release.
- **RO-010**: Each release MUST carry release notes taken from that version's entry in
  `CHANGELOG.md` at the repository root; a pre-release with no entry of its own uses the entry of
  the version it prepares (`0.1.0-rc.1` uses `0.1.0`). A release with no matching entry MUST NOT be
  published. The changelog follows the Keep a Changelog format: one section per version with its
  date, an "Unreleased" section, and the standard change groups (Added, Changed, Deprecated,
  Removed, Fixed, Security) plus a "Breaking" group, which is Aprumo's addition for RO-011. Every
  pull request that changes the public contract (RO-013), fixes a defect, or changes the README MUST
  add a line under "Unreleased"; this is checked in pull request review, not by automation. To cut a
  release, the maintainer turns "Unreleased" into the version's section (`## [0.1.0] - <date>`)
  before pushing the tag. The changelog is in English only; it is a release record, not one of the
  documents that need a pt-BR reading copy.
- **RO-011**: Release notes for a version with breaking changes (as defined in RO-014) MUST list
  them in a separate section, each with its migration steps.
- **RO-012**: Building the same tag twice with the same toolchain version MUST produce
  byte-identical executables, and the toolchain version used MUST be recorded in the release
  notes. The build MUST use only the module versions recorded in `go.mod` and `go.sum`, checked by
  the Go tool, and MUST NOT update any dependency during the run.
- **RO-013**: The repository MUST publish a versioning policy (with its pt-BR reading copy) that
  follows Semantic Versioning 2.0.0, states that before `1.0.0` a breaking change increases the
  minor number and from `1.0.0` on the major number, and defines Aprumo's public contract as: the
  command line (commands, flags, exit codes), the configuration file, the link conventions of each
  language, how results are matched to tests, the rule set and what each rule reports, and the
  JSON report schema. The policy MUST also state that:
    - a patch release only fixes defects. A fix that brings behavior back in line with the spec or
    a published contract is a patch even when it makes an unchanged repository fail: when it can
    add findings, its notes MUST say "may add findings"; when it makes input that the contract
    already called invalid stop with exit code 2, its notes MUST say "may stop with exit 2"; both
    in the Fixed group. A change that rejects input the contract called valid is breaking;
  - a minor release adds things without breaking the contract: opt-in rules, new languages, new
    optional JSON fields;
    - the JSON report's `schemaVersion`, defined by spec 001's report contract, keeps that meaning:
    it is independent of the program version and changes only with a breaking change to the JSON
    report;
    - something that will be removed from the public contract SHOULD be announced as Deprecated in
    the notes of an earlier release; from `1.0.0` on, this announcement MUST precede the removal
    by at least one release. The release notes are the only required place for the announcement;
    - release tags are never moved or reused, and are pushed one at a time (RO-023). This is a
    process rule for the maintainer; protecting `v*` tags in the repository settings is
    recommended to enforce the first part.
- **RO-014**: The versioning policy MUST define a breaking change as any change to the public
  contract that can make an existing, unchanged repository go from passing the audit to failing
  it, from running to not running (exit code 2), or that removes or renames something a script may
  read (a JSON report field, a command, a flag, an exit code). A new rule therefore ships off by
  default (opt-in) in a minor release; turning a rule on by default later is breaking. A defect
  fix that RO-013 classifies as a patch does not change the public contract and is not breaking,
  even when it makes an unchanged repository fail.
  Adding a new optional JSON field or support for a new language is not breaking.
- **RO-015**: The README and its pt-BR copy MUST document installation of a pinned version from
  the releases: on Windows (PowerShell), on Linux and on macOS, including verification against the
  checksums file and the list of supported systems. The install section MUST come right after
  the README's opening description. It MUST:
  - install without administrator rights by default: into `~/.local/bin` on Linux and macOS (with
    how to add it to the `PATH` if it is not there), with `/usr/local/bin` and `sudo` shown as an
    alternative, and into a folder of the user on Windows, with the command that adds that folder
    to the user's `PATH`;
    - name `https://github.com/rafaelltlins/aprumo/releases` as the only official download address,
    and say in two sentences what the checksum check protects against (a corrupted or altered
    download) and what it does not (a compromised release);
  - stop with an error when GitHub cannot be reached or a download is incomplete, before the
    binary is made executable or put on the path; a file left on disk is never used. Downloads go
    to a temporary folder and replace the installed binary only after the check passes, so a
    failed upgrade leaves the previous version working. A failed
    checksum check MUST name the file and say to download it again and, if it fails again, to
    open an issue;
  - say how to upgrade (repeat the install with the new version, which replaces the binary) and
    how to remove Aprumo (delete the binary and, on Windows, its folder and its `PATH` entry);
  - say to run `aprumo version` after installing, and that a different version means another
    `aprumo` comes first on the `PATH` (for example one installed with the Go tool);
  - say that where GitHub is blocked or a proxy is needed, the two files can be downloaded by
    other means and then checked with the verification command, which the README also shows on its
    own; proxy setup is out of scope.
- **RO-016**: The README and its pt-BR copy MUST give a copyable CI step for GitHub Actions that
  installs a pinned version on Ubuntu and on Windows runners, and recommend pinning over "latest"
  with the reason. The step MUST download the pinned binary, verify it against the checksums
    file and put it on the job's path, without any third-party action or tool beyond what the runner
  provides, and MUST fail when the download fails. The README MUST say which values to change to
  use the step on arm64 or macOS runners, and the documented steps MUST fail with a message
  naming the runner system and processor when none of them applies (another system, or a
  processor other than x64), instead of leaving the audit step to fail
  with "command not found". The README MUST also say that test results must be produced before
  the audit step, where Aprumo's configuration looks for them; that moving to a new version means
  changing one value; and that CI and developers' machines should use the same version. CI
  systems other than GitHub Actions are out of scope: the README says to use the machine commands
  for Linux or Windows in a script step there.
- **RO-017**: The README and its pt-BR copy MUST give two copyable pre-push Git hooks, written as
  POSIX `sh` scripts (the shell Git runs hooks with on Windows, Linux and macOS), that need `aprumo`
  on the `PATH` and stop the push when `aprumo audit` exits non-zero: a quick one that audits the
  test results already on disk, and a full one that first runs the project's tests to produce fresh
  results (showing the .NET and the Go test commands) and stops the push if the tests fail, before
  the audit runs. Before running the tests, the full hook MUST delete only the result files
  (`*.trx`, `*.xml`, `*.json`) in the results folder it writes to, never the folder or other files.
  The README MUST recommend configuring Aprumo to read results only from that folder
  (`tests.results`), and say that with the default configuration, which reads every `*.trx` in the
  repository, older result files elsewhere may still be read. The README MUST explain the trade-off
  (speed against possibly stale results), recommend the quick hook for daily work, and state that CI
  runs the full check and is the enforcing gate (Constitution, Principle III). It MUST also say:
  - how to make the hook executable on Linux and macOS, and that the file must use LF line
    endings, with a command to check this on Windows;
  - that when a `pre-push` hook already exists (for example Git LFS's), the Aprumo line is added
    at its end instead of replacing it;
  - that Git runs the hook from the repository root, also when the push starts in a subfolder;
  - how to skip the hook once (`git push --no-verify`), and that CI still runs the check.
- **RO-017a**: In the pt-BR README, every command and snippet of the install section MUST be
  identical to the English one, including the messages inside them, which stay in English; only
  the prose is translated.
- **RO-018**: The README and its pt-BR copy MAY document installing with the Go tool at a version
  tag, stating that the downloaded binaries are the supported route.
- **RO-019**: The versioning policy MUST require that every opt-in rule be announced in the
  release notes of the version that adds it and listed in the README's rule table with whether it
  is on or off by default, and that a user can turn it on through configuration. The mechanism
  for turning rules on is defined by the first feature that adds an opt-in rule.
- **RO-020**: When the maintainer judges that a published version has a serious defect (for
  example a wrong verdict, a crash on valid input, or a security problem), it MUST NOT be deleted
  or have its files replaced. Instead, in this order: the fix MUST first be published as a new
  version (normally the next patch); then ` [YANKED]` MUST be appended to the defective release's
  title, its notes MUST gain a notice naming the defect and the version that fixes it, and its
  `CHANGELOG.md` entry MUST be marked `[YANKED]`. The same procedure applies to pre-releases.
  Exception: for a security problem that users must stop using at once, the yank MAY come before
  the fix, with a notice saying to stop using the version and that a fix is coming; the notice is
  updated to name the fix when it is published. A published file found not to match what its
  tag builds (SC-006) is a serious defect handled by this procedure. The
  versioning policy MUST describe this procedure.
- **RO-021**: In the release process, permission to write to the repository MUST be given only to
  the publishing job, and only as `contents: write` (no other permission); every other job MUST run
  with read-only access to contents. The release MUST use only the token GitHub creates for the
  run, never a personal token stored as a secret.
- **RO-022**: The release process MUST NOT use any third-party automation other than
  `actions/checkout` and `actions/setup-go`, and both MUST be pinned to a full commit hash (with
  the version in a comment) in the release workflow and in the CI workflow it runs (RO-002).
  Building, packaging and publishing MUST use the project's own scripts and the tools GitHub's
  runners provide.
- **RO-023**: Release runs MUST run one at a time: a run started while another is in progress waits
  for it. GitHub keeps only one waiting run, so when a third tag is pushed while one run is in
  progress and another is waiting, the waiting run is cancelled; it had not started, so it publishes
  nothing and leaves no draft, and the maintainer runs it again. The versioning policy says to push
  release tags one at a time.
- **RO-024**: "Latest" MUST always be the highest stable version, by SemVer order, that is not
  yanked. A pre-release, a stable release lower than the current latest, or a yanked release never
  becomes latest. When the yanked release was latest, its fix, published first (RO-020), is
  latest; when a security yank comes before the fix, latest MUST be moved to the highest stable
  version that is not yanked. Yanking any other release leaves latest unchanged.
- **RO-025**: The repository MUST have a `SECURITY.md` that says how to report a security problem
  privately, using GitHub's private vulnerability reporting, which MUST be turned on. The README
  MUST link it.

### Key Entities

- **Release**: one published version of Aprumo, named by its tag (`vX.Y.Z[-pre]`); holds 14
  files (six executables, six archives, a checksums file and the license) and release notes;
  stable or pre-release; its files are never modified once published, and only its title and
  notes may change, to add a yank notice (RO-020).
- **Changelog entry**: the section of `CHANGELOG.md` for one version; the single
  source of that release's notes, with a breaking-changes section when there are any.
- **Versioning policy**: the document that defines the public contract, what counts as breaking,
  and how version numbers move.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The durations of the release run's jobs, as GitHub shows them on the run's page,
  add up to under 15 minutes (time a job waits in GitHub's runner queue is not part of a job's
  duration), and the release becomes public with no manual step after the tag push.
- **SC-002**: A developer on a clean Windows, Linux or macOS machine with internet access and no
  Go toolchain goes from opening the README's install section to running `aprumo version` on a
  pinned, checksum-verified binary in under 5 minutes, including putting it on the `PATH` and
  opening a new terminal where needed.
- **SC-003**: The documented CI step installs a pinned version in under 30 seconds on both Ubuntu
  and Windows runners.
- **SC-004**: 6 of 6 supported platforms have an executable and an archive in every release, and
  100% of the files in a release are listed in its checksums file.
- **SC-005**: 0 releases are published from a commit whose checks fail, or with a missing platform
  binary or missing notes.
- **SC-006**: Rebuilding a published tag yields the same SHA-256 digests as the published
  checksums file for all 6 executables.
- **SC-007**: The versioning policy classifies at least 10 example changes, covering each part of
  the public contract (RO-013) and including at least 2 patch-level, 2 minor-level and 2 breaking
  changes, and for 100% of them a reader can tell from the policy alone which kind the change is.

## Clarifications

### Session 2026-12-14

- Q: Does a new audit rule that is on by default count as a breaking change? → A: New rules ship
  off by default (opt-in) in a minor release; turning a rule on by default later is a breaking
  change. Users learn about new rules from the release notes and the README's rule table, and
  turn them on through configuration; once on, a rule checks the whole repository as it is now,
  so no separate "retroactive" run is needed (RO-014, RO-019).
- Q: How should another project's CI install Aprumo? → A: With a copyable step in the README that
  downloads the pinned binary, verifies its checksum and puts it on the path (RO-016). A dedicated
  GitHub Action that installs Aprumo is a later feature, recorded in the roadmap.
- Q: Should the documented pre-push hook run the project's tests before auditing, or audit the
  results already on disk? → A: Both variants are documented; the quick one (existing results) is
  recommended for daily work, and CI runs the full check as the enforcing gate (RO-017).
- Q: Are executables published as plain files or as archives? → A: Both: a plain executable and
  an archive (`.zip` on Windows, `.tar.gz` elsewhere, with the license and README) per platform;
  the documented install uses the plain executables (RO-004, RO-004a).
- Q: Can a release be published from a tag on a commit that is not on `main`? → A: Stable
  releases only from `main`; pre-releases from any branch, after the same checks (RO-003).
- Q: What format does the changelog use, and does it need a pt-BR copy? → A: `CHANGELOG.md` in
  the Keep a Changelog format, in English only (RO-010).
- Q: What happens to a published version that has a serious defect? → A: It stays downloadable;
  its release title and notes get a notice pointing to the fix, its changelog entry is marked
    `[YANKED]`, and the fix ships as a new patch version (RO-020).
- Q: What version does a local build report? → A: A development version derived from the version
  Go records from Git: the next patch plus `-dev` after a stable release (`0.1.1-dev`, also for
  `v0.1.0` with uncommitted changes), or the pre-release plus `.dev` (`0.1.0-rc.1.dev`);
  `0.0.0-dev` when Go recorded none; a clean checkout exactly at a release tag reports that
  release (FR-004, FR-005).
- Q: Is fixing a defect that made Aprumo miss drift a breaking change, since it can add findings?
  → A: No, it is a patch, marked "may add findings" in the notes (RO-013).
- Q: Is a fix that makes input the contract already called invalid stop with exit code 2 a
  breaking change? → A: No, it is a patch marked "may stop with exit 2"; rejecting input the
  contract called valid is breaking (RO-013).
- Q: May a new opt-in rule ship in a patch release? → A: No, only in a minor release (RO-014).
- Q: Where does the documented install put Aprumo on Linux and macOS? → A: In `~/.local/bin`,
  without administrator rights; `/usr/local/bin` with `sudo` is shown as an alternative (RO-015).
- Q: Are CI systems other than GitHub Actions covered? → A: No; the README says to use the
  machine commands in a script step there (RO-016).
- Q: May a pre-release be published from unreviewed code on any branch? → A: Yes, as an accepted
  risk: only the maintainer pushes tags and pre-releases never become latest.
- Q: Are GitHub's immutable releases used? → A: Yes, if they still allow editing title and notes
  for a yank; otherwise RO-008 is kept by process.
- Q: Is build provenance (attestations) in scope? → A: No; it joins signing on the roadmap.
- Q: How are the actions used by the release process pinned? → A: By full commit hash, with the
  version in a comment, in both the release workflow and the CI workflow it runs (RO-022).
- Q: Must removals from the public contract be announced first? → A: Announcing them as
  Deprecated in an earlier release is recommended before `1.0.0` and required from `1.0.0` on
  (RO-013).

## Assumptions

- The first release is `v0.1.0`; while the version is below `1.0.0`, the public contract may still
  change, but every breaking change is announced in the notes as RO-011 requires.
- The documented install uses the plain executables, so installing is one download and one
  checksum check; the archives serve users and tools that expect a packaged download.
- The maintainer's GitHub account uses two-factor authentication; whoever holds it can push tags
  and publish.
- A pre-release can be published from any branch, including code not yet reviewed in a pull
  request. This is an accepted risk: only the maintainer pushes tags, and a pre-release never
  becomes latest and is never recommended for CI.
- GitHub's setting that makes published releases immutable (files and tag locked) is turned on if
  it still lets the maintainer edit a release's title and notes, which the yank needs (RO-020);
  otherwise RO-008 and the rule that tags never move are kept by process.
- The Go toolchain the release uses is the version pinned in `go.mod`, downloaded by
  `actions/setup-go` and checked by the Go tool; it is trusted on the same terms as GitHub's
  runners.
- Only the maintainer can push tags to the repository. The versioning policy recommends a
  repository rule that protects `v*` tags from being moved or deleted; until the maintainer
  applies it, the rule that tags are never moved (RO-013) is kept by process alone, and a moved
  tag is an accepted risk (RO-008 still keeps published files unchanged).
- Checksums protect against a download that was corrupted or altered on its way (a broken
  transfer, a tampered mirror or cache). They do not protect against a compromised release, since
  the checksums file is published next to the files; signing and build provenance (attestations)
  are out of scope (see [docs/roadmap.md](../../docs/roadmap.md)).
- The release runs on GitHub-hosted Ubuntu and Windows runners, which provide `gh`, `zip`, `tar`,
  `sha256sum`, `curl` and PowerShell. If one is missing, the run fails without publishing; a
  draft can be left only when the failure comes after the publishing job created it (RO-007).
- The documented verification needs `sha256sum` from GNU coreutils 8.25 or later (Ubuntu 18.04
  and later), the `shasum` of macOS 12 or later, or PowerShell 5.1 or 7 on Windows; GitHub's
  runners meet all three.
- Local development versions (FR-005) rely on the Go tool recording a version from Git in every
  build, which Go does from version 1.24 on; Aprumo requires Go 1.27. This concerns building only:
  the built executable still needs no runtime (Constitution, Technical Constraints).

- The changelog's first released entry is written for `v0.1.0`.
- Package managers (winget, Homebrew, Scoop), code signing and notarization, container images, a
  dedicated GitHub Action for installing Aprumo and the Spec Kit extension are out of scope (see
  [docs/roadmap.md](../../docs/roadmap.md)). Users on macOS may need to allow an unsigned binary;
  the README says how.
- Aprumo's audit behavior, configuration and report formats do not change in this feature; the
  only program change is how the version is reported (FR-001 to FR-005).
