package k
class Fld { @JvmField var l: List<Number> = listOf()
    @JvmField val v: List<Number> = listOf()
    lateinit var m: List<Number>
    @JvmField var p: List<List<*>> = listOf()
    @JvmField @JvmSuppressWildcards var w: List<Number> = listOf()
    @JvmField var f: (Number) -> Number = { it }
    companion object { @JvmField var c: Map<String, Number> = mapOf()
        lateinit var d: List<Number> } }
@JvmField var fldTop: List<Number> = listOf()
class Ov @JvmOverloads constructor(a: Int = 1, v: V2 = V2(""), b: String = "") { @JvmOverloads fun a(x: Int = 1, y: V2 = V2("")) = x
    @JvmOverloads fun b(y: V2 = V2(""), x: Int = 1) = x
    @JvmOverloads @JvmName("cc") fun c(x: Int = 1, y: V2 = V2("")) = x
    @JvmOverloads fun d(x: Int = 1): V2 = V2("") }
@JvmOverloads fun ovTop(x: Int = 1, y: V2 = V2("")) = y
@JvmOverloads fun V2.ovExt(x: Int = 1) = x
class Allv(val a: V2 = V2(""), val b: Int = 1)
class HMi : HashMap<Int, Int>() { override fun get(key: Int) = 1
    override fun remove(key: Int) = 1
    override fun containsKey(key: Int) = true }
interface MyM : MutableMap<Int, Int> { override fun get(key: Int): Int
    override fun remove(key: Int): Int }
abstract class MyMI : MyM
abstract class Base1<T> : List<T>
abstract class Der1 : Base1<Int>()
abstract class Der2 : Der1()
abstract class DerS : Base1<String>()
abstract class DerV : Base1<V2>()
abstract class DerG<T : Any> : Base1<T>()
abstract class BaseN<T : Number> : List<T>
abstract class DerN : BaseN<Int>()
abstract class BaseC<T> : MutableCollection<T>
abstract class DerC : BaseC<String>()
abstract class BaseS<T> : Set<T>
abstract class DerSet : BaseS<Long>()
abstract class BaseM<K, V> : MutableMap<K, V>
abstract class DerM : BaseM<Int, String>()
abstract class DerK<V> : BaseM<Int, V>()
abstract class DerKV : DerK<Long>()
abstract class BaseL<T> : MutableList<T>
abstract class DerL : BaseL<Int>()
fun raw1() = j.J.Raw().raw()!!
fun raw2() = j.J.Raw().map()["x"]
fun raw3() = j.J.Raw().map()
fun raw4() = j.J.Raw().wild()
fun raw5(r: j.J.Raw) = r.raw()?.let { it }
val raw6 = listOf(j.J.Raw().raw())
fun raw7() = j.J.Raw().plain()
interface MyL : MutableList<String> { override fun contains(element: String): Boolean
    override fun removeAt(index: Int): String
    override val size: Int }
interface MyS : MutableMap<String, String> { override fun get(key: String): String
    override fun remove(key: String) = "" }
interface MyI : MutableMap<Int, Int> { override fun get(key: Int) = 1
    override fun containsKey(key: Int): Boolean }
class MyIC(m: MyI) : MyI by m
interface MyQ : MutableMap<Int, Int> { override fun get(key: Int): Int? }
fun flex1() = j.J.Raw().deep()
fun flex2() = j.J.Raw().array()
fun flex3() = j.J.Raw().number()
fun flex4(l: java.util.ArrayList<V2>) = l.stream()
fun flex5(l: java.util.ArrayList<V2>) = l.iterator().next()
fun flex6(o: java.util.Optional<V2>) = o.get()
fun <T> flex7(o: java.util.Optional<List<T>>) = o.orElse(null)
