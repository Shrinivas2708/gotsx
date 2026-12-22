#!/usr/bin/env bash
# Builds the release archives into dist/. Usage: scripts/release.sh v0.1.0
set -euo pipefail

version=${1:?usage: scripts/release.sh VERSION}
if [[ ! $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "invalid version: $version" >&2
  exit 1
fi

cd "$(dirname "$0")/.."
rm -rf dist
mkdir dist
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os=${target%/*} arch=${target#*/}
  name=gotsx_${version#v}_${os}_${arch}
  exe=gotsx
  if [[ $os == windows ]]; then exe=gotsx.exe; fi
  mkdir "$stage/$name"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X main.release=$version" -o "$stage/$name/$exe" ./cmd/gotsx
  cp LICENSE README.md "$stage/$name/"
  if [[ $os == windows ]]; then
    (cd "$stage" && zip -qr "$OLDPWD/dist/$name.zip" "$name")
  else
    tar -C "$stage" -czf "dist/$name.tar.gz" "$name"
  fi
done

cd dist
sha256sum -- * > "$stage/checksums.txt"
mv "$stage/checksums.txt" .
cat checksums.txt
