# scripts/check.sh sources this: which modules and source sets see each other in the run of the Kotlin compiler
# (KotlinFragments, spec FR-052). The step kotlin-exact runs these functions.
# shellcheck shell=sh disable=SC2154,SC2015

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
# The names of expect declarations with a receiver, and of an interface.
P="$A/kmp"; mkdir -p "$P"
sets_src commonMain/kotlin/C.kt 'package o
expect class Box()'
sets_src nativeMain/kotlin/N.kt 'package o
actual class Box { fun nat() = 1 }
expect fun Map<String, Int>.leaf(): Int'
sets_src appleMain/kotlin/A.kt 'package o
actual class Box { fun apple() = 1 }
expect fun interface Leaf { fun go(): Int }'
sets_src linuxMain/kotlin/L.kt 'package o
actual fun Map<String, Int>.leaf() = Box().nat()'
sets_src macosMain/kotlin/M.kt 'package o
actual fun interface Leaf { actual fun go(): Int }
fun mac() = Box().apple()'
views 'linuxMain:o.LKt.Map<String,Int>.leaf > nativeMain:o.Box.nat' 'macosMain:o.MKt.mac > appleMain:o.Box.apple'
# An expect class without a body before a function with a receiver.
P="$A/kmp"; mkdir -p "$P"
sets_src commonMain/kotlin/C.kt 'package o
expect class Box()'
sets_src nativeMain/kotlin/N.kt 'package o
actual class Box { fun nat() = 1 }
expect class Handle
expect fun String.open(): Handle'
sets_src linuxMain/kotlin/L.kt 'package o
actual class Handle
actual fun String.open() = Handle()
fun lin() = Box().nat()'
views 'linuxMain:o.LKt.lin > nativeMain:o.Box.nat'
# A function of a class with the name of one in the module that uses it.
for names in 'a b' 'b a'; do
  in_module ${names% *} B.kt 'package p
interface Api
class Runner { fun handler() = 1
    fun r() = handler() }'
  in_module ${names#* } A.kt 'package p
class Impl : Api
fun handler() = 1'
  twice a x; twice b y
  views 'main:p.Impl > main:p.Api'
done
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
