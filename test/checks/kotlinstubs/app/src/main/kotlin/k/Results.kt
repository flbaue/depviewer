package k
interface An { fun a(): Any
    fun n(): Int?
    val v: Any
    var w: Int?
    fun num(): Number
    fun cmp(): Comparable<Int>
    fun i(): Int
    fun u(): Any
    fun <T : Any> g(t: T): T
    fun b(): Boolean?
    suspend fun s(): Any
    suspend fun t(): Any?
    suspend fun <T> z(): T }
open class AnI : An { override fun a() = 1
    override fun n() = 1
    override val v = 1
    override var w: Int? = 1
    override fun num() = 1
    override fun cmp() = 1
    override fun i() = 1
    override fun u() = 1u
    override fun <T : Any> g(t: T) = t
    override fun b() = true
    override suspend fun s() = 1
    override suspend fun t() = 1
    override suspend fun <T> z(): T = TODO() }
class AnS : AnI() { override fun a() = 2 }
class AnD(a: An) : An by a
class AnE(a: AnI) : An by a
class SvI : j.Sv { override fun c() = 1
    override fun d() = 1
    override fun e() = 1
    override fun f() = 1
    override fun g() = 1L
    override fun isH() = true }
interface Two1 { fun x(): Any }
interface Two2 { fun x(): Int }
class TwoI : Two1, Two2 { override fun x() = 1 }
abstract class Ga : j.Sv.Coll<Int>()
abstract class Ga1 : j.Sv.Coll1<Int>()
abstract class Ga2 : j.Sv.Coll2<Int>()
abstract class Ga3 : j.Sv.Coll3<Int>()
abstract class Gb : Ga()
