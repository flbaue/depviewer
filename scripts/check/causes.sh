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

# without_kotlinc <folder>: the PATH without kotlinc. It can be next to all other tools, as in /usr/bin of the
# runner, so links to these, in the folder, replace a folder of the PATH that has it.
without_kotlinc() {
i=0
printf '%s\n' "$PATH" | tr : '\n' | while read -r d; do
  if [ -e "$d/kotlinc" ]; then
    i=$((i + 1)); mkdir -p "$1/$i"; ln -s "$d"/* "$1/$i/"; rm "$1/$i/kotlinc"; d="$(cd "$1/$i" && pwd -P)"
  fi
  printf '%s:' "$d"
done | sed 's/:$//'
}

causes_java() {
# The fixture has no JUnit jar, for either language.
causes_of fixture test/fixture java/java-library-missing/--cp java/java-library-missing/org.junit.jupiter.api kotlin/kotlin-library-missing/--cp kotlin/kotlin-library-missing/org.junit.jupiter.api
causes_next_to_kotlin
(PATH=$(without_kotlinc "$W/path"); DV_KOTLIN=; causes_skipped)
# A library that another one needs.
mkdir -p "$W/lib/src/y" "$W/lib/src/z" "$W/lib/classes" "$W/needs/src/main/java/p"
printf 'package z;\n\npublic class Base { }\n' > "$W/lib/src/z/Base.java"
printf 'package y;\n\npublic class Mid extends z.Base { public void m() { } }\n' > "$W/lib/src/y/Mid.java"
javac --release 17 -d "$W/lib/classes" "$W"/lib/src/*/*.java; rm -r "$W/lib/classes/z"
printf 'package p;\n\nimport y.Mid;\n\nclass A { void g(Mid m) { m.m(); } }\n' > "$W/needs/src/main/java/p/A.java"
(CP="$W/lib/classes"; causes_of needs "$W/needs" java/java-library-missing/z)
# A mistake in the project's own code is neither.
J="$W/java/src/main/java/p"
printf 'package p;\n\nimport p.q.Gone;\n\nclass C { Gone g; int x = "s"; }\n' > "$J/C.java"
printf 'package p.q;\n\npublic class Here { }\n' > "$J/q/Here.java"
causes_of own "$W/java" java/other-errors
causes_broken_off
}

# javac throws an exception on a cast to an interface whose own interface is missing, and the first one ends its analysis.
# Each costs the rest of its class, not the scan: every such file is named, a class loses nothing by those it extends,
# and the errors in classes that javac had not reached count too.
causes_broken_off() {
B="$W/broken/src/main/java/p"; mkdir -p "$B"
printf 'package p;\n\ninterface To<T> extends gone.lib.Gone<T> { }\n' > "$B/To.java"
printf 'package p;\n\ninterface From<T> { }\n' > "$B/From.java"
for c in One Two Three "Deep extends Mid" "Mid extends Top" Top; do
  printf 'package p;\n\nclass %s {\n    Object before() { return new Used(); }\n    To<String> cast(From<String> f) { return (To<String>) f; }\n    Object after() { return new Used(); }\n}\n' "$c" > "$B/${c%% *}.java"
done
# javac analyses a class in a method or an initializer apart from the one around it when its superclass is broken.
printf 'package p;\n\nclass Inner {\n    Object a = new Top() { To<String> own(From<String> f) { return (To<String>) f; } };\n    void m() { class L extends Mid { To<String> own(From<String> f) { return (To<String>) f; } } }\n}\n' > "$B/Inner.java"
# Names without an element in a file that javac analysed in full, as the types around them are missing.
printf 'package p;\n\nclass Fine extends gone.lib.Sup {\n    Fine(Used u) { super(u); }\n}\n' > "$B/Fine.java"
printf 'package p;\n\nclass FineToo {\n    gone.lib.Fun f = FineToo::help;\n    static void help() { }\n}\n' > "$B/FineToo.java"
printf 'package p;\n\nclass Late { void f() { other.miss.Lib.go(); } }\n' > "$B/Late.java"
printf 'package p;\n\nclass Used { Object other() { return new Whole(); } }\n' > "$B/Used.java"
printf 'package p;\n\nclass Whole { Object make() { return new Used(); } }\n' > "$B/Whole.java"
causes_of broken "$W/broken" java/java-library-missing/gone.lib java/java-library-missing/other.miss java/other-errors
grep -q "^java: warning: analysis stopped early" "$W/broken.log" || { cat "$W/broken.log"; fail "javac does not break off, so this case tests nothing"; }
for c in One Two Three Deep Mid Top; do
  [ "$(grep -c "^java: javac broke off in .*/$c\\.java: java.lang.NullPointerException" "$W/broken.log")" = 1 ] || { cat "$W/broken.log"; fail "$c.java is not named once as a file javac broke off in"; }
done
! grep "^java: javac broke off in .*/Fine[^/]*\.java:" "$W/broken.log" || fail "a file that javac analysed in full is named as one it broke off in"
python3 -I -c '
import json, sys
d = json.load(open(sys.argv[1])); n = d["nodes"]
have = {(n[e[0]].get("q"), n[e[1]].get("q")) for e in d["edges"]}
want = {(f"p.{c}.before()", "p.Used") for c in ("One", "Two", "Three", "Deep", "Mid", "Top")} | {("p.Used.other()", "p.Whole"), ("p.Whole.make()", "p.Used")}
members = {f"p.{c}.cast(From<String>)" for c in ("One", "Two", "Three")}
lost = sorted(want - have) + sorted(members - {x.get("q") for x in n})
sys.exit(f"missing: {lost}" if lost else 0)' "$W/broken.json" || fail "javac breaking off loses more than the rest of a class"
# The modules a and c declare p.Dup, so there are several javac runs, that of a first. It does not scan Sup.java and
# leaves out the body that ends the analysis: this happens only in the run of b, and only Sup.java is named.
B="$W/apart"
for m in a b c; do
  mkdir -p "$B/$m/src/main/java/p"
  dep=; [ $m != a ] || dep='<dependencies><dependency><groupId>p</groupId><artifactId>b</artifactId><version>1</version></dependency></dependencies>'
  printf '<project>\n  <parent><groupId>p</groupId><artifactId>all</artifactId><version>1</version></parent>\n  <artifactId>%s</artifactId>%s\n</project>\n' $m "$dep" > "$B/$m/pom.xml"
  [ $m = b ] || printf 'package p;\n\nclass Dup { }\n' > "$B/$m/src/main/java/p/Dup.java"
done
printf '<project>\n  <groupId>p</groupId><artifactId>all</artifactId><version>1</version><packaging>pom</packaging>\n  <modules><module>a</module><module>b</module><module>c</module></modules>\n</project>\n' > "$B/pom.xml"
cp "$W/broken/src/main/java/p/To.java" "$W/broken/src/main/java/p/From.java" "$B/b/src/main/java/p/"
printf 'package p;\n\npublic class Sup {\n    To<String> cast(From<String> f) { return (To<String>) f; }\n    public Object after() { return new Sup(); }\n}\n' > "$B/b/src/main/java/p/Sup.java"
printf 'package p;\n\nclass Heir extends Sup {\n    Object own() { return after(); }\n}\n' > "$B/a/src/main/java/p/Heir.java"
causes_of apart "$B" java/java-library-missing/gone.lib java/other-errors
[ "$(grep -c "^java: warning: analysis stopped early" "$W/apart.log")" = 1 ] || { cat "$W/apart.log"; fail "a javac run reads a body of a file that it does not scan"; }
[ "$(grep -o "^java: javac broke off in [^:]*" "$W/apart.log")" = "java: javac broke off in src/main/java/p/Sup.java" ] || { cat "$W/apart.log"; fail "not only the file javac broke off in is named"; }
# javac resolves less at the first use of a library class whose superclass is missing. Here that is a body in b, which
# the run of a must not leave out, or a loses a reference.
L="$W/lib"; mkdir -p "$L/src/l" "$L/classes"
printf 'package l;\n\npublic class M { }\n' > "$L/src/l/M.java"
printf 'package l;\n\npublic class L extends M { public static int stat() { return 1; } public static int stat(String s) { return 1; } }\n' > "$L/src/l/L.java"
javac --release 17 -d "$L/classes" "$L"/src/l/*.java && rm "$L/classes/l/M.class"
# This run is then repeated with all bodies.
B="$W/first"; cp -R "$W/apart" "$B"; rm "$B/a/src/main/java/p/Heir.java" "$B"/b/src/main/java/p/*.java
printf 'package p;\n\npublic class Target { public void go() { } }\n' > "$B/b/src/main/java/p/Target.java"
printf 'package p;\n\npublic class Help {\n    int first() { return l.L.stat(); }\n    public static Target of(int i) { return null; }\n    public static Target of(String s) { return null; }\n}\n' > "$B/b/src/main/java/p/Help.java"
printf 'package p;\n\nclass Mid {\n    void call() { Help.of(l.L.stat()).go(); }\n}\n' > "$B/a/src/main/java/p/Mid.java"
CP="$L/classes" causes_of first "$B" java/java-library-missing/l
causes_mid_calls first
# The same when javac breaks off before it reaches Mid.java.
cp "$W/broken/src/main/java/p/To.java" "$W/broken/src/main/java/p/From.java" "$B/b/src/main/java/p/"
printf 'package p;\n\nclass Bad { To<String> cast(From<String> f) { return (To<String>) f; } }\n' > "$B/a/src/main/java/p/Bad.java"
CP="$L/classes" causes_of both "$B" java/java-library-missing/l java/java-library-missing/gone.lib java/other-errors
causes_mid_calls both
}

causes_mid_calls() {
python3 -I -c '
import json, sys
d = json.load(open(sys.argv[1])); n = d["nodes"]
sys.exit(("p.Mid.call()", "p.Target.go()") not in {(n[e[0]].get("q"), n[e[1]].get("q")) for e in d["edges"]})' "$W/$1.json" || { cat "$W/$1.log"; fail "$1: a reference is lost with a body that a javac run leaves out"; }
}

# Java code that uses Kotlin code has no errors of its own, and its calls are recorded (FR-052).
causes_next_to_kotlin() {
N="$W/next"; mkdir -p "$N/src/main/java/p" "$N/src/main/java/f" "$N/src/main/kotlin/k"
printf 'package f;\n\npublic class F { public void run() { } }\n' > "$N/src/main/java/f/F.java"
printf 'package p;\n\npublic interface JI { }\n' > "$N/src/main/java/p/JI.java"
printf 'package k\n\nopen class Base {\n    val size = 1\n    open fun make(): f.F = f.F()\n}\nopen class Sub : Base()\nfun interface Job { fun run(x: f.F) }\nobject Jobs { @JvmStatic fun start(j: Job) {} }\nopen class KEx(m: String) : RuntimeException(m)\ninterface KJ : p.JI\nfun top() = 1\n' > "$N/src/main/kotlin/k/K.kt"
printf 'package p;\n\nimport k.*;\nimport static k.KKt.*;\n\nclass D extends Sub {\n    @Override public f.F make() { return super.make(); }\n    void ret(Base b) { b.make().run(); int n = getSize() + top(); }\n    void lam() { Jobs.start(x -> x.run()); }\n    void ex() { throw new KEx("x"); }\n    Object an = new Base() { void h() { make(); } };\n}\nclass T { void take(JI j) { } }\nclass E implements KJ { void f(T t) { t.take(new E()); } }\n' > "$N/src/main/java/p/D.java"
# It declares the version that reads it: without one the scan has a note on that (FR-164).
mkdir -p "$N/gradle"
printf '[plugins]\nkotlin = "org.jetbrains.kotlin.jvm:%s"\n' "$(cut -d- -f1 "$DV_KOTLIN/build.txt")" > "$N/gradle/libs.versions.toml"
causes_of next "$N"
python3 -I -c '
import json, sys
d = json.load(open(sys.argv[1])); n = d["nodes"]
have = {(n[e[0]].get("q"), n[e[1]].get("q")) for e in d["edges"]}
want = {("p.D.make()", "k.Base.make()"), ("p.D.ret(Base)", "f.F.run()"), ("p.D.ret(Base)", "k.Base.size"), ("p.D.ret(Base)", "k.KKt.top()"), ("p.D.lam()", "f.F.run()"),
        ("p.D.lam()", "k.Jobs.start(Job)"), ("p.D.ex()", "k.KEx.KEx(String)"), ("p.D.an", "k.Base.make()"), ("p.E.f(T)", "p.T.take(JI)")}
sys.exit(f"missing: {sorted(want - have)}" if want - have else 0)' "$W/next.json" || fail "Java code next to Kotlin loses calls"
# Errors of the Java code itself stay errors.
printf 'package p;\n\nimport k.Base;\n\nclass G extends GeneratedBase { Base b; int x = "s"; void g() { b.gone().run(); } }\n' > "$N/src/main/java/p/G.java"
causes_of own "$N" java/other-errors
}

# Without a supported Kotlin compiler the Kotlin code is skipped, and the errors of Java code that uses it have the
# same cause (FR-052).
causes_skipped() {
J="$W/java/src/main/java/p"; mkdir -p "$J/q" "$W/java/src/main/kotlin/p/k"
printf 'package p.k\n\nclass K\nobject O { @JvmField val N = 1 }\nfun top() = 1\n' > "$W/java/src/main/kotlin/p/k/K.kt"
printf 'package p\n\nclass Near\n' > "$W/java/src/main/kotlin/p/Near.kt"
printf 'package p;\n\nimport java.util.List;\n\npublic class Ok { List<String> l; }\n' > "$J/Ok.java"
causes_of complete "$W/java" kotlin/toolchain-missing
printf 'package p;\n\nimport p.k.K;\nimport p.k.*;\nimport static p.k.KKt.top;\nimport static p.k.O.*;\n\nclass A { K k; int t = top() + N; Near n; p.k.K q; }\n' > "$J/A.java"
causes_of kotlin "$W/java" kotlin/toolchain-missing java/toolchain-missing
printf 'package p;\n\nimport org.lib.Thing;\nimport static org.other.Tool.run;\n\nclass B { Thing t; Object o = run(t); org.third.X x; }\n' > "$J/B.java"
causes_of library "$W/java" kotlin/toolchain-missing java/toolchain-missing java/java-library-missing/org.lib java/java-library-missing/org.other java/java-library-missing/org.third
rm "$J/B.java"
# Java code that uses what Kotlin code returns.
mkdir -p "$W/java/src/main/java/f"
printf 'package f;\n\npublic class F { public void run() { } }\n' > "$W/java/src/main/java/f/F.java"
printf 'package p.k\n\nopen class Base {\n    val size = 1\n    fun make(): f.F = f.F()\n}\n' > "$W/java/src/main/kotlin/p/k/Base.kt"
printf 'package p;\n\nimport p.k.Base;\n\nclass D extends Base { void g(Base b) { b.make().run(); make(); int n = getSize(); } }\n' > "$J/D.java"
causes_of returns "$W/java" kotlin/toolchain-missing java/toolchain-missing
# What Java code inherits from Kotlin, overrides of it and lambdas for its interfaces.
printf 'package p.k\n\nopen class Sub : Base()\nfun interface Job { fun run(x: f.F) }\nobject Jobs { @JvmStatic fun start(j: Job) {} }\n' > "$W/java/src/main/kotlin/p/k/Sub.kt"
printf 'package p;\n\nimport p.k.*;\n\nclass D extends Sub {\n    @Override public f.F make() { return super.make(); }\n    void use(Job j) { }\n    void g() { int n = getSize(); this.make(); use(x -> x.run()); Jobs.start(x -> x.run()); }\n    class In { void h() { make(); D.this.make(); } }\n    Object an = new Base() { void h() { make(); this.make(); } };\n    void local() { class L extends Base { void h() { make(); } } }\n}\nclass G { void g(D d) { d.make(); } }\n' > "$J/D.java"
causes_of inherits "$W/java" kotlin/toolchain-missing java/toolchain-missing
printf 'package p.k\n\nopen class KEx(m: String) : RuntimeException(m)\nopen class Q { class Nested }\ninterface KJ : p.JI\nfun interface Act { fun go() }\n' > "$W/java/src/main/kotlin/p/k/Supers.kt"
printf 'package p;\n\npublic interface JI { }\n' > "$J/JI.java"
# An argument that needs a Kotlin supertype, and a lambda for a Kotlin interface.
printf 'package p;\n\nimport p.k.*;\n\nclass T { void take(JI j) { } }\nclass E implements KJ { void f(T t) { t.take(new E()); } }\n' > "$J/E.java"
causes_of argument "$W/java" kotlin/toolchain-missing java/toolchain-missing
printf 'package p;\n\nimport p.k.*;\n\nclass T { void lam(Act a) { } }\nclass E { void f(T t) { t.lam(() -> { }); } }\n' > "$J/E.java"
causes_of lambda "$W/java" kotlin/toolchain-missing java/toolchain-missing
# The other errors of a file that uses the Kotlin code count for it too, as they do for a missing library. One in another file does not.
printf 'package p;\n\nclass E extends GeneratedBase { }\n' > "$J/E.java"
causes_of alone "$W/java" kotlin/toolchain-missing java/toolchain-missing java/other-errors
for body in 'class E extends GeneratedBase { Base b; void g() { gone().run(); } }' 'class E { Base b; int x = "s"; }' 'class E { Base b; void f( { } }' \
  'class E { Base b; void g(f.F o) { o.make(); } }' 'class E { Base b; void g() { getSize(); } }' 'class E { Base b; void g() { size.trim(); } }' \
  'class E { Base b; void g() { this.make().run(); } }' 'class E { Base b; int g() { return this.size; } }' 'class E { Base b; Object g() { return new Object() { void h() { make(); } }; } }' \
  'class J { } class E extends J { Base b; void g() { super.make(); } }' 'class J { } class E extends J { Base b; @Override public f.F make() { return null; } }' \
  'class E extends Base { class In { void g() { In.this.make(); } } }' 'class E { class In extends Base { void g() { E.this.make(); } } }' \
  'class E extends p.k.KEx { Base b; E() { super("x"); } String s = new E(); }' 'class E extends p.k.KEx { Base b; E() { super("x"); } Runnable r() { return new E(); } }' \
  'class E implements p.k.KJ { Base b; JI[] a = new E(); }' \
  'class E extends Base { make m; }' 'class E extends p.k.Q { Base b; Gone m; }'; do
  printf 'package p;\n\nimport p.k.Base;\n\n%s\n' "$body" > "$J/E.java"
  causes_of mixed "$W/java" kotlin/toolchain-missing java/toolchain-missing
done
# The same with a wildcard import.
for body in 'class E extends GeneratedBase { void g() { top(); } }' 'class E { void g() { top(); missing.run(); } }' 'class J { } class E extends J { @Override public int top() { return 1; } int g() { return top(); } }' \
  'class E { K c; int g() { return top(); } }' 'class E { int g() { notify.send(); return top(); } }'; do
  printf 'package p;\n\nimport static p.k.KKt.*;\n\n%s\n' "$body" > "$J/E.java"
  causes_of wildcard "$W/java" kotlin/toolchain-missing java/toolchain-missing
done
printf 'package p;\n\nimport p.k.Base.*;\n\nclass E { Gone g; }\n' > "$J/E.java"
causes_of nested "$W/java" kotlin/toolchain-missing java/toolchain-missing
printf 'package p.k\n\nclass Comp {\n    class In\n    companion object {\n        @JvmStatic fun of(): Comp = Comp()\n        const val MAX = 1\n    }\n}\n' > "$W/java/src/main/kotlin/p/k/Comp.kt"
printf 'package p;\n\nimport p.k.Comp.*;\nimport p.k.Comp.Companion;\nimport static p.k.Comp.of;\nimport static p.k.Comp.*;\nimport static p.k.KKt.*;\n\nclass E { In in; int g() { of(); top(); return MAX + p.k.Comp.Companion.of().hashCode(); } }\n' > "$J/E.java"
causes_of companion "$W/java" kotlin/toolchain-missing java/toolchain-missing
printf 'package p.k\n\nobject Obj {\n    fun go() {}\n}\n' > "$W/java/src/main/kotlin/p/k/Obj.kt"
printf 'package p;\n\nimport static p.k.Obj.INSTANCE;\n\nclass E { void g() { INSTANCE.go(); } }\n' > "$J/E.java"
causes_of instance "$W/java" kotlin/toolchain-missing java/toolchain-missing
# A class that a Kotlin type of the project does not have is no library.
for name in 'p.k.Base.Gone' 'static p.k.Base.Gone.x'; do
  printf 'package p;\n\nimport %s;\n\nclass E { int x = "s"; }\n' "$name" > "$J/E.java"
  causes_of nolibrary "$W/java" kotlin/toolchain-missing java/toolchain-missing
done
rm "$J/A.java" "$J/D.java"
# A class that the project's own Kotlin package does not have is no library.
printf 'package p;\n\nimport p.k.Gone;\n\nclass E { Gone g; }\n' > "$J/E.java"
causes_of gone "$W/java" kotlin/toolchain-missing java/other-errors
rm "$J/E.java"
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
