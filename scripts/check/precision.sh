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
python3 -I test/checks/classes.py "$OUT/fixture-classes.json" names > /dev/null || fail "without --classes, the overload is not linked by name"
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
classes_maven
classes_same_name
classes_one_line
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

step_trust() {
step "the opt-in --trust-project (spec/wiki/functional-requirements/FR-105-run-the-projects-build-only-when-trusted.md)"
# A TypeScript in the project folder whose main script writes a marker: without the opt-in it never
# runs, with it it does (CON-014).
if [ -n "$HAVE_TS" ]; then
  T="$(pwd -P)/$OUT/trust-ts"; rm -rf "$T" "$T.marker" && cp -R test/fixture-ts "$T" && mkdir -p "$T/node_modules/typescript"
  printf '{"name": "typescript", "version": "5.9.3", "main": "index.js"}\n' > "$T/node_modules/typescript/package.json"
  printf 'require("fs").writeFileSync(%s, "ran\\n");\nmodule.exports = require(%s);\n' \
    "\"$T.marker\"" "\"$(pwd -P)/extractors/typescript/node_modules/typescript\"" > "$T/node_modules/typescript/index.js"
  dv -o "$T-static.json" "$T" > "$T-static.log" 2>&1 || { cat "$T-static.log"; fail "scan without --trust-project failed"; }
  [ ! -e "$T.marker" ] || fail "the project's TypeScript ran without --trust-project"
  grep -qF "TypeScript/JavaScript: TypeScript (project: $T/node_modules/typescript) runs only with --trust-project, trying the next one" "$T-static.log" \
    || { cat "$T-static.log"; fail "the project's TypeScript is not named as left out"; }
  python3 -I -c 'import json,sys; a=json.load(open(sys.argv[1]))["analysis"]; sys.exit(not (len(a) == 1 and a[0]["source"] != "project" and "trusted" not in a[0]))' "$T-static.json" \
    || fail "without --trust-project the analysis does not record another TypeScript in the static mode"
  dv -o "$T-trusted.json" --trust-project "$T" > "$T-trusted.log" 2>&1 || { cat "$T-trusted.log"; fail "scan with --trust-project failed"; }
  [ -e "$T.marker" ] || { cat "$T-trusted.log"; fail "the project's TypeScript did not run with --trust-project"; }
  grep -q "^--trust-project: code of the project may run and use the network: " "$T-trusted.log" || { cat "$T-trusted.log"; fail "--trust-project is not said on stderr"; }
  python3 -I -c 'import json,sys; a=json.load(open(sys.argv[1]))["analysis"]; sys.exit(not (len(a) == 1 and a[0]["source"] == "project" and a[0].get("trusted") is True))' "$T-trusted.json" \
    || fail "with --trust-project the analysis does not record the project's TypeScript as trusted"
  python3 -I test/checks/typescript.py "$T-trusted.json" > /dev/null
else
  skip "TypeScript case skipped: node not installed (set DEPVIEWER_NODE)"
fi
# A processor that writes a source file: with the opt-in it runs, and what it writes goes to a temporary
# folder, not to the folder the scan runs in.
P="$(pwd -P)/$OUT/trust-proc"; rm -rf "$P" && mkdir -p "$P/src/gen" "$P/classes/META-INF/services" "$P/cwd"
cat > "$P/src/gen/Gen.java" <<'JAVA'
package gen;

import java.io.Writer;
import java.util.Set;
import javax.annotation.processing.*;
import javax.lang.model.SourceVersion;
import javax.lang.model.element.TypeElement;

@SupportedAnnotationTypes("*")
public class Gen extends AbstractProcessor {
    boolean done;

    @Override
    public SourceVersion getSupportedSourceVersion() { return SourceVersion.latestSupported(); }

    @Override
    public boolean process(Set<? extends TypeElement> annotations, RoundEnvironment env) {
        if (done) return false;
        done = true;
        try (Writer w = processingEnv.getFiler().createSourceFile("gen.Generated").openWriter()) {
            w.write("package gen; public class Generated {}");
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
        return false;
    }
}
JAVA
javac --release 17 -d "$P/classes" "$P/src/gen/Gen.java" && echo gen.Gen > "$P/classes/META-INF/services/javax.annotation.processing.Processor"
cp -R test/fixture "$P/project" && mkdir -p "$P/project/lib" && (cd "$P/classes" && jar cf "$P/project/lib/gen.jar" .)
printf 'package com.example.app;\n\nclass UsesGen {\n    Object make() {\n        return new gen.Generated();\n    }\n}\n' > "$P/project/src/main/java/com/example/app/UsesGen.java"
dvenv sh -c 'cd "$1" && shift && exec "$@"' sh "$P/cwd" "$DV_GO" --trust-project -o "$P/out.json" "$P/project" > "$P/scan.log" 2>&1 || { cat "$P/scan.log"; fail "scan with a processor failed"; }
[ -z "$(find "$P/cwd" "$P/project" -name Generated.java)" ] || fail "--trust-project: a processor wrote its source into the scan's folders"
# The class the processor wrote is neither a node nor an external, and the reference to it is left out.
python3 -I -c 'import json,sys; n=json.load(open(sys.argv[1]))["nodes"]; bad=[x.get("q") for x in n if "Generated" in x.get("q", "")]; sys.exit(str(bad) if bad else 0)' "$P/out.json" \
  || fail "--trust-project: a class a processor generated is in the model"
[ -z "$(find "${TMPDIR:-/tmp}" -maxdepth 1 -name 'depviewer-javac*' 2>/dev/null)" ] || fail "--trust-project: javac's temporary folder is left"
# A getter Lombok generates: with the opt-in javac runs Lombok from the classpath (lib/), and a call of
# the getter links to its class; without it the call is unresolved. The getter is not in the model.
need_lombok
[ -n "$LOMBOK" ] || return 0
L="$OUT/trust-lombok"; rm -rf "$L" && cp -R test/fixture "$L" && mkdir -p "$L/lib" && cp "$LOMBOK" "$L/lib/"
mkdir -p "$L/src/main/java/com/example/customer"
printf 'package com.example.customer;\n\n@lombok.Getter\n@lombok.Builder(toBuilder = true, builderMethodName = "builder")\npublic class Customer {\n    private final String name;\n}\n' > "$L/src/main/java/com/example/customer/Customer.java"
printf 'package com.example.customer;\n\npublic class Greeting {\n    String text(Customer customer) {\n        return "hello " + customer.getName();\n    }\n\n    Customer make() {\n        return Customer.builder().name("bo").build();\n    }\n}\n' > "$L/src/main/java/com/example/customer/Greeting.java"
# Real declarations the test for generated ones must keep: a compact record constructor and a class
# with a comment before its name.
printf 'package com.example.customer;\n\npublic record Money(long cents) {\n    public Money {\n        if (cents < 0) throw new IllegalArgumentException(Tax.rate());\n    }\n}\n\nclass /* note */ Tax {\n    static String rate() { return "0"; }\n}\n' > "$L/src/main/java/com/example/customer/Money.java"
for mode in static trusted; do
  opt=; [ $mode = static ] || opt=--trust-project
  dv -o "$L-$mode.json" $opt "$L" > "$L-$mode.log" 2>&1 || { cat "$L-$mode.log"; fail "Lombok scan ($mode) failed"; }
  python3 -I - "$L-$mode.json" "$mode" <<'PY' || { cat "$L-$mode.log"; fail "Lombok case ($mode): see above"; }
import json, sys
d = json.load(open(sys.argv[1])); n = d["nodes"]; k = d["edgeKinds"]
q = {i: x.get("q", "") for i, x in enumerate(n)}
text = [i for i in q if q[i] == "com.example.customer.Greeting.text(Customer)"]
assert len(text) == 1, "no Greeting.text(Customer)"
calls = {q[t] for f, t, kind, c, l in d["edges"] if f == text[0] and k[kind] == "call"}
targets = {q[t] for f, t, kind, c, l in d["edges"] if f == text[0]}
generated = [x["q"] for x in n if x.get("k") in ("method", "field", "class", "ctor") and any(g in x.get("q", "") for g in ("getName", "uilder"))]
assert not generated, f"generated members are in the model: {generated}"
assert not [x for x in n if x.get("k") == "ext-type" and x.get("q", "").startswith("com.example.customer")], "a project class is also an external"
money = [i for i in q if q[i] == "com.example.customer.Money.Money(long)"]
assert money and "com.example.customer.Tax.rate()" in {q[t] for f, t, kind, c, l in d["edges"] if f == money[0]}, "the compact constructor or the class Tax is missing"
if sys.argv[2] == "trusted":
    assert calls == {"com.example.customer.Customer"}, f"with --trust-project the call links to {calls}"
    make = [i for i in q if q[i] == "com.example.customer.Greeting.make()"]
    made = {q[t] for f, t, kind, c, l in d["edges"] if f == make[0]}
    assert made <= {"com.example.customer.Customer"} and made, f"Customer.builder()... links to {made}"
else:
    assert not calls and "?com.example.customer.Customer.getName" in targets, f"without --trust-project the call is not unresolved: {targets}"
PY
done
echo ok
}
