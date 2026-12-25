# Part of scripts/check.sh, which sources it with the clone as working folder: classes that several
# source sets of one module declare (FR-131).

# sets_tree <name>: P is a new project build/sets/<name>/app.
sets_tree() { rm -rf "$OUT/sets/$1"; P="$OUT/sets/$1/app"; mkdir -p "$P"; }
# sets_src <file> <text>: a source file of the project, with its folder.
sets_src() { mkdir -p "$P/src/$(dirname "$1")" && printf '%s\n' "$2" > "$P/src/$1"; }
# sets_facts [--classes] <fact...>: scans the project and checks the facts (test/checks/sets.py).
sets_facts() {
  opt=; [ "$1" != --classes ] || { opt=--classes; shift; }
  L="$(dirname "$P")/deps"
  # A tree that did not change since its last scan gives the same model: only the facts are checked again.
  state="$opt $(find "$(dirname "$P")" -type f ! -name 'deps.*' -exec cksum {} + 2>&1 | sort | cksum)"
  if [ "$(cat "$L.state" 2>/dev/null)" != "$state" ]; then
    dv -o "$L.json" $opt "$(dirname "$P")" > "$L.log" 2>&1 || { cat "$L.log"; fail "scan of $P failed"; }
    printf '%s\n' "$state" > "$L.state"
  fi
  python3 -I test/checks/sets.py "$L.json" "$@" || { cat "$L.log"; fail "wrong copies in $P"; }
}

step_sets() {
step "classes several source sets declare (spec/wiki/functional-requirements/FR-131-keep-classes-with-the-same-name-in-different-source-sets.md)"
sets_java
sets_kotlin
sets_mixed
sets_modules
sets_files
sets_values
sets_facade
sets_classes
}

# Java: the variants of an Android app, and a class main and test both declare.
sets_java() {
sets_tree java
sets_src main/java/a/Main.java 'package a; public class Main { Config c; static void m() { } }'
for s in debug release; do
  sets_src $s/java/a/Config.java "package a; public class Config { static class In { int $s; } void $s() { Main.m(); } }"
  sets_src $s/java/a/Use_$s.java "package a; class Use_$s { Config c; Config.In i; void u() { c.$s(); } }"
done
sets_src test/java/a/MainTest.java 'package a; class MainTest { Main m; Config c; }'
sets_facts errors=0 debug:a.Config release:a.Config debug:a.Config.debug release:a.Config.release \
  '!debug:a.Config.release' '!release:a.Config.debug' debug:a.Config.In.debug release:a.Config.In.release \
  'debug:a.Use_debug.u > debug:a.Config.debug' 'release:a.Use_release.u > release:a.Config.release' \
  'debug:a.Use_debug.i > debug:a.Config.In' '!debug:a.Use_debug > release:a.Config' '!release:a.Use_release > debug:a.Config' \
  'debug:a.Config.debug > main:a.Main.m' 'release:a.Config.release > main:a.Main.m' \
  '!main:a.Main > *:a.Config' '!test:a.MainTest > *:a.Config' 'test:a.MainTest.m > main:a.Main'
sets_tree test
sets_src main/java/a/F.java 'package a; class F { void main() { } }'
sets_src main/java/a/U.java 'package a; class U { void u(F f) { f.main(); } }'
sets_src test/java/a/F.java 'package a; class F { void test() { } }'
sets_src test/java/a/T.java 'package a; class T { void u(F f) { f.test(); } U u; }'
sets_facts errors=0 main:a.F test:a.F 'main:a.U.u > main:a.F.main' 'test:a.T.u > test:a.F.test' 'test:a.T.u > test:a.F' \
  '!main:a.U > test:a.F' '!test:a.T > main:a.F' 'test:a.T.u > main:a.U'
}

# Kotlin Multiplatform: expect and actual classes, functions, properties and type aliases.
sets_kotlin() {
sets_tree kotlin
sets_src commonMain/kotlin/a/Platform.kt 'package a
expect class Platform { fun name(): String }
expect fun greet(): Int
expect val os: String
fun common() = greet()
fun Platform.ext() = 1
fun log(s: String) { }'
sets_src commonMain/kotlin/a/Common.kt 'package a
class Common { fun c(p: Platform) { p.name() } }'
for s in jvm js; do
  sets_src ${s}Main/kotlin/a/Platform.kt "package a
class Only$s { fun x() = 1 }
actual class Platform { actual fun name(): String = Only$s().x().toString()
  fun $s() = 2
  class Part { val $s = 1 } }
actual fun greet(): Int { return Only$s().x() }
actual val os: String = Only$s().toString()"
  sets_src ${s}Main/kotlin/a/Use$s.kt "package a
class Use$s { fun u() { Platform().$s() }
  fun g() { greet() }
  fun e(p: Platform) { p.ext() }
  fun o() = os
  fun l() { log(\"\") }
  fun p(): Platform.Part = Platform.Part() }"
done
sets_src jvmTest/kotlin/a/T.kt 'package a
import a.Platform
class T { fun t() { val p = Platform()
  p.name() }
  fun g() { greet() }
  fun o() = os
  fun c() { Common() } }'
sets_src jvmTest/kotlin/b/Q.kt 'package b
import a.*
class Q { fun q(p: a.Platform, r: Platform) { a.greet() } }'
sets_facts errors=0 commonMain:a.Platform jvmMain:a.Platform jsMain:a.Platform commonMain:a.PlatformKt.greet jvmMain:a.PlatformKt.greet \
  jsMain:a.PlatformKt.greet commonMain:a.PlatformKt.os jvmMain:a.PlatformKt.os jsMain:a.PlatformKt.os jvmMain:a.Platform.jvm jsMain:a.Platform.js \
  '!commonMain:a.Platform.jvm' '!commonMain:a.Platform.js' '!commonMain:a > jvmMain:a' '!commonMain:a > jsMain:a' \
  'jvmMain:a.Platform.name > jvmMain:a.Onlyjvm' 'jsMain:a.Platform.name > jsMain:a.Onlyjs' 'jvmMain:a.PlatformKt.greet > jvmMain:a.Onlyjvm' \
  'jvmMain:a.Usejvm.u > jvmMain:a.Platform.jvm' 'jsMain:a.Usejs.u > jsMain:a.Platform.js' 'jvmMain:a.Usejvm.g > jvmMain:a.PlatformKt.greet' \
  'jsMain:a.Usejs.g > jsMain:a.PlatformKt.greet' 'jvmMain:a.Usejvm.o > jvmMain:a.PlatformKt.os' 'jsMain:a.Usejs.p > jsMain:a.Platform.Part' \
  'jvmMain:a.Usejvm.e > commonMain:a.PlatformKt.Platform.ext' 'jvmMain:a.Usejvm.l > commonMain:a.PlatformKt.log' \
  '!jvmMain:a > jsMain:a' '!jsMain:a > jvmMain:a' 'commonMain:a.Common.c > commonMain:a.Platform.name' 'commonMain:a.PlatformKt.common > commonMain:a.PlatformKt.greet' \
  '!jvmTest:a.T > *:a.Platform' '!jvmTest:a.T > *:a.PlatformKt' 'jvmTest:a.T.c > commonMain:a.Common' '!jvmTest:b.Q > *:a.Platform' '!jvmTest:b.Q > *:a.PlatformKt' \
  '!jvmTest:a.T > *:?a.Platform' '!jvmTest:a.T > :a.Platform' '!jvmTest:b.Q > :a.Platform'
sets_tree alias
sets_src commonMain/kotlin/a/L.kt 'package a
expect class Lock'
sets_src jvmMain/kotlin/a/Jvm.kt 'package a
class JvmLock { fun lock() { } }
actual typealias Lock = JvmLock
class U { fun u(l: Lock) { l.lock() } }'
sets_facts commonMain:a.Lock jvmMain:a.Lock 'jvmMain:a.Lock > jvmMain:a.JvmLock' 'jvmMain:a.U.u > jvmMain:a.Lock' 'jvmMain:a.U.u > jvmMain:a.JvmLock.lock' '!commonMain:a > jvmMain:a'
}

# Java and Kotlin copies in one module, and references between the two languages.
sets_mixed() {
sets_tree mixed
sets_src debug/java/a/Config.java 'package a; public class Config { public void debug() { } }'
sets_src debug/kotlin/a/K.kt 'package a
class K { fun k(c: Config) { c.debug() } }'
sets_src release/kotlin/a/Config.kt 'package a
class Config { fun release() { } }
fun tool() { }'
sets_src release/java/a/J.java 'package a; class J { Config c; }'
sets_src beta/kotlin/a/Config.kt 'package a
fun tool() { }'
sets_src beta/java/a/B.java 'package a; class B { void b() { ConfigKt.tool(); } }'
sets_src main/kotlin/a/M.kt 'package a
class M { fun m(c: Config) { c.debug() } }'
sets_src main/java/a/N.java 'package a; class N { Config c; void n() { ConfigKt.tool(); } }'
sets_facts debug:a.Config release:a.Config debug:a.Config.debug release:a.Config.release \
  'debug:a.K.k > debug:a.Config.debug' 'release:a.J.c > release:a.Config' '!release:a.J > debug:a.Config' \
  'beta:a.B.b > beta:a.ConfigKt.tool' '!beta:a.B > release:a.ConfigKt' '!main:a.M > *:a.Config' '!main:a.N > *:a.Config' \
  '!main:a.N > *:a.ConfigKt.tool' '!main:a.N > :?a.Config' '!main:a.N > release:Config.kt' '!main:a.N > beta:Config.kt'
}

# With another module that declares the class too, or only uses it (FR-099).
sets_modules() {
sets_tree modules
for s in debug release; do
  sets_src $s/java/a/Config.java "package a; public class Config { public void $s() { } }"
  sets_src $s/java/a/Use_$s.java "package a; class Use_$s { void u(Config c) { c.$s(); } }"
done
M=$P; P="$(dirname "$P")/lib"
sets_src main/java/a/Config.java 'package a; public class Config { public void lib() { } }'
sets_src main/java/a/L.java 'package a; class L { void l(Config c) { c.lib(); } }'
sets_src test/java/a/LT.java 'package a; class LT { void l(Config c) { c.lib(); } }'
P="$(dirname "$M")/other"; sets_src main/java/b/O.java 'package b; class O { a.Config c; }'
P=$M
sets_facts errors=0 debug:a.Config release:a.Config main:a.Config 'debug:a.Use_debug.u > debug:a.Config.debug' 'release:a.Use_release.u > release:a.Config.release' \
  'main:a.L.l > main:a.Config.lib' 'test:a.LT.l > main:a.Config.lib' '!main:b.O > *:a.Config'
}

# Files with several copied classes: a file compiled for one of them must bring no second copy of another.
sets_files() {
sets_tree files
sets_src debug/java/a/X.java 'package a; class A { int d; } class B { int e; }'
sets_src release/java/a/A.java 'package a; class A { int r; }'
sets_src release/java/a/B.java 'package a; class B { int s; }'
sets_src main/java/a/B.java 'package a; class B { int m; }'
sets_src main/java/a/U.java 'package a; class U { A a; int u(B b) { return b.m; } }'
sets_facts errors=0 debug:a.A.d debug:a.B.e release:a.A.r release:a.B.s main:a.B.m 'main:a.U.u > main:a.B.m' '!main:a.U > *:a.A' '!main:a.U > *:?a.B.m'
rm "$P/src/release/java/a/B.java"
sets_facts errors=0 debug:a.A.d debug:a.B.e release:a.A.r main:a.B.m 'main:a.U.u > main:a.B.m'
# A class without copies in the file of a copied one stays exact for the other sets.
sets_tree shared
sets_src main/java/a/F.java 'package a;
/** F. */ @Deprecated class F { String s = "}"; } class G { F f; void g() { } }'
sets_src test/java/a/F.java 'package a; class F { int t; }'
sets_src test/java/a/T.java 'package a; class T { void t(G g) { g.g(); g.f.t = 1; } }'
sets_facts errors=0 main:a.F test:a.F 'test:a.T.t > main:a.G.g' 'main:a.G.f > main:a.F' '!test:a.T > *:?G'
}

# Kotlin values whose type has copies: the copy the use sees counts, not the one the declaration sees.
sets_values() {
sets_tree values
sets_src commonMain/kotlin/a/Platform.kt 'package a
expect open class Platform() { fun name(): Int }
expect class Lock { fun lock() }
fun Lock.withLock() { }
fun make(): Platform = Platform()
fun all(): List<Platform> = listOf()
open class Holder(val p: Platform)
open class Sub : Platform()
fun Platform.ext() { }'
sets_src jvmMain/kotlin/a/Platform.kt 'package a
class JvmLock { fun lock() { } }
actual typealias Lock = JvmLock
actual open class Platform actual constructor() { actual fun name(): Int = 1
  fun jvm() = 2 }
class U { fun a() { make().name() }
  fun b(h: Holder) { h.p.name() }
  fun c() { make().jvm() }
  fun d(l: Lock) { l.withLock() }
  fun e() { Lock().withLock() }
  fun f() { Sub().jvm() }
  fun g() { all().first().jvm() } }'
sets_src jvmTest/kotlin/a/T.kt 'package a
class Other { fun name() = 1 }
class T { fun s(o: Other, q: Platform) { q.name() }
  fun t(o: Other) { make().name() }
  fun u(o: Other) { Platform().name() }
  fun v(o: Other, q: a.Platform) { q.name() }
  fun w(o: Other, q: List<Platform>) { q.first().name() }
  fun x(o: Other) { o.name() }
  fun y() { val o = Other()
    val p = make()
    p.name() }
  fun z(q: Platform) { q.ext() } }'
sets_facts errors=0 'jvmMain:a.U.a > jvmMain:a.Platform.name' '!jvmMain:a.U > commonMain:a.Platform' 'jvmMain:a.U.b > jvmMain:a.Platform.name' \
  'jvmMain:a.U.c > jvmMain:a.Platform.jvm' 'jvmMain:a.U.d > commonMain:a.PlatformKt.Lock.withLock' 'jvmMain:a.U.e > commonMain:a.PlatformKt.Lock.withLock' \
  'jvmMain:a.U.f > jvmMain:a.Platform.jvm' 'jvmMain:a.U.g > jvmMain:a.Platform.jvm' '!jvmTest:a.T > *:a.Platform' '!jvmTest:a.T.s > *:a.Other.name' '!jvmTest:a.T.t > *:a.Other.name' \
  '!jvmTest:a.T.u > *:a.Other.name' '!jvmTest:a.T.v > *:a.Other.name' '!jvmTest:a.T.w > *:a.Other.name' '!jvmTest:a.T.y > *:a.Other.name' 'jvmTest:a.T.z > commonMain:a.PlatformKt.Platform.ext' 'jvmTest:a.T.x > jvmTest:a.Other.name'
sets_tree javavalues
sets_src main/java/a/Maker.java 'package a; public class Maker { public static Config make() { return null; } public static class Sub extends Config { } }'
sets_src main/kotlin/a/Ext.kt 'package a
fun Config.ext() { }
class Other { fun name() { }
  fun log() { } }
class M { fun a(o: Other, c: Config) { c.next().name() }
  fun b(o: Other) { Config.Part().name() }
  fun c() { logger().log() }
  fun d(o: Other) { val l = logger()
    l.log() }
  fun e(c: Config) { c.ext() }
  fun f(c: Config) { c.base() }
  fun g(o: Other) { o.name() } }'
sets_src main/java/a/Base.java 'package a; public class Base { public void base() { } }'
for s in debug release; do
  sets_src $s/java/a/Config.java "package a; public class Config extends Base { public void $s() { } public void name() { } public Config next() { return this; }
  public static class Part { public void name() { } } }"
  sets_src $s/kotlin/a/Use$s.kt "package a
class Log$s { fun log() { } }
fun logger() = Log$s()
class Use$s { fun a() { Maker.make().$s() }
  fun b(m: Maker.Sub) { m.$s() }
  fun c(c: Config) { c.ext() } }"
done
# main uses a function that only debug and release have: an error for each of the two uses.
sets_facts errors=2 'debug:a.Usedebug.a > debug:a.Config.debug' 'release:a.Userelease.a > release:a.Config.release' 'debug:a.Usedebug.b > debug:a.Config.debug' \
  'release:a.Userelease.b > release:a.Config.release' 'debug:a.Usedebug.c > main:a.ExtKt.Config.ext' 'release:a.Userelease.c > main:a.ExtKt.Config.ext' '!debug:a > release:a.Config' \
  '!main:a.M > debug:a' '!main:a.M > release:a' '!main:a.M.a > main:a.Other.name' '!main:a.M.b > main:a.Other.name' '!main:a.M.c > main:a.Other.log' '!main:a.M.d > main:a.Other.log' \
  'main:a.M.e > main:a.ExtKt.Config.ext' 'main:a.M.f > main:a.Base.base' 'main:a.M.g > main:a.Other.name'
}

# Java calls a Kotlin function one set declares, in a file several sets have.
sets_facade() {
sets_tree facade
sets_src main/kotlin/a/Util.kt 'package a
fun m() { }'
sets_src test/kotlin/a/Util.kt 'package a
fun t() { }'
sets_src androidTest/java/a/J.java 'package a; class J { void j() { UtilKt.m(); } void k() { UtilKt.none(); } }'
sets_src test/java/a/K.java 'package a; class K { void k() { UtilKt.m(); UtilKt.t(); } }'
sets_facts 'androidTest:a.J.j > main:a.UtilKt.m' '!androidTest:a.J > test:Util.kt' '!androidTest:a.J > main:Util.kt' 'test:a.K.k > main:a.UtilKt.m' 'test:a.K.k > test:a.UtilKt.t'
}

# --classes: a compiled class goes to the copy of the set its folder names, else to none.
sets_classes() {
sets_tree classes
sets_src main/java/a/F.java 'package a; class F {
  void main() { X.x(); }
}'
sets_src main/java/a/X.java 'package a; class X { static void x() { } }'
sets_src debug/java/a/F.java 'package a; class F {
  void debug() { }
}'
javac --release 17 -d "$P/target/classes" "$P"/src/main/java/a/*.java
sets_facts --classes errors=0 main:a.F debug:a.F '!debug:a.F > *:a.X' 'main:a.F.main > main:a.X.x'
grep -q "^java: compiled classes: 2 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "the class of main is not read"; }
mv "$P/src/main" "$P/src/release"
sets_facts --classes errors=0 '!debug:a.F > *:a.X' 'release:a.F.main > release:a.X.x'
grep -q "^java: compiled classes: 1 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a compiled class several sets declare must be left out"; }
# Two files with one name but other classes: the class decides.
sets_tree sources
sets_src gen/java/a/Same.java 'package a;
class Gen { void g() {
  K.k(); } }'
sets_src main/java/a/Same.java 'package a;
class Mn { void a() {
  int i = 0; } }'
sets_src main/java/a/K.java 'package a; class K { static void k() { } }'
javac --release 17 -d "$P/target/classes" "$P"/src/*/java/a/*.java
sets_facts --classes errors=0 '!main:a.Mn > main:a.K' 'gen:a.Gen.g > main:a.K.k'
grep -q "^java: compiled classes: 3 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a class is read for the wrong file"; }
mv "$P/src/main" "$P/src/extra"
sets_facts --classes errors=0 '!extra:a.Mn > extra:a.K'
grep -q "^java: compiled classes: 3 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a class only one set declares is left out"; }
# A Kotlin file's facade class comes from the file with functions. javac stands in for the Kotlin compiler.
sets_tree facades
sets_src gen/kotlin/a/Same.kt 'package a
fun gen() {
  K.k() }'
sets_src main/kotlin/a/Same.kt 'package a
class Mn { fun a() {
  val i = 0 } }'
sets_src main/java/a/K.java 'package a; class K { static void k() { } }'
mkdir -p "$P/../facade" && printf 'package a;\nclass SameKt { static void gen() {\n  K.k(); } }\n' > "$P/../facade/SameKt.java"
javac --release 17 -d "$P/target/classes" "$P/../facade/SameKt.java" "$P/src/main/java/a/K.java"
python3 -I -c 'import sys; p = sys.argv[1]; b = open(p, "rb").read(); a = b"\0\x0bSameKt.java"; assert a in b; open(p, "wb").write(b.replace(a, b"\0\x07Same.kt"))' "$P/target/classes/a/SameKt.class"
sets_facts --classes errors=0 '!main:a.Mn > main:a.K' 'gen:a.SameKt.gen > main:a.K.k'
grep -q "^java: compiled classes: 2 read, 0 older .*, 0 added$" "$L.log" || { cat "$L.log"; fail "a facade is read for the wrong file"; }
}
