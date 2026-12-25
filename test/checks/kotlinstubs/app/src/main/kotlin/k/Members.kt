@file:OptIn(ExperimentalUnsignedTypes::class)
package k
import java.io.IOException
class P private constructor(val a: Int) { protected constructor(s: String) : this(1)
    internal constructor(l: Long) : this(1)
    companion object Named { const val K = 1
        val v = 1
        var w = 2
        lateinit var lt: String
        @JvmStatic var st = 1
        @JvmStatic @JvmOverloads fun js(a: Int = 1, b: Int = 2) = a
        @JvmStatic internal fun ji() = 1
        @JvmStatic protected fun jp() = 1
        fun f() {} } }
object O { const val K = "s"
    @JvmField val f = 1
    @JvmStatic fun s() = 1
    @JvmStatic val ps = 1
    fun n() {}
    lateinit var l: String
    var isOn = true
    @get:JvmName("other") @set:JvmName("otherSet") var q = 1 }
interface I { val a: Int
    var b: String
    fun d() = 1
    private fun e() = 1
    fun f(x: Int = 1)
    companion object { const val KI = 1
        @JvmStatic fun js() = 1
        val plain = 1 } }
interface If { companion object { @JvmField val jf = "a" } }
open class Op : I { override val a = 1
    override var b = ""
    override fun f(x: Int) {}
    final override fun toString() = ""
    protected open fun po() = 1
    protected val pv = 1
    internal open fun io() = 1
    internal var iv = 1
    internal val `is`: Boolean = true
    var isX = 1
    val isY get() = true
    var isz = false
    @Transient @Volatile var tv = 1
    @JvmField protected var jf = 1
    @JvmField internal val jfi = 1
    var ps = 1
        protected set
    var pr = 1
        private set
    private var pp = 1
    val aURL = ""
    val URLa = ""
    val ünic = 1
    var x2: Int by Delegates()
    inner class Inn(val z: Int) { inner class Deep }
    class Nes
    protected class Pro
    private class Pri
    internal class Int1
    protected interface PI;
    @Throws(IOException::class, IllegalStateException::class) constructor() {}
    constructor(vararg s: String)
    @JvmOverloads constructor(a: Int, b: Int = 1) }
class Delegates { operator fun getValue(a: Any?, p: kotlin.reflect.KProperty<*>) = 1
    operator fun setValue(a: Any?, p: kotlin.reflect.KProperty<*>, v: Int) {} }
class AllDef(val a: Int = 1, val b: String = "")
class AllDefP private constructor(val a: Int = 1)
abstract class Ab<T> { abstract val t: T
    abstract fun f(t: T): T
    abstract val i: Int
    protected abstract fun g(): Int }
class AbI : Ab<Int>() { override val t = 1
    override fun f(t: Int) = t
    override val i = 1
    override fun g() = 1 }
open class AbU : Ab<UInt>() { override val t = 1u
    override fun f(t: UInt) = t
    override val i = 1
    override fun g() = 1 }
enum class En(val c: Int) : Runnable { A(1) { override fun x() = 1 }, B(2) { override fun x() = 2 };
    abstract fun x(): Int
    override fun run() {}
    companion object { fun of() = A } }
enum class Em
enum class Eo { A { override fun y() = 2 }; open fun y() = 1 }
data class Da<T>(val a: T, var b: Int = 1, internal val c: UInt, private val d: V2) { val e = 1 }
data class Dp internal constructor(val a: Int)
class Sub : Op(), Comparable<Sub> { override fun compareTo(other: Sub) = 1
    override fun po() = 2 }
fun interface Fi<T> { fun go(t: T): Int }
class FiI : Fi<Int> { override fun go(t: Int) = t }
class Fn : Function1<Int, String> { override fun invoke(p1: Int) = "" }
class Fn2 : (Int) -> String { override fun invoke(p1: Int) = "" }
class Sf : suspend (Int) -> String { override suspend fun invoke(p1: Int) = "" }
class Prov : java.util.concurrent.Callable<Int>, Comparator<String> { override fun call() = 1
    override fun compare(a: String, b: String) = 1 }
@JvmInline value class V2(val s: String) : Comparable<V2> { constructor(i: Int) : this("")
    val len get() = 1
    fun m(i: Int) = i
    override fun compareTo(other: V2) = 1 }
@JvmInline value class V3<T>(private val l: List<T>)
class Us { val u = 1u
    var v: V2 = V2("")
    fun a(u: UInt) = u
    fun b(u: UInt?): V2? = null
    fun c(l: List<V2>, m: V3<Int>) = l
    fun d(a: UIntArray) = a
    @JvmName("ee") fun e(v: V2) = v
    val f: V2? = null
    fun g(): V2 = v
    suspend fun h(): V2 = v
    @JvmField val i = 1 }
fun topV(v: V2) = v
fun topR(): V2 = V2("")
fun String.x(v: V2?) = v
