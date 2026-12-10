#!/bin/sh
# Builds the release binaries of the Go core
# (spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md):
#   scripts/build-binaries.sh <outdir> [<version> [<os>/<arch>...]]
# First the jvm extractor's jar, build/depviewer.jar, compiled for Java 17, and the copy of the Go
# extractor in build/_go-extractor (scripts/build.sh --embed), then one binary per platform,
# depviewer-<os>-<arch> (.exe on Windows), each embedding the viewer, the jar and the extractors. <version> is what --version prints, e.g. v1.2.3; without one it prints dev and the
# commit. Default platforms: macOS, Linux and Windows on amd64 and arm64. Needs a JDK 17+ and Go.
set -eu

cd "$(dirname "$0")/.."
out=$1
version=${2:-}
if [ $# -gt 2 ]; then
  shift 2
else
  set -- darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64
fi
# The jar and the copy of the Go extractor; fails without a JDK, so a release always has the jar.
scripts/build.sh --embed
mkdir -p "$out"

ldflags=-s
[ -z "$version" ] || ldflags="$ldflags -X github.com/flbaue/depviewer/internal/cli.Version=$version"
for target; do
  os=${target%/*}
  arch=${target#*/}
  name=depviewer-$os-$arch
  [ "$os" != windows ] || name=$name.exe
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -tags release -trimpath -ldflags "$ldflags" -o "$out/$name" ./cmd/depviewer
  echo "$out/$name"
done
