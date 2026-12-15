# Versioning policy

> Portuguese reading copy: [versioning.pt-BR.md](versioning.pt-BR.md). This English file is the
> source of truth.

Aprumo follows [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html). A version is
`MAJOR.MINOR.PATCH`, optionally with a pre-release part (`0.1.0-rc.1`). This page says what each
kind of release may change, so you can decide when to upgrade the version you pin.

## Public contract

These are the parts of Aprumo that your repository, your CI or your scripts may rely on:

1. **Command line**: the commands (`audit`, `version`, `help`), their flags and the exit codes
   (0 no findings, 1 findings, 2 could not run).
2. **Configuration file**: `aprumo.yml`, its keys, their meaning and their defaults.
3. **Link conventions**: how tests link to requirements in each language (`[Trait("Spec", …)]`,
   `// Spec:` lines, …) and how tasks cite requirements (`[FR-NNN]`).
4. **Result matching**: which result files are read and how a result is matched to a test.
5. **Rules**: the set of rules, whether each is on by default, and what each one reports.
6. **JSON report**: the schema of the `--json` report.
7. **Release files**: the names and formats of the files a release publishes
   ([contracts/release.md](../specs/003-release-distribution/contracts/release.md)).

The wording of messages meant for people (the text report, `message` in the JSON report, error
text) is not part of the contract.

## What each release may change

| Release | May contain | Before 1.0.0 | From 1.0.0 |
|---|---|---|---|
| Patch | Defect fixes only | `0.1.0` → `0.1.1` | `1.2.0` → `1.2.1` |
| Minor | Additions that break nothing: opt-in rules, new languages, new flags, new optional JSON fields | `0.1.1` → `0.2.0` | `1.2.1` → `1.3.0` |
| Breaking | Anything that breaks the contract | minor: `0.2.0` → `0.3.0` | major: `1.3.0` → `2.0.0` |

Before `1.0.0`, a breaking change increases the minor number; from `1.0.0` on, the major number.
Read the release notes before moving to a new minor version while Aprumo is below `1.0.0`.

### Breaking changes

A change is **breaking** when it can make an existing, unchanged repository:

- go from passing the audit to failing it;
- go from running to not running (exit code 2); or
- break a script, because something it may read is removed or renamed: a JSON report field, a
  command, a flag or an exit code.

A change that rejects input the contract called valid is breaking.

### Fixes

A patch release only fixes defects. A fix that brings Aprumo back in line with its spec or a
published contract is a patch even when it makes an unchanged repository fail. Such a fix is not
breaking, but its line in the release notes (in the `Fixed` group) says so:

- **"may add findings"**: the fix can add findings that the defect hid;
- **"may stop with exit 2"**: the fix makes Aprumo stop on input that the contract already called
  invalid but that was accepted by mistake.

### New rules are opt-in

A new rule ships **off by default** in a minor release, so upgrading never adds findings from a
rule you did not ask for. Turning a rule on by default later is a breaking change. Every opt-in
rule:

- is announced in the release notes of the version that adds it;
- is listed in the README's rule table, which says whether each rule is on or off by default;
- can be turned on through the configuration file. How rules are turned on is defined by the
  first feature that adds an opt-in rule.

New languages are additions too: a repository that does not use the new language sees no change.

### JSON `schemaVersion`

The JSON report's `schemaVersion` keeps the meaning spec 001's
[report contract](../specs/001-minimal-audit-cli/contracts/report.schema.json) gives it. It is
independent of Aprumo's version and changes only with a breaking change to the JSON report.

### Deprecation

Something that will be removed from the public contract should first be announced as
**Deprecated** in the notes of an earlier release. From `1.0.0` on, that announcement must come at
least one release before the removal. The release notes are the place for the announcement.

### Pre-releases

Pre-releases (`0.1.0-rc.1`, `0.2.0-beta.2`) are for trying a version before it is final. They are
marked as pre-releases on GitHub, never become "latest", and follow the same rules as the version
they prepare.

## Examples

| # | Change | Contract part | Kind |
|---|---|---|---|
| 1 | A test linked with a misspelled attribute name was counted as linked; the fix stops counting it ("may add findings") | Link conventions | Patch |
| 2 | A crash on a valid TRX file is fixed | Result matching | Patch |
| 3 | A config value the contract already called invalid was accepted by mistake; it now stops with exit 2 ("may stop with exit 2") | Configuration | Patch |
| 4 | A typo in a finding's message is fixed | none (messages are not contract) | Patch |
| 5 | A new opt-in rule `spec-without-tasks`, off by default | Rules | Minor |
| 6 | Support for auditing Python tests | Link conventions | Minor |
| 7 | A new optional field `duration` in the JSON report | JSON report | Minor |
| 8 | A new flag `--quiet` | Command line | Minor |
| 9 | The configuration key `tests.results` is renamed | Configuration | Breaking |
| 10 | An existing rule starts reporting a case its spec never covered (for example tests with no link at all), without an opt-in | Rules | Breaking |
| 11 | Exit code 2 becomes 3 for configuration errors | Command line | Breaking |
| 12 | JUnit XML result files are no longer read by default | Result matching | Breaking |
| 13 | The JSON field `subject` is renamed `id` (and `schemaVersion` changes) | JSON report | Breaking |
| 14 | An archive is renamed from `.tar.gz` to `.tar.xz` | Release files | Breaking |
| 15 | A NUnit link written in a form the contract allows stops being read | Link conventions | Breaking |

## Changelog and release notes

[CHANGELOG.md](../CHANGELOG.md) follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Each release's notes are its section of the changelog.

- Every pull request that changes the public contract, fixes a defect or changes the README adds a
  line under `Unreleased`. Reviewers check this; no automation does.
- Groups: `Breaking`, `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, `Security`. Every
  breaking change is listed under `Breaking` with the steps to migrate.
- A pre-release without its own section uses the section of the version it prepares.

## Withdrawing a release (yank)

Published releases are never deleted and their files are never replaced. When the maintainer
judges that a release has a serious defect (a wrong verdict, a crash on valid input, a security
problem, or a published file that does not match what its tag builds), the release is
**yanked**, in this order:

1. The fix is published as a new version, normally the next patch.
2. ` [YANKED]` is appended to the defective release's title on GitHub.
3. Its notes get a notice naming the defect and the version that fixes it.
4. Its `CHANGELOG.md` heading is marked `[YANKED]`.

The files stay downloadable, so pinned installs keep working until you upgrade. Pre-releases are
yanked the same way.

**Security exception**: when users must stop using a version at once, the yank may come before
the fix, with a notice saying to stop using that version and that a fix is coming. The notice is
updated to name the fix when it is published.

**"Latest"** is always the highest stable version that is not yanked. A pre-release, a stable
release lower than the current latest, or a yanked release never becomes latest. When the latest
release is yanked, its fix (published first) is the new latest; after a security yank that comes
before the fix, the maintainer moves latest to the highest stable version that is not yanked
(`gh release edit <tag> --latest`).

## For the maintainer: cutting a release

1. Make sure `main` has every change for the release and CI is green.
2. In a pull request, turn `## [Unreleased]` in `CHANGELOG.md` into `## [X.Y.Z] - YYYY-MM-DD`,
   add an empty `## [Unreleased]` above it, and merge it.
3. From the merged commit on `main`, push the tag: `git tag vX.Y.Z && git push origin vX.Y.Z`.
   Pre-release tags (`vX.Y.Z-rc.N`) may be pushed from any branch.
4. Watch the Release workflow. It publishes the release only when every check, build and upload
   succeeded.

Rules:

- **Tags are never moved or reused.** A wrong release is yanked and fixed with a new version.
  Protecting `v*` tags in the repository's rules is recommended to enforce this.
- **Push release tags one at a time.** Release runs wait for each other, but GitHub keeps only one
  waiting run: with three or more tags at once, a waiting run is cancelled. It publishes nothing;
  run it again.
- **A failed run** leaves at most an invisible draft. The next run for that tag fails and says to
  delete the draft: `gh release delete vX.Y.Z`, then run the release again.
