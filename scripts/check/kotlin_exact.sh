# Part of scripts/check.sh, which sources it with the clone as working folder: Kotlin and the Java code next
# to it as the Kotlin compiler resolves them (FR-052), with the versions each build of the extractor supports.
# The helpers sets_* are in sets.sh, pinned is in precision.sh.

# exact_kotlin: the examples of the Issues about Kotlin that was resolved by name.
exact_kotlin() {
sets_tree "exact$K"
sets_src main/kotlin/p/Types.kt 'package p
import kotlin.concurrent.thread
class Conn { fun close() {}; fun name() = 1 }
object Factory { fun make(): Conn = Conn(); fun name() = 2 }
class Item(val name: String)
class Dep { fun go() = 1 }
class Order { fun cancel() {}; fun save() {} }
class Repo { fun save() {} }
class I078 { fun f() { val c = Factory.make(); c.close() }
    fun g() { val c = Factory.make(); c.name() } }
class I079 { fun a() { thread { } }
    fun b() = java.time.Instant.now()
    fun c() = System.nanoTime() }
class I080 { fun t(l: List<Item>) = "${l.joinToString("{") { it.name } } tail ${"{"}"
    fun after() = Dep() }
class I081 { fun t(l: List<String>) = l.map(::Item).map(::named)
    fun named(i: Item) = i.name }
fun Order.a1() { cancel() }
class I082 { fun t(o: Order) { o.apply { cancel() } }
    fun Order.inside() { this.save() } }
class I083(val order: Order, val repo: Repo) {
    fun a(repos: List<Repo>) { repos.forEach { order -> order.save() } }
    fun b(m: Map<Int, Int>) { m.forEach { (repo, v) -> repo + v } } }
open class Par { open fun other() {} }
open class Chi : Par() { override fun other() {}
    fun z() { super.other() } }
class I086(d: Dep) { val z = d.go()
    init { d.go() } }
class Ext : (Dep) -> Unit { override fun invoke(d: Dep) { d.go() } }
val List<Dep>.third: Dep get() = this[2]
fun (() -> Unit).fifth() { }
class I089 { fun a(l: List<Dep>) = l.third
    fun b(f: () -> Unit) { f.fifth() } }
class V(val n: Int) { operator fun plus(o: V) = V(1)
    operator fun get(i: Int) = 1
    operator fun invoke() = 1
    operator fun contains(i: Int) = true
    operator fun component1() = 1
    infix fun join(o: V) = 1 }
operator fun V.compareTo(o: V) = 1
class Del { operator fun getValue(t: Any?, p: Any?) = 1 }
class I090 { fun plus(x: V, y: V) = x + y
    fun get(x: V) = x[1]
    fun call(x: V) = x()
    fun has(x: V) = 1 in x
    fun join(x: V, y: V) = x join y
    fun parts(x: V) { val (a) = x }
    fun more(x: V, y: V) = x > y
    val by by Del() }
fun boom() {}
class I091 { fun run() {}
    fun start() { object : Runnable { override fun run() {} } }
    fun local() { fun boom() {}
        boom() } }
fun String.sx() {}
class I093 { fun a() { "a".sx() }
    fun b(s: String) { s.trim().sx() } }
open class Top { class Nest }
open class Mid : Top()
class I098 : Mid() { fun n() = Nest() }
fun util() = 1
class Over { fun f(x: Int) = 1
    fun f(x: String) = 2
    fun a() = f("")
    fun b() = f(1) }'
sets_src main/kotlin/p/A.kt 'package p
private fun helper() {}
fun inA() { helper() }'
sets_src main/kotlin/p/B.kt 'package p
private fun helper() {}
fun inB() { helper() }'
sets_src main/kotlin/q/Q.kt 'package q
fun util() = 1'
sets_src main/kotlin/p/Imports.kt 'package p
import q.util
fun i092() = util()'
printf '\357\273\277package bom\nimport p.Dep\nfun marked() = Dep()\n' > "$P/src/main/kotlin/p/Bom.kt"
sets_src main/kotlin/p/my-utils.kt 'package p
fun dashed() {}'
sets_src main/kotlin/p/Plat.android.kt 'package p
fun dotted() {}'
sets_src main/java/p/J.java 'package p; class J { void j() { My_utilsKt.dashed(); Plat_androidKt.dotted(); } }'
T=main:p.TypesKt
sets_facts errors=0 'main:p.I078.f > main:p.Conn.close' 'main:p.I078.g > main:p.Conn.name' '!main:p.I078.g > main:p.Factory.name' \
  'main:p.I079.a > *:kotlin.concurrent.ThreadsKt' 'main:p.I079.b > *:java.time.Instant' 'main:p.I079.c > *:java.lang.System' \
  'main:p.I080.t > main:p.Item.name' 'main:p.I080.after > main:p.Dep' 'main:p.I081.t -new-> main:p.Item' 'main:p.I081.t -call-> main:p.I081.named' \
  "$T.Order.a1 > main:p.Order.cancel" 'main:p.I082.t > main:p.Order.cancel' 'main:p.I082.Order.inside > main:p.Order.save' \
  'main:p.I083.a > main:p.Repo.save' '!main:p.I083.a > main:p.I083.order' '!main:p.I083.b > main:p.I083.repo' \
  'main:p.AKt.inA > main:p.AKt.helper' 'main:p.BKt.inB > main:p.BKt.helper' '!main:p.AKt > main:p.BKt' '!main:p.BKt > main:p.AKt' \
  'main:p.Chi.z > main:p.Par.other' '!main:p.Chi.z > main:p.Chi.other' 'main:p.I086.z > main:p.Dep.go' 'main:p.I086 -call-> main:p.Dep.go' \
  'main:p.Ext.invoke > main:p.Dep.go' "$T.List<Dep>.third" 'main:p.I089.a > main:p.TypesKt.List<Dep>.third' \
  'main:p.I089.b > main:p.TypesKt' 'main:p.I090.plus > main:p.V.plus' 'main:p.I090.get > main:p.V.get' 'main:p.I090.call > main:p.V.invoke' \
  'main:p.I090.has > main:p.V.contains' 'main:p.I090.join > main:p.V.join' 'main:p.I090.parts > main:p.V.component1' "main:p.I090.more > $T.V.compareTo" 'main:p.I090.by > main:p.Del.getValue' \
  '!main:p.I091.start > main:p.I091.run' "!main:p.I091.local > $T.boom" 'main:p.ImportsKt.i092 > main:q.QKt.util' "!main:p.ImportsKt.i092 > $T.util" \
  "main:p.I093.a > $T.String.sx" "main:p.I093.b > $T.String.sx" 'main:bom.BomKt.marked > main:p.Dep' main:p.My_utilsKt.dashed \
  'main:p.J.j > main:p.My_utilsKt.dashed' 'main:p.J.j > main:p.Plat_androidKt.dotted' 'main:p.I098.n > main:p.Top.Nest'
python3 -I -c '
import json, sys
d = json.load(open(sys.argv[1])); n = d["nodes"]
calls = sorted((n[e[0]]["q"], n[e[1]]["q"]) for e in d["edges"] if n[e[0]].get("q") in ("p.Over.a()", "p.Over.b()") and d["edgeKinds"][e[2]] == "call")
sys.exit(0 if calls == [("p.Over.a()", "p.Over.f(String)"), ("p.Over.b()", "p.Over.f(Int)")] else str(calls))' "$L.json" || fail "a call does not link to the overload the compiler selects"
}

# exact_java: the forms of ISS-087, and what Java inherits, overrides and throws, without a build.
exact_java() {
sets_tree "exact-java$K"
sets_src main/kotlin/k/U.kt 'package k
fun helper() {}
open class KBase { fun base() {}
    open fun hook() {} }
class KSvc { fun process() {}
    fun next() = this }
class Prov { fun dep(): j.Dep = j.Dep() }
class Data(val list: List<KSvc>, var size: Int) { companion object { @JvmStatic fun of(vararg s: String) = Data(listOf(), 1)
        const val MAX = 1 }
    @JvmField val field = 1
    @JvmOverloads fun many(a: Int = 1, b: Int = 2) {}
    @JvmName("renamed") fun kept() {}
    @Throws(KEx::class) fun fails() {} }
class KEx(m: String) : Exception(m)
enum class Color { RED, GREEN }
fun KSvc.extended(n: Int) {}
interface Shape { fun area(): Double }
annotation class Mark(val value: String)
class Caller { fun inherited(m: j.M) { m.base() } }'
sets_src main/java/j/Dep.java 'package j; public class Dep { public void run() { } }'
sets_src main/java/j/M.java 'package j;
import static k.UKt.helper;
import k.*;
import java.util.List;
@Mark("m") public class M extends KBase implements Shape {
  void a() { helper(); }
  void b() { base(); }
  @Override public void hook() { super.hook(); }
  void c() { new KSvc().process(); }
  void d(List<KSvc> l) { l.forEach(s -> s.process()); }
  void e(KSvc s) { s.next().process(); }
  void f(Prov p) { var d = p.dep(); d.run(); }
  void g(Data d) { d.getList().get(0).process(); d.setSize(2); }
  void h() { Data.of("a", "b").many(1); int i = Data.MAX; }
  void i(Data d) { d.renamed(); int i = d.field; }
  void k(Data d) { try { d.fails(); } catch (KEx e) { throw new RuntimeException(e.getMessage()); } }
  int l(Color c) { switch (c) { case RED: return 1; default: return Color.GREEN.ordinal(); } }
  void m(KSvc s) { UKt.extended(s, 1); }
  @Override public double area() { return 1; }
}'
M=main:j.M
sets_facts errors=0 "$M.a > main:k.UKt.helper" "$M.b > main:k.KBase.base" "$M.hook > main:k.KBase.hook" "$M.c > main:k.KSvc.process" "$M.d > main:k.KSvc.process" \
  "$M.e > main:k.KSvc.next" "$M.e > main:k.KSvc.process" "$M.f > main:k.Prov.dep" "$M.f > main:j.Dep.run" "$M.g > main:k.Data.list" "$M.g > main:k.KSvc.process" "$M.g > main:k.Data.size" \
  "$M.h > main:k.Data.Companion.of" "$M.h > main:k.Data.many" "$M.h > main:k.Data.Companion.MAX" "$M.i > main:k.Data.kept" "$M.i > main:k.Data.field" "$M.k > main:k.Data.fails" "$M.k > main:k.KEx" \
  "$M.l > main:k.Color.RED" "$M.l > main:k.Color.GREEN" "$M.m > main:k.UKt.KSvc.extended" "$M > main:k.Mark" "$M -implements-> main:k.Shape" 'main:k.Caller.inherited > main:k.KBase.base'
# A name the compiler does not know costs nothing else, in the file or for Java.
sets_tree "broken$K"
sets_src main/kotlin/k/B.kt 'package k
class B { fun bad(x: Missing) = gone(x)
    fun good() = Fine().ok() }
class Fine { fun ok() = 1 }'
sets_src main/java/j/J.java 'package j; class J { int j(k.B b) { return b.good() + new k.Fine().ok(); } }'
sets_facts main:k.B.bad 'main:k.B.good > main:k.Fine.ok' 'main:j.J.j > main:k.B.good' 'main:j.J.j > main:k.Fine.ok'
python3 -I -c 'import json, sys; sys.exit({a["language"]: a.get("errors", 0) > 0 for a in json.load(open(sys.argv[1]))["analysis"]} != {"java": False, "kotlin": True} and "wrong errors")' "$L.json" || fail "Java code has errors because of an unresolved name in Kotlin code"
}

# exact_versions: the oldest and the newest Kotlin version of each build of the extractor.
exact_versions() {
found=
for v in 2.2.0:1adb6f1a5845ba0aa5a59e412e44c8e405236b957de1a9683619f1dca3b16932 2.3.10:c8d546f9ff433b529fb0ad43feceb39831040cae2ca8d17e7df46364368c9a9e \
  2.3.20:222ba516cdc4052ce0be9d2ec6adf3c5c64fc53156d7dd91d1f5317809431b98 2.3.21:a8cfc1d62cd4d0de4d04f42575e40135bd620588c17d568a20eb9c7c259af14f \
  2.4.0:ba1b9e6eb6ddc3275079224f2e9ea4a2b02eef7d59ce2d38404f04b22613c20a 2.5.0:eed3e0c994d7588d27f74e80c5623a97118006d78ed2c5bb756af97903815a27; do
  sha=${v#*:} v=${v%%:*}
  if ! pinned "https://github.com/JetBrains/kotlin/releases/download/v$v/kotlin-compiler-$v.zip" "kotlin-compiler-$v.zip" "$sha"; then
    [ -z "${CI:-}" ] || fail "the Kotlin compiler $v could not be downloaded, CI must run this step"
    skip "Kotlin $v not downloaded (no network?): skipped"; continue
  fi
  [ -f "$OUT/tools/kotlinc-$v/kotlinc/lib/kotlin-compiler.jar" ] || { rm -rf "$OUT/tools/kotlinc-$v"; mkdir -p "$OUT/tools/kotlinc-$v"; (cd "$OUT/tools/kotlinc-$v" && unzip -q "../kotlin-compiler-$v.zip"); }
  found="$found $v"
done
# Three at a time: each takes about a gigabyte.
set -- $found
while [ $# -gt 0 ]; do
  pids=; n=0
  while [ $# -gt 0 ] && [ $n -lt 3 ]; do exact_version "$1" & pids="$pids $!"; shift; n=$((n + 1)); done
  for pid in $pids; do wait "$pid" || fail "Kotlin in one of its versions, see above"; done
done
}

# exact_version <version>: the fixture and the examples with this compiler.
exact_version() {
v=$1 K=-$1
DV_KOTLIN="$(pwd -P)/$OUT/tools/kotlinc-$v/kotlinc"
dv -o "$OUT/kotlin-$v.json" test/fixture > "$OUT/kotlin-$v.log" 2>&1 || { cat "$OUT/kotlin-$v.log"; fail "scan with Kotlin $v failed"; }
grep -q "^java: Kotlin $v (override: " "$OUT/kotlin-$v.log" || { cat "$OUT/kotlin-$v.log"; fail "the scan does not use Kotlin $v"; }
python3 -I test/checks/jvm.py "$OUT/kotlin-$v.json" || fail "test/fixture with Kotlin $v"
exact_kotlin; exact_java; java_inherits; java_forms; java_made; java_diamond; java_setters; java_sealed
}

# exact_modules: classes with one name in two modules, Kotlin and Kotlin (K) or Kotlin and Java (J).
exact_modules() {
D="$OUT/sets/exact-modules"; rm -rf "$D"
for m in a b c; do mkdir -p "$D/$m/src/main/kotlin/p" "$D/$m/src/main/java/p"; done
printf 'package p\nclass K { fun one() = 1 }\nclass J { fun k() = 1 }\nclass A { fun u() = K().one() + J().k() }\n' > "$D/a/src/main/kotlin/p/A.kt"
printf 'package p; class JA { int v() { return new K().one() + new J().k(); } }\n' > "$D/a/src/main/java/p/JA.java"
printf 'package p\nclass K { fun two() = "" }\nclass B { fun u() = K().two() + J().j() }\n' > "$D/b/src/main/kotlin/p/B.kt"
printf 'package p; public class J { public String j() { return new K().two(); } }\n' > "$D/b/src/main/java/p/J.java"
printf 'package p\nclass C { fun u() = K() }\n' > "$D/c/src/main/kotlin/p/C.kt"
dv -o "$D.json" "$D" > "$D.log" 2>&1 || { cat "$D.log"; fail "scan of modules with classes of one name failed"; }
python3 -I -c '
import json, sys
d = json.load(open(sys.argv[1])); n = d["nodes"]
def module(i):
    while n[i].get("p") is not None: i = n[i]["p"]
    return n[i]["n"] + ":"
name = lambda i: module(i) + n[i].get("q", "")
calls = sorted((name(f), name(t)) for f, t, k, *_ in d["edges"] if d["edgeKinds"][k] == "call" and n[t].get("q"))
want = [("a:p.A.u()", "a:p.J.k()"), ("a:p.A.u()", "a:p.K.one()"), ("a:p.JA.v()", "a:p.J.k()"), ("a:p.JA.v()", "a:p.K.one()"),
        ("b:p.B.u()", "b:p.J.j()"), ("b:p.B.u()", "b:p.K.two()"), ("b:p.J.j()", "b:p.K.two()")]
types = sorted(name(i) for i, x in enumerate(n) if x.get("q") in ("p.K", "p.J"))
lost = [name(t) for f, t, *_ in d["edges"] if name(f).startswith("c:p") and n[t].get("q") == "p.K"]
sys.exit(0 if calls == want and types == ["a:p.J", "a:p.K", "b:p.J", "b:p.K"] and not lost else str((calls, types, lost)))
' "$D.json" || fail "classes with one name in two modules are not kept apart"
}

# exact_between: a source set between the common and the platform ones, whose names no build tool fixes. It
# uses a name that only a platform declares (the actual of its expect), which must not cost the platform's uses.
exact_between() {
sets_tree between
sets_src commonMain/kotlin/o/C.kt 'package o
expect class Path() { fun up(): Path }
class Common { fun c() = Path().up() }'
sets_src jvmMain/kotlin/o/J.kt 'package o
actual class Path { actual fun up() = this }'
sets_src nativeMain/kotlin/o/N.kt 'package o
actual class Path { actual fun up() = this }
internal expect fun variant(): Int
internal fun toError(n: Int) = Failure(n)
class Failure(val n: Int)
class Shared { fun s() = Extra().hashCode() }'
sets_src mingwX64Main/kotlin/o/M.kt 'package o
internal actual fun variant() = 1
class Extra
class Windows { fun w() = toError(variant()).n
    fun p() = Path().up() }'
sets_src unixMain/kotlin/o/U.kt 'package o
internal actual fun variant() = 2
class Unix { fun u() = toError(variant()).n }'
sets_facts 'mingwX64Main:o.Windows.w > nativeMain:o.NKt.toError' 'mingwX64Main:o.Windows.w > nativeMain:o.Failure.n' 'mingwX64Main:o.Windows.w > mingwX64Main:o.MKt.variant' \
  'unixMain:o.Unix.u > nativeMain:o.NKt.toError' 'unixMain:o.Unix.u > nativeMain:o.Failure.n' 'unixMain:o.Unix.u > unixMain:o.UKt.variant' 'commonMain:o.Common.c > commonMain:o.Path.up'
}

# in_module <module> <file> <text>: a file of the main code of a module in the folder $A.
in_module() { P="$A/$1"; mkdir -p "$P"; sets_src "main/kotlin/$2" "$3"; }

# views <fact>...: scans the modules in $A, which must give these facts and no error, and removes them.
views() { dv -o "$L.json" "$A" > "$L.log" 2>&1 || { cat "$L.log"; fail "scan of views failed"; }
  python3 -I test/checks/sets.py "$L.json" errors=0 "$@" || { cat "$L.log"; fail "a source set sees the wrong copy of a name"; }; rm -rf "$A"/*/; }

# exact_apart: names that two other modules both declare change nothing for the rest.
exact_apart() {
sets_tree apart; P1=$P L="$OUT/sets/apart/deps"; A="$(dirname "$P1")"; rm -r "$P1"
in_module base V.kt 'package c
class V(val n: Int)'
in_module ops Ops.kt 'package b
import c.V
operator fun V.plus(o: V) = V(1)'
in_module app App.kt 'package a
import b.*
import c.V
fun f(x: V) = x + x'
in_module lib Lib.kt 'package p
class Lib { fun go(): Int { val render = 1; return render } }'
in_module ui Ui.kt 'package p
fun render() = Lib().go()'
apart() { dv -o "$L.json" "$A" > "$L.log" 2>&1 || { cat "$L.log"; fail "scan of modules $1 failed"; }
  shift; python3 -I test/checks/sets.py "$L.json" errors=0 'main:a.AppKt.f > main:b.OpsKt.V.plus' 'main:p.UiKt.render > main:p.Lib.go' "$@" || { cat "$L.log"; fail "a duplicate name costs other modules links"; }; }
apart "without a duplicate"
in_module z1 Main.kt 'package z
class Main'
in_module z2 Main.kt 'package z
class Main'
apart "with a duplicate"
# The users of a copy are apart. They see an operator of a star import and of their package.
in_module base Main.kt 'package c
class Twice'
in_module ops Main.kt 'package b
class Main
class Uses(val m: Main)'
in_module app Main.kt 'package a
class Main'
in_module ui Main.kt 'package p
import c.V
class Main
operator fun V.minus(o: V) = this'
in_module last Last.kt 'package p
import c.V
class Main2
fun last(x: V) = x - x'
in_module other Main.kt 'package a
class Main'
apart "with copies" 'main:p.LastKt.last > main:p.MainKt.V.minus'
}
# exact_views: source sets of one package, of which each sees only its own copy of a name.
exact_views() {
sets_tree views; P1=$P L="$OUT/sets/views/deps"; A="$(dirname "$P1")"; rm -r "$P1"
for m in a b; do
  in_module $m Main.kt "package p
class Config { fun $m() = 1 }
fun main() { }"
  P="$A/$m"; sets_src test/kotlin/T.kt "package p
class T$m { fun t() { main(); Config().$m() } }"
done
in_module c Main.kt 'package p
class Lone'
views 'test:p.Ta.t > main:p.Config.a' 'test:p.Tb.t > main:p.Config.b'
P="$A/variants"; mkdir -p "$P"
for v in Debug Release; do
  sets_src "$(echo $v | tr DR dr)/kotlin/F.kt" "package a
object Flags { fun is$v() = 1 }"
  sets_src "test$v/kotlin/T.kt" "package a
class Test$v { fun t() = Flags.is$v() }"
done
views 'testDebug:a.TestDebug.t > debug:a.Flags.isDebug' 'testRelease:a.TestRelease.t > release:a.Flags.isRelease'
for pkg in o o.t; do
  P="$A/kmp"; mkdir -p "$P"
  sets_src commonMain/kotlin/C.kt 'package o
expect fun plat(): Int'
  for s in jvm ios; do sets_src ${s}Main/kotlin/$s.kt 'package o
actual fun plat() = 1'; done
  for s in common jvm ios; do sets_src ${s}Test/kotlin/T.kt "package $pkg
$([ $pkg = o ] || echo import o.plat)
class T$s { fun t() = plat() }"; done
  views "commonTest:$pkg.Tcommon.t > commonMain:o.CKt.plat" "jvmTest:$pkg.Tjvm.t > jvmMain:o.JvmKt.plat" "iosTest:$pkg.Tios.t > iosMain:o.IosKt.plat"
done
in_module fake F.kt 'package net
class Client { fun go() = 1 }
class FakeOnly { fun x() = Client().go() }'
in_module real R.kt 'package net
class Client { fun go() = 1 }
class RealOnly { fun x() = Client().go() }'
in_module app A.kt 'package app
import net.*
class App { fun a() = RealOnly().x() }'
views 'main:app.App.a > main:net.RealOnly.x' '!main:app.App.a > main:net.FakeOnly'
for names in 'a b' 'b a'; do   # the order of the modules must not matter
in_module ${names% *} A.kt 'package p
interface Api { fun go(): Int }
class Dup
fun api(impl: Api): Int { val handler = impl.go(); val runner = 2; return handler + runner }'
in_module ${names#* } I.kt 'package p
class Impl : Api { override fun go() = api(this) }
fun handler() = 1
fun runner() = 1
class Dup2'
in_module x X.kt 'package p
class Dup'
in_module y Y.kt 'package p
class Dup2'
views 'main:p.Impl.go > main:p.AKt.api'
done
# A class overrides the members of the copy its module sees, also if other modules follow.
for i in 1 2; do
  in_module api$i A.kt "package p
interface Api { fun go$i(): Int }
open class Base { open val b$i get() = 1 }"
  P="$A/api$i"; sets_src test/kotlin/T.kt "package p
class T$i : Api { override fun go$i() = 1
    fun use(a: Api) = a.go$i() }
class S$i : Base() { override val b$i get() = 2 }"
done
in_module last L.kt 'package l
class Last'
views 'test:p.T1.use > main:p.Api.go1' 'test:p.T2.use > main:p.Api.go2'
for i in 1 2; do   # in both orders
  in_module m$i K.kt "package p
$([ $i = 1 ] && echo 'open class A; class B' || echo 'class A; open class B')"
  P="$A/m$i"; sets_src test/kotlin/T.kt "package p
class T$i : $([ $i = 1 ] && echo A || echo B)()"
done
in_module last L.kt 'package l
class Last'
views 'test:p.T1 > main:p.A' 'test:p.T2 > main:p.B'
}
# exact_guess: which module uses which, where the words of the text mislead.
exact_guess() {
sets_tree guess; P1=$P L="$OUT/sets/guess/deps"; A="$(dirname "$P1")"; rm -r "$P1"
twice() { for m; do in_module $m Twice$1.kt "package m
class Twice$1"; done; }
# Many imports: 900 files with 50 each.
in_module lib L.kt "package lib
$(seq 50 | sed 's/.*/class C&/')"
P="$A/app"; mkdir -p "$P/src/main/kotlin"
imports="$(seq 50 | sed 's/.*/import lib.C&/')"
i=0; while [ $i -lt 900 ]; do i=$((i + 1)); printf 'package app\n%s\nclass A%s { val c = C1() }\n' "$imports" $i > "$P/src/main/kotlin/A$i.kt"; done
twice lib other; twice app another
views 'main:app.A900.c > main:lib.C1'
# A word before thousands of others.
in_module infix I.kt "package i
class B { infix fun expect(b: B) = this; infix fun actual(b: B) = this; infix fun operator(b: B) = this; infix fun or(b: B) = this }
val b = B()
$(for w in expect actual operator; do printf 'val %s1 = b %s b' $w $w; i=0; while [ $i -lt 1500 ]; do printf ' or b'; i=$((i + 1)); done; echo; done)"
twice infix other
views 'main:i.IKt.expect1 > main:i.B.expect'
# A file with an actual declaration and an expect one of another name.
P="$A/kmp"; mkdir -p "$P"
sets_src commonMain/kotlin/C.kt 'package o
expect fun plat(): Int'
sets_src nativeMain/kotlin/N.kt 'package o
actual fun plat() = 1
expect fun leaf(): Int'
sets_src jvmMain/kotlin/J.kt 'package o
actual fun plat() = 2
fun j() = plat()'
views 'jvmMain:o.JKt.j > jvmMain:o.JKt.plat'
# A variable named after the function that makes it.
for names in 'a b' 'b a'; do
  in_module ${names% *} Log.kt 'package p
class Logger { fun log() = 1 }
fun logger() = Logger()
class Queue { fun f(size: Int) { val limit = 1; println(limit + size) } }
class Dup'
  in_module ${names#* } Svc.kt 'package p
class Svc { val logger = logger()
    fun f() = 1 }
fun limit() = 1
fun size() = 1
class Dup2'
  in_module x X.kt 'package p
class Dup'
  in_module y Y.kt 'package p
class Dup2'
  views 'main:p.Svc.logger > main:p.LogKt.logger'
done
}
# exact_choice: which compiler a scan takes.
exact_choice() {
H="$(pwd -P)/$OUT/kotlin-home"; rm -rf "$H"
sets_tree choice; L="$OUT/sets/choice"
sets_src main/kotlin/a/A.kt 'package a
class A'
# fake <folder> <version>: a compiler that only has a version.
fake() { mkdir -p "$1/bin" "$1/lib"; printf '%s-release-1\n' "$2" > "$1/build.txt"; : > "$1/lib/kotlin-compiler.jar"; printf '#!/bin/sh\nexit 1\n' > "$1/bin/kotlinc"; chmod +x "$1/bin/kotlinc"; }
fake "$H/old" 2.1.21; fake "$H/new" 9.0.0
(DV_KOTLIN=; PATH="$H/old/bin:$PATH"; dv -o "$L.old.json" "$P/.." > "$L.old.log" 2>&1) || { cat "$L.old.log"; fail "a project with an unsupported Kotlin compiler is not scanned"; }
python3 -I -c '
import json, sys
s = json.load(open(sys.argv[1]))["skipped"]
sys.exit(0 if [(x["module"], x["language"], x["causes"][0]["code"]) for x in s] == [("app", "kotlin", "toolchain-missing")] and "2.2 to 2.5" in s[0]["reason"] else str(s))
' "$L.old.json" || { cat "$L.old.log"; fail "Kotlin code is not skipped without a supported compiler"; }
grep -q 'Kotlin 2.1.21 (path: .*) is not supported (needs 2.2 to 2.5), trying the next one' "$L.old.log" || { cat "$L.old.log"; fail "the unsupported Kotlin compiler is not named"; }
chmod +x "$OUT/tools/kotlinc-2.4.0/kotlinc/bin/kotlinc"   # jar, which unpacked it, drops this
(DV_KOTLIN="$H/new"; PATH="$(pwd -P)/$OUT/tools/kotlinc-2.4.0/kotlinc/bin:$PATH"; dv -o "$L.next.json" "$P/.." > "$L.next.log" 2>&1) || { cat "$L.next.log"; fail "scan with an unsupported DEPVIEWER_KOTLIN failed"; }
grep -q 'Kotlin 9.0.0 (override: .*) is not supported' "$L.next.log" && grep -q '^java: Kotlin 2.4.0 (path: .*) for app$' "$L.next.log" || { cat "$L.next.log"; fail "the next Kotlin compiler is not used"; }
}

step_kotlin_exact() {
step "Kotlin and Java through the Kotlin compiler (spec/wiki/functional-requirements/FR-052-analyse-kotlin-with-the-kotlin-compiler.md)"
exact_versions
exact_modules
exact_between
exact_apart
exact_views
exact_guess
exact_choice
K=
java_places
java_chain
java_excluded
java_copies
java_memory
java_built
echo ok
}
