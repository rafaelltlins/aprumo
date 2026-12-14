#!/usr/bin/env sh
# Cross-compiles static aprumo binaries (CGO disabled) into dist/.
# Usage: scripts/build.sh [version]
set -eu

version="${1:-dev}"
root="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$root/dist"

for target in windows/amd64 windows/arm64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os="${target%/*}"
  arch="${target#*/}"
  ext=""
  [ "$os" = "windows" ] && ext=".exe"
  out="$root/dist/aprumo-$os-$arch$ext"
  echo "building $out"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$out" ./cmd/aprumo
done
