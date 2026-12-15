#!/usr/bin/env sh
# Packages the executables built by build.sh into release assets
# (spec 003, contracts/release.md):
#   - one archive per platform, aprumo-<version>-<os>-<arch>.zip (Windows) or
#     .tar.gz (Linux, macOS), holding the executable, LICENSE and README.md;
#   - a copy of LICENSE;
#   - SHA256SUMS, in sha256sum format, for every other asset, sorted by name.
# Usage: scripts/package.sh <version> [dir]   (default dir: the repository's dist/)
# LICENSE and README.md are always read from the repository root.
set -eu

if [ $# -lt 1 ] || [ $# -gt 2 ]; then
  echo "usage: scripts/package.sh <version> [dir]" >&2
  exit 2
fi
version="$1"
root="$(cd "$(dirname "$0")/.." && pwd)"
dir="$(cd "${2:-$root/dist}" && pwd)"

assets="LICENSE"
for target in windows/amd64 windows/arm64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os="${target%/*}"
  arch="${target#*/}"
  exe="aprumo-$os-$arch"
  [ "$os" = "windows" ] && exe="$exe.exe"
  if [ ! -f "$dir/$exe" ]; then
    echo "package.sh: $dir/$exe not found; run scripts/build.sh $version first" >&2
    exit 1
  fi
  if [ "$os" = "windows" ]; then
    archive="aprumo-$version-$os-$arch.zip"
    rm -f "$dir/$archive"
    # -j stores the files without their folders, -X leaves out extra file attributes.
    zip -q -j -X "$dir/$archive" "$dir/$exe" "$root/LICENSE" "$root/README.md"
  else
    archive="aprumo-$version-$os-$arch.tar.gz"
    tar -czf "$dir/$archive" -C "$dir" "$exe" -C "$root" LICENSE README.md
  fi
  echo "packaged $dir/$archive"
  assets="$assets $exe $archive"
done

cp "$root/LICENSE" "$dir/LICENSE"

# Checksums, sorted by file name in byte order. The sed turns the "*" that some
# sha256sum builds put before a binary file's name into the standard space.
(
  cd "$dir"
  # shellcheck disable=SC2086 # the asset names have no spaces
  printf '%s\n' $assets | LC_ALL=C sort | while read -r name; do
    sha256sum "$name"
  done | sed 's/ \*/  /' > SHA256SUMS
)
echo "wrote $dir/SHA256SUMS"
