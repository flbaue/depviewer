# Part of scripts/check.sh, which sources it with the clone as working folder: source forms the Kotlin
# parser must read alike. The helpers sets_* are in sets.sh.

step_kotlin() {
step "Kotlin declarations and type aliases (spec/wiki/functional-requirements/FR-060-map-kotlin-declarations-to-model-elements.md, FR-061)"
kotlin_property_ends
kotlin_next_line
kotlin_ambiguous
kotlin_class_alias
kotlin_library_alias
kotlin_scopes
kotlin_alias_chain
kotlin_import_alias
kotlin_nested_library
kotlin_alias_arguments
kotlin_inner_annotation
kotlin_bad_file
}

# A property with a type and nothing after it ends there: the next declaration has its own node (ISS-047).
kotlin_property_ends() {
sets_tree property-ends
sets_src main/kotlin/a/Ends.kt 'package a
class Dep
abstract class Late {
    lateinit var z: String
    private fun lost() = Dep()
    abstract val p: Map<String,
        List<Int>>
    val q = Dep()
    abstract val f: (Int) -> Unit

    @Deprecated("") internal val r: Dep
    init { r = Dep() }
    protected abstract val g: Int?
    class Inner(val d: Dep)
    abstract val h: Int
    constructor(d: Dep)
    abstract val i: Int // the last one
}
interface Face {
    val a: String
    fun lost() = Dep()
    val b: String

    val c: Dep
    val d: String
    companion object { val e = Dep() }
}'
sets_src main/kotlin/a/Kept.kt 'package a
class Kept {
    val a: Dep
        = Dep()
    val b: Dep
        get() = Dep()
    var c: Int
        private set
    var d: Int
        @Deprecated("") internal set(v) { Dep() }
    val e: Dep
        by lazy { Dep() }
    val f: String; val g = Dep()
    val i: Int = 1
    fun j() = Dep()
}'
sets_src commonMain/kotlin/a/Top.kt 'package a
expect val os: String
expect fun after(d: Dep): Int
expect val name: String

expect val dep: Dep'
sets_facts main:a.Late.z main:a.Late.lost 'main:a.Late.lost > main:a.Dep' '!main:a.Late.z > main:a.Dep' \
  main:a.Late.p main:a.Late.q 'main:a.Late.q > main:a.Dep' '!main:a.Late.p > main:a.Dep' \
  main:a.Late.f main:a.Late.r 'main:a.Late.r > main:a.Dep' '!main:a.Late.f > main:a.Dep' \
  main:a.Late.g main:a.Late.Inner 'main:a.Late.Inner.d > main:a.Dep' '!main:a.Late.g > main:a.Dep' \
  main:a.Late.h 'main:a.Late.Late > main:a.Dep' '!main:a.Late.h > main:a.Dep' main:a.Late.i \
  main:a.Face.a main:a.Face.lost 'main:a.Face.lost > main:a.Dep' '!main:a.Face.a > main:a.Dep' \
  main:a.Face.b main:a.Face.c 'main:a.Face.c > main:a.Dep' '!main:a.Face.b > main:a.Dep' \
  main:a.Face.d main:a.Face.Companion 'main:a.Face.Companion.e > main:a.Dep' '!main:a.Face.d > main:a.Dep' \
  commonMain:a.TopKt.os commonMain:a.TopKt.after 'commonMain:a.TopKt.after > main:a.Dep' '!commonMain:a.TopKt.os > main:a.Dep' \
  commonMain:a.TopKt.name commonMain:a.TopKt.dep 'commonMain:a.TopKt.dep > main:a.Dep' '!commonMain:a.TopKt.name > main:a.Dep' \
  'main:a.Kept.a > main:a.Dep' 'main:a.Kept.b > main:a.Dep' 'main:a.Kept.d > main:a.Dep' 'main:a.Kept.e > main:a.Dep' \
  main:a.Kept.f 'main:a.Kept.g > main:a.Dep' '!main:a.Kept.f > main:a.Dep' \
  main:a.Kept.i 'main:a.Kept.j > main:a.Dep' '!main:a.Kept.i > main:a.Dep'
}

# An object or a function on the line after `=` or `by` is the value and no declaration (ISS-050).
kotlin_next_line() {
sets_tree next-line
sets_src main/kotlin/a/Next.kt 'package a
class Dep
interface Face { fun x(): Dep }
class Next {
    val typed: Any =
        object : Face { override fun x() = Dep() }
    val plain =
        object : Face { override fun x() = Dep() }
    val function =
        fun(): Dep { return Dep() }
    val delegate: Face by
        object : Face { override fun x() = Dep() }
    val getter: Any
        get() =
            object : Face { override fun x() = Dep() }
    var setter: Any = 1
        set(v) =
            object : Face { override fun x() = Dep() }.run { }
    val commented: Any = // why
        object : Face { override fun x() = Dep() }
    val annotated: Any =
        @Suppress("X")
        @Deprecated("") object : Face { override fun x() = Dep() }
    val annotatedBy: Face by
        @Suppress("X")
        object : Face { override fun x() = Dep() }
    val annotatedGetter: Any
        get() =
            @Suppress("X")
            object : Face { override fun x() = Dep() }
    val last = 1
    @Deprecated("")
    object Named { val d = Dep() }
    fun after() =
        object : Face { override fun x() = Dep() }
    fun annotatedFun() =
        @Suppress("X")
        object : Face { override fun x() = Dep() }
}
val top: Any =
    object : Face { override fun x() = Dep() }
object Other'
N=main:a.Next
sets_facts "$N.typed > main:a.Face" "$N.typed > main:a.Dep" "$N.plain > main:a.Face" "$N.plain > main:a.Dep" \
  "$N.function > main:a.Dep" "$N.delegate > main:a.Face" "$N.delegate > main:a.Dep" "$N.getter > main:a.Face" "$N.getter > main:a.Dep" \
  "$N.setter > main:a.Face" "$N.setter > main:a.Dep" "$N.commented > main:a.Face" "$N.commented > main:a.Dep" \
  "$N.annotated > main:a.Face" "$N.annotated > main:a.Dep" "$N.annotatedBy > main:a.Dep" "$N.annotatedGetter > main:a.Dep" "$N.annotatedFun > main:a.Dep" \
  "!$N.fun" "$N.last" "!$N.last > main:a.Dep" "$N.Named.d > main:a.Dep" "$N.after > main:a.Face" \
  'main:a.NextKt.top > main:a.Face' 'main:a.NextKt.top > main:a.Dep' main:a.Other
# An annotation of the project is not the type of the value.
sets_tree annotated-value
sets_src main/kotlin/a/Value.kt 'package a
annotation class Ann(val v: String = "")
class Dep
interface Face { fun x(): Dep
    val v: Int }
class C {
    val a =
        @Ann
        object : Face { override fun x() = Dep()
            override val v = 1 }
    val b = @Ann("x") @Ann object : Face { override fun x() = Dep()
        override val v = 1 }
    fun member() { a.v }
    fun call() { a.x() }
    fun sameLine() { b.v }
}'
sets_facts 'main:a.C.a > main:a.Ann' 'main:a.C.member > main:a.Face.v' '!main:a.C.member > main:a.Ann.v' 'main:a.C.call > main:a.Face.x' \
  'main:a.C.sameLine > main:a.Face.v' '!main:a.C.sameLine > main:a.Ann.v'
}

# A member that matches several types a declaration uses gives no edge, also not to the type of a
# property of the class (ISS-052). Without a match there, the property types still count.
kotlin_ambiguous() {
sets_tree ambiguous
sets_src main/kotlin/a/Amb.kt 'package a
class P { val size = 1
    fun go() { } }
class Q { val size = 1
    fun go() { } }
class R { val size = 1
    fun go() { }
    val only = 1 }
class Amb(val r: R) {
    fun property(p: List<P>, q: List<Q>) { p.map { it.size }; q.first() }
    fun call(p: List<P>, q: List<Q>) { p.map { it.go() }; q.first() }
    fun one(p: List<P>) { p.map { it.size } }
    fun none(p: List<P>, q: List<Q>) { p.map { it.only }; q.first() }
}'
A=main:a.Amb
sets_facts "!$A.property > main:a.R.size" "!$A.property > main:a.P.size" "!$A.property > main:a.Q.size" \
  "!$A.call > main:a.R.go" "!$A.call > main:a.P.go" "!$A.call > main:a.Q.go" \
  "$A.one > main:a.P.size" "$A.none > main:a.R.only"
}

# An extension on an alias of a project class is one on the class (ISS-048).
kotlin_class_alias() {
sets_tree class-alias
sets_src main/kotlin/a/Foo.kt 'package a
class Foo { fun own() { } }
class Box<T>
typealias Bar = Foo
typealias Baz = Bar
typealias FooBox = Box<(Foo) -> Unit>
fun Bar.ext() { }
fun Bar.own() { }
val Bar.size: Int get() = 1
fun Baz.far() { }
fun FooBox.open() { }
class U {
    fun alias(b: Bar) { b.ext() }
    fun target(f: Foo) { f.ext() }
    fun made() { Bar().ext() }
    fun prop(f: Foo) = f.size
    fun member(b: Bar) { b.own() }
    fun chain(z: Baz) { z.far() }
    fun middle(b: Bar) { b.far() }
    fun end(f: Foo) { f.far() }
    fun near(z: Baz) { z.ext() }
    fun box(b: Box<(Foo) -> Unit>) { b.open() }
    fun inBox(f: Foo) { f.open() }
}'
E=main:a.FooKt.Bar
sets_facts "main:a.U.alias > $E.ext" "main:a.U.target > $E.ext" "main:a.U.made > $E.ext" "main:a.U.prop > $E.size" \
  'main:a.U.member > main:a.Foo.own' "!main:a.U.member > $E.own" 'main:a.U.chain > main:a.FooKt.Baz.far' \
  'main:a.U.middle > main:a.FooKt.Baz.far' 'main:a.U.end > main:a.FooKt.Baz.far' "main:a.U.near > $E.ext" \
  'main:a.U.box > main:a.FooKt.FooBox.open' '!main:a.U.inBox > main:a.FooKt.FooBox.open'
# The class has copies: a use in each set finds the extension.
sets_tree copied-target
sets_src commonMain/kotlin/a/P.kt 'package a
expect class Platform
typealias P = Platform
fun P.ext() { }'
sets_src jvmMain/kotlin/a/P.kt 'package a
actual class Platform
class U { fun u(p: Platform) { p.ext() }
  fun v(p: P) { p.ext() } }'
sets_facts 'jvmMain:a.U.u > commonMain:a.PKt.P.ext' 'jvmMain:a.U.v > commonMain:a.PKt.P.ext'
}

# An extension on an alias of a library class: only a use through the alias or an import of the
# extension links to it, not every call of that name on the class (ISS-048).
kotlin_library_alias() {
sets_tree library-alias
sets_src main/kotlin/a/Lib.kt 'package a
import java.io.File
class Item { fun save() { } }
typealias Doc = File
typealias Page = Doc
typealias Items = List<Item>
typealias Hook = (Item) -> Unit
typealias Block = Item.(Map<String, (Item) -> Unit>) -> Unit
fun Doc.ext() { }
fun Doc.path() { }
val Doc.size: Int get() = 1
fun Page.turn() { }
fun Items.all() { }
fun Hook.fire() { }
fun Block.run() { }
fun make(): Doc = Doc("")
fun made() = Doc("")
class U {
    val field = Doc("")
    fun alias(d: Doc) { d.ext() }
    fun ctor() { Doc("").ext() }
    fun local() { val d = Doc("")
        d.ext() }
    fun result() { make().ext() }
    fun inferred() { made().ext() }
    fun own() { field.ext() }
    fun prop(d: Doc) = d.size
    fun element(ds: List<Doc>) { ds.first().ext() }
    fun chain(p: Page) { p.turn() }
    fun middle(d: Doc) { d.turn() }
    fun library(f: File) { f.ext() }
    fun text(s: String, d: Doc) { s.ext() }
    fun unknown(d: Doc) { d.let { it.ext() } }
    fun items(i: Items) { i.all() }
    fun saved(i: Items) { i.first().save() }
    fun item(i: Item) { i.all() }
    fun hook(h: Hook) { h.fire() }
    fun noHook(i: Item) { i.fire() }
    fun block(b: Block) { b.run() }
    fun noBlock(i: Item) { i.run() }
}'
sets_src main/kotlin/b/Use.kt 'package b
import a.ext
import a.path as where
import a.size
import java.io.File
class I {
    fun imported(f: File) { f.ext() }
    fun renamed(f: File) { f.where() }
    fun prop(f: File) = f.size
    fun other(l: List<String>) { l.ext() }
    fun path(f: File) { f.path() }
}'
E=main:a.LibKt.Doc
sets_facts "main:a.U.alias > $E.ext" "main:a.U.ctor > $E.ext" "main:a.U.local > $E.ext" "main:a.U.result > $E.ext" \
  "main:a.U.inferred > $E.ext" "main:a.U.own > $E.ext" "main:a.U.prop > $E.size" "main:a.U.element > $E.ext" \
  'main:a.U.chain > main:a.LibKt.Page.turn' 'main:a.U.middle > main:a.LibKt.Page.turn' "!main:a.U.library > $E.ext" "!main:a.U.text > $E.ext" "main:a.U.unknown > $E.ext" \
  'main:a.U.items > main:a.LibKt.Items.all' 'main:a.U.saved > main:a.Item.save' '!main:a.U.item > main:a.LibKt.Items.all' \
  'main:a.U.hook > main:a.LibKt.Hook.fire' '!main:a.U.noHook > main:a.LibKt.Hook.fire' 'main:a.U.block > main:a.LibKt.Block.run' '!main:a.U.noBlock > main:a.LibKt.Block.run' \
  "main:b.I.imported > $E.ext" "main:b.I.renamed > $E.path" "main:b.I.prop > $E.size" \
  "!main:b.I.other > $E.ext" "!main:b.I.path > $E.path"
# The alias names the class with its package, and an import counts for a subclass and from an object too.
sets_tree library-import
sets_src main/kotlin/a/Lib.kt 'package a
import java.io.File
typealias Doc = java.io.File
typealias Short = File
typealias Again = java.io.File
typealias Items = List<Item>
typealias Hook = Item.() -> Unit
typealias Names = List<String>
typealias Page = Doc
typealias Docs = List<Doc>
typealias Box<T> = List<T>
typealias Boxed = Box<Item>
typealias OnDoc = (Doc) -> Unit
typealias InDoc = Doc.() -> Unit
open class Item : File("")
fun Doc.ext() { }
fun Short.near() { }
fun Items.delete() { }
fun Hook.run() { }
fun Names.sorted() { }
fun Page.turn() { }
fun Docs.list() { }
fun Boxed.first() { }
fun OnDoc.exists() { }
fun InDoc.length() { }
object Exts { fun Doc.inside() { } }'
sets_src main/kotlin/b/Use.kt 'package b
import a.Again
import a.Exts.inside
import a.Item
import a.delete
import a.exists
import a.ext
import a.first
import a.length
import a.list
import a.near
import a.run
import a.sorted
import a.turn
import java.io.File
import java.io.Reader
class Sub : File("")
class ViaAlias : Again("")
class SubItem : Item()
class I {
    fun full(f: File) { f.ext() }
    fun sub(s: Sub) { s.near() }
    fun subFull(s: Sub) { s.ext() }
    fun member(f: File) { f.inside() }
    fun again(g: Again) { g.ext() }
    fun viaAlias(v: ViaAlias) { v.near() }
    fun names(l: List<String>) { l.sorted()
        l.first() }
    fun other(r: Reader) { r.ext() }
    fun element(i: Item, s: SubItem) { i.delete()
        i.run()
        s.run() }
    fun page(f: File, s: Sub) { f.turn() }
    fun wrapped(f: File, s: Sub, d: a.Doc) { f.list()
        f.exists()
        f.length()
        s.list()
        d.list() }
}'
E=main:a.LibKt
sets_facts "main:b.I.full > $E.Doc.ext" "main:b.I.sub > $E.Short.near" "main:b.I.subFull > $E.Doc.ext" \
  'main:b.I.member > main:a.Exts.Doc.inside' "main:b.I.again > $E.Doc.ext" "main:b.I.viaAlias > $E.Short.near" "main:b.I.names > $E.Names.sorted" \
  "!main:b.I.other > $E.Doc.ext" "!main:b.I.element > $E.Items.delete" "!main:b.I.element > $E.Hook.run" "main:b.I.page > $E.Page.turn" \
  "!main:b.I.names > $E.Boxed" "!main:b.I.wrapped > $E.Docs" "!main:b.I.wrapped > $E.OnDoc" "!main:b.I.wrapped > $E.InDoc"
# An extension on such an alias changes no guess on another value.
sets_tree library-guess
sets_src main/kotlin/a/Guess.kt 'package a
import java.io.File
class Item { fun save() { }
    val size = 1 }
class Q { fun save() { } }
class R { val size = 1 }
typealias Items = List<Item>
typealias Doc = File
fun Items.all() { }
fun Doc.ext() { }
val Doc.size: Int get() = 1
class U(val i: Item) { fun both(x: Items, q: List<Q>) { q.forEach { it.save() } } }
class V(val r: R) { fun text(d: Doc, i: Item, l: List<String>) { l.size } }'
sets_facts '!main:a.U.both > main:a.Item.save' '!main:a.V.text > main:a.R.size' '!main:a.V.text > main:a.GuessKt.Doc.size'
}

# One file that cannot be read or parsed stops no scan (ISS-077): the others stay in the model, and its error counts for Kotlin.
kotlin_bad_file() {
bad_tree() {
  sets_tree "bad-$1"
  sets_src main/kotlin/a/Good.kt 'package a
class Good { fun g(b: Other) { b.o() } }
class Other { fun o() { } }'
  sets_src main/java/a/J.java 'package a; class J { K k; } class K { }'
  D="$P/src/main/kotlin/a"
}
# bad_facts <errors> <text of the log, "" for none> <fact...>: also with --classes, which reads the files' dates.
bad_facts() {
  n=$1 text=$2; shift 2
  for opt in "" --classes; do
    sets_facts $opt "errors=$n" 'main:a.Good.g > main:a.Other.o' 'main:a.J.k > main:a.K' "$@"
    [ -z "$text" ] || grep -qF "$text" "$L.log" || { cat "$L.log"; fail "the scan does not name the bad file: $text"; }
    ! grep -q 'Exception in thread' "$L.log" || { cat "$L.log"; fail "a bad Kotlin file ends the extractor"; }
    python3 -I -c '
import json, sys
found = {a["language"]: a.get("errors", 0) for a in json.load(open(sys.argv[1]))["analysis"]}
sys.exit(found != {"java": 0, "kotlin": int(sys.argv[2])} and str(found))' "$L.json" "$n" || fail "the errors of $P do not count for Kotlin"
  done
}
bad_tree latin1; printf 'package a\n// caf\351\nclass Bad { fun b(o: Other) { o.o() } }\n' > "$D/Bad.kt"
bad_facts 1 'java:   src/main/kotlin/a/Bad.kt: not valid UTF-8' main:a.Bad 'main:a.Bad.b > main:a.Other.o'
if ln -s nobody@host.1 "$P/link" 2>/dev/null && [ -L "$P/link" ]; then
  rm "$P/link"; bad_tree symlink; ln -s nobody@host.1 "$D/.#Bad.kt"
  bad_facts 1 'java:   src/main/kotlin/a/.#Bad.kt: cannot be read'
fi
# Code that is not finished, and names without a letter, are no errors: the parser takes what it knows.
bad_tree constructor; printf 'package a\nclass Bad { fun b(o: Other) { o.o() }\n  constructor() :' > "$D/Bad.kt"
bad_facts 0 "" main:a.Bad 'main:a.Bad.b > main:a.Other.o'
bad_tree backtick; printf 'package a\nclass Bad { fun b(o: Other) { ``; ``.x(); o.o() } }\n' > "$D/Bad.kt"
bad_facts 0 "" main:a.Bad 'main:a.Bad.b > main:a.Other.o'
bad_tree name; printf 'package a\nclass Bad\nfun top() { }\n' > "$D/.kt"
bad_facts 0 "" main:a.Bad
bad_tree property; printf 'package a\nclass Bad { fun b(o: Other) { o.o() } }\nval' > "$D/Bad.kt"
bad_facts 0 "" main:a.Bad 'main:a.Bad.b > main:a.Other.o'
# An import with a dot too many, used by a type and by an extension on an alias of it.
bad_tree import; printf 'package a\nimport java.util. .UUID\ntypealias L = UUID\nfun L.ext() = 1\nclass Bad { fun b(o: Other) { o.o() } }\n' > "$D/Bad.kt"
bad_facts 0 "" main:a.Bad 'main:a.Bad.b > main:a.Other.o'
# What no case above foresees: a file the parser gives up on, while it reads the text and while it reads the declarations.
bad_tree lexer; python3 -I -c 'print("package a\nval s = " + "\"${" * 20000 + "1" + "}\"" * 20000)' > "$D/Bad.kt"
bad_facts 1 'java:   src/main/kotlin/a/Bad.kt: not read in full'
# One that it gives up on while it resolves names, for Kotlin and for Java code that uses it.
bad_tree chain; python3 -I -c '
print("package a\nclass Bad { fun b(o: Other) { o.o() } }\nobject Deep : C0()")
for i in range(20000): print(f"open class C{i} : C{i + 1}()")' > "$D/Bad.kt"
sets_src main/java/a/U.java 'package a; class U { void u() { Deep.INSTANCE.x(); } }'
for opt in "" --classes; do
  sets_facts $opt main:a.Bad 'main:a.Good.g > main:a.Other.o' 'main:a.J.k > main:a.K' main:a.U.u
  grep -qF 'java:   src/main/kotlin/a/Bad.kt: not read in full' "$L.log" || { cat "$L.log"; fail "the scan does not name the file with the chain"; }
done
# What the parser read before it gave up stays, with the lines the contract asks for.
bad_tree partial; python3 -I -c 'print("package a\nclass Bad { fun b(o: Other) { o.o() } }\n" + "class A { " * 20000 + "}" * 20000)' > "$D/Bad.kt"
bad_facts 1 'java:   src/main/kotlin/a/Bad.kt: not read in full' main:a.Bad 'main:a.Bad.b > main:a.Other.o'
python3 -I -c '
import json, sys
sys.exit(any(n["k"] not in ("module", "package", "file") and not n["k"].startswith("ext") and not n.get("l") for n in json.load(open(sys.argv[1]))["nodes"]))' "$L.json" \
  || fail "a declaration of a file that was not read in full has no line"
[ "$(grep -o '"n":"A"' "$L.json" | wc -l)" -eq 200 ] || fail "a file with deeply nested classes does not give 200 of them"
# Each module with a bad file gets its cause, and Java's errors in one of them keep their own (FR-148).
sets_tree bad-modules
for m in app lib good; do
  P="$OUT/sets/bad-modules/$m"; sets_src main/kotlin/$m/Good.kt "package $m
class Good"; [ $m = good ] || printf 'package %s\n// caf\351\n' $m > "$P/src/main/kotlin/$m/Bad.kt"
done
P="$OUT/sets/bad-modules/lib"; sets_src main/java/lib/J.java 'package lib; class J { Lost l; }'
sets_facts errors=3
python3 -I -c '
import json, sys
found = sorted((a["language"], c["code"], c["module"]) for a in json.load(open(sys.argv[1]))["analysis"] for c in a.get("causes", []))
sys.exit(found != [("java", "other-errors", "lib"), ("kotlin", "other-errors", "app"), ("kotlin", "other-errors", "lib")] and str(found))' "$L.json" \
  || fail "bad Kotlin files do not give a cause per module"
}
