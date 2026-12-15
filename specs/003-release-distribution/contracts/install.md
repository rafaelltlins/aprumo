# Contract: Installing Aprumo

What the README (and its pt-BR copy) gives users to install a pinned version and run it in CI and
in a Git hook (RO-015 to RO-018). The snippets below are the reference; the README may reword the
prose around them but keeps their behavior, and the pt-BR README keeps every command identical
(RO-017a). `0.1.0` stands for the pinned version. The install section comes right after the
README's opening description.

## On a machine

Download Aprumo only from `https://github.com/rafaelltlins/aprumo/releases`. The checksum check
catches a download that was corrupted or altered on its way; it does not protect against a
compromised release, since `SHA256SUMS` is published next to the files.

Supported systems: Windows, Linux and macOS on amd64 (x86-64) and arm64. Others build from source
(`scripts/build.sh` or `scripts/build.ps1`).

**Linux / macOS** (`sh`; pick the right `os`/`arch`; no administrator rights needed):

```sh
version=0.1.0; os=linux; arch=amd64            # os: linux | darwin; arch: amd64 | arm64
sum="sha256sum"                                # macOS: sum="shasum -a 256"
base=https://github.com/rafaelltlins/aprumo/releases/download/v$version
dir="$HOME/.local/bin"; mkdir -p "$dir"; cd "$(mktemp -d)"
curl -fsSLO "$base/aprumo-$os-$arch" -O "$base/SHA256SUMS" &&
  $sum -c --ignore-missing SHA256SUMS &&
  chmod +x "aprumo-$os-$arch" && mv "aprumo-$os-$arch" "$dir/aprumo" &&
  echo "installed $dir/aprumo" ||
  echo "install failed: download again; if the checksum fails again, open an issue" >&2
case ":$PATH:" in *":$dir:"*) ;; *) echo "add $dir to PATH in your shell profile" ;; esac
aprumo version
```

Every step is chained, so nothing is made executable or moved when a download or the checksum
check fails, even when the lines are pasted one by one. To install for all users instead, use
`dir=/usr/local/bin` and `sudo mv`.

**Windows** (PowerShell 5.1 or 7; installs for the current user):

```powershell
$version = '0.1.0'; $arch = 'amd64'            # amd64 | arm64
$base = "https://github.com/rafaelltlins/aprumo/releases/download/v$version"
$file = "aprumo-windows-$arch.exe"
$dir = "$env:LOCALAPPDATA\Programs\aprumo"; New-Item -ItemType Directory -Force $dir | Out-Null
$tmp = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
New-Item -ItemType Directory $tmp | Out-Null
Invoke-WebRequest "$base/$file" -OutFile "$tmp\$file" -UseBasicParsing
Invoke-WebRequest "$base/SHA256SUMS" -OutFile "$tmp\SHA256SUMS" -UseBasicParsing
$expected = (Get-Content "$tmp\SHA256SUMS" | Where-Object { $_ -match "  $([regex]::Escape($file))$" }) -replace ' .*$'
if (-not $expected -or (Get-FileHash "$tmp\$file" -Algorithm SHA256).Hash -ne $expected) {
  throw "checksum mismatch for ${file}: download it again; if it fails again, open an issue"
}
Move-Item -Force "$tmp\$file" "$dir\aprumo.exe"
# once: put the folder on your user PATH, then open a new terminal
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($userPath -split ';') -notcontains $dir) {
  [Environment]::SetEnvironmentVariable('Path', (@($userPath, $dir) -ne '' -join ';'), 'User')
}
& "$dir\aprumo.exe" version
```

- Verification failure (file changed, missing from `SHA256SUMS`, or `SHA256SUMS` missing) stops
  the install, names the file and says what to do next. Both shells download into a temporary
  folder and replace the installed binary only after the check passes, so a failed install or
  upgrade leaves the previous version working (Linux/macOS: the chain stops before `chmod` and
  `mv`; Windows: `throw` stops before `Move-Item`). Messages inside the commands stay in English
  in both READMEs.
- The checksums file is saved and read as text (`-OutFile`, `Get-Content`), so the check does not
  depend on how GitHub labels the file.
- **Check**: run `aprumo version` in a new terminal. A different version means another `aprumo`
  comes first on the `PATH` (for example one installed with `go install` in `~/go/bin`).
- **Upgrade**: run the same commands with the new version; the binary is replaced.
- **Remove**: delete `~/.local/bin/aprumo` (or `/usr/local/bin/aprumo`); on Windows delete
  `%LOCALAPPDATA%\Programs\aprumo` and remove it from the user `PATH`.
- **Blocked network or proxy**: download the binary and `SHA256SUMS` by other means into one
  folder and run only the verification there: `sha256sum -c --ignore-missing SHA256SUMS` (macOS:
  `shasum -a 256 -c --ignore-missing SHA256SUMS`), or on Windows the `$expected`/`Get-FileHash`
  lines above with `$tmp` set to that folder. Configuring a proxy is out of scope.
- macOS: files downloaded with `curl` are not quarantined. A file downloaded with a browser may be
  blocked as unsigned; `xattr -d com.apple.quarantine aprumo` allows it.
- Pin a version. "latest" (`…/releases/latest/download/<file>`) is for trying Aprumo by hand only:
  a new version may add findings.
- Tools: `sha256sum` from GNU coreutils 8.25 or later, `shasum` from macOS 12 or later, PowerShell
  5.1 or 7.
- Optional: `go install github.com/rafaelltlins/aprumo/cmd/aprumo@v0.1.0` (needs Go; the
  downloaded binaries are the supported route).

## In CI (GitHub Actions)

One step per runner system; no third-party action, only tools the runners provide. Use the same
version as developers' machines; moving to a new version means changing `APRUMO_VERSION`.

```yaml
env:
  APRUMO_VERSION: 0.1.0

steps:
  - name: Install Aprumo (unsupported runner)
    if: (runner.os != 'Linux' && runner.os != 'Windows') || runner.arch != 'X64'
    shell: bash
    run: |
      echo "::error::The Aprumo install steps cover Linux and Windows on x64; set the values for $RUNNER_OS $RUNNER_ARCH (see the README)"
      exit 1

  - name: Install Aprumo (Linux)
    if: runner.os == 'Linux' && runner.arch == 'X64'
    shell: bash
    run: |
      base=https://github.com/rafaelltlins/aprumo/releases/download/v$APRUMO_VERSION
      dir="$RUNNER_TEMP/aprumo" && mkdir -p "$dir" && cd "$dir"
      curl -fsSLO "$base/aprumo-linux-amd64" -O "$base/SHA256SUMS"
      sha256sum -c --ignore-missing SHA256SUMS || {
        echo "::error::checksum mismatch for aprumo-linux-amd64: re-run the job; if it fails again, open an issue"
        exit 1
      }
      mv aprumo-linux-amd64 aprumo && chmod +x aprumo
      echo "$dir" >> "$GITHUB_PATH"

  - name: Install Aprumo (Windows)
    if: runner.os == 'Windows' && runner.arch == 'X64'
    shell: pwsh
    run: |
      $base = "https://github.com/rafaelltlins/aprumo/releases/download/v$env:APRUMO_VERSION"
      $dir = Join-Path $env:RUNNER_TEMP 'aprumo'; New-Item -ItemType Directory -Force $dir | Out-Null
      $file = 'aprumo-windows-amd64.exe'
      Invoke-WebRequest "$base/$file" -OutFile "$dir\aprumo.exe"
      Invoke-WebRequest "$base/SHA256SUMS" -OutFile "$dir\SHA256SUMS"
      $expected = (Get-Content "$dir\SHA256SUMS" | Where-Object { $_ -match "  $([regex]::Escape($file))$" }) -replace ' .*$'
      if (-not $expected -or (Get-FileHash "$dir\aprumo.exe" -Algorithm SHA256).Hash -ne $expected) {
        throw "checksum mismatch for ${file}: re-run the job; if it fails again, open an issue"
      }
      Add-Content $env:GITHUB_PATH $dir

  # produce test results where Aprumo looks for them (see the configuration docs):
  #   dotnet test --logger trx            or   go test -json ./... > TestResults/go-test.json
  - name: Aprumo audit
    run: aprumo audit
```

- Test results must exist before the audit step, in the place Aprumo's configuration reads
  (by default every `*.trx`, and JUnit XML and Go JSON under `TestResults`).
- The audit step fails the job on exit 1 (drift) or 2 (could not run).
- No network or a cut download: `curl -f` and `Invoke-WebRequest` fail the step, and a truncated
  file fails the checksum check, so no usable binary is left (RO-015, RO-016).
- Other runners (RO-016): for arm64 runners use `aprumo-linux-arm64` / `aprumo-windows-arm64.exe`;
  for macOS runners use the Linux step with `aprumo-darwin-<arch>` and `shasum -a 256 -c` instead
  of `sha256sum -c`, and change the three `if:` conditions to match. Without those changes the
  first step fails with a message naming the runner system and processor.
- Other CI systems (out of scope): use the machine commands for Linux or Windows in a script
  step.
- `actions/checkout` is the only action the project's own workflow needs before these steps.

## Git pre-push hooks

Save as `.git/hooks/pre-push`. Git runs hooks with `sh` on Windows (Git for Windows), Linux and
macOS, always from the repository root (also when the push starts in a subfolder). Both hooks
need `aprumo` on the `PATH`.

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
rm -f TestResults/*.trx TestResults/*.xml TestResults/*.json   # only old result files
# .NET:
dotnet test --logger trx --results-directory TestResults
# Go:
# mkdir -p TestResults && go test -json ./... > TestResults/go-test.json
exec aprumo audit
```

- **Make it run**: on Linux and macOS, `chmod +x .git/hooks/pre-push`. The file must use LF line
  endings (a `#!/bin/sh` line ending in CRLF fails on Linux and macOS; Git for Windows tolerates
  it, so a hook written on Windows can work there and fail elsewhere); in Git Bash on Windows,
  `file .git/hooks/pre-push` reports "CRLF" when it is wrong and `sed -i 's/\r$//'
  .git/hooks/pre-push` fixes it.
- **A hook already exists** (for example Git LFS's): do not replace it. Add `aprumo audit || exit 1`
  (without `exec`) at its end, before any final `exit 0`.
- In the full hook, a failing test stops the push before the audit runs (`set -e`). Every `.trx`,
  `.xml` and `.json` file directly in `TestResults/` is deleted first, so no other files with
  those extensions belong there; subfolders and other files stay.
- To make sure the audit reads only these fresh results, set in `aprumo.yml`:
  `tests: { results: ["TestResults/*.trx", "TestResults/*.xml", "TestResults/*.json"] }`. With the
  default configuration, which reads every `*.trx` in the repository, older result files in other
  folders (for example a test project's own `TestResults`) may still be read.
- The quick hook can pass with stale results; the full one is as slow as the test suite. CI runs
  the full check and is the gate that cannot be skipped.
- **Skip once**: `git push --no-verify` skips the hook; CI still runs the check.
- Teams that want shared hooks may commit them to a folder and set `git config core.hooksPath`.
