#!/bin/sh
# Builds the release binaries of the Go core
# (spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md):
#   scripts/build-binaries.sh <outdir> [<version> [<os>/<arch>...]]
# First the jvm extractor's jar, build/depviewer.jar, compiled for Java 17, then one binary per
# platform (with a copy of the Go extractor in build/_go-extractor), depviewer-<os>-<arch> (.exe on Windows), each embedding the viewer, the jar and the
# extractors. <version> is what --version prints, e.g. v1.2.3; without one it prints dev and the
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
mkdir -p "$out"

rm -rf build/jar-classes
javac --release 17 -encoding UTF-8 -nowarn -d build/jar-classes src/depviewer/*.java   # UTF-8 sources also where the platform encoding differs (Windows)
jar --create --file build/depviewer.jar -C build/jar-classes .

# The Go extractor is a module of its own, which go:embed refuses: embed a copy whose go.mod is
# go.mod.embed. The bundle writes it back as go.mod when it unpacks the files.
rm -rf build/_go-extractor
cp -R extractors/go build/_go-extractor
mv build/_go-extractor/go.mod build/_go-extractor/go.mod.embed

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
