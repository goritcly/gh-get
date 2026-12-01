#!/usr/bin/env bash
# Package .deb for amd64 and arm64. Requires nfpm on PATH and binaries in dist/.
#   VERSION=0.1.0 scripts/package.sh
set -euo pipefail
cd "$(dirname "$0")/.."
version="${VERSION:?set VERSION, e.g. VERSION=0.1.0}"
mkdir -p dist
for arch in amd64 arm64; do
  sed -e "s/\${VERSION}/$version/g" -e "s/\${ARCH}/$arch/g" nfpm.yaml > "dist/nfpm-$arch.yaml"
  nfpm package --config "dist/nfpm-$arch.yaml" --packager deb --target dist/
done