# Contract: Installing Aprumo

What the README (and its pt-BR copy) gives users to install a pinned version and run it in CI and
in a Git hook (RO-015 to RO-018). The snippets below are the reference; the README may reword the
prose around them but keeps their behavior. `0.1.0` stands for the pinned version.

## On a machine

Supported systems: Windows, Linux and macOS on amd64 (x86-64) and arm64. Others build from source
(`scripts/build.sh` or `scripts/build.ps1`).

**Linux / macOS** (`sh`; pick the right `os`/`arch`):

```sh
version=0.1.0; os=linux; arch=amd64            # os: linux | darwin; arch: amd64 | arm64
base=https://github.com/rafaelltlins/aprumo/releases/download/v$version
curl -fsSLO "$base/aprumo-$os-$arch" -O "$base/SHA256SUMS"
sha256sum -c --ignore-missing SHA256SUMS       # macOS: shasum -a 256 -c --ignore-missing SHA256SUMS
chmod +x "aprumo-$os-$arch" && sudo mv "aprumo-$os-$arch" /usr/local/bin/aprumo
aprumo version
```

**Windows** (PowerShell 5.1 or 7):

```powershell
$version = '0.1.0'; $arch = 'amd64'            # amd64 | arm64
$base = "https://github.com/rafaelltlins/aprumo/releases/download/v$version"
$file = "aprumo-windows-$arch.exe"
$dir = "$env:LOCALAPPDATA\Programs\aprumo"; New-Item -ItemType Directory -Force $dir | Out-Null
Invoke-WebRequest "$base/$file" -OutFile "$dir\aprumo.exe"
$sums = (Invoke-WebRequest "$base/SHA256SUMS" -UseBasicParsing).Content
$expected = ($sums -split "`n" | Where-Object { $_ -match "  $([regex]::Escape($file))$" }) -replace ' .*$'
if (-not $expected -or (Get-FileHash "$dir\aprumo.exe" -Algorithm SHA256).Hash -ne $expected) {
  Remove-Item "$dir\aprumo.exe"; throw "checksum mismatch for $file"
}
# add $dir to your user PATH once, then open a new terminal:
& "$dir\aprumo.exe" version
```

- Verification failure (file changed, missing from `SHA256SUMS`, or `SHA256SUMS` missing) stops
  the install and leaves no usable binary (Linux/macOS: `sha256sum -c` exits non-zero before
  `mv`; Windows: the file is removed).
- macOS: files downloaded with `curl` are not quarantined. A file downloaded with a browser may be
  blocked as unsigned; `xattr -d com.apple.quarantine aprumo` allows it.
- Pin a version. "latest" (`…/releases/latest/download/<file>`) is for trying Aprumo by hand only:
  a new version may add findings.
- Optional: `go install github.com/rafaelltlins/aprumo/cmd/aprumo@v0.1.0` (needs Go; the
  downloaded binaries are the supported route).

## In CI (GitHub Actions)

One step per runner system; no third-party action, only tools the runners provide.

```yaml
env:
  APRUMO_VERSION: 0.1.0

steps:
  - name: Install Aprumo (Linux)
    if: runner.os == 'Linux'
    shell: bash
    run: |
      base=https://github.com/rafaelltlins/aprumo/releases/download/v$APRUMO_VERSION
      dir="$RUNNER_TEMP/aprumo" && mkdir -p "$dir" && cd "$dir"
      curl -fsSLO "$base/aprumo-linux-amd64" -O "$base/SHA256SUMS"
      sha256sum -c --ignore-missing SHA256SUMS
      mv aprumo-linux-amd64 aprumo && chmod +x aprumo
      echo "$dir" >> "$GITHUB_PATH"

  - name: Install Aprumo (Windows)
    if: runner.os == 'Windows'
    shell: pwsh
    run: |
      $base = "https://github.com/rafaelltlins/aprumo/releases/download/v$env:APRUMO_VERSION"
      $dir = Join-Path $env:RUNNER_TEMP 'aprumo'; New-Item -ItemType Directory -Force $dir | Out-Null
      $file = 'aprumo-windows-amd64.exe'
      Invoke-WebRequest "$base/$file" -OutFile "$dir\aprumo.exe"
      $sums = (Invoke-WebRequest "$base/SHA256SUMS").Content
      $expected = ($sums -split "`n" | Where-Object { $_ -match "  $([regex]::Escape($file))$" }) -replace ' .*$'
      if (-not $expected -or (Get-FileHash "$dir\aprumo.exe" -Algorithm SHA256).Hash -ne $expected) {
        throw "checksum mismatch for $file"
      }
      Add-Content $env:GITHUB_PATH $dir

  # produce test results first (dotnet test --logger trx, go test -json …), then:
  - name: Aprumo audit
    run: aprumo audit
```

- The audit step fails the job on exit 1 (drift) or 2 (could not run).
- No network or a cut download: `curl -f` and `Invoke-WebRequest` fail the step, and a truncated
  file fails the checksum check, so no usable binary is left (RO-015, RO-016).
- Other runners (RO-016): for arm64 runners use `aprumo-linux-arm64` / `aprumo-windows-arm64.exe`; for
  macOS runners use the Linux step with `aprumo-darwin-<arch>` and `shasum -a 256 -c` instead of
  `sha256sum -c`.
- `actions/checkout` is the only action the project's own workflow needs before these steps.

## Git pre-push hooks

Save as `.git/hooks/pre-push` (executable). Git runs hooks with `sh` on Windows (Git for Windows),
Linux and macOS. Both need `aprumo` on the `PATH`.

**Quick (recommended for daily work)** — audits the test results already on disk:

```sh
#!/bin/sh
# Stops the push when Aprumo finds drift. Uses the latest test results on disk;
# CI runs the full check.
exec aprumo audit
```

**Full** — runs the tests first, so the audit uses fresh results (slower):

```sh
#!/bin/sh
set -e
# .NET:
dotnet test --logger trx --results-directory TestResults
# Go:
# mkdir -p TestResults && go test -json ./... > TestResults/go-test.json
exec aprumo audit
```

- The quick hook can pass with stale results; the full one is as slow as the test suite. CI runs
  the full check and is the gate that cannot be skipped (`git push --no-verify` skips hooks).
- Teams that want shared hooks may commit them to a folder and set `git config core.hooksPath`.
- In the full hook, a failing test stops the push before the audit runs (`set -e`).
