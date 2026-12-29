# Aprumo

> Portuguese reading copy: [README.pt-BR.md](README.pt-BR.md). This English file is the source of truth.

Aprumo is a deterministic auditor for repositories that use
[GitHub Spec Kit](https://github.com/github/spec-kit). It checks that the spec, the task list, the
tests and the test results stay aligned, and it **fails** when they drift apart. It uses no AI:
the same repository always gives the same report.

Audited languages: .NET (C#, with xUnit, NUnit or MSTest), Go, and
[JavaScript and TypeScript](#javascript-and-typescript) (with Node's own runner, Vitest or Jest). A
repository can mix them; Aprumo detects every language in one run and writes one report.

## Install

Download Aprumo only from the official releases page,
<https://github.com/rafaelltlins/aprumo/releases>. Each release has a `SHA256SUMS` file: checking
a download against it catches a file that was corrupted or altered on its way to you. It does not
protect against a compromised release, since `SHA256SUMS` is published next to the files.

Releases cover Windows, Linux and macOS on amd64 (x86-64) and arm64. On any other system,
[build from source](#build-from-source). Pin a version (`0.2.0` below) and use the same one on
every machine and in CI; the [versioning policy](docs/versioning.md) says what a new version may
change.

### On a machine

**Linux / macOS** (`sh`; set `os` and `arch`; no administrator rights needed):

```sh
version=0.2.0; os=linux; arch=amd64            # os: linux | darwin; arch: amd64 | arm64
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
$version = '0.2.0'; $arch = 'amd64'            # amd64 | arm64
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

Both download into a temporary folder and replace the installed binary only after the check
passes, so a failed install or upgrade leaves the previous version working. When the check fails,
the message names the file: download it again, and open an issue if it fails again.

- **Check**: run `aprumo version` in a new terminal. If it shows another version, a different
  `aprumo` comes first on your `PATH` (for example one installed with `go install` in `~/go/bin`).
- **Upgrade**: run the same commands with the new version; the binary is replaced.
- **Remove**: delete `~/.local/bin/aprumo` (or `/usr/local/bin/aprumo`). On Windows, delete
  `%LOCALAPPDATA%\Programs\aprumo` and remove that folder from your user `PATH`.
- **Blocked network or proxy**: download the binary and `SHA256SUMS` by other means into one
  folder and run only the check there:

  ```sh
  sha256sum -c --ignore-missing SHA256SUMS      # macOS: shasum -a 256 -c --ignore-missing SHA256SUMS
  ```

  On Windows, run the `$expected` and `if` lines above with `$tmp` set to that folder.
  Configuring a proxy is up to you.
- **macOS**: files downloaded with `curl` are not quarantined. A file downloaded with a browser
  may be blocked as unsigned; `xattr -d com.apple.quarantine aprumo` allows it.
- **Pin a version**: `…/releases/latest/download/<file>` is fine for trying Aprumo by hand, but a
  new version may add findings, so pin one for real use.
- **Tools**: `sha256sum` from GNU coreutils 8.25 or later, `shasum` from macOS 12 or later,
  PowerShell 5.1 or 7.
- **With Go** (optional): `go install github.com/rafaelltlins/aprumo/cmd/aprumo@v0.2.0`. The
  downloaded binaries are the supported route.

### In CI (GitHub Actions)

These steps install a pinned version on GitHub's Ubuntu and Windows runners using only tools the
runners provide; no third-party action. To move to a new version, change `APRUMO_VERSION`; keep
it the same as on developers' machines.

```yaml
env:
  APRUMO_VERSION: 0.2.0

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
  #   npx vitest run --reporter=junit --outputFile=TestResults/vitest.xml   (Node and Jest: see the README)
  - name: Aprumo audit
    run: aprumo audit
```

- Run your tests before the audit step, so their results are where Aprumo's
  [configuration](#configuration-optional) reads them (by default every `*.trx`, and JUnit XML and
  Go JSON under `TestResults`).
- The audit step fails the job on exit 1 (drift) or 2 (could not run).
- No network or a cut download fails the install step (`curl -f`, `Invoke-WebRequest`, or the
  checksum check), so no usable binary is left behind.
- **Other runners**: for arm64 runners, use `aprumo-linux-arm64` or `aprumo-windows-arm64.exe`. For
  macOS runners, use the Linux step with `aprumo-darwin-<arch>` and `shasum -a 256 -c` instead of
  `sha256sum -c`. Change the three `if:` conditions to match; until then, the first step fails
  with a message naming the runner's system and processor.
- **Other CI systems**: use the machine commands for Linux or Windows in a script step.
- To keep the JSON report, run `aprumo audit --json aprumo-report.json` and upload the file with
  your usual artifact step.

### Git pre-push hooks

Save one of these as `.git/hooks/pre-push`. Git runs hooks with `sh` on Windows (Git for
Windows), Linux and macOS, always from the repository root, even when you push from a subfolder.
Both need `aprumo` on the `PATH`.

**Quick (recommended for daily work)**: audits the test results already on disk.

```sh
#!/bin/sh
# Stops the push when Aprumo finds drift. Uses the latest test results on disk;
# CI runs the full check.
exec aprumo audit
```

**Full**: runs the tests first, so the audit uses fresh results (slower).

```sh
#!/bin/sh
set -e
rm -f TestResults/*.trx TestResults/*.xml TestResults/*.json   # only old result files
# .NET:
dotnet test --logger trx --results-directory TestResults
# Go:
# mkdir -p TestResults && go test -json ./... > TestResults/go-test.json
# JavaScript with Node (Vitest and Jest: see "JavaScript and TypeScript"):
# mkdir -p TestResults && node --test --test-reporter=junit --test-reporter-destination=TestResults/node.xml "tests/**/*.test.mjs"
exec aprumo audit
```

- **Make it run**: on Linux and macOS, run `chmod +x .git/hooks/pre-push`. The file must use LF
  line endings: a `#!/bin/sh` line that ends in CRLF fails on Linux and macOS (Git for Windows
  tolerates it, so a hook written on Windows can work there and fail elsewhere). In Git Bash on
  Windows, `file .git/hooks/pre-push` reports "CRLF" when it is wrong, and
  `sed -i 's/\r$//' .git/hooks/pre-push` fixes it.
- **A hook already exists** (for example Git LFS's): do not replace it. Add
  `aprumo audit || exit 1` (without `exec`) at its end, before any final `exit 0`.
- In the full hook, a failing test stops the push before the audit runs. It first deletes every
  `.trx`, `.xml` and `.json` file directly in `TestResults/`, so keep no other files with those
  extensions there; subfolders and other files stay.
- To make the audit read only those fresh results, set this in `aprumo.yml`:
  `tests: { results: ["TestResults/*.trx", "TestResults/*.xml", "TestResults/*.json"] }`. With
  the default configuration, which reads every `*.trx` in the repository, older result files in
  other folders (for example a test project's own `TestResults`) may still be read.
- The quick hook can pass with stale results, and the full one takes as long as your tests. CI
  runs the full check and is the gate that cannot be skipped.
- **Skip once**: `git push --no-verify` skips the hook; CI still runs the check.
- Teams that want shared hooks can commit them to a folder and set `git config core.hooksPath`.

## What it checks

| Rule | Finding | Default |
|---|---|---|
| `requirement-without-test` | A requirement (`FR-NNN`) that no test links to. | On |
| `orphan-test` | A test that links to a requirement no spec defines, or whose link is malformed. | On |
| `task-done-without-passing-test` | A task marked done that cites a requirement with no passing test in the latest results. | On |

New rules ship off by default and are turned on in the configuration, so upgrading never adds
findings from a rule you did not ask for (see the [versioning policy](docs/versioning.md)).

A test counts as passed only if every result entry for it passed, including each case of a
data-driven test, each Go subtest and each result file that mentions it.

Aprumo reads files only. It never builds, runs or tests your project, and it never changes a file
in it. The only file it can write is the JSON report you ask for with `--json`.

## Build from source

Aprumo is a single binary with no runtime dependencies. To build it you
need [Go](https://go.dev/dl/) 1.27 or later.

```powershell
go build -o bin/aprumo.exe ./cmd/aprumo     # Windows
go build -o bin/aprumo ./cmd/aprumo         # Linux and macOS
```

Binaries for every platform, as the release process builds them:

```powershell
pwsh scripts/build.ps1 -Version 0.2.0       # or: scripts/build.sh 0.2.0
```

## Use

```text
aprumo audit [--config <file>] [--json <file>] [<repository>]
aprumo version
aprumo help
```

```text
Aprumo 0.2.0 — Spec Kit 1.5.0 (detected: 1.5.0)

requirement-without-test (1)
  specs/001-sample/spec.md:9  001/FR-003  Requirement 001/FR-003 has no linked test.

orphan-test (0)

task-done-without-passing-test (1)
  specs/001-sample/tasks.md:4  001/T002  Task 001/T002 "Accept valid names in src/Name.cs" is done, but 001/FR-002 has no passing test.

Result: 2 findings (requirement-without-test: 1, orphan-test: 0, task-done-without-passing-test: 1)
```

### Exit codes

| Code | Meaning | stdout | stderr |
|---|---|---|---|
| 0 | Audit completed, no findings | Text report | Empty |
| 1 | Audit completed, at least one finding | Text report | Empty |
| 2 | Audit could not complete (bad input, bad configuration, bad flag) | Nothing | `aprumo: error: …` |

The exit code alone decides whether a hook or pipeline passes. The full contract is in
[contracts/cli.md](specs/001-minimal-audit-cli/contracts/cli.md).

### JSON report

`--json report.json` also writes the report as JSON, following
[report.schema.json](specs/001-minimal-audit-cli/contracts/report.schema.json). Each finding has
`rule`, `path`, `line`, `subject`, `related`, `description` and `message`. The `message` is meant
for people. To word a finding your own way, build it from the other fields.

## Conventions

Aprumo reads what Spec Kit 1.5.0 writes, plus two small conventions. See
[contracts/conventions.md](specs/001-minimal-audit-cli/contracts/conventions.md) for the exact
formats.

1. **Tasks cite requirements** with `[FR-NNN]` markers, from the same feature:

   ```markdown
   - [X] T012 [P] [US1] [FR-003] Validate the name in src/App/Name.cs
   ```

   Done tasks that cite no requirement (setup, docs) are outside the task rule.

2. **Tests link to requirements** with one attribute per requirement. The value is
   `<feature key>/<requirement ID>`, where the feature key is the numeric prefix of the feature
   directory (`001` for `specs/001-minimal-audit-cli`):

   ```csharp
   [Fact]
   [Trait("Spec", "001/FR-003")]               // xUnit
   public void Rejects_empty_name() { }

   [Test]
   [Property("Spec", "001/FR-003")]            // NUnit
   public void Rejects_empty_name() { }

   [TestMethod]
   [TestProperty("Spec", "001/FR-003")]        // MSTest
   public void Rejects_empty_name() { }
   ```

   In Go, a test links to requirements with `// Spec:` lines in its doc comment, one per
   requirement, directly above `func`:

   ```go
   // TestRejectsEmptyName checks that an empty name is refused.
   // Spec: 001/FR-003
   func TestRejectsEmptyName(t *testing.T) { ... }
   ```

   A `// Spec:` line on anything that is not a test (a helper, `TestMain`, a benchmark, a type)
   stops the audit with exit 2. Go conventions are in
   [conventions.md](specs/002-go-adapter-self-audit/contracts/conventions.md).

   JavaScript and TypeScript have [their own section](#javascript-and-typescript).

Test results come from files your test run already produced: TRX (`dotnet test --logger trx`),
JUnit XML, or the JSON stream of `go test -json`:

```sh
mkdir -p TestResults && go test -json ./... > TestResults/go-test.json
```

By default Aprumo reads every `*.trx` file, and every JUnit `*.xml` file and every Go JSON stream
(`*.json`) under a `TestResults` directory. Other XML and JSON files there are ignored.

## JavaScript and TypeScript

From Aprumo 0.2.0. Tests written with Node's own runner (`node:test`, Node 20, 22, 24 and 26),
Vitest 3 to 5, or Jest 29 and 30, in `.js`, `.jsx`, `.mjs`, `.cjs`, `.ts`, `.tsx`, `.mts` and `.cts`
files. The exact formats are in
[conventions.md](specs/004-javascript-adapter/contracts/conventions.md).

### Link a test

Use a comment directly above the test, or the requirement in the title. Either one is enough:

```js
// Spec: 001/FR-003
test('rejects an empty name', () => {});

test('[001/FR-003] rejects an empty name', () => {});
```

- One requirement per `// Spec:` line or pair of brackets; use several for several requirements.
- A test that uses both forms must name the same requirements in both, or the audit stops with
  exit 2.
- A linked test, and the groups around it, need a fixed title: text without `${}` or placeholders
  such as `%s`. A title built at run time stops the audit with exit 2.
- Links go on tests, never on a group (`describe`), a hook or a subtest (`t.test`): exit 2.
- After `Spec:`, prose such as `// Spec: see the RFC` is ignored here, while in .NET and Go it is
  reported. A lone number or requirement (`// Spec: 003`, `[FR-003]`) looks like an unfinished link
  and is reported.
- A test marked `.todo`, `.fails`, `.failing` or `.expectFailure` never proves a requirement.

**Test files** are, by default, those named `*.test.<ext>` or `*.spec.<ext>` and those in a
`__tests__` folder. Links in any other file are ignored, without a warning. To choose other files,
set [`tests.javascript.files`](#configuration-optional). `node_modules`, `bin`, `obj` and folders
starting with `.` are never searched.

### Produce the results

**Node** (put your own test files at the end):

```sh
mkdir -p TestResults
node --test --test-reporter=junit --test-reporter-destination=TestResults/node.xml "tests/**/*.test.mjs"
```

- Node 20 does not expand a quoted glob: list the files, or let the shell expand it without the
  quotes.
- **Before Node 24.11.1** the report does not say which file a test is in. A linked test then needs
  titles that no other file repeats; otherwise its result is not used, and the finding names the
  other file.
- When a test has subtests (`t.test`), Node reports only the subtests. Use a `describe` whose tests
  carry the links.

**Vitest**:

```sh
npx vitest run --reporter=junit --outputFile=TestResults/vitest.xml
```

**Jest**, with `jest-junit` 16 or 17. The four settings below `outputName` are required:

```js
// jest.config.js
module.exports = {
  reporters: ['default', ['jest-junit', {
    outputDirectory: 'TestResults', outputName: 'jest.xml',
    classNameTemplate: '{classname}', titleTemplate: '{title}',
    ancestorSeparator: ' > ', addFileAttribute: 'true',
  }]],
};
```

**TypeScript compiled before testing**: compile with source maps, add `--enable-source-maps` to the
Node command (Node 24.11.1 or later), and list the output folder (for example `dist`) under
`exclude`.

When a result is not used, the finding says why. A test that passed in one run and was skipped in
another is not proven, so run the audit where tests that skip themselves (for a missing browser or
system, for example) really run.

### Start in an existing project

1. Write the first spec with Spec Kit. Without a `specs` folder the audit stops with exit 2.
2. Leave the old tests alone: a test without a link is never reported, not even when it fails.
3. Link the tests of the new spec, run them with a command above, and run `aprumo audit`. The first
   run lists the requirements that still have no test and the done tasks that nothing proves.

### Not supported

- Other runners (Mocha, Jasmine, Playwright Test, Bun, Deno), and tests in `.vue` or other files.
- Tests called by another name, such as `const check = test; check('…')`: a `// Spec:` link above
  one stops the audit with exit 2.
- Links in block comments (`/* */`) or in shared helpers that create tests.

## Configuration (optional)

An `aprumo.yml` at the repository root overrides the defaults. Every key is optional. Unknown keys
are an error.

```yaml
specs: specs                     # directory with the Spec Kit feature directories
exclude:                         # never read as test projects, test sources or results
  - "**/testdata"
tests:
  dotnet:
    projects:                    # .csproj globs; skips the test-project detection
      - "tests/**/*.csproj"
  go:
    projects:                    # go.mod globs; every go.mod by default
      - "go.mod"
  javascript:
    files:                       # JavaScript and TypeScript test files; replaces the default names
      - "web/tests/**/*.mjs"
  results:                       # TRX, JUnit XML or Go JSON result files
    - "**/TestResults/*.trx"
```

- Each language is detected unless you set its `projects` (`files` for JavaScript and TypeScript,
  which share the `javascript` key). An empty list (`projects: []`, `files: []`) turns it off; a setting for one language never changes another.
- `exclude` wins over every other setting. It never applies to the specs directory or to this file.

Use `--config <file>` to point to another file. See
[contracts/config.md](specs/002-go-adapter-self-audit/contracts/config.md) and, for the `javascript`
key, [its addition](specs/004-javascript-adapter/contracts/config.md).

### Migrating from version 1

| Version 1 | Version 2 |
|---|---|
| `tests.projects: [...]` | `tests.dotnet.projects: [...]` |

A version 1 file stops with exit 2 and a message that names the new key.

## Project status

Early development: Aprumo covers .NET, Go, JavaScript, TypeScript and Spec Kit 1.5.0, and audits its
own repository in its CI. When Aprumo detects another Spec Kit version, it prints a notice and still runs.

## Versions and changes

Aprumo follows Semantic Versioning. The [versioning policy](docs/versioning.md) defines the
public contract, what counts as a breaking change, and how a bad release is withdrawn. Every
release's changes are in [CHANGELOG.md](CHANGELOG.md).

## Security

To report a security problem, do not open a public issue; see [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
