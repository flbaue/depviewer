# Steps of the scan's precision (m5): compiled classes (FR-070) and the opt-in --trust-project (FR-105).
# Their tools are pinned here with their SHA-256 and downloaded into build/tools once, for the tests
# only: the Kotlin compiler builds the fixture, Lombok is the annotation processor of FR-105's case.
# The maintainer approved both (spec/wiki/constraints/CON-009-no-new-tooling-or-dependencies-without-the-maintainer.md).
KOTLIN_VERSION=2.4.0
KOTLIN_SHA256=ba1b9e6eb6ddc3275079224f2e9ea4a2b02eef7d59ce2d38404f04b22613c20a
LOMBOK_VERSION=1.18.46
LOMBOK_SHA256=01f7b1a015e33e2b62d5f5f37053306357ab1415fd181fcba7794f5d198c1126

# pinned <url> <file> <sha256>: downloads a pinned file into build/tools once and checks it. Without
# the network the step is skipped with a note, and fails in CI.
pinned() {
  mkdir -p "$OUT/tools"
  if [ ! -f "$OUT/tools/$2" ]; then
    curl -fsSL -o "$OUT/tools/$2.part" "$1" || { rm -f "$OUT/tools/$2.part"; return 1; }
    mv "$OUT/tools/$2.part" "$OUT/tools/$2"
  fi
  got=$(shasum -a 256 "$OUT/tools/$2" 2>/dev/null || sha256sum "$OUT/tools/$2")
  [ "${got%% *}" = "$3" ] || { rm -f "$OUT/tools/$2"; fail "$2: SHA-256 ${got%% *}, expected $3"; }
}

# need_kotlinc: KOTLINC, the pinned Kotlin compiler, or "" with a note.
need_kotlinc() {
  KOTLINC="$OUT/tools/kotlinc-$KOTLIN_VERSION/kotlinc/bin/kotlinc"
  [ -x "$KOTLINC" ] && return 0
  if pinned "https://github.com/JetBrains/kotlin/releases/download/v$KOTLIN_VERSION/kotlin-compiler-$KOTLIN_VERSION.zip" \
      "kotlin-compiler-$KOTLIN_VERSION.zip" "$KOTLIN_SHA256"; then
    rm -rf "$OUT/tools/kotlinc-$KOTLIN_VERSION" && mkdir -p "$OUT/tools/kotlinc-$KOTLIN_VERSION"
    (cd "$OUT/tools/kotlinc-$KOTLIN_VERSION" && unzip -q "../kotlin-compiler-$KOTLIN_VERSION.zip")
    return 0
  fi
  [ -z "${CI:-}" ] || fail "the Kotlin compiler $KOTLIN_VERSION could not be downloaded, CI must run this step"
  echo "Kotlin compiler $KOTLIN_VERSION not downloaded (no network?): skipped"
  KOTLINC=
}

# need_lombok: LOMBOK, the pinned Lombok jar, or "" with a note.
need_lombok() {
  LOMBOK="$(pwd -P)/$OUT/tools/lombok-$LOMBOK_VERSION.jar"
  if pinned "https://repo1.maven.org/maven2/org/projectlombok/lombok/$LOMBOK_VERSION/lombok-$LOMBOK_VERSION.jar" \
      "lombok-$LOMBOK_VERSION.jar" "$LOMBOK_SHA256"; then
    return 0
  fi
  [ -z "${CI:-}" ] || fail "Lombok $LOMBOK_VERSION could not be downloaded, CI must run this step"
  echo "Lombok $LOMBOK_VERSION not downloaded (no network?): skipped"
  LOMBOK=
}

step_classes() {
step "compiled classes (spec/wiki/functional-requirements/FR-070-read-dependencies-from-compiled-classes.md)"
need_kotlinc
[ -n "$KOTLINC" ] || return 0
C="$OUT/fixture-classes"
rm -rf "$C" && cp -R test/fixture "$C"
# A build of the main sources, as Maven would write it: Kotlin first, which reads the Java sources, then Java.
"$KOTLINC" -jvm-target 17 -d "$C/target/classes" "$C/src/main/kotlin" "$C/src/main/java" > "$OUT/kotlinc.log" 2>&1 \
  || { cat "$OUT/kotlinc.log"; fail "kotlinc could not build the fixture"; }
javac --release 17 -cp "$C/target/classes" -d "$C/target/classes" $(find "$C/src/main/java" -name '*.java') \
  || fail "javac could not build the fixture"
dv -o "$OUT/fixture-classes.json" "$C" > "$OUT/fixture-classes.log" 2>&1 || { cat "$OUT/fixture-classes.log"; fail "scan of the built fixture failed"; }
python3 -I test/checks/classes.py "$OUT/fixture-classes.json" stale > /dev/null || fail "without --classes, the overload is not linked by name"
dv -o "$OUT/fixture-classes-on.json" --classes "$C" > "$OUT/fixture-classes-on.log" 2>&1 || { cat "$OUT/fixture-classes-on.log"; fail "scan with --classes failed"; }
grep -q "^java: compiled classes: [1-9][0-9]* read, 0 older than their source" "$OUT/fixture-classes-on.log" || { cat "$OUT/fixture-classes-on.log"; fail "--classes does not report the classes it read"; }
python3 -I test/checks/classes.py "$OUT/fixture-classes-on.json"
# Every dependency of the sources stays, apart from the one linked to the wrong overload.
python3 -I -c '
import json, sys
def deps(p):
    d = json.load(open(p)); n = d["nodes"]
    return {(n[f].get("q"), n[t].get("q"), d["edgeKinds"][k]) for f, t, k, c, l in d["edges"]}
gone = deps(sys.argv[1]) - deps(sys.argv[2])
sys.exit(gone != {("com.example.notify.Channel.Companion.announce(Channel)", "com.example.notify.Channel.describe()", "call")} and str(gone))
' "$OUT/fixture-classes.json" "$OUT/fixture-classes-on.json" || fail "--classes removes dependencies of the sources"
# The model without --classes is the model of the sources, also when the classes are there.
need_model
python3 -I -c 'import json,sys; a,b=(json.load(open(f)) for f in sys.argv[1:]); sys.exit(a["nodes"]!=b["nodes"] or a["edges"]!=b["edges"])' \
  "$OUT/fixture.json" "$OUT/fixture-classes.json" || fail "classes in target/ change the model without --classes"
# A source newer than its classes: its classes are left out, and its call stays linked by name.
touch "$C/src/main/kotlin/com/example/notify/Channel.kt"
dv -o "$OUT/fixture-classes-stale.json" --classes "$C" > "$OUT/fixture-classes-stale.log" 2>&1 || { cat "$OUT/fixture-classes-stale.log"; fail "scan with stale classes failed"; }
grep -q "^java: compiled classes: [0-9]* read, [1-9][0-9]* older than their source" "$OUT/fixture-classes-stale.log" || { cat "$OUT/fixture-classes-stale.log"; fail "stale classes are not reported"; }
python3 -I test/checks/classes.py "$OUT/fixture-classes-stale.json" stale
classes_java
}
classes_java() {
# depviewer's own Java sources, built: javac resolves them exactly, so their classes change nothing.
# A wrong length in the bytecode reader would show here as a dependency the sources do not have.
J="$OUT/self-classes"
rm -rf "$J" && mkdir -p "$J" && cp -R src/depviewer "$J/"
javac --release 17 -d "$J/target/classes" "$J"/depviewer/*.java
dv -o "$OUT/self-classes-off.json" "$J" > "$OUT/self-classes.log" 2>&1 && dv -o "$OUT/self-classes-on.json" --classes "$J" >> "$OUT/self-classes.log" 2>&1 \
  || { cat "$OUT/self-classes.log"; fail "scan of depviewer's own classes failed"; }
grep -q "^java: compiled classes: [1-9][0-9]* read, 0 older than their source and left out; 0 dependencies linked to the overload the compiler chose, 0 added$" "$OUT/self-classes.log" \
  || { cat "$OUT/self-classes.log"; fail "the classes of depviewer's Java sources change the model"; }
python3 -I test/checks/same_data.py json "$OUT/self-classes-off.json" "$OUT/self-classes-on.json"
}
