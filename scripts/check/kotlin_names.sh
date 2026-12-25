# Part of scripts/check.sh, which sources it with the clone as working folder: Kotlin names that
# must link to one declaration and no other. The helpers sets_* are in sets.sh.

# A local hides a name only up to the end of its block (ISS-040).
kotlin_scopes() {
sets_tree scopes
sets_src main/kotlin/a/Scope.kt 'package a
class First { fun run() = 1
    fun early() = 1
    fun late() = 1 }
class Second : AutoCloseable { fun run() = 1
    fun early() = 1
    fun late() = 1 }
fun First.only() = 1
class S(val all: List<Second>) {
    fun block(x: First) {
        if (true) { val x = Second(); x.early() }
        x.late()
    }
    fun lambda(x: First) {
        all.forEach { x: Second -> x.early() }
        x.late()
    }
    fun loop(x: First) {
        for (x: Second in all) { x.early() }
        x.late()
    }
    fun line(x: First) {
        for (x: Second in all) x.early()
        x.late()
    }
    fun next(x: First) {
        for (x: Second in all)
            if (true) {
                x.early()
            }
        x.late()
    }
    fun caught(x: First) {
        try { } catch (x: Second) { x.early() }
        x.late()
    }
    fun local(x: First) {
        fun inner(x: Second): Int { return x.early() }
        fun short(x: Second) = x.early()
        x.late()
    }
    fun chosen(x: First) {
        when (val x = Second()) { else -> x.early() }
        x.late()
    }
    fun inside(x: First) {
        for (x: Second in all)
            if (x.run() > 0)
                x.early()
        x.late()
    }
    fun operator(x: First) {
        fun short(x: Second) = x.run() +
            x.early()
        x.late()
    }
    fun leading(x: First) {
        for (x: Second in all) null
            ?: x.early()
        x.late()
    }
    fun logical(x: First) {
        for (x: Second in all) check(true
        ) || true
            && x.early() > 0
        x.late()
    }
    fun elseLine(x: First) {
        for (x: Second in all)
            if (true) x.run()
            else
                x.early()
        x.late()
    }
    fun infix(x: First) {
        for (x: Second in all) 1 shl
            x.early()
        x.late()
    }
    fun looped(x: First) {
        for (x: Second in all)
            while (x.run() > 0)
                x.early()
        x.late()
    }
    fun chain(x: First) {
        for (x: Second in all) x
            ?.early()
        x.late()
    }
    fun attempt(x: First) {
        for (x: Second in all)
            try { }
            finally { x.early() }
        x.late()
    }
    fun counted(x: First) {
        var n = 0
        for (x: Second in all) n++
        x.late()
        if (n > 0) x.late()
    }
    fun pair(x: First, b: Int) {
        fun key(x: Second) = x to b
        x.late()
        fun key2(x: Second) = x.early()
    }
    fun shift(x: First, b: Int) {
        fun key(x: Second) = x.early() + b shl b
        x.late()
    }
    fun doWhile(x: First) {
        for (x: Second in all)
            do { x.run() } while (x.early() > 1)
        x.late()
    }
    fun doLine(x: First) {
        for (x: Second in all)
            do { x.run() }
            while (x.early() > 1)
        x.late()
    }
    fun doBare(x: First) {
        for (x: Second in all)
            do x.run()
            while (x.early() > 1)
        x.late()
    }
    fun atLast(x: First) {
        for (x: Second in all)
            try { }
            finally
            { x.early() }
        x.late()
    }
    fun raw(x: First) {
        fun text(x: Second) = """
            ${x.run()}
            ${x.early()}
        """
        x.late()
    }
    fun operands(x: First, b: Int) {
        fun literal(x: Second) = x.early() to Second::class to b
        x.late()
    }
    fun casts(x: First, b: Int) {
        fun cast(x: Second) = x.early() as List<Int> to b
        x.late()
    }
    fun nullable(x: First, b: Int) {
        fun cast(x: Second) = x.early() as Int? to b
        x.late()
    }
    fun safe(x: First, b: Any) {
        fun cast(x: Second) = x.early().hashCode() + b as? Int
        x.late()
    }
    fun prefix(x: First) {
        var n = 0
        for (x: Second in all)
            if (x.early() > 1) ++n
        x.late()
    }
    fun template(x: First, b: Int) {
        fun text(x: Second) = """a ${
            b
        } """ + x.early()
        x.late()
    }
    fun counter(x: First, b: Int) {
        var n = 0
        fun count(x: Second) = x.early() + n++ to b
        x.late()
    }
    fun labelled(x: First, b: Int) {
        all.forEach { fun early(x: Second) { x.early() } }
        for (x: Second in all) return@labelled b
        x.late()
    }
    fun afterText(x: First) {
        fun text(x: Second) = """a
            b""" + x.early()
        x.late()
    }
    fun kept(x: First) = listOf(1)
        .map { x.late() }
    fun catch(only: (Int) -> Int, x: First): Int =
        x.run(only)
    fun after() {
        val x = Second()
        if (true) { x.early() }
        x.late()
    }
}'
for f in block lambda loop line next caught local chosen inside operator leading logical elseLine infix looped chain attempt pair shift doWhile doLine doBare atLast raw operands casts nullable safe prefix template counter labelled afterText; do
  sets_facts "main:a.S.$f > main:a.Second.early" "!main:a.S.$f > main:a.First.early" \
    "main:a.S.$f > main:a.First.late" "!main:a.S.$f > main:a.Second.late"
done
sets_facts 'main:a.S.counted > main:a.First.late' '!main:a.S.counted > main:a.Second.late'
sets_facts '!main:a.S.catch > main:a.ScopeKt.First.only' 'main:a.S.kept > main:a.First.late' 'main:a.S.after > main:a.Second.early' 'main:a.S.after > main:a.Second.late'
}

# An alias of an alias stands for the class at the end, also over a cycle of aliases (ISS-051).
kotlin_alias_chain() {
sets_tree alias-chain
sets_src main/kotlin/a/Chain.kt 'package a
import java.io.File
class Foo(val n: Int) { fun own() { } }
typealias One = Foo
typealias Two = One
typealias Three = Two
typealias Doc = File
typealias Page = Doc
typealias Loop = Pool
typealias Pool = Loop
class C {
    fun two(z: Two) { z.own() }
    fun three(z: Three) { z.own() }
    fun made() { Three(1).own() }
    fun library(p: Page) { p.own() }
    fun cycle(l: Loop) { l.own() }
}'
sets_facts 'main:a.C.two > main:a.Foo.own' 'main:a.C.three > main:a.Foo.own' 'main:a.C.made > main:a.Foo.own' \
  'main:a.C.made > main:a.Foo.Foo' '!main:a.C.library > main:a.Foo' '!main:a.C.cycle > main:a.Foo'
}

# An extension imported under another name is found by that name (ISS-053).
kotlin_import_alias() {
sets_tree import-alias
sets_src main/kotlin/a/Foo.kt 'package a
open class Foo { fun taken() { } }
class Other
fun Foo.ext() { }
val Foo.size: Int get() = 1
fun Foo.hidden() { }
fun Other.far() { }
object Exts { fun Foo.inside() { } }'
sets_src main/kotlin/b/O.kt 'package b
import a.Foo
import a.ext as renamed
import a.size as length
import a.hidden as taken
import a.far as distant
import a.Exts.inside as within
class Sub : Foo()
class O {
    fun function(f: Foo) { f.renamed() }
    fun property(f: Foo) = f.length
    fun member(f: Foo) { f.taken() }
    fun sub(s: Sub) { s.renamed() }
    fun other(f: Foo) { f.distant() }
    fun nested(f: Foo) { f.within() }
}'
E=main:a.FooKt.Foo
sets_facts "main:b.O.function > $E.ext" "main:b.O.property > $E.size" 'main:b.O.member > main:a.Foo.taken' \
  "!main:b.O.member > $E.hidden" "main:b.O.sub > $E.ext" '!main:b.O.other > main:a.FooKt.Other.far' \
  'main:b.O.nested > main:a.Exts.Foo.inside'
}

# A nested library class is not its outer class (ISS-054).
kotlin_nested_library() {
sets_tree nested-library
sets_src main/kotlin/a/Ent.kt 'package a
import java.util.AbstractMap.SimpleEntry
typealias Ent = Map.Entry<String, String>
typealias Simple = SimpleEntry<String, String>
fun Ent.isEmpty() = false
fun Simple.clear() { }'
sets_src main/kotlin/b/U.kt 'package b
import a.Ent
import a.isEmpty
import a.clear
import java.util.AbstractMap
import java.util.AbstractMap.SimpleEntry
import kotlin.text.RegexOption
import kotlin.text.RegexOption.MULTILINE
class U {
    fun outer(x: Map<String, String>) { x.isEmpty() }
    fun entry(x: Map.Entry<String, String>) { x.isEmpty() }
    fun alias(x: Ent) { x.isEmpty() }
    fun outerImport(x: AbstractMap<String, String>) { x.clear() }
    fun entryImport(x: SimpleEntry<String, String>) { x.clear() }
    fun constant() = Regex("x", RegexOption.IGNORE_CASE)
    fun constantImport() = Regex("x", MULTILINE)
}'
E=main:a.EntKt
sets_facts "!main:b.U.outer > $E.Ent.isEmpty" "main:b.U.entry > $E.Ent.isEmpty" "main:b.U.alias > $E.Ent.isEmpty" \
  "!main:b.U.outerImport > $E.Simple.clear" "main:b.U.entryImport > $E.Simple.clear" \
  'main:b.U.entry > *:kotlin.collections.Map' 'main:b.U.entry > *:kotlin.collections.Map.Entry' \
  'main:b.U.entryImport > *:java.util.AbstractMap' \
  'main:b.U.constant > *:kotlin.text.RegexOption' '!main:b.U.constant > *:kotlin.text.RegexOption.IGNORE_CASE' \
  '!main:b.U.constantImport > *:kotlin.text.RegexOption.MULTILINE'
# A constructor called through the outer class is a new instance, as with an import.
sets_tree nested-new
sets_src main/kotlin/a/New.kt 'package a
import java.util.AbstractMap
import java.util.AbstractMap.SimpleEntry
class Outer {
    class Inner(val x: Int) { fun run() = 1 }
    object Obj { operator fun invoke(x: Int): Res = Res() }
    class Money private constructor(val x: Int) { companion object { operator fun invoke(x: String): Res = Res() } }
    class Heir private constructor(val x: Int) { companion object : Maker() }
    class Case(val x: Int) { operator fun invoke() = 1; fun go() = 2 }
}
class U {
    fun qualified() = AbstractMap.SimpleEntry(1, 2)
    fun imported() = SimpleEntry(1, 2)
    fun own() = Outer.Inner(1).run()
    fun named() = Outer.Inner::class
    fun next(x: Any, r: Res) { val u = x as Outer.Inner
        (r).only() }
    fun obj(r: Res) = Outer.Obj(1).only()
    fun money(r: Res) = Outer.Money("x").only()
    fun heir(r: Res) = Outer.Heir("x").only()
    fun case() = Outer.Case(1).go()
}
open class Maker { operator fun invoke(x: String): Res = Res() }
class Res { fun only() = 1; fun run() = 2 }'
for f in qualified imported; do
  sets_facts "main:a.U.$f -new-> *:java.util.AbstractMap.SimpleEntry" "main:a.U.$f -new-> *:java.util.AbstractMap"
done
sets_facts 'main:a.U.own -new-> main:a.Outer.Inner.Inner' 'main:a.U.own -call-> main:a.Outer.Inner.run' \
  'main:a.U.named -uses-> main:a.Outer.Inner' '!main:a.U.named -new-> main:a.Outer.Inner' \
  'main:a.U.next -uses-> main:a.Outer.Inner' '!main:a.U.next -new-> main:a.Outer.Inner.Inner' 'main:a.U.next > main:a.Res.only' \
  'main:a.U.obj -uses-> main:a.Outer.Obj' 'main:a.U.obj > main:a.Res.only' \
  'main:a.U.money -uses-> main:a.Outer.Money' 'main:a.U.money > main:a.Res.only' \
  'main:a.U.heir -uses-> main:a.Outer.Heir' 'main:a.U.heir > main:a.Res.only' \
  'main:a.U.case -new-> main:a.Outer.Case.Case' 'main:a.U.case -call-> main:a.Outer.Case.go'
# The same class in an expression, with and without another file that names it (the order of files must not count).
sets_tree nested-expression
sets_src main/kotlin/c/E.kt 'package c
import java.util.AbstractMap
import java.util.concurrent.TimeUnit
class E {
    fun tested(x: Any) = x is Map.Entry<*, *>
    fun cast(x: Any) { (x as Map.Entry<*, *>).key }
    fun safe(x: Any) { x as? Map.Entry<*, *> }
    fun literal() = Map.Entry::class
    fun made() = AbstractMap.SimpleEntry(1, 2)
    fun argument() = listOf<Map.Entry<String, String>>()
    fun second() = mapOf<String, Map.Entry<String, String>>()
    fun local() { val e: Map.Entry<String, String>? = null }
    fun value() = TimeUnit.Seconds
    fun method() = TimeUnit.valueOf("x")
    fun parameter(g: (Map.Entry<String, Int>) -> Int) = 1
    fun later(g: (Int, Map.Entry<String, Int>) -> Int) = 1
    fun result(g: (Int) -> Map.Entry<String, Int>) = 1
    fun optional(g: ((Map.Entry<String, Int>) -> Int)?) = 1
    fun Map.Entry<String, Int>.receiver() = 1
    val Map.Entry<String, Int>.property get() = 1
    val member: (Map.Entry<String, Int>) -> Int = { 1 }
    fun inner() { val p: (Map.Entry<String, Int>) -> Int = { 1 } }
    val Any.small get() = 1
    fun lambda() = AbstractMap.SimpleEntry { 1 }
    fun arrow() { listOf(1).map { x: Int -> TimeUnit.Seconds } }
    fun branch(x: Any) = when (x) { is Int -> TimeUnit.Seconds; else -> 1 }
    fun passed() = object : Wide(TimeUnit.Seconds) { }
    fun cast2(x: Any) = x as Any to TimeUnit.Seconds
    fun test2(x: Any) = (x is Int) or TimeUnit.Seconds
    fun list2(x: Any) = x as List<Int> to TimeUnit.Seconds
    fun loop2() { for (x: Int in TimeUnit.Seconds) { } }
    fun text2(x: Any) = "${x as Int} ${TimeUnit.Seconds}"
    fun object2() = object : Wide2 by TimeUnit.Seconds { }
    fun next2(x: Any) { val u = TimeUnit.Seconds
        (x as Any).hashCode() }
    fun marked2(x: @Level(TimeUnit.Seconds) Int, y: List<@Level(TimeUnit.Seconds) Int>) = 1
    fun marked4(x: @Level(Array<Map.Entry<String, Int>>::class) Int) = 1
    fun labelled(l: List<Any>) = l.map { return@map(it as Map.Entry<String, Int>) }
    val marked3 = fun(@Level(TimeUnit.Seconds) x: Int) = 1
    fun compared2(b: Int) = listOf(b < TimeUnit.Seconds, b > 1)
    fun branch2(x: Any) = when (x) { is (Int) -> TimeUnit.Seconds; else -> 1 }
    val TimeUnit.Seconds: Int get() = 1
    fun lazy2() { val x by AbstractMap.SimpleEntry { 1 } }
    fun listed(g: @[Mark] Map.Entry<String, Int>) = 1
    fun annotated(g: @Mark (Map.Entry<String, Int>) -> Int) = 1
    fun suppressed(g: @Suppress("x") Map.Entry<String, Int>) = 1
    val anonymous = fun Map.Entry<String, Int>.(x: Int): Int = 1
    fun @receiver:Mark Map.Entry<String, Int>.targeted() = 1
    fun generic(g: @Gen<Int> Map.Entry<String, Int>) = 1
    fun boxed() { Box<List<Item>>().open() }
}
class Item
class Box<T> { fun open() { } }
open class Wide(x: Any)
interface Wide2
annotation class Mark
annotation class Gen<T>
annotation class Level(val x: Any)
class Body : Wide2 by TimeUnit.Seconds { }
typealias Fun = (Map.Entry<String, Int>) -> Int
class Header<T : Comparable<List<Item>>>(val a: Item) : Box2<List<Item>>() { fun own() = Item() }
open class Box2<T>
fun <T : Comparable<List<Item>>> bound(x: T) = Item()'
E='*:kotlin.collections.Map.Entry'
for i in 1 2; do
  for f in E.parameter E.later E.result E.optional 'E.Entry<String,Int>.receiver' 'E.Entry<String,Int>.property' E.member E.inner E.annotated E.listed E.suppressed E.anonymous E.generic E.marked4 E.labelled 'E.Entry<String,Int>.targeted' Fun; do sets_facts "main:c.$f > $E"; done
  for f in arrow branch passed cast2 test2 list2 loop2 text2 object2 next2 marked2 marked3 compared2 branch2; do sets_facts "main:c.E.$f > *:java.util.concurrent.TimeUnit" "!main:c.E.$f > *:java.util.concurrent.TimeUnit.Seconds"; done
  [ $i = 2 ] || sets_facts '!*:java.util.concurrent.TimeUnit.Seconds'
  sets_facts 'main:c.E.lazy2 > *:java.util.AbstractMap.SimpleEntry' '!main:c.Body > *:java.util.concurrent.TimeUnit.Seconds' '!main:c.E > *:kotlin.Any.small' 'main:c.E.lambda > *:java.util.AbstractMap.SimpleEntry' main:c.Header.own 'main:c.Header.own > main:c.Item' \
    'main:c.Header > main:c.Box2' 'main:c.EKt.bound > main:c.Item'
  sets_facts '!main:c.E.method > *:java.util.concurrent.TimeUnit.valueOf' 'main:c.E.boxed > main:c.Box.open' "main:c.E.tested > $E" "main:c.E.cast > $E" "main:c.E.safe > $E" "main:c.E.literal > $E" "main:c.E.argument > $E" \
    "main:c.E.second > $E" "main:c.E.local > $E" 'main:c.E.made > *:java.util.AbstractMap.SimpleEntry' \
    'main:c.E.tested > *:kotlin.collections.Map' 'main:c.E.value > *:java.util.concurrent.TimeUnit' '!main:c.E.value > *:java.util.concurrent.TimeUnit.Seconds'
  sets_src main/kotlin/d/Other.kt 'package d
import java.util.concurrent.TimeUnit
class Other(val e: Map.Entry<String, String>, val s: TimeUnit.Seconds)'
done
}

# An extension on a library type of a project type is none on the library class (ISS-055).
kotlin_alias_arguments() {
sets_tree alias-arguments
sets_src main/kotlin/a/Users.kt 'package a
class User
typealias Box<T> = List<T>
typealias Named = List<a.User>
typealias Users = Box<User>
typealias Texts = Box<String>
fun Box<User>.onReceiver() { }
fun Named.withPackage() { }
fun Users.overAlias() { }
fun Texts.plain() { }
class Here {
    fun box(b: Box<String>) { b.overAlias() }
    fun users(u: Users) { u.overAlias() }
    fun named(n: Named) { n.withPackage() }
}'
sets_src main/kotlin/b/Use.kt 'package b
import a.onReceiver
import a.withPackage
import a.overAlias
import a.plain
class B {
    fun receiver(l: List<String>) { l.onReceiver() }
    fun qualified(l: List<String>) { l.withPackage() }
    fun over(l: List<String>) { l.overAlias() }
    fun text(l: List<String>) { l.plain() }
}'
E=main:a.UsersKt
sets_facts "!main:b.B.receiver > $E.Box" "!main:b.B.qualified > $E.Named" "!main:b.B.over > $E.Users" \
  "main:b.B.text > $E.Texts.plain" "!main:a.Here.box > $E.Users" "main:a.Here.users > $E.Users.overAlias" \
  "main:a.Here.named > $E.Named.withPackage"
}

# An annotation inside a type or a value is not the type (ISS-057).
kotlin_inner_annotation() {
sets_tree inner-annotation
sets_src main/kotlin/a/Ann.kt 'package a
@Target(AnnotationTarget.TYPE, AnnotationTarget.EXPRESSION)
annotation class Ann(val v: String = "")
class Dep { val v = 1 }
class U(val d: List<@Ann Dep>, val e: Map<String, @Ann("x") Dep>) {
    val inner = (@Ann Dep())
    fun list() { d.first().v }
    fun map() { e.values.first().v }
    fun value() { inner.v }
}'
for f in list map value; do sets_facts "main:a.U.$f > main:a.Dep.v" "!main:a.U.$f > main:a.Ann.v"; done
sets_facts 'main:a.U.d > main:a.Ann'
}
