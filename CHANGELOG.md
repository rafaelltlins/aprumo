# Changelog

All notable changes to Aprumo are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html); see the
[versioning policy](docs/versioning.md) for what each kind of release may change.

Change groups: Breaking, Added, Changed, Deprecated, Removed, Fixed, Security. "Breaking" is
Aprumo's addition: each entry there says what breaks and gives the migration steps.

## [Unreleased]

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
