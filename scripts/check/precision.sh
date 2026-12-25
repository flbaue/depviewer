# The step of the scan's precision (m5): compiled classes (FR-070).
# Their tools are pinned here with their SHA-256 and downloaded into build/tools once, for the tests
# only: the Kotlin compiler builds the fixture, Lombok is the annotation processor of FR-147's case and
# TypeScript is the oldest version the extractor supports (step ts, QR-017).
# The maintainer approved them (spec/wiki/constraints/CON-009-no-new-tooling-or-dependencies-without-the-maintainer.md).
KOTLIN_VERSION=2.4.0
KOTLIN_SHA256=ba1b9e6eb6ddc3275079224f2e9ea4a2b02eef7d59ce2d38404f04b22613c20a
LOMBOK_VERSION=1.18.46
LOMBOK_SHA256=01f7b1a015e33e2b62d5f5f37053306357ab1415fd181fcba7794f5d198c1126
OLDEST_TS_VERSION=5.0.2   # the first release of the range in extractors/typescript/extract.mjs
OLDEST_TS_SHA256=7cb7931fef6d42c03a22c0f73198ac28d678131c1977b05e99a6bcaf468ef65a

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
  if pinned "https://github.com/JetBrains/kotlin/releases/download/v$KOTLIN_VERSION/kotlin-compiler-$KOTLIN_VERSION.zip" \
      "kotlin-compiler-$KOTLIN_VERSION.zip" "$KOTLIN_SHA256"; then
    [ -x "$KOTLINC" ] && return 0
    rm -rf "$OUT/tools/kotlinc-$KOTLIN_VERSION" && mkdir -p "$OUT/tools/kotlinc-$KOTLIN_VERSION"
    (cd "$OUT/tools/kotlinc-$KOTLIN_VERSION" && unzip -q "../kotlin-compiler-$KOTLIN_VERSION.zip")
    return 0
  fi
  [ -z "${CI:-}" ] || fail "the Kotlin compiler $KOTLIN_VERSION could not be downloaded, CI must run this step"
  skip "Kotlin compiler $KOTLIN_VERSION not downloaded (no network?): skipped"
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
  skip "Lombok $LOMBOK_VERSION not downloaded (no network?): skipped"
  LOMBOK=
}

# need_oldest_ts: OLDEST_TS, the folder of the oldest supported TypeScript, or "" with a note.
need_oldest_ts() {
  OLDEST_TS="$(pwd -P)/$OUT/tools/typescript-$OLDEST_TS_VERSION/package"
  if pinned "https://registry.npmjs.org/typescript/-/typescript-$OLDEST_TS_VERSION.tgz" \
      "typescript-$OLDEST_TS_VERSION.tgz" "$OLDEST_TS_SHA256"; then
    [ -f "$OLDEST_TS/package.json" ] && return 0
    rm -rf "${OLDEST_TS%/*}" && mkdir -p "${OLDEST_TS%/*}"
    tar -xzf "$OUT/tools/typescript-$OLDEST_TS_VERSION.tgz" -C "${OLDEST_TS%/*}"
    return 0
  fi
  [ -z "${CI:-}" ] || fail "TypeScript $OLDEST_TS_VERSION could not be downloaded, CI must run this step"
  skip "TypeScript $OLDEST_TS_VERSION not downloaded (no network?): skipped"
  OLDEST_TS=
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
python3 -I test/checks/classes.py "$OUT/fixture-classes.json" > /dev/null || fail "without --classes, the overload is not the one the compiler chose"
dv -o "$OUT/fixture-classes-on.json" --classes "$C" > "$OUT/fixture-classes-on.log" 2>&1 || { cat "$OUT/fixture-classes-on.log"; fail "scan with --classes failed"; }
grep -q "^java: compiled classes: [1-9][0-9]* read, 0 older than their source" "$OUT/fixture-classes-on.log" || { cat "$OUT/fixture-classes-on.log"; fail "--classes does not report the classes it read"; }
python3 -I test/checks/classes.py "$OUT/fixture-classes-on.json"
# The classes tell nothing that the sources do not: the same dependencies.
python3 -I -c '
import json, sys
def deps(p):
    d = json.load(open(p)); n = d["nodes"]
    return {(n[f].get("q"), n[t].get("q"), d["edgeKinds"][k]) for f, t, k, c, l in d["edges"]}
other = deps(sys.argv[1]) ^ deps(sys.argv[2])
sys.exit(str(other) if other else 0)
' "$OUT/fixture-classes.json" "$OUT/fixture-classes-on.json" || fail "--classes changes the dependencies of the built fixture"
# The project's own classes on --cp do not replace its sources.
dv -o "$OUT/fixture-classes-cp.json" --classes --cp "$C/target/classes" "$C" > "$OUT/fixture-classes-cp.log" 2>&1 || { cat "$OUT/fixture-classes-cp.log"; fail "scan with --classes --cp failed"; }
python3 -I test/checks/same_data.py json "$OUT/fixture-classes-on.json" "$OUT/fixture-classes-cp.json"
classes_mcp
# The model without --classes is the model of the sources, also when the classes are there.
need_model
python3 -I -c 'import json,sys; a,b=(json.load(open(f)) for f in sys.argv[1:]); sys.exit(a["nodes"]!=b["nodes"] or a["edges"]!=b["edges"])' \
  "$OUT/fixture.json" "$OUT/fixture-classes.json" || fail "classes in target/ change the model without --classes"
# A source newer than its classes: its classes are left out, and its calls stay as the sources give them.
touch "$C/src/main/kotlin/com/example/notify/Channel.kt"
dv -o "$OUT/fixture-classes-stale.json" --classes "$C" > "$OUT/fixture-classes-stale.log" 2>&1 || { cat "$OUT/fixture-classes-stale.log"; fail "scan with stale classes failed"; }
grep -q "^java: compiled classes: [0-9]* read, [1-9][0-9]* older than their source" "$OUT/fixture-classes-stale.log" || { cat "$OUT/fixture-classes-stale.log"; fail "stale classes are not reported"; }
python3 -I test/checks/classes.py "$OUT/fixture-classes-stale.json"
classes_java
classes_kotlin
classes_maven
classes_same_name
classes_one_line
}

classes_mcp() {
# FR-163: the MCP tools read the classes as the command line does. test/checks/mcp_classes.py compares
# them on a built project that uses a library the scan does not see: only the classes have the call on its result.
MK="$OUT/mcp-classes"; rm -rf "$MK"; mkdir -p "$MK/lib" "$MK/app/src/main/kotlin/app" "$MK/app/src/main/kotlin/notify"
printf 'package lib\n\nfun <T> same(x: T): T = x\n' > "$MK/lib/Lib.kt"
printf 'package notify\n\nclass Service { fun register() { } }\n' > "$MK/app/src/main/kotlin/notify/Service.kt"
printf 'package app\n\nimport lib.same\nimport notify.Service\n\nclass Main { fun main() { same(make()).register() } }\n' > "$MK/app/src/main/kotlin/app/Main.kt"
printf 'package app\n\nimport notify.Service\n\nfun make() = Service()\n' > "$MK/app/src/main/kotlin/app/Make.kt"
"$KOTLINC" -jvm-target 17 -d "$MK/lib.jar" "$MK/lib" > "$OUT/kotlinc.log" 2>&1 && "$KOTLINC" -jvm-target 17 -cp "$MK/lib.jar" -d "$MK/app/target/classes" "$MK/app/src/main/kotlin" >> "$OUT/kotlinc.log" 2>&1 \
  || { cat "$OUT/kotlinc.log"; fail "kotlinc could not build the project for MCP"; }
cat > "$MK/rules.json" <<'EOF'
{"version": 1, "views": [{"id": "v", "name": "V",
  "groups": [{"id": "app", "name": "App", "match": ["package:app"]},
             {"id": "notify", "name": "Notify", "match": ["package:notify"]}],
  "rules": [{"id": "app-notify", "kind": "forbid", "from": "app", "to": "notify"}]}]}
EOF
set +e; dv check --classes --cp "$MK/app/target/classes" --rules "$MK/rules.json" --format json "$MK/app" > "$MK/check.json" 2> "$MK/check.err"; got=$?; set -e
[ "$got" = 1 ] || { cat "$MK/check.err"; fail "check --classes --cp of a built project: exit $got, expected 1"; }
dvenv python3 -I test/checks/mcp_classes.py "$MK" "$MK/app" "$DV_GO" mcp
}

classes_one_line() {
# Two overloads on one line: javac's exact edges stay, and nothing is placed on the wrong overload.
O="$OUT/one-line"
rm -rf "$O" && mkdir -p "$O/src/main/java/a"
printf 'package a;\n\npublic class Shape {\n    static void f() { } static void f(int x) { Util.touch(); }\n\n    void g() {\n        f(1);\n    }\n}\n' > "$O/src/main/java/a/Shape.java"
printf 'package a;\n\nclass Util {\n    static void touch() { }\n}\n' > "$O/src/main/java/a/Util.java"
javac --release 17 -d "$O/target/classes" "$O"/src/main/java/a/*.java
dv -o "$OUT/one-line-off.json" "$O" > "$OUT/one-line.log" 2>&1 && dv -o "$OUT/one-line-on.json" --classes "$O" >> "$OUT/one-line.log" 2>&1 \
  || { cat "$OUT/one-line.log"; fail "scan of the one-line case failed"; }
grep -q "^java: compiled classes: 2 read, 0 older than their source and left out; 0 dependencies linked to the overload the compiler chose, 0 added$" "$OUT/one-line.log" \
  || { cat "$OUT/one-line.log"; fail "--classes changes two overloads on one line"; }
python3 -I test/checks/same_data.py json "$OUT/one-line-off.json" "$OUT/one-line-on.json"
}

classes_same_name() {
# A main and a test file with the same package and name, each in its classes folder: each class is
# placed in its own file, so the test's lines add nothing to main.
K="$OUT/same-name"
rm -rf "$K" && mkdir -p "$K/src/main/kotlin/a" "$K/src/test/kotlin/a"
printf 'package a\n\nclass Store {\n    fun put(x: Int) = x\n}\n\nclass Target {\n    fun hit() = Store().put(1)\n}\n' > "$K/src/main/kotlin/a/Models.kt"
printf 'package a\n\nclass StoreTest {\n    fun one() = 1\n    fun two() = 2\n    fun three() = 3\n    fun four() = 4\n    fun five() = 5\n    fun six() = 6\n    fun seven() = 7\n    fun eight() = 8\n}\n' > "$K/src/test/kotlin/a/Models.kt"
"$KOTLINC" -jvm-target 17 -d "$K/target/classes" "$K/src/main/kotlin" > "$OUT/kotlinc.log" 2>&1 || { cat "$OUT/kotlinc.log"; fail "kotlinc main"; }
"$KOTLINC" -jvm-target 17 -d "$K/target/test-classes" "$K/src/test/kotlin" > "$OUT/kotlinc.log" 2>&1 || { cat "$OUT/kotlinc.log"; fail "kotlinc test"; }
dv -o "$OUT/same-name-off.json" "$K" > "$OUT/same-name.log" 2>&1 && dv -o "$OUT/same-name-on.json" --classes "$K" >> "$OUT/same-name.log" 2>&1 \
  || { cat "$OUT/same-name.log"; fail "scan of the same-name case failed"; }
grep -q "^java: compiled classes: 3 read, 0 older than their source and left out; 0 dependencies linked to the overload the compiler chose, 0 added$" "$OUT/same-name.log" \
  || { cat "$OUT/same-name.log"; fail "--classes mixes a main and a test file of the same name"; }
python3 -I test/checks/same_data.py json "$OUT/same-name-off.json" "$OUT/same-name-on.json"
}

classes_kotlin() {
# Java code next to Kotlin has its calls with and without a build (FR-052).
B="$OUT/next-to-kotlin"
rm -rf "$B" && mkdir -p "$B/src/main/java/p" "$B/src/main/java/f" "$B/src/main/kotlin/k"
printf 'package f;\n\npublic class Out {\n    public void run() { }\n    public static Out take(k.Base b) { return null; }\n}\n' > "$B/src/main/java/f/Out.java"
printf 'package k\n\nopen class Base { open fun make(): f.Out = f.Out() }\n' > "$B/src/main/kotlin/k/Base.kt"
printf 'package p;\n\nimport k.Base;\n\nclass Returned { void g(Base b) { b.make().run(); } }\nclass Inherited extends Base { void g() { make().run(); } }\nclass Argument { void g(Base b) { f.Out.take(b).run(); } }\n' > "$B/src/main/java/p/Returned.java"
"$KOTLINC" -jvm-target 17 -d "$B/target/classes" "$B/src/main/kotlin" "$B/src/main/java" > "$OUT/kotlinc.log" 2>&1 || { cat "$OUT/kotlinc.log"; fail "kotlinc next to Java"; }
javac --release 17 -cp "$B/target/classes" -d "$B/target/classes" $(find "$B/src/main/java" -name '*.java') || fail "javac next to Kotlin"
dv -o "$OUT/next-off.json" "$B" > "$OUT/next.log" 2>&1 && dv -o "$OUT/next-on.json" --classes --cp "$B/target/classes" "$B" >> "$OUT/next.log" 2>&1 || { cat "$OUT/next.log"; fail "scan of Java next to Kotlin failed"; }
python3 -I -c '
import json, sys
def callers(p):
    d = json.load(open(p)); n = d["nodes"]
    return sorted(n[f]["q"].split(".")[1] for f, t, *_ in d["edges"] if n[t].get("q") == "f.Out.run()")
off, on = map(callers, sys.argv[1:])
sys.exit((off, on) != (["Argument", "Inherited", "Returned"],) * 2 and f"callers of Out.run: {off} without a build, {on} with it")
' "$OUT/next-off.json" "$OUT/next-on.json" || fail "Java code next to Kotlin loses calls"
}

classes_maven() {
# test/fixture-maven built per module: --classes must keep each copy of ex.util.Helper apart and leave
# the reference from client, which has no copy, out (FR-099).
M="$OUT/maven-classes"
rm -rf "$M" && cp -R test/fixture-maven "$M"
javac --release 17 -d "$M/impl/target/classes" $(find "$M/impl/src" -name '*.java')
javac --release 17 -cp "$M/impl/target/classes" -d "$M/app/target/classes" $(find "$M/app/src" -name '*.java')
javac --release 17 -cp "$M/app/target/classes:$M/impl/target/classes" -d "$M/client/target/classes" $(find "$M/client/src" -name '*.java')
dv -o "$OUT/maven-classes.json" --classes "$M" > "$OUT/maven-classes.log" 2>&1 || { cat "$OUT/maven-classes.log"; fail "scan of the built Maven fixture failed"; }
grep -q "^java: compiled classes: 7 read" "$OUT/maven-classes.log" || { cat "$OUT/maven-classes.log"; fail "--classes did not read the 7 classes of the Maven fixture"; }
python3 -I test/checks/maven.py "$OUT/maven-classes.json"
}
classes_java() {
# depviewer's own Java sources, built: javac resolves them exactly, so their classes change nothing.
# A wrong length in the bytecode reader would show here as a dependency the sources do not have.
J="$OUT/self-classes"
rm -rf "$J" && mkdir -p "$J" && cp -R extractors/jvm/src/depviewer "$J/"
javac --release 17 -d "$J/target/classes" "$J"/depviewer/*.java
dv -o "$OUT/self-classes-off.json" "$J" > "$OUT/self-classes.log" 2>&1 && dv -o "$OUT/self-classes-on.json" --classes "$J" >> "$OUT/self-classes.log" 2>&1 \
  || { cat "$OUT/self-classes.log"; fail "scan of depviewer's own classes failed"; }
grep -q "^java: compiled classes: [1-9][0-9]* read, 0 older than their source and left out; 0 dependencies linked to the overload the compiler chose, 0 added$" "$OUT/self-classes.log" \
  || { cat "$OUT/self-classes.log"; fail "the classes of depviewer's Java sources change the model"; }
python3 -I test/checks/same_data.py json "$OUT/self-classes-off.json" "$OUT/self-classes-on.json"
}
