# scripts/check.sh sources this: Java code that extends, implements and uses Kotlin types of every form, and
# projects the Kotlin compiler needs care with (spec FR-052). The step kotlin-exact runs these functions.
# shellcheck shell=sh disable=SC2154,SC2015

# java_errors <errors of Java> <errors of Kotlin>: of the last scan of the project.
java_errors() {
python3 -I -c '
import json, sys
found = {a["language"]: a.get("errors", 0) for a in json.load(open(sys.argv[1]))["analysis"]}
sys.exit(0 if found == {"java": int(sys.argv[2]), "kotlin": int(sys.argv[3])} else str(found))' "$L.json" "$1" "$2" || { cat "$L.log"; fail "wrong errors in $P"; }
}

# java_inherits: classes that the compiler adds members to, because they delegate or implement a type of Kotlin's library.
java_inherits() {
sets_tree "java-inherits$K"
mkdir -p "$P/lib"; cp "${DV_KOTLIN:?}/lib/kotlin-stdlib.jar" "$P/lib/"   # Java needs it for a superclass of its library
sets_src main/kotlin/k/Z.kt 'package k
interface Face { fun two(): Int
    val prop: String }'
sets_src main/kotlin/k/U.kt 'package k
abstract class Deleg(f: Face) : Face by f
abstract class DelegList : MutableList<String> by ArrayList<String>()
abstract class RoColl : Collection<String>
abstract class RoList<E> : List<E>
abstract class RoMap : Map<String, String>
abstract class RoIter : Iterator<String>
abstract class Text : CharSequence
abstract class Num : Number()
abstract class Abs : AbstractList<String>() { abstract override val size: Int }
open class Own(val all: List<String>) : Collection<String> { override val size: Int get() = all.size
    override fun isEmpty() = true
    override fun iterator() = all.iterator()
    override fun contains(element: String) = true
    override fun containsAll(elements: Collection<String>) = true }
interface Sized { val size: Int
    fun removeAt(i: Int): String
    fun toInt(): Int
    fun get(i: Int): Char }
abstract class SBase : Sized { abstract override val size: Int
    abstract override fun removeAt(i: Int): String
    abstract override fun toInt(): Int
    abstract override fun get(i: Int): Char }'
sets_src main/java/j/J.java 'package j;
import java.util.*;
import k.*;
class J {
  static class A extends Deleg { A(Face f) { super(f); } int a() { return two() + getProp().length(); } }
  static class B extends DelegList { @Override public boolean removeAll(Collection<?> c) { return false; } }
  static class C extends RoColl {
    @Override public int getSize() { return 0; } @Override public boolean contains(String s) { return false; }
    @Override public boolean isEmpty() { return true; } @Override public boolean containsAll(Collection<?> c) { return false; }
    @Override public Iterator<String> iterator() { return null; } }
  static class D extends RoList<Integer> {
    @Override public int getSize() { return 0; } @Override public boolean contains(Object o) { return false; }
    @Override public boolean isEmpty() { return true; } @Override public boolean containsAll(Collection<?> c) { return false; }
    @Override public Iterator<Integer> iterator() { return null; } @Override public Integer get(int i) { return i; }
    @Override public int indexOf(Object o) { return 0; } @Override public int lastIndexOf(Object o) { return 0; } }
  static class E extends RoMap {
    @Override public int getSize() { return 0; } @Override public boolean isEmpty() { return true; }
    @Override public boolean containsKey(String k) { return false; } @Override public boolean containsValue(String v) { return false; }
    @Override public String get(String k) { return k; } @Override public Set<String> getKeys() { return null; }
    @Override public Collection<String> getValues() { return null; } @Override public Set<Map.Entry<String, String>> getEntries() { return null; } }
  static class F extends RoIter { @Override public boolean hasNext() { return false; } @Override public String next() { return ""; } }
  static class G extends Text { @Override public int getLength() { return 0; } @Override public char get(int i) { return 0; }
    @Override public CharSequence subSequence(int a, int b) { return this; } }
  static class H extends Num { @Override public int toInt() { return 0; } @Override public long toLong() { return 0; } @Override public float toFloat() { return 0; }
    @Override public double toDouble() { return 0; } @Override public byte toByte() { return 0; } @Override public short toShort() { return 0; } }
  static class I extends Abs { @Override public int getSize() { return 0; } @Override public String get(int i) { return ""; } }
  static class L extends Own { L() { super(List.of()); } int l(Own o) { return o.size() + size(); } }
  static class M extends SBase { @Override public int getSize() { return 0; } @Override public String removeAt(int i) { return ""; }
    @Override public int toInt() { return 0; } @Override public char get(int i) { return 0; } }
}'
sets_facts 'main:j.J.A > main:k.Deleg' 'main:j.J.A.a > main:k.Face.two' 'main:j.J.A.a > main:k.Face.prop' 'main:j.J.L.l > main:k.Own.size'
java_errors 0 0
}

# java_forms: what annotations change about the types and names of a member, and annotation classes.
java_forms() {
sets_tree "java-forms$K"
sets_src main/kotlin/k/U.kt '@file:OptIn(ExperimentalStdlibApi::class)
package k
import kotlin.reflect.KClass
open class Model
interface Cb { fun onResult(r: Result<String>) }
@JvmSuppressWildcards interface Dao { fun insert(l: List<Model>)
    fun map(m: Map<String, List<Model>>): List<Model> }
interface Dao2 { @JvmSuppressWildcards fun a(l: List<Model>)
    fun b(l: @JvmSuppressWildcards List<Model>)
    fun c(l: List<@JvmSuppressWildcards Model>)
    fun d(l: List<Model>) }
annotation class Many(val c: KClass<*>, val cs: Array<KClass<*>> = [])
@Repeatable annotation class Rep(val v: Int)
@JvmRepeatable(Reps::class) annotation class Rep2(val v: Int)
annotation class Reps(val value: Array<Rep2>)
@Target(AnnotationTarget.TYPE) annotation class Ty
@JvmRecord data class Rec(val a: Int, val b: String) { fun x() = a }
@JvmInline value class V(val s: String)
class Boxes @JvmExposeBoxed constructor(val v: V) { @JvmExposeBoxed fun f(v: V): V = v }
class Holder { var count = 0
    internal set
    companion object { @JvmField val one = Holder() } }'
sets_src main/java/j/J.java 'package j;
import java.util.*;
import k.*;
@Many(c = String.class, cs = {J.class, int.class}) @Rep(v = 1) @Rep(v = 2) @Rep2(v = 1) @Rep2(v = 2)
class J {
  static class A implements Cb { @Override public void onResult(Object r) { } }
  static class B implements Dao { @Override public void insert(List<Model> l) { } @Override public List<Model> map(Map<String, List<Model>> m) { return null; } }
  static class C implements Dao2 { @Override public void a(List<Model> l) { } @Override public void b(List<Model> l) { }
    @Override public void c(List<Model> l) { } @Override public void d(List<? extends Model> l) { } }
  @Ty String t;
  int r(Rec r) { return r.a() + r.b().length() + r.x(); }
  V v(Boxes b, V v) { return new Boxes(v).f(v); }
  int h() { return Holder.one.getCount(); }
}'
sets_facts 'main:j.J.r > main:k.Rec.a' 'main:j.J.r > main:k.Rec.b' 'main:j.J.v > main:k.Boxes.f' 'main:j.J.h > main:k.Holder.Companion.one' 'main:j.J > main:k.Many' 'main:j.J > main:k.Rep2'
java_errors 0 0
}

# java_made: members the compiler makes up or changes: of enums, for type arguments, delegates and value classes.
java_made() {
sets_tree "java-made$K"
# Kotlin 2.4 and newer repeat the exceptions on the methods that Java names in another way.
renamed='l.remove(0); t.length();'
case $DV_KOTLIN in *kotlinc-2.[23].*) ;; *) renamed="try { $renamed } catch (java.io.IOException e) { } try { t.length(); } catch (java.io.IOException e) { }" ;; esac
mkdir -p "$P/lib"; cp "${DV_KOTLIN:?}/lib/kotlin-stdlib.jar" "$P/lib/"
sets_src main/kotlin/k/U.kt '@file:OptIn(ExperimentalStdlibApi::class)
package k
import java.io.IOException
enum class E { A, B; fun low() = name }
interface Api { @Throws(IOException::class) fun th() }
class DApi(a: Api) : Api by a
interface Sets { @set:Throws(IOException::class) var s: Int }
open class Thrown { @get:Throws(IOException::class) @set:Throws(IOException::class) var t = 1 }
class DSets(s: Sets) : Sets by s
abstract class ThList : AbstractMutableList<String>() { @Throws(IOException::class) override fun removeAt(index: Int) = "" }
class ThSize : AbstractList<String>() { override val size: Int @Throws(IOException::class) get() = 0
    override fun get(index: Int) = "" }
class ThText : CharSequence { override val length: Int @Throws(IOException::class) get() = 0
    override fun get(index: Int) = name[index]
    val name = "a"
    override fun subSequence(startIndex: Int, endIndex: Int) = this }
class Own { annotation class Throws(val c: kotlin.reflect.KClass<*>)
    @Throws(IOException::class) fun f() {}
    @kotlin.Throws(IOException::class) fun g() {} }
class MuList(l: MutableList<Int>) : MutableList<Int> by l
abstract class AbList : MutableList<Int>
interface G<T> { val p: T
    fun f(): T }
open class GI : G<Int> { override val p = 1
    override fun f() = 1 }
class DG(g: G<Int>) : G<Int> by g
@JvmInline value class V(val s: String) { companion object { @JvmStatic fun st(i: Int) = i
    @JvmStatic val sp = 1 } }
@JvmExposeBoxed class E1(var w: V)
class E2(v: V) { @set:JvmExposeBoxed var w: V = v }
@JvmRecord data class RecP(val a: Int, val u: UInt) { val z get() = a }
open class Model
@JvmSuppressWildcards interface Dao { suspend fun all(): List<Model>
    suspend fun one(): Int }
class R(r: j.JI) : j.JI by r
class Dl(l: List<String>) : List<String> by l
open class Sup : java.util.function.Supplier<Int> { override fun get() = 1 }
open class PJ : j.JG<Long> { override fun v() = 1L
    override fun getW() = 2L }
interface Two { fun f(x: Int): Int }
interface TwoG<T> { fun f(x: String): T }
open class Mix : Two, TwoG<String> { override fun f(x: Int) = 1
    override fun f(x: String) = "" }
@JvmSuppressWildcards class Pl { fun list(): List<V> = listOf()
    fun take(l: List<V>, m: Map<String, UInt>) {} }'
sets_src main/java/j/JG.java 'package j; public interface JG<T> { T v(); T getW(); }'
sets_src main/java/j/JI.java 'package j; public interface JI { void m(); int getP(); void setP(int p); }'
sets_src main/java/j/J.java 'package j;
import java.util.*;
import k.*;
class J {
  void e() { for (E e : E.values()) e.low(); E.valueOf("A").low(); switch (E.A) { case A: break; default: } }
  void th(DApi a) { a.th(); }
  void set(Sets s, Thrown t, DSets d) { d.setS(1); try { s.setS(1); } catch (java.io.IOException e) { }
    try { t.setT(1); } catch (java.io.IOException e) { } try { t.getT(); } catch (java.io.IOException e) { } }
  void more(ThList l, ThSize s, ThText t, Own o) { '"$renamed"' s.size(); o.f();
    try { o.g(); } catch (java.io.IOException e) { } }
  int remove(MuList a) { a.remove(Integer.valueOf(3)); return a.remove(0) + 1; }
  static class A extends GI { @Override public Integer getP() { return 2; } @Override public Integer f() { return 2; } }
  String g(GI g, DG d) { return g.getP().toString() + g.f().toString() + d.getP().toString() + d.f().toString(); }
  int st() { return V.st(1) + V.getSp(); }
  void w(E1 e, E2 f, V v) { e.setW(v); f.setW(v); }
  int rec(Object o, RecP r) { return r.a() + r.u() + r.z(); }
  static class D implements Dao { @Override public Object all(kotlin.coroutines.Continuation<List<Model>> c) { return null; }
    @Override public Object one(kotlin.coroutines.Continuation<Integer> c) { return null; } }
  void r(R r) { r.m(); r.setP(r.getP()); }
  int dl(Dl l) { return l.size(); }
  static class S extends Sup { @Override public Integer get() { return 2; } }
  static class M extends Mix { @Override public int f(int x) { return 2; } }
  String boxed(Sup s, PJ p) { return s.get().toString() + p.v().toString() + p.getW().toString(); }
  void plain(Pl p, V v, Map<String, kotlin.UInt> m) { for (V x : p.list()) x.getS(); p.take(List.of(v), m); }
}'
sets_facts 'main:j.J.e > main:k.E' 'main:j.J.e > main:k.E.low' 'main:j.J.th > main:k.Api.th' 'main:j.J.g > main:k.GI.p' 'main:j.J.st > main:k.V.Companion.st' \
  'main:j.J.w > main:k.E1.w' 'main:j.J.rec > main:k.RecP.u' 'main:j.J.r > main:j.JI.m' 'main:j.J.r > main:j.JI.getP' 'main:j.J.r > main:j.JI.setP' 'main:j.J.dl > :java.util.List'
java_errors 0 0
}

# java_diamond: of a member that comes from several supertypes, the one that overrides the others is meant.
java_diamond() {
sets_tree "java-diamond$K"
sets_src main/kotlin/k/U.kt 'package k
interface A { fun f(): Int
    val p: Int }
interface B1 : A
interface B2 : A { override fun f(): Int = 1
    override val p get() = 1 }
interface C : B1, B2
class D : C
class E(c: C) : C by c
interface G<T> { fun g(t: T) }
interface G1<T> : G<T>
interface G2<T> : G<T> { override fun g(t: T) {} }
class H : G1<Int>, G2<Int>
class Q { fun q(d: D) = d.f() + d.p }
class R { fun r(h: H) { h.g(1) } }'
sets_src main/java/j/J.java 'package j; class J { int j(k.D d) { return d.f(); }
  int e(k.E e) { return e.f(); } }'
sets_facts 'main:k.Q.q > main:k.B2.f' 'main:k.Q.q > main:k.B2.p' '!main:k.Q.q > main:k.A' 'main:k.R.r > main:k.G2.g' '!main:k.R.r > main:k.G' \
  'main:j.J.j > main:k.B2.f' 'main:j.J.e > main:k.B2.f'
java_errors 0 0
}

# java_setters: a change of a Java property calls its getter and its setter.
java_setters() {
sets_tree "java-setters$K"
sets_src main/java/j/J.java 'package j;
public class J { private int count; public int getCount() { return count; } public void setCount(int n) { count = n; } }'
sets_src main/kotlin/k/K.kt 'package k
class A { fun a(j: j.J) { j.count++ } }
class B { fun b(j: j.J) { j.count += 2 } }
class C { fun c(j: j.J) { j.apply { count += 1 } } }
class D { fun d(j: j.J) { --j.count } }'
sets_facts 'main:k.A.a > main:j.J.getCount' 'main:k.A.a > main:j.J.setCount' 'main:k.B.b > main:j.J.getCount' 'main:k.B.b > main:j.J.setCount' \
  'main:k.C.c > main:j.J.setCount' 'main:k.D.d > main:j.J.setCount'
java_errors 0 0
}

# java_places: names with an apostrophe and paths with a comma, in modules with a class of one name each.
java_places() {
sets_tree "java,places"; P1=$P
for m in a b; do
  P="$(dirname "$P1")/$m"; mkdir -p "$P"
  sets_src main/kotlin/$m/S.kt "package $m
class Svc$m { fun go(j: j$m.J$m) = j.run() }"
  sets_src main/java/j$m/J$m.java "package j$m; public class J$m { public void run() { new $m.Svc$m().go(this); } }"
  sets_src test/kotlin/$m/STest.kt "package $m
class STest$m { fun \`doesn't fail\`() { util.Helper().help(); Svc$m().go(j$m.J$m()) } }"
  sets_src test/kotlin/util/Helper.kt 'package util
class Helper { fun help() {} }'
done
P=$P1; rm -r "$P"
dv -o "$(dirname "$P")/deps.json" "$(dirname "$P")" > "$(dirname "$P")/deps.log" 2>&1 || fail "scan of a path with a comma failed"
L="$(dirname "$P")/deps"
python3 -I - "$L.json" <<'PY' || { cat "$L.log"; fail "names with an apostrophe or paths with a comma lose references"; }
import json, sys
m = json.load(open(sys.argv[1]))
id = {n["i"] if "i" in n else i: n for i, n in enumerate(m["nodes"])}
text = json.dumps(m)
errors = {a["language"]: a.get("errors", 0) for a in m["analysis"]}
sys.exit(0 if errors == {"java": 0, "kotlin": 0} and not m["skipped"] and "(unresolved)" not in text else str(errors))
PY
}

# java_chain: generated code can hold very long names.
java_chain() {
sets_tree java-chain
sets_src main/java/j/J.java 'package j; class J { k.Big b; }'
sets_src main/kotlin/k/K.kt "package k
class Big { val a: Big get() = this; fun f() = a$(printf '.a%.0s' $(seq 3000)) }"
sets_facts 'main:j.J.b > main:k.Big' 'main:k.Big.f > main:k.Big.a'
}

# java_excluded: a Java class that --exclude leaves out is unknown to both languages.
java_excluded() {
sets_tree java-excluded; L="$OUT/sets/java-excluded/deps"
sets_src main/java/j/Gen.java 'package j; public class Gen { public void run() { } }'
sets_src main/java/j/Use.java 'package j; class Use { void u() { new Gen().run(); } }'
sets_src main/java/j/Other.java 'package j; public class Other { public void o() { } }'
sets_src main/kotlin/k/K.kt 'package k
class K { fun k() { j.Gen().run(); j.Other().o() } }'
dv -o "$L.json" --exclude '**/Gen.java' "$P/.." > "$L.log" 2>&1 || { cat "$L.log"; fail "scan with --exclude failed"; }
python3 -I test/checks/sets.py "$L.json" 'main:k.K.k > main:j.Other.o' || fail "an excluded Java class costs other references"
python3 -I -c '
import json, sys
found = {a["language"]: a.get("errors", 0) for a in json.load(open(sys.argv[1]))["analysis"]}
sys.exit(0 if found["java"] > 0 and found["kotlin"] > 0 else str(found))' "$L.json" || { cat "$L.log"; fail "Kotlin code does not miss an excluded Java class"; }
}

# java_copies: a Java class with a copy in each of many modules, named with its package or imported.
# java_sealed: a switch over all subclasses needs no default. A Java class may extend a sealed type below JVM target 17.
java_sealed() {
sets_tree "java-sealed$K"
sets_src main/kotlin/k/S.kt 'package k
sealed interface S { class C(val c: Int) : S }
class A(val a: Int) : S
sealed class T
class T1 : T()
object T2 : T()
sealed interface Open
class O1 : Open
class Out { sealed interface Free }
class F1 : Out.Free'
sets_src main/java/j/J.java 'package j; import k.*;
class J implements Open { Object o = new Out.Free() { };
  int f(S s) { return s instanceof A a ? a.getA() : 0; } }'
# The switch needs JDK 21. CI runs with 17 and has 25 too.
newer=
java -version 2>&1 | grep -q 'version "\(2[1-9]\|[3-9][0-9]\)' || newer="${JAVA_HOME_25_X64:-none}/bin/java"
if [ -z "$newer" ] || [ -x "$newer" ]; then sets_src main/java/j/Sw.java 'package j; import k.*;
class Sw { int f(S s) { return switch (s) { case A a -> a.getA(); case S.C c -> c.getC(); }; }
  int g(T t) { return switch (t) { case T1 x -> 1; case T2 y -> 2; }; } }'; else rm -f "$P/src/main/java/j/Sw.java"; skip "switch over sealed types: needs JDK 21"; fi
[ ! -x "$newer" ] || export DEPVIEWER_JAVA="$newer"
sets_facts 'main:j.J.f > main:k.A.a'
java_errors 0 0
[ -z "$newer" ] || unset DEPVIEWER_JAVA
}
java_copies() {
sets_tree java-copies; P1=$P L="$OUT/sets/java-copies/deps"
for i in 1 2 3 4 5 6 7 8 9 10 11 12; do
  P="$(dirname "$P1")/m$i"; mkdir -p "$P"
  sets_src main/java/g/Gen.java "package g; public class Gen { public void r$i() { } }"
  sets_src main/kotlin/m$i/K.kt "package m$i
$([ $((i % 2)) = 0 ] || echo 'import g.Gen')
class K$i { fun k() = $([ $((i % 2)) = 1 ] || echo g.)Gen().r$i() }"
done
P=$P1; rm -r "$P"
start=$(date +%s)
dv -o "$L.json" "$(dirname "$P")" > "$L.log" 2>&1 || { cat "$L.log"; fail "scan of many modules with one class failed"; }
[ $(($(date +%s) - start)) -lt 60 ] || fail "a scan of 12 modules with one class each takes over a minute"
python3 -I test/checks/sets.py "$L.json" errors=0 'main:m1.K1.k > main:g.Gen.r1' 'main:m2.K2.k > main:g.Gen.r2' 'main:m11.K11.k > main:g.Gen.r11' 'main:m12.K12.k > main:g.Gen.r12' \
  || { cat "$L.log"; fail "a module does not see its own copy of a Java class"; }
}

# java_memory: a compiler that runs out of memory is not a missing one.
java_memory() {
sets_tree java-memory; L="$OUT/sets/java-memory/deps"
{ echo 'package k'; i=0; while [ $i -lt 1500 ]; do echo "class C$i { fun f(x: C$i): List<C$i> = listOf(x).map { it }.filter { it.hashCode() > $i } }"; i=$((i + 1)); done; } > "$P/A.kt.txt"
mkdir -p "$P/src/main/kotlin/k"; mv "$P/A.kt.txt" "$P/src/main/kotlin/k/A.kt"
sets_src main/java/j/J.java 'package j; class J { k.C1 c; }'
(DEPVIEWER_JAVA_OPTS=-Xmx32m dv -o "$L.json" "$P/.." > "$L.log" 2>&1) || { cat "$L.log"; fail "scan with little memory failed"; }
python3 -I -c '
import json, sys
m = json.load(open(sys.argv[1]))
codes = {c["code"] for a in m["analysis"] + m["skipped"] for c in a.get("causes", [])}
sys.exit(0 if codes == {"extractor-failed"} and "DEPVIEWER_JAVA_OPTS" in m["skipped"][0]["reason"] else str(m["skipped"]))' "$L.json" || { cat "$L.log"; fail "the scan does not say that the Kotlin compiler ran out of memory"; }
}

# java_built: the compiler that a build with Gradle leaves in its cache, and one with Maven in its repository. Its
# classes have other package names than those of a kotlinc folder.
java_built() {
R="$(pwd -P)/$OUT/kotlin-built"; rm -rf "$R"
for f in kotlin/kotlin-compiler-embeddable/2.2.21/kotlin-compiler-embeddable-2.2.21.pom:0b33c64f2622ba3bc8283378bdb7505f2be330a2275807038ad54359b33ddf9b \
  kotlin/kotlin-compiler-embeddable/2.2.21/kotlin-compiler-embeddable-2.2.21.jar:9588fa696ac5507af764fd5660df6894185e12704ec1bc3f5cb772af4987f295 \
  kotlin/kotlin-stdlib/2.2.21/kotlin-stdlib-2.2.21.jar:6558a3d233da56a20934b32159f9db5f86ed5816ef098f78a2c223dc6abb79dd \
  kotlin/kotlin-script-runtime/2.2.21/kotlin-script-runtime-2.2.21.jar:2b1519b427b514d1536c1b425674b03fe914af637924028e9959c6625442df51 \
  kotlin/kotlin-reflect/1.6.10/kotlin-reflect-1.6.10.jar:3277ac102ae17aad10a55abec75ff5696c8d109790396434b496e75087854203 \
  kotlin/kotlin-daemon-embeddable/2.2.21/kotlin-daemon-embeddable-2.2.21.jar:91c0673c22e44b054ae0314d323860ebe1f3aff3f0ebc74fff82c4733dde09be \
  kotlinx/kotlinx-coroutines-core-jvm/1.8.0/kotlinx-coroutines-core-jvm-1.8.0.jar:9860906a1937490bf5f3b06d2f0e10ef451e65b95b269f22daf68a3d1f5065c5; do
  sha=${f##*:} f=${f%:*}; name=${f##*/}
  if ! pinned "https://repo1.maven.org/maven2/org/jetbrains/$f" "$name" "$sha"; then
    [ -z "${CI:-}" ] || fail "$name could not be downloaded, CI must run this step"
    skip "Kotlin compiler of a build not downloaded (no network?): skipped"; return 0
  fi
  mkdir -p "$R/maven/.m2/repository/org/jetbrains/${f%/*}"; cp "$OUT/tools/$name" "$R/maven/.m2/repository/org/jetbrains/$f"
  version=${f%/*}; artifact=${version%/*}; group=org.jetbrains.${artifact%/*}   # Gradle has a folder for each file, named after its checksum
  D="$R/gradle/.gradle/caches/modules-2/files-2.1/$group/${artifact#*/}/${version##*/}/$sha"; mkdir -p "$D"; cp "$OUT/tools/$name" "$D/"
done
for tool in gradle maven; do
  sets_tree "java-built-$tool"; L="$OUT/sets/java-built-$tool/deps"
  sets_src main/kotlin/k/K.kt 'package k
class K { fun k(j: j.J) = j.name }'
  sets_src main/java/j/J.java 'package j; public class J { public String getName() { return new k.K().k(this); } }'
  if [ $tool = gradle ]; then echo 'plugins { kotlin("jvm") version "2.2.21" }' > "$P/build.gradle.kts"
  else echo '<project><artifactId>app</artifactId><build><plugins><plugin><artifactId>kotlin-maven-plugin</artifactId><version>2.2.21</version></plugin></plugins></build></project>' > "$P/pom.xml"; fi
  (DV_KOTLIN=; HOME="$R/$tool" GRADLE_USER_HOME='' PATH="$(dirname "$(command -v java)"):/usr/bin:/bin" dv -o "$L.json" "$P/.." > "$L.log" 2>&1) || { cat "$L.log"; fail "scan after a build with $tool failed"; }
  grep -q '^java: Kotlin 2.2.21 (project: .*kotlin-compiler-embeddable-2.2.21.jar) for app$' "$L.log" || { cat "$L.log"; fail "the compiler of a build with $tool is not used"; }
  python3 -I test/checks/sets.py "$L.json" errors=0 'main:k.K.k > main:j.J.getName' 'main:j.J.getName > main:k.K.k' || fail "wrong model with the compiler of a build with $tool"
done
}
