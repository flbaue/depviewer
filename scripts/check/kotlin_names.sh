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
for f in block lambda loop line next caught local chosen; do
  sets_facts "main:a.S.$f > main:a.Second.early" "!main:a.S.$f > main:a.First.early" \
    "main:a.S.$f > main:a.First.late" "!main:a.S.$f > main:a.Second.late"
done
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
