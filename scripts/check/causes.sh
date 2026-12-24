# Part of scripts/check.sh, which sources it with the clone as working folder: why a scan is not complete
# (FR-148), with one scan behind each cause. internal/toolchain/causes_test.go has those that need a broken tool.

step_causes() {
step "the causes of an incomplete scan (spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md)"
W="$OUT/causes"; rm -rf "$W"; mkdir -p "$W"
causes_java
if [ -n "$HAVE_GO" ]; then causes_go; else skip "Go cases skipped: go not installed (set DEPVIEWER_GO)"; fi
if [ -n "$HAVE_TS" ]; then causes_ts; else skip "TypeScript cases skipped: node not installed (set DEPVIEWER_NODE)"; fi
if [ -n "$HAVE_DART" ]; then causes_dart; else skip "Dart cases skipped: dart not installed (set DEPVIEWER_DART)"; fi
echo ok
}

# causes_of <name> <project> <language/code[/text]...>: a scan of the project has these causes in the reports
# of check and query, and one note for each in its messages.
causes_of() {
n=$1 p=$2; shift 2
dv -o "$W/$n.json" --cp "${CP:-}" "$p" > "$W/$n.log" 2>&1 || { cat "$W/$n.log"; fail "scan of $n failed"; }
printf '{"views": [{"id": "v", "groups": [], "rules": [{"id": "r", "kind": "no-cycles", "level": "type"}]}]}\n' > "$W/rules.json"
dv check --format json --rules "$W/rules.json" --model "$W/$n.json" > "$W/$n.check.json" 2> /dev/null || [ -s "$W/$n.check.json" ] || fail "check of $n failed"
dv query cycles --format json --model "$W/$n.json" > "$W/$n.query.json" || [ $? = 1 ] || fail "query of $n failed" # 1: no cycle
for r in check query; do python3 -I test/checks/causes.py "$W/$n.$r.json" "$@"; done
for c; do
  code=${c#*/}; code=${code%%/*}
  [ "$(grep -c "^note: .*: $code: " "$W/$n.log")" -ge 1 ] || { cat "$W/$n.log"; fail "$n: no note names $code"; }
done
[ -n "$*" ] || ! grep '^note: ' "$W/$n.log" || fail "$n: a complete scan has a note"
}

causes_java() {
# The fixture has no JUnit jar, and its Java code refers to Kotlin.
causes_of fixture test/fixture java/java-library-missing/--cp java/java-library-missing/org.junit.jupiter.api "java/java-kotlin-references/--classes --cp"
J="$W/java/src/main/java/p"; mkdir -p "$J/q" "$W/java/src/main/kotlin/p/k"
printf 'package p.k\n\nclass K\nobject O { @JvmField val N = 1 }\nfun top() = 1\n' > "$W/java/src/main/kotlin/p/k/K.kt"
printf 'package p\n\nclass Near\n' > "$W/java/src/main/kotlin/p/Near.kt"
printf 'package p;\n\nimport java.util.List;\n\npublic class Ok { List<String> l; }\n' > "$J/Ok.java"
causes_of complete "$W/java"
printf 'package p;\n\nimport p.k.K;\nimport p.k.*;\nimport static p.k.KKt.top;\nimport static p.k.O.*;\n\nclass A { K k; int t = top() + N; Near n; p.k.K q; }\n' > "$J/A.java"
causes_of kotlin "$W/java" java/java-kotlin-references
printf 'package p;\n\nimport org.lib.Thing;\nimport static org.other.Tool.run;\n\nclass B { Thing t; Object o = run(t); org.third.X x; }\n' > "$J/B.java"
causes_of library "$W/java" java/java-kotlin-references java/java-library-missing/org.lib java/java-library-missing/org.other java/java-library-missing/org.third
rm "$J/B.java"
# Java code that uses what Kotlin code returns: the errors are expected, and the lost call is a known limit.
mkdir -p "$W/java/src/main/java/f"
printf 'package f;\n\npublic class F { public void run() { } }\n' > "$W/java/src/main/java/f/F.java"
printf 'package p.k\n\nopen class Base {\n    val size = 1\n    fun make(): f.F = f.F()\n}\n' > "$W/java/src/main/kotlin/p/k/Base.kt"
printf 'package p;\n\nimport p.k.Base;\n\nclass D extends Base { void g(Base b) { b.make().run(); make(); int n = getSize(); } }\n' > "$J/D.java"
causes_of returns "$W/java" java/java-kotlin-references
grep -q '"limits":\[.*{"language":"java","kind":"calls on what Kotlin code returns or passes to a lambda, calls of members inherited from it"}' "$W/returns.check.json" || fail "the calls on what Kotlin code returns are no known limit"
dv query dependencies type:p.D --model "$W/returns.json" > "$W/returns.txt"
grep -q 'p.k.Base.make' "$W/returns.txt" || { cat "$W/returns.txt"; fail "a call of a Kotlin method is lost"; }
! grep -q 'f.F' "$W/returns.txt" || fail "calls on what Kotlin code returns are recorded: no known limit any more, see internal/arch/gaps.go"
# What Java code inherits from Kotlin, overrides of it and lambdas for its interfaces.
printf 'package p.k\n\nopen class Sub : Base()\nfun interface Job { fun run(x: f.F) }\nobject Jobs { @JvmStatic fun start(j: Job) {} }\n' > "$W/java/src/main/kotlin/p/k/Sub.kt"
printf 'package p;\n\nimport p.k.*;\n\nclass D extends Sub {\n    @Override public f.F make() { return super.make(); }\n    void use(Job j) { }\n    void g() { int n = getSize(); this.make(); use(x -> x.run()); Jobs.start(x -> x.run()); }\n    class In { void h() { make(); D.this.make(); } }\n    Object an = new Base() { void h() { make(); this.make(); } };\n    void local() { class L extends Base { void h() { make(); } } }\n}\nclass G { void g(D d) { d.make(); } }\n' > "$J/D.java"
causes_of inherits "$W/java" java/java-kotlin-references
dv query dependencies type:p.D --model "$W/inherits.json" > "$W/inherits.txt"
! grep 'Base.make\|F.run' "$W/inherits.txt" || fail "calls of inherited Kotlin members or on lambda parameters are recorded: no known limit any more, see internal/arch/gaps.go"
printf 'package p.k\n\nopen class KEx(m: String) : RuntimeException(m)\nopen class Q { class Nested }\ninterface KJ : p.JI\nfun interface Act { fun go() }\n' > "$W/java/src/main/kotlin/p/k/Supers.kt"
printf 'package p;\n\npublic interface JI { }\n' > "$J/JI.java"
# javac loses a call with an argument that needs a Kotlin supertype. No known limit names it, so the scan is not complete.
printf 'package p;\n\nimport p.k.*;\n\nclass T { void take(JI j) { } }\nclass E implements KJ { void f(T t) { t.take(new E()); } }\n' > "$J/E.java"
causes_of argument "$W/java" java/java-kotlin-references java/other-errors
dv query dependencies type:p.E --model "$W/argument.json" > "$W/argument.txt"
! grep 'p.T.take(JI)' "$W/argument.txt" || fail "a call with an argument of a Kotlin supertype is recorded: it needs no other-errors any more"
printf 'package p;\n\nimport p.k.*;\n\nclass T { void lam(Act a) { } }\nclass E { void f(T t) { t.lam(() -> { }); } }\n' > "$J/E.java"
causes_of lambda "$W/java" java/java-kotlin-references java/other-errors
# Errors that Kotlin does not explain stay errors, also in a file that imports Kotlin code.
for body in 'class E extends GeneratedBase { Base b; void g() { gone().run(); } }' 'class E { Base b; int x = "s"; }' 'class E { Base b; void f( { } }' \
  'class E { Base b; void g(f.F o) { o.make(); } }' 'class E { Base b; void g() { getSize(); } }' 'class E { Base b; void g() { size.trim(); } }' \
  'class E { Base b; void g() { this.make().run(); } }' 'class E { Base b; int g() { return this.size; } }' 'class E { Base b; Object g() { return new Object() { void h() { make(); } }; } }' \
  'class J { } class E extends J { Base b; void g() { super.make(); } }' 'class J { } class E extends J { Base b; @Override public f.F make() { return null; } }' \
  'class E extends Base { class In { void g() { In.this.make(); } } }' 'class E { class In extends Base { void g() { E.this.make(); } } }' \
  'class E extends p.k.KEx { Base b; E() { super("x"); } String s = new E(); }' 'class E extends p.k.KEx { Base b; E() { super("x"); } Runnable r() { return new E(); } }' \
  'class E implements p.k.KJ { Base b; JI[] a = new E(); }' \
  'class E extends Base { make m; }' 'class E extends p.k.Q { Base b; Gone m; }'; do
  printf 'package p;\n\nimport p.k.Base;\n\n%s\n' "$body" > "$J/E.java"
  causes_of mixed "$W/java" java/java-kotlin-references java/other-errors
done
# A wildcard import brings only what the Kotlin type or file has.
for body in 'class E extends GeneratedBase { void g() { top(); } }' 'class E { void g() { top(); missing.run(); } }' 'class J { } class E extends J { @Override public int top() { return 1; } int g() { return top(); } }' \
  'class E { K c; int g() { return top(); } }' 'class E { int g() { notify.send(); return top(); } }'; do
  printf 'package p;\n\nimport static p.k.KKt.*;\n\n%s\n' "$body" > "$J/E.java"
  causes_of wildcard "$W/java" java/java-kotlin-references java/other-errors
done
printf 'package p;\n\nimport p.k.Base.*;\n\nclass E { Gone g; }\n' > "$J/E.java"
causes_of nested "$W/java" java/java-kotlin-references java/other-errors
printf 'package p.k\n\nclass Comp {\n    class In\n    companion object {\n        @JvmStatic fun of(): Comp = Comp()\n        const val MAX = 1\n    }\n}\n' > "$W/java/src/main/kotlin/p/k/Comp.kt"
printf 'package p;\n\nimport p.k.Comp.*;\nimport p.k.Comp.Companion;\nimport static p.k.Comp.of;\nimport static p.k.Comp.*;\nimport static p.k.KKt.*;\n\nclass E { In in; int g() { of(); top(); return MAX + p.k.Comp.Companion.of().hashCode(); } }\n' > "$J/E.java"
causes_of companion "$W/java" java/java-kotlin-references
printf 'package p.k\n\nobject Obj {\n    fun go() {}\n}\n' > "$W/java/src/main/kotlin/p/k/Obj.kt"
printf 'package p;\n\nimport static p.k.Obj.INSTANCE;\n\nclass E { void g() { INSTANCE.go(); } }\n' > "$J/E.java"
causes_of instance "$W/java" java/java-kotlin-references
# A class that a Kotlin type of the project does not have is no library.
for name in 'p.k.Base.Gone' 'static p.k.Base.Gone.x'; do
  printf 'package p;\n\nimport %s;\n\nclass E { int x = "s"; }\n' "$name" > "$J/E.java"
  causes_of nolibrary "$W/java" java/java-kotlin-references java/other-errors
done
rm "$J/A.java" "$J/D.java"
# A class that the project's own Kotlin package does not have is no library.
printf 'package p;\n\nimport p.k.Gone;\n\nclass E { Gone g; }\n' > "$J/E.java"
causes_of gone "$W/java" java/other-errors
rm "$J/E.java"
# A library that another one needs.
mkdir -p "$W/lib/src/y" "$W/lib/src/z" "$W/lib/classes" "$W/needs/src/main/java/p"
printf 'package z;\n\npublic class Base { }\n' > "$W/lib/src/z/Base.java"
printf 'package y;\n\npublic class Mid extends z.Base { public void m() { } }\n' > "$W/lib/src/y/Mid.java"
javac --release 17 -d "$W/lib/classes" "$W"/lib/src/*/*.java; rm -r "$W/lib/classes/z"
printf 'package p;\n\nimport y.Mid;\n\nclass A { void g(Mid m) { m.m(); } }\n' > "$W/needs/src/main/java/p/A.java"
(CP="$W/lib/classes"; causes_of needs "$W/needs" java/java-library-missing/z)
# A mistake in the project's own code is neither.
printf 'package p;\n\nimport p.q.Gone;\n\nclass C { Gone g; int x = "s"; }\n' > "$J/C.java"
printf 'package p.q;\n\npublic class Here { }\n' > "$J/q/Here.java"
causes_of own "$W/java" java/other-errors
}

causes_go() {
(export GOPROXY=off GOTOOLCHAIN=local
 causes_of go test/fixture-go "go/go-module-missing/go mod download" go/go-module-missing/example.com/missing/thing go/go-too-old go/other-errors)
}

causes_ts() {
need_ts
T="$W/ts"; mkdir -p "$T/src" "$T/node_modules/there"
printf '{"name": "t"}\n' > "$T/package.json"
printf 'export const x = 1;\n' > "$T/src/ok.ts"
causes_of ts-complete "$T"
printf 'import { a } from "@scope/lib/sub";\nimport b from "plain";\nimport fs from "node:fs";\nexport const c: string = a(b, fs);\nexport const wrong: number = "s";\n' > "$T/src/a.ts"
causes_of ts-missing "$T" "typescript/npm-packages-missing/npm install" typescript/npm-packages-missing/@scope/lib typescript/npm-packages-missing/plain typescript/npm-packages-missing/@types/node
printf 'import { y } from "./gone";\nimport z from "there";\nimport w from "@/alias";\nexport const v = [y, z, w];\n' > "$T/src/a.ts"
causes_of ts-own "$T" typescript/other-errors
printf 'describe("x", () => { it("y", () => {}); });\n' > "$T/src/a.ts"
causes_of ts-test "$T" "typescript/npm-packages-missing/@types/jest or @types/mocha"
printf '{"name": "t", "devDependencies": {"@types/mocha": "1"}}\n' > "$T/package.json"
causes_of ts-mocha "$T" "typescript/npm-packages-missing/: @types/mocha."
mkdir -p "$W/node_modules/@types/jest"; printf '{"name": "t"}\n' > "$T/package.json"
causes_of ts-installed "$T" typescript/other-errors
rm -r "$W/node_modules"
printf 'export const q = $("a");\n' > "$T/src/a.ts"
causes_of ts-jquery "$T" typescript/npm-packages-missing/@types/jquery
# The same names in plain JavaScript, which TypeScript does not check.
rm "$T/src/a.ts"; printf 'describe("x", () => { it("y", () => {}); });\n' > "$T/src/a.test.js"
causes_of js-test "$T" "typescript/npm-packages-missing/@types/jest or @types/mocha"
printf '$("a");\n' > "$T/src/a.test.js"
causes_of js-jquery "$T" typescript/npm-packages-missing/@types/jquery
rm "$T/src/a.test.js"
# A folder of the module is no package that package.json lists.
mkdir "$T/graphql"; printf 'export const s = 1;\n' > "$T/graphql/schema.ts"; printf 'import { parse } from "graphql";\nexport const p = parse;\n' > "$T/src/a.ts"
causes_of ts-folder "$T" typescript/other-errors
printf '{"name": "t", "dependencies": {"graphql": "16"}}\n' > "$T/package.json"
causes_of ts-listed "$T" typescript/npm-packages-missing/graphql
}

causes_dart() {
need_dart_errors
causes_of dart-got "$OUT/dart-errors"
cp -R test/fixture-dart "$W/dart"; find "$W/dart" -name .dart_tool -prune -exec rm -r {} +
causes_of dart "$W/dart" "dart/dart-packages-missing/dart pub get"
[ "$(grep -c 'dart pub get' "$W/dart.log")" = 1 ] || { cat "$W/dart.log"; fail "dart pub get is not suggested once for shop_app, the only package with errors"; }
mkdir -p "$W/typo/lib" "$W/typo/.dart_tool"
printf 'name: typo\nenvironment:\n  sdk: ">=3.0.0 <4.0.0"\n' > "$W/typo/pubspec.yaml"
printf '{"configVersion": 2, "packages": []}\n' > "$W/typo/.dart_tool/package_config.json"
printf 'int one() => "s";\n' > "$W/typo/lib/a.dart"
causes_of dart-typo "$W/typo" dart/other-errors
}
