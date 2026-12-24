# Part of scripts/check.sh, which sources it with the clone as working folder: Java and Kotlin files
# outside every src/<set>/{java,kotlin} folder (FR-117) and the names of their modules (FR-118).

# plain_src <file> [text]: a source file below P, with its folder.
plain_src() { mkdir -p "$P/$(dirname "$1")" && printf '%s\n' "${2:-}" > "$P/$1"; }
# plain_tree <name>: P is an empty folder build/plain/<name>.
plain_tree() { P="$OUT/plain/$1"; rm -rf "$P" && mkdir -p "$P"; }
# plain_scan <log> <arguments...>: scans into build/plain/<log>.json, with the log in build/plain/<log>.log.
plain_scan() { L="$OUT/plain/$1"; shift; dv -o "$L.json" "$@" > "$L.log" 2>&1 || { cat "$L.log"; fail "scan $* failed"; }; }
# plain_files <module:path...>: the files of the last scan.
plain_files() { python3 -I test/checks/plain.py "$L.json" "$@" || { cat "$L.log"; fail "$L.json"; }; }
# plain_notes <n>: how many notes the last scan printed.
plain_notes() { [ "$(grep -c "^note: " "$L.log")" = "$1" ] || { cat "$L.log"; fail "$L.log: expected $1 note(s)"; }; }

step_plain() {
step "files outside every source root (spec/wiki/functional-requirements/FR-117-scan-java-and-kotlin-files-outside-every-source-root.md)"
plain_tree outside
plain_src app/src/main/java/a/A.java 'package a; public class A { }'
plain_src tools/gen/src/g/Gen.java 'package g; class Gen { a.A a; }'
plain_scan outside "$P"; plain_files app:src/main/java/a/A.java gen:g/Gen.java; plain_notes 1
grep -qF "note: $P/tools/gen/src is outside every src/<set>/{java,kotlin} folder: 1 file scanned as module gen" "$L.log" \
  || { cat "$L.log"; fail "no note on tools/gen/src"; }
plain_scan outside-excluded --exclude tools "$P"; plain_files app:src/main/java/a/A.java; plain_notes 0
plain_src app/src/integrationTest/java/a/ItA.java 'package a; class ItA { A a; }'
plain_scan sets --exclude tools "$P"; plain_files app:src/main/java/a/A.java 'app:src/integrationTest/java/a/ItA.java!'
plain_scan sets-no-tests --no-tests --exclude tools "$P"; plain_files app:src/main/java/a/A.java
plain_tree resources
plain_src app/src/main/java/a/A.java 'package a; class A { }'
plain_src app/src/test/resources/fixtures/Broken.java 'class {'
plain_src api/com/example/resources/UserResource.java 'package com.example.resources; class UserResource { }'
plain_scan resources "$P"; plain_files app:src/main/java/a/A.java api:com/example/resources/UserResource.java
plain_tree loader
plain_src tool/src/acme/resources/Loader.java 'package acme.resources; class Loader { }'
plain_scan loader "$P"; plain_files tool:acme/resources/Loader.java; plain_notes 0

step "names of plain source roots (spec/wiki/functional-requirements/FR-118-name-a-plain-source-roots-module-after-its-project-folder.md)"
plain_tree names
plain_src codegen/tools/codegen/Gen.java 'package codegen; class Gen { }'
plain_src run/scripts/Run.java 'package a.b; class Run { }'
plain_src kotlin/kt/src/A.kt 'package com.acme'
plain_src kotlin/kt/src/util/B.kt 'package com.acme.util'
plain_src one/services/a/src/X.java 'class X { }'
plain_src one/libs/a/src/Y.java 'class Y { }'
plain_scan codegen "$P/codegen"; plain_files tools:codegen/Gen.java
plain_scan run "$P/run"; plain_files scripts:Run.java
plain_scan kotlin "$P/kotlin"; plain_files kt:A.kt kt:util/B.kt
plain_scan one "$P/one"; plain_files a:X.java a:Y.java; plain_notes 0
plain_src one/services/a/src/Main.java 'class Main { int services; }'
plain_src one/libs/a/src/Main.java 'class Main { int libs; }'
plain_scan clash "$P/one"; plain_files a:X.java a:Y.java a:Main.java; plain_notes 1
grep -qF "note: $P/one/services/a/src/Main.java is left out: module a already has $P/one/libs/a/src/Main.java with the same path" "$L.log" \
  || { cat "$L.log"; fail "no note on the two Main.java"; }
grep -q '"n":"libs"' "$L.json" && ! grep -q '"n":"services"' "$L.json" || fail "the model does not hold the Main.java of libs/a/src"
plain_changed
plain_self
plain_builds
}

# check --changed and SARIF know which of the two Main.java is in the model.
plain_changed() {
R="$OUT/plain/rules.json"
printf '%s' '{"views":[{"id":"v","groups":[{"id":"m","match":["type:Main"]},{"id":"p","match":["package:p"]}],"rules":[{"id":"r","kind":"forbid","from":"m","to":"p"}]}]}' > "$R"
plain_src one/services/a/src/Main.java 'class Main { p.P services; }'
plain_src one/libs/a/src/Main.java 'class Main { p.P libs; }'
plain_src one/libs/a/src/p/P.java 'package p; public class P { }'
printf '%s\n' "$P/one/services/a/src/Main.java" > "$OUT/plain/dropped.txt"
printf '%s\n' "$P/one/libs/a/src/Main.java" > "$OUT/plain/kept.txt"
expect 0 "errors: 0" --rules "$R" --changed "$OUT/plain/dropped.txt" "$P/one"
expect 1 "errors: 1" --rules "$R" --changed "$OUT/plain/kept.txt" "$P/one"
expect 1 "\"uri\": *\"$P/one/libs/a/src/Main.java\"" --rules "$R" --format sarif "$P/one/services" "$P/one/libs"
}

# depviewer's own Java files are the module jvm wherever the scan starts.
plain_self() {
S=extractors/jvm/src
plain_scan self --no-tests .
python3 -I test/checks/plain.py "$L.json" --module jvm "$S" || fail "the scan of the clone lacks files of $S in the module jvm"
grep -q "^note: $S is outside every " "$L.log" || { cat "$L.log"; fail "no note on $S"; }
dv check "$S" > "$OUT/plain/self-check.log" 2>&1 || { cat "$OUT/plain/self-check.log"; fail "$S breaks the rules of its architecture.json"; }
plain_scan self-extractors extractors; python3 -I test/checks/plain.py "$L.json" --module jvm "$S"
plain_tree src
mkdir -p "$P/src/extractors/jvm" && cp -R "$S" "$P/src/extractors/jvm/" && printf 'class Hello { }\n' > "$P/src/Hello.java"
plain_scan self-src "$P/src"; python3 -I test/checks/plain.py "$L.json" --module jvm "$S"
# The first criterion of FR-116: only depviewer's own modules (the plugin for Kotlin has four roots), less those without a toolchain here.
plain_scan self-own --no-tests --exclude 'test/**' --exclude build .
python3 -I -c '
import json, sys
got = sorted(n["n"] for n in json.load(open(sys.argv[1]))["nodes"] if n["k"] == "module")
want = ["depviewer-go-extractor", "github.com/flbaue/depviewer", "jvm", "kotlin", "v2.2", "v2.3", "v2.4"] + (["depviewer-typescript-extractor"] if sys.argv[2] else []) + (["depviewer_dart_extractor"] if sys.argv[3] else [])
sys.exit(got != sorted(want) and f"modules {got}, expected {sorted(want)}")' "$L.json" "$HAVE_TS" "$HAVE_DART" || fail "modules of the clone without test/ and build/"
}

# The jars and the compiled classes of a plain root are found in the folder above src and in the
# scanned folder, where a scan found them while the scanned folder was the root.
plain_builds() {
plain_tree builds
plain_src lib/q/Q.java 'package q; public class Q { }'
javac --release 17 -d "$P/lib/classes" "$P/lib/q/Q.java"
for d in app/lib app/target; do mkdir -p "$P/scan/$d"; done
jar cf "$P/scan/app/lib/q.jar" -C "$P/lib/classes" .
plain_src scan/app/src/a/A.java 'package a; class A { q.Q q; static void f(long x) { } static void f(int x) { } void g() { f(1); } }'
javac --release 17 -cp "$P/lib/classes" -d "$P/scan/app/target/classes" "$P/scan/app/src/a/A.java"
for start in scan scan/app scan/app/src; do
  plain_scan builds --classes "$P/$start"
  grep -q '"errors":0,' "$L.json" || { cat "$L.log"; fail "$start: app/lib/q.jar is not on the classpath"; }
  grep -q "^java: compiled classes: 1 read, 0 older" "$L.log" || { cat "$L.log"; fail "$start: the classes in app/target are not read"; }
done
mkdir -p "$P/scan/lib" && mv "$P/scan/app/lib/q.jar" "$P/scan/lib/" && mv "$P/scan/app/target" "$P/scan/"
plain_scan builds --classes "$P/scan"
grep -q '"errors":0,' "$L.json" && grep -q "^java: compiled classes: 1 read, 0 older" "$L.log" || { cat "$L.log"; fail "lib/ and target/ of the scanned folder are not used"; }
plain_classes
}

# Compiled classes near several plain roots go to the file they come from, or to none: no copy of a
# class gets the uses of another one's (FR-070), and a class older than its source stays out.
plain_classes() {
plain_tree classes
plain_src services/a/src/X.java 'class X { }'
plain_src libs/a/src/Y.java 'class Y {
  void f() { Z.z(); }
  void g() { }
}'
plain_src libs/a/src/Z.java 'class Z { static void z() { } }'
javac --release 17 -d "$P/target/classes" "$P"/services/a/src/X.java "$P"/libs/a/src/*.java
touch -t 202001010000 "$P/target/classes/Y.class"
plain_src libs/a/src/Y.java 'class Y {
  void g() { }
  void f() { Z.z(); }
}'
plain_scan classes --classes "$P"
grep -q "^java: compiled classes: 2 read, 1 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a stale class of a plain root is read"; }
plain_tree copies
plain_src src/main/java/a/A.java 'package a; class A {
  void one() { }
  void g() {
    B.b(); } }'
plain_src src/main/java/a/B.java 'package a; class B { static void b() { } }'
javac --release 17 -d "$P/target/classes" "$P"/src/main/java/a/*.java
plain_src examples/src/a/A.java 'package a; class A {
  void two() {
    int i = 0;
    i++; } }'
plain_src examples/src/a/B.java 'package a; class B { static void b() { } }'
touch "$P"/target/classes/a/*.class
plain_scan copies --classes "$P"
grep -q "^java: compiled classes: 2 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a copy of a class gets the uses of the project's class"; }
plain_scan copies-excluded --exclude src/main --classes "$P"
grep -q "^java: compiled classes: 0 read" "$L.log" || { cat "$L.log"; fail "a copy gets the uses of an excluded class"; }
# The same with copies in the project's own folder.
mkdir -p "$P/a" && cp "$P"/examples/src/a/*.java "$P/a/" && touch "$P"/target/classes/a/*.class
plain_scan copies-inside --exclude src --exclude examples --classes "$P"
grep -q "^java: compiled classes: 0 read, 0 older" "$L.log" || { cat "$L.log"; fail "a copy in the project's folder gets the uses of an excluded class"; }
# A src folder that cannot be read does not stop the scan.
chmod 000 "$P/src"
if ls "$P/src" >/dev/null 2>&1; then
  skip "unreadable src folder skipped: root reads it anyway"
else
  (plain_scan src-unreadable --exclude src --exclude examples --classes "$P" && grep -q "^java: compiled classes: 0 read" "$L.log") || { chmod 755 "$P/src"; fail "an unreadable src folder stops the scan or lends its classes"; }
fi
chmod 755 "$P/src"
# Its jars still count for them, also when none of its sources is scanned.
plain_tree jars
plain_src src/test/java/m/T.java 'package m; class T { }'
plain_src examples/src/a/A.java 'package a; class A { q.Q q; }'
mkdir -p "$P/lib" && jar cf "$P/lib/q.jar" -C "$OUT/plain/builds/lib/classes" .
plain_scan jars --no-tests "$P"
grep -q '"errors":0,' "$L.json" || { cat "$L.log"; fail "lib/ of a project without scanned sources is not used"; }
# The class of a file that a clash left out: its place in the model is another file's.
plain_tree contested
plain_src services/a/src/Main.java 'class Main {
  void one() { }
  void two() {
    X.x(); } }'
plain_src services/a/src/X.java 'class X { static void x() { } }'
javac --release 17 -d "$P/target/classes" "$P"/services/a/src/*.java
plain_src libs/a/src/Main.java 'class Main {
  void other() {
    int i = 0;
    i++; } }'
touch "$P"/target/classes/*.class
plain_scan contested --classes "$P"
grep -q "^java: compiled classes: 1 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a file gets the uses of the one left out for it"; }
# Nor with inputs that overlap, in any order.
plain_src libs/a/src/X.java 'class X { static void x() { } }'
touch "$P"/target/classes/*.class
for order in "services ." ". services" "services/a/src ."; do
  plain_scan contested-overlap --classes $(for i in $order; do echo "$P/$i"; done)
  grep -q "^java: compiled classes: 0 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a file gets the uses of the one left out with the inputs $order"; }
done
rm "$P/libs/a/src/X.java"
# A third file that fits the class does not get it either.
mkdir -p "$P/c/src" && cp "$P/libs/a/src/Main.java" "$P/c/src/" && touch "$P"/target/classes/*.class
plain_scan contested-third --classes "$P"
grep -q "^java: compiled classes: 1 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a third file gets the uses of the one left out"; }
# With a build folder of its own, the kept file has its class.
javac --release 17 -d "$P/libs/a/target/classes" "$P/libs/a/src/Main.java"
plain_scan contested-kept --classes "$P"
grep -q "^java: compiled classes: 2 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a kept file loses the class in its own project folder"; }
# The same with both roots, a and a/src, in one project folder.
plain_tree contested-own
plain_src a/src/p/Main.java 'package p; class Main {
  void one() { }
  void two() {
    X.x(); } }'
plain_src a/src/p/X.java 'package p; class X { static void x() { } }'
javac --release 17 -d "$P/a/target/classes" "$P"/a/src/p/*.java
plain_src a/p/Main.java 'package p; class Main {
  void other() {
    int i = 0;
    i++; } }'
touch "$P"/a/target/classes/p/*.class
plain_scan contested-own --classes "$P"
grep -q "^java: compiled classes: 1 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a file in the project folder gets the uses of the one left out for it"; }
plain_scan contested-own-overlap --classes "$P/a/src/p" "$P"
grep -q "^java: compiled classes: 1 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a file gets the uses of the one left out when its package folder is scanned first"; }
mkdir -p "$P/a/b/src/p" && cp "$P/a/p/Main.java" "$P/a/b/src/p/" && touch "$P"/a/target/classes/p/*.class
plain_scan contested-own-third --classes "$P/a"
grep -q "^java: compiled classes: 1 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a third file gets the uses of the one left out in a project folder"; }
# A root's own project folder comes before the scan's other modules, here a copy of the class.
plain_tree own
plain_src src/a/A.java 'package a; class A { void f() { } }'
plain_src examples/src/a/A.java 'package a; class A { }'
javac --release 17 -d "$P/target/classes" "$P/src/a/A.java"
plain_scan own --classes "$P"
grep -q "^java: compiled classes: 1 read, 0 older" "$L.log" || { cat "$L.log"; fail "a plain project loses its own classes to a copy"; }
}
