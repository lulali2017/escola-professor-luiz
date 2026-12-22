#!/bin/sh
# Developer-side build only. End users do not need Go.
set -eu
cd "$(dirname "$0")"
out="$(pwd)/../dist"
mkdir -p "$out"
go test ./...
for target in windows/386 windows/amd64 windows/arm64 linux/386 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
 os=${target%/*}
 arch=${target#*/}
 dir="$out/$os-$arch"
 mkdir -p "$dir"
 name=renasce
 if [ "$os" = windows ]; then name=renasce.exe; fi
 CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o "$dir/$name" .
 printf '%s\n' "Built $dir/$name"
done
# These are launcher binaries only, not complete portable distributions.
# Web assets and platform-specific native engine must be packaged separately.
