#Requires -Version 7
# Cross-compiles static aprumo binaries (CGO disabled) into dist/.
# Usage: pwsh scripts/build.ps1 [-Version 0.1.0]
param(
    [string]$Version = 'dev'
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $root 'dist'
New-Item -ItemType Directory -Force -Path $dist | Out-Null

$targets = @(
    @{ OS = 'windows'; Arch = 'amd64' },
    @{ OS = 'windows'; Arch = 'arm64' },
    @{ OS = 'linux';   Arch = 'amd64' },
    @{ OS = 'linux';   Arch = 'arm64' },
    @{ OS = 'darwin';  Arch = 'amd64' },
    @{ OS = 'darwin';  Arch = 'arm64' }
)

$env:CGO_ENABLED = '0'
try {
    foreach ($t in $targets) {
        $ext = if ($t.OS -eq 'windows') { '.exe' } else { '' }
        $out = Join-Path $dist "aprumo-$($t.OS)-$($t.Arch)$ext"
        $env:GOOS = $t.OS
        $env:GOARCH = $t.Arch
        Write-Host "building $out"
        go build -trimpath -ldflags "-s -w -X main.version=$Version" -o $out ./cmd/aprumo
        if ($LASTEXITCODE -ne 0) { throw "go build failed for $($t.OS)/$($t.Arch)" }
    }
}
finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
}
