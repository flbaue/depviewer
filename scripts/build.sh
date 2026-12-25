#!/bin/sh
# Builds depviewer from a clone like a release
# (spec/wiki/functional-requirements/FR-108-build-depviewer-from-a-clone-like-a-release.md):
#   scripts/build.sh           build/depviewer.jar and build/depviewer, a release build for this machine
#   scripts/build.sh --embed   only what a release embeds besides viewer/ and extractors/: the jar
#                              and the copy of the Go extractor (scripts/build-binaries.sh)
# Needs Go. The jar needs a JDK 17+: javac on the PATH, else in JAVA_HOME. Without one, the build
# leaves the jvm extractor out, and the binary stops on a project with Java or Kotlin; --embed fails.
# Kotlin needs three Kotlin compilers, which the first build downloads (scripts/kotlin-plugin.sh). When
# they cannot be downloaded, the binary skips Kotlin code; --embed fails.
set -eu

cd "$(dirname "$0")/.."

# javac on the PATH, else in JAVA_HOME; on macOS /usr/bin/javac is a stub when no JDK is installed.
JAVAC=$(command -v javac 2>/dev/null) || JAVAC=
if [ "$JAVAC" = /usr/bin/javac ] && [ "$(uname)" = Darwin ] && ! /usr/libexec/java_home >/dev/null 2>&1; then JAVAC=; fi
if [ -z "$JAVAC" ] && [ -n "${JAVA_HOME:-}" ] && [ -x "$JAVA_HOME/bin/javac" ]; then JAVAC=$JAVA_HOME/bin/javac; fi

mkdir -p build
tags=release
if [ -n "$JAVAC" ]; then
  rm -rf build/jar-classes
  # UTF-8 sources also where the platform encoding differs (Windows)
  "$JAVAC" --release 17 -encoding UTF-8 -nowarn -d build/jar-classes extractors/jvm/src/depviewer/*.java
  got=0; JAVAC=$JAVAC scripts/kotlin-plugin.sh || got=$?
  if [ "$got" = 0 ]; then
    mkdir -p build/jar-classes/kotlin
    cp build/kotlin/plugin-*.jar build/jar-classes/kotlin/
  elif [ "$got" != 3 ] || [ "${1:-}" = --embed ]; then
    echo "build.sh: the Kotlin part of the jvm extractor could not be built" >&2
    exit 1
  else
    echo "build.sh: no Kotlin compiler could be downloaded: building without Kotlin, so Kotlin code is skipped" >&2
  fi
  JAR=$(dirname "$JAVAC")/jar
  [ -x "$JAR" ] || JAR=jar   # a javac linked alone into a folder: jar from the PATH
  "$JAR" --create --file build/depviewer.jar -C build/jar-classes .
elif [ "${1:-}" = --embed ]; then
  echo "build.sh: no JDK found (javac on the PATH or in JAVA_HOME); a release needs the jvm extractor" >&2
  exit 1
else
  echo "build.sh: no JDK found (javac on the PATH or in JAVA_HOME): building without the jvm extractor, so Java and Kotlin cannot be scanned" >&2
  rm -f build/depviewer.jar   # an older jar would no longer match the sources
  tags="release nojvm"
fi

# The Go extractor is a module of its own, which go:embed refuses: embed a copy whose go.mod is
# go.mod.embed. The bundle writes it back as go.mod when it unpacks the files.
rm -rf build/_go-extractor
cp -R extractors/go build/_go-extractor
mv build/_go-extractor/go.mod build/_go-extractor/go.mod.embed
[ "${1:-}" != --embed ] || exit 0

# for this machine, even when GOOS/GOARCH are set to analyse Go for another platform (FR-110)
unset GOOS GOARCH
bin=build/depviewer$(go env GOEXE)   # .exe on Windows
CGO_ENABLED=0 go build -tags "$tags" -trimpath -ldflags -s -o "$bin" ./cmd/depviewer
echo "$bin"
