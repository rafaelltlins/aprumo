# Quickstart: Validating Release Distribution

Runnable checks that prove the feature works. Contracts: [release](contracts/release.md),
[version](contracts/version.md), [install](contracts/install.md). Commands use PowerShell 7 on
Windows unless marked `sh`.

## Prerequisites

- Go (the version pinned in `go.mod`), Git, the GitHub CLI signed in as the maintainer.
- A clean checkout of branch `003-release-distribution`.

## 1. Unit and repository checks

```powershell
gofmt -l .            # prints nothing
go vet ./...
go test ./...         # includes FR-001..FR-005 tests and tools/releasenotes tests
```

Expected: all pass. Then the self-audit, as CI runs it:

```powershell
New-Item -ItemType Directory -Force TestResults | Out-Null
go test -json ./... > TestResults/go-test.json
go run ./cmd/aprumo audit     # Result: no findings
```

## 2. Version reporting (FR-001 to FR-005)

```powershell
go build -o bin/aprumo.exe ./cmd/aprumo; bin/aprumo.exe version      # aprumo 0.0.0-dev (no tag yet)
                                                                       # or aprumo <next patch>-dev
go build -ldflags "-X main.version=0.1.0-rc.1" -o bin/aprumo.exe ./cmd/aprumo
bin/aprumo.exe version                                                 # aprumo 0.1.0-rc.1
bin/aprumo.exe audit testdata/fixtures/go-clean | Select-Object -First 1   # Aprumo 0.1.0-rc.1 — …
```

## 3. Local packaging dry run (RO-004 to RO-006, RO-012)

```sh
scripts/build.sh 0.1.0-rc.1 && scripts/package.sh 0.1.0-rc.1
ls dist                         # 6 executables, 6 archives, LICENSE, SHA256SUMS
(cd dist && sha256sum -c SHA256SUMS)
mkdir -p /tmp/a && cp dist/aprumo-* /tmp/a && scripts/build.sh 0.1.0-rc.1
for f in /tmp/a/aprumo-*; do cmp "$f" "dist/$(basename "$f")"; done   # no output: reproducible
```

## 4. Release notes extraction (RO-010)

```powershell
go run ./tools/releasenotes 0.1.0 CHANGELOG.md        # prints the 0.1.0 section
go run ./tools/releasenotes 0.1.0-rc.1 CHANGELOG.md   # same section (falls back to 0.1.0)
go run ./tools/releasenotes 9.9.9 CHANGELOG.md        # error, exit 1
```

## 5. Pre-release from this branch (RO-001 to RO-009, RO-012; SC-001, SC-004)

With a `## [0.1.0]` section in `CHANGELOG.md` committed and pushed:

```powershell
git tag v0.1.0-rc.1; git push origin v0.1.0-rc.1
gh run watch          # the release workflow
gh release view v0.1.0-rc.1
```

Expected: the checks ran on Ubuntu and Windows; the release is a pre-release (not "latest") with
14 assets; its notes are the 0.1.0 section plus the toolchain footer, whose Go version equals the
`toolchain` line of `go.mod`; only the publishing job had write permission and no action other
than `actions/checkout` and `actions/setup-go` ran; the publishing job's executables matched the
build job's (its log shows the comparison); the run took under 15 min from its first job
starting (queue time not counted).

## 6. Negative runs (RO-001, RO-003, RO-008, RO-010)

| Action | Expected |
|---|---|
| Push tag `test-tag` | Workflow ends with a notice; no release |
| Push tag `v0.0.1` on a commit of this branch (not on `main`) | Run fails before building: not on `main`; no release |
| Push tag `v0.1.0-rc.2` with `CHANGELOG.md` lacking 0.1.0 and 0.1.0-rc.2 sections (on a throwaway commit) | Run fails: notes missing; no release |
| Re-run the workflow for `v0.1.0-rc.1` | Run fails: release exists; assets unchanged |
| Push `v0.1.0-rc.4` and `v0.1.0-rc.5` together | The second run waits for the first (RO-023); neither becomes "latest" |
| Make the publish step fail once (for example, push `v0.1.0-rc.3` with a temporarily invalid notes footer) | Run fails; at most a draft exists; a new run fails before publishing and says to delete the draft; after `gh release delete v0.1.0-rc.3` a new run succeeds |

Delete the throwaway tags afterwards (`git push origin :refs/tags/<tag>`).

## 7. Install from the release (RO-015, RO-016; SC-002, SC-003)

- On Windows and on Linux (or WSL), follow the README's install section for `0.1.0-rc.1` in a new
  shell: `aprumo version` prints `aprumo 0.1.0-rc.1`; time it (under 5 min).
- Corrupt check: change one byte of the downloaded file and run the verification again; it fails,
  names the file and says to download again, and nothing is moved or made executable.
- Failed upgrade: with `0.1.0-rc.1` installed, run the install for a version that does not exist;
  it fails and `aprumo version` still prints `aprumo 0.1.0-rc.1`, on Windows and on Linux.
- Linux: the install works without `sudo` into `~/.local/bin`; Windows: after the PATH line and a
  new terminal, `aprumo version` works by name. Repeating the install with another version
  replaces the binary.
- CI: a scratch workflow on a branch with the README's two install steps and `aprumo version`
  passes on `ubuntu-latest` and `windows-latest`; each install step takes under 30 s.
- macOS: the same scratch workflow runs the README's Linux/macOS machine commands on
  `macos-latest` (arm64) with `os=darwin arch=arm64`; `aprumo version` prints the pinned version.
  The README's CI steps on `macos-latest` unchanged fail in the first step with a message naming
  macOS.
- Compare the install sections of `README.md` and `README.pt-BR.md`: every code block is
  identical (RO-017a).

## 8. Hooks (RO-017)

In a copy of `testdata/fixtures/go-drift` made into a Git repository with a local bare remote,
install the quick hook and push: the push is refused and the report is shown. Repeat with
`go-clean`: the push succeeds. Repeat the drift case with the full hook (Go variant), with an old
results file left in `TestResults/`: it is deleted before the tests run. Save the hook with CRLF line endings: on Linux or macOS the push fails (Git for Windows tolerates
it), and the README's check and fix commands find and fix it. With an
existing hook that prints a line, add the Aprumo line at its end: both run.

## 9. Go install (FR-004, RO-018)

After the pre-release exists:

```powershell
go install github.com/rafaelltlins/aprumo/cmd/aprumo@v0.1.0-rc.1
aprumo version      # aprumo 0.1.0-rc.1
```

## 10. Cross-machine reproducibility (SC-006)

On Windows, `scripts/build.ps1 -Version 0.1.0-rc.1` with the Go version named in the release
notes; the SHA-256 of each executable equals the line in the release's `SHA256SUMS`.

## 11. Documents (RO-010, RO-011, RO-013, RO-014, RO-019, RO-020; SC-007)

Read `docs/versioning.md`: it classifies at least 10 examples covering every part of the public
contract, and each can be classified without other sources; it covers patch/minor/major,
"may add findings" fixes, deprecation, `schemaVersion`, tag rules and yanking. Check the pt-BR
copy matches; check the README links the policy and the changelog and lists rules with their
default; check `CHANGELOG.md` has an `Unreleased` section and the `0.1.0` section.

## Verification map

Each repository obligation and where it is checked:

| Obligation | Checked in |
|---|---|
| RO-001 tag grammar | §5, §6 (`test-tag`) |
| RO-002 CI checks first | §5 (checks ran on both systems) |
| RO-003 stable only from `main` | §6 (`v0.0.1` off `main`) |
| RO-004, RO-004a, RO-005, RO-006 assets | §3 (dry run), §5 (14 assets) |
| RO-007 whole or nothing | §6 (failed publish leaves a draft) |
| RO-008 immutable | §6 (re-run) |
| RO-009 pre-release flag | §5 |
| RO-010, RO-011 notes | §4, §5, §11 |
| RO-012 reproducible | §3, §10 |
| RO-013, RO-014, RO-019, RO-020 policy | §11 |
| RO-015, RO-016 install docs | §7 |
| RO-017, RO-017a hooks, pt-BR snippets | §7, §8 |
| RO-018 go install | §9 |
| RO-021, RO-022 least privilege, no extra actions | §5: `grep -n "permissions:\|contents:\|uses:" .github/workflows/release.yml .github/workflows/ci.yml` shows `contents: write` only on the publishing job and only `actions/checkout` and `actions/setup-go`, each at a 40-character commit hash |
| RO-023 one run at a time | §6 (two tags together) |
| RO-025 security reporting | §11: `SECURITY.md` exists, the README links it, and the repository's Security tab offers "Report a vulnerability" |
| RO-024 "latest" | §5 (pre-release not latest), §6 |
