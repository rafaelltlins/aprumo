# Changelog

All notable changes to Aprumo are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html); see the
[versioning policy](docs/versioning.md) for what each kind of release may change.

Change groups: Breaking, Added, Changed, Deprecated, Removed, Fixed, Security. "Breaking" is
Aprumo's addition: each entry there says what breaks and gives the migration steps.

## [Unreleased]

## [0.2.0] - 2026-12-29

### Breaking

- JavaScript and TypeScript test files are now audited. A repository whose test files (named
  `*.test.<ext>` or `*.spec.<ext>`, or under `__tests__`) already contain link text, such as
  `// Spec: 001/FR-003` or a title with `[FR-003]`, may get new findings or stop with exit 2. Other
  repositories keep the same report. To migrate, fix or remove those links, or turn the language off
  in `aprumo.yml`:

  ```yaml
  tests:
    javascript:
      files: []
  ```

### Added

- JavaScript and TypeScript, tested with Node's own runner (20, 22, 24, 26), Vitest (3 to 5) or Jest
  (29 and 30, with `jest-junit`), next to .NET and Go in the same audit. Tests link to requirements
  with a `// Spec: 001/FR-003` comment or `[001/FR-003]` in the title. Tests without links are never
  reported. The
  [conventions](https://github.com/rafaelltlins/aprumo/blob/main/specs/004-javascript-adapter/contracts/conventions.md)
  define links, test files, runner commands and settings.
- `tests.javascript.files` in `aprumo.yml` chooses the test files of both languages.
- A done task without a passing JavaScript or TypeScript test says why a result was not used, for
  example a title that two files repeat.

## [0.1.0] - 2026-12-15

### Added

- Versioned releases on GitHub: executables for Windows, Linux and macOS (amd64 and arm64),
  per-platform archives, a `SHA256SUMS` file and the license, published when a `vX.Y.Z` tag is
  pushed.
- Install instructions in the README: on a machine, as a GitHub Actions step on Ubuntu and
  Windows, and as quick and full pre-push hooks.
- A versioning policy (`docs/versioning.md`) that defines the public contract, breaking changes,
  opt-in rules and how a bad release is withdrawn.
- `aprumo version` reports the release version; other builds report a development version such as
  `0.1.1-dev`.
- `SECURITY.md`: how to report a security problem privately.
