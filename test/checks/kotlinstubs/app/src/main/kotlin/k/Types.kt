@file:JvmName("Tops")
package k
import kotlin.reflect.*
sealed class Shape { object None : Shape()
    data object Dot : Shape()
    class Sq(val a: Double) : Shape()
    sealed interface In { class X : In } }
open class V<out T>(val t: T)
class C<in T, out R : Number, X>(val f: (T) -> R, protected2: X) where X : Comparable<X>, X : java.io.Serializable { fun <Q : X> q(a: Q, b: List<Q>): Map<in Q, *>? = null }
class W { fun a(l: List<V<String>>, m: Map<String, List<Number>>, s: Set<out Any>, n: MutableList<in Int>) {}
    fun b(): List<V<Number>> = listOf()
    fun c(f: (V<Int>) -> List<Any>, g: suspend (Int) -> Unit, h: Int.(String) -> Unit) {}
    fun d(a: Array<out V<Int>>, b: Array<Int>, c: IntArray, d: Array<IntArray>, e: Array<List<String>>) {}
    fun e(vararg s: String, t: Int = 1) {}
    fun f(vararg i: Int) {}
    fun <T> g(t: T & Any, k: List<T & Any>, c: Class<*>) {}
    fun <T : Any> g2(k: KClass<out T>) where T : Comparable<T> {}
    fun h(n: Nothing?): Nothing = TODO()
    fun i(u: Unit): Unit? = u
    fun j(a: Any?, b: Number?, c: Int?, d: Annotation, e: Enum<*>, f: Throwable) {}
    fun k(l: List<String>): List<@JvmWildcard Any> = listOf()
    fun l(p: KProperty1<W, Int>, q: KFunction<Int>, r: Function2<Int, Int, Int>) {}
    fun <T : List<V<T>>, U : Comparable<in U>> m(t: T, u: U) {}
    fun n(c: Comparable<*>, i: Iterable<Shape>, p: Pair<Int, V<Any>>): Result<Int>? = null
    fun o(f: (Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int, Int) -> Int) {}
    suspend fun p(a: Int): List<Any> = listOf()
    suspend fun q() {}
    fun Int.r(b: Int): Int = b
    val String.s: Int get() = 1
    var <T> List<T>.t: T get() = this[0]
        set(v) {}
    infix fun u(l: Lazy<List<V<Int>>>) = l
    operator fun plus(o: W) = o
    fun cont(c: j.J<String>, r: j.J.Raw, b: j.J.Cb<in Int>) = r.raw() }
class Ob { private val x = object { val z = 1 }
    val anon = object : Runnable { override fun run() {} }
    private val an2 = object : Runnable, java.io.Closeable by TODO() { override fun run() {} } }
inline fun <reified T> re(t: T) = t
inline fun inl(crossinline f: () -> Unit) = f()
fun top(a: Int = 1, b: String = "") {}
@JvmOverloads fun over(a: Int = 1, b: String = "", vararg c: Int, d: Long = 1L) {}
var topVar = 1
    private set
const val CON = 5
const val CHR = 'x'
const val STR = "a" + "b"
const val LNG = 1L shl 3
const val UIN = 4u
const val ULG = 5uL
const val UBY: UByte = 200u
const val USH: UShort = 60000u
const val DBL = 1.5
const val BOO = true
val lazyV by lazy { 1 }
lateinit var late: String
@JvmField val fld = 1
private fun priv() {}
internal fun inte() {}
@JvmSynthetic fun syn() {}
@Deprecated("x", level = DeprecationLevel.HIDDEN) fun hid() {}
@Deprecated("x", level = DeprecationLevel.ERROR) fun err() {}
@SinceKotlin("99.0") fun since() {}
typealias Al = Map<String, V<Int>>
fun al(a: Al): Al = a
context(w: W) fun ctx(i: Int) = i
context(w: W) val ctp: Int get() = 1
tailrec fun tr(i: Int): Int = if (i > 0) tr(i - 1) else 1
@get:JvmSynthetic val gs = 1
@set:JvmSynthetic var ss = 1
@Deprecated("x", level = DeprecationLevel.HIDDEN) var hp = 1
@JvmSynthetic @JvmField val sf = 1
inline val <reified T> T.rp: Int get() = 1
fun rr(m: Map<String, List<Int>>) = j.J.Raw().raw()
external fun ext(): Int
@Synchronized @Strictfp fun sy() {}
fun dyn(vararg l: List<String>) {}
