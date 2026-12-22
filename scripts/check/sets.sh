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
  dv -o "$L.json" $opt "$(dirname "$P")" > "$L.log" 2>&1 || { cat "$L.log"; fail "scan of $P failed"; }
  python3 -I test/checks/sets.py "$L.json" "$@" || { cat "$L.log"; fail "wrong copies in $P"; }
}

step_sets() {
step "classes several source sets declare (spec/wiki/functional-requirements/FR-131-keep-classes-with-the-same-name-in-different-source-sets.md)"
sets_java
sets_kotlin
sets_mixed
sets_modules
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

# Kotlin Multiplatform: expect and actual classes, functions, properties and type aliases. The `expect val`
# comes last, as the scanner drops the declaration after it (ISS-047).
sets_kotlin() {
sets_tree kotlin
sets_src commonMain/kotlin/a/Platform.kt 'package a
expect class Platform { fun name(): String }
expect fun greet(): Int
fun common() = greet()
fun Platform.ext() = 1
fun log(s: String) { }
expect val os: String'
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
}
