# Part of scripts/check.sh, which sources it with the clone as working folder: building depviewer
# yourself with scripts/build.sh (spec/wiki/functional-requirements/FR-108-build-depviewer-from-a-clone-like-a-release.md).
# Each step is a function step_<name>; its body is not indented.

# tools <folder> <command...>: links the named commands into <folder>, for a PATH without a JDK
# (/usr/bin holds a javac on macOS and on many Linux systems).
tools() {
  d=$1; shift; mkdir -p "$d"
  for c; do p=$(command -v "$c") && ln -sf "$p" "$d/$c"; done
}

# userenv <folder> <command...>: runs a command outside the clone, with no DEPVIEWER_* and an empty
# user cache in <folder>/cache (macOS has it below HOME, so HOME moves there and the npm cache is named).
userenv() {
  c=$1/cache; shift
  if [ "$(uname)" = Darwin ]; then set -- HOME="$c" npm_config_cache="${NPMC:-$c/npm}" "$@"; else set -- XDG_CACHE_HOME="$c" "$@"; fi
  env -u DEPVIEWER_HOME -u DEPVIEWER_JVM_EXTRACTOR -u DEPVIEWER_JAVA -u DEPVIEWER_TYPESCRIPT -u DEPVIEWER_NODE -u JAVA_HOME "$@"
}

step_build() {
need_build
step "build it yourself (spec/wiki/functional-requirements/FR-108-build-depviewer-from-a-clone-like-a-release.md)"
B=$(mktemp -d "${TMPDIR:-/tmp}/depviewer-build.XXXXXX")
root=$(pwd -P)
# With a JDK: build/depviewer, copied outside the clone, scans the Java fixture from its embedded files.
# The commands of "Build it yourself" in docs/quick-start.md: build/depviewer --version.
"$OUT/depviewer" --version | grep -q '^dev' || fail "build.sh: build/depviewer --version does not print dev"
cp "$OUT/depviewer" "$B/depviewer"
# The JDK's own java, not the one on the PATH: a version manager's shim does not run from this PATH.
mkdir -p "$B/jdk" && ln -sf "$DV_JAVA" "$B/jdk/java"
(cd "$B" && userenv "$B/with" PATH="$B/jdk:$DV_KOTLIN/bin:/usr/bin:/bin" ./depviewer -o "$B/fixture.json" "$root/test/fixture") > "$B/fixture.log" 2>&1 \
  || { cat "$B/fixture.log"; fail "build.sh: build/depviewer outside the clone did not scan test/fixture"; }
python3 -I test/checks/jvm.py "$B/fixture.json" >/dev/null
# Without a JDK, in a copy of the clone that holds a jar from an earlier build: a binary without the jar.
W="$B/clone"; mkdir -p "$W/build"
tar -cf - --exclude node_modules --exclude .dart_tool go.mod $(ls go.sum 2>/dev/null) files.go embed*.go cmd internal viewer extractors scripts/build.sh scripts/kotlin-plugin.sh | (cd "$W" && tar -xf -)
cp "$OUT/depviewer.jar" "$W/build/depviewer.jar"
cp -R "$OUT/kotlin" "$W/build/kotlin"; ln -s "$root/$OUT/tools" "$W/build/tools"   # no second download
tools "$B/nojdk" shasum sha256sum cat uname dirname rm mkdir cp mv tar
ln -s "$(go env GOROOT)/bin/go" "$B/nojdk/go"   # the go binary itself, not a shim of a version manager
(cd "$W" && env -u JAVA_HOME PATH="$B/nojdk" /bin/sh scripts/build.sh) > "$B/nojdk-build.log" 2>&1 \
  || { cat "$B/nojdk-build.log"; fail "build.sh without a JDK failed"; }
grep -q "no JDK" "$B/nojdk-build.log" || { cat "$B/nojdk-build.log"; fail "build.sh without a JDK printed no note"; }
[ ! -e "$W/build/depviewer.jar" ] || fail "build.sh without a JDK left the jar of an earlier build"
NOJVM="$B/nojvm/depviewer"; mkdir -p "$B/nojvm"; cp "$W/build/depviewer" "$NOJVM"
if [ -n "$HAVE_TS" ] && command -v npm >/dev/null 2>&1 && ! PATH=/usr/bin:/bin sh -c 'command -v tsc' >/dev/null; then
  tools "$B/ts" node npm
  NPMC=$(npm config get cache 2>/dev/null || true)
  (cd "$B/nojvm" && userenv "$B/nojvm" PATH="$B/ts:/usr/bin:/bin" ./depviewer -o "$B/ts.json" "$root/test/fixture-ts") > "$B/ts.log" 2>&1 \
    || { cat "$B/ts.log"; fail "build.sh without a JDK: the binary did not scan test/fixture-ts"; }
  python3 -I test/checks/typescript.py "$B/ts.json" >/dev/null
else
  skip "build.sh without a JDK: the TypeScript scan skipped: node or npm not installed, or a tsc in /usr/bin or /bin"
fi
# With a JDK on the PATH, Java and Kotlin stop the scan: exit 1, no model; check exits 2.
set +e; (cd "$B/nojvm" && userenv "$B/nojvm" PATH="$B/jdk:/usr/bin:/bin" ./depviewer -o "$B/java.json" "$root/test/fixture") > "$B/java.log" 2>&1; got=$?; set -e
[ "$got" = 1 ] && [ ! -e "$B/java.json" ] && grep -q "this build has no jvm extractor" "$B/java.log" \
  || { cat "$B/java.log"; fail "build.sh without a JDK: scan of test/fixture: exit $got, expected 1, no model and the missing jvm extractor named"; }
set +e; (cd "$B/nojvm" && userenv "$B/nojvm" PATH="$B/jdk:/usr/bin:/bin" ./depviewer check --rules "$root/test/fixture-architecture.json" "$root/test/fixture") > "$B/check.log" 2>&1; got=$?; set -e
[ "$got" = 2 ] && grep -q "this build has no jvm extractor" "$B/check.log" || { cat "$B/check.log"; fail "build.sh without a JDK: check of test/fixture: exit $got, expected 2"; }
# A javac linked alone into a folder: jar comes from the PATH.
JAVAC_REAL=$DV_JDK/bin/javac; mkdir -p "$B/javac-only" && ln -s "$JAVAC_REAL" "$B/javac-only/javac"
rm -f "$W/build/depviewer.jar"
(cd "$W" && env -u JAVA_HOME PATH="$B/javac-only:$B/nojdk:$(dirname "$JAVAC_REAL")" /bin/sh scripts/build.sh) > "$B/javac-only.log" 2>&1 \
  && [ -s "$W/build/depviewer.jar" ] || { cat "$B/javac-only.log"; fail "build.sh with a javac linked alone did not build the jar"; }
# build-binaries.sh never builds a release without the jar.
set +e; (cd "$W" && cp "$root/scripts/build-binaries.sh" scripts/ && env -u JAVA_HOME PATH="$B/nojdk" /bin/sh scripts/build-binaries.sh "$B/bin") > "$B/bin.log" 2>&1; got=$?; set -e
[ "$got" != 0 ] && [ -z "$(ls "$B/bin" 2>/dev/null)" ] || { cat "$B/bin.log"; fail "build-binaries.sh without a JDK: exit $got and $(ls "$B/bin" 2>/dev/null | wc -l) binaries, expected a failure and none"; }
# Nothing names the wrapper or the old layout any more, apart from the wiki, which keeps their history.
old='(^|[^.])\./depviewer([^-a-z]|$)|(^|[^/])src/depviewer/|build/depviewer-classes|depviewer` script|wrapper script'
hits=$(git grep -nE "$old" -- . ':!spec' ':!scripts/check/build.sh' || true)
[ -z "$hits" ] || { printf '%s\n' "$hits"; fail "a file names the wrapper, src/depviewer/ or build/depviewer-classes"; }
rm -rf "$B"
echo ok
}
