package k
abstract class MI : MutableList<Int>
abstract class RI : List<Int>
abstract class MS<E> : MutableSet<E>
abstract class SI : Set<Int>
abstract class MM : MutableMap<String, Int>
abstract class RM : Map<Int, Long>
abstract class ME : MutableMap.MutableEntry<String, Int>
abstract class RE : Map.Entry<String, Int>
abstract class LU : List<UInt>
abstract class LV : List<V2>
abstract class MU : MutableList<UInt>
abstract class MMU : MutableMap<UInt, V2>
abstract class RMU : Map<UInt, V2>
abstract class SV : MutableSet<V2>
abstract class LL : List<List<Shape>>
abstract class LC : List<Comparable<Shape>>
abstract class LN : List<Int?>
abstract class LT<T : Any> : List<T>
abstract class LIs : List<V<Number>>
open class LB(l: List<Int>) : List<Int> by l
class LB2 : LB(listOf())
class LIt(l: ListIterator<Int>) : ListIterator<Int> by l
abstract class IL : ListIterator<Int>
abstract class ML : MutableListIterator<Int>
abstract class IT : Iterable<Int>
abstract class MIT : MutableIterable<Int>
abstract class MC : MutableCollection<Char>
abstract class AM : AbstractMutableMap<String, Int>()
abstract class AS : AbstractMutableSet<Long>()
abstract class AI : AbstractMutableList<Int>()
abstract class JA : java.util.AbstractList<Int>()
open class AR : ArrayList<Int>() { override fun add(element: Int) = true }
class DM(m: MutableMap<String, Int>) : MutableMap<String, Int> by m
class DS<E>(s: Set<E>) : Set<E> by s
class DE(e: Map.Entry<Int, Int>) : Map.Entry<Int, Int> by e
interface IfL : List<Int>
interface IfM<K, V> : MutableMap<K, V> { fun more(k: K): V? }
class CS : CharSequence by "a"
abstract class Cmp : Comparable<Cmp>, Comparator<Int>
class It : IntIterator() { override fun nextInt() = 1
    override fun hasNext() = false }
class Full : MutableCollection<Int> { override val size = 0
    override fun add(element: Int) = true
    override fun addAll(elements: Collection<Int>) = true
    override fun clear() {}
    override fun contains(element: Int) = true
    override fun containsAll(elements: Collection<Int>) = true
    override fun isEmpty() = true
    override fun iterator(): MutableIterator<Int> = mutableListOf(1).iterator()
    override fun remove(element: Int) = true
    override fun removeAll(elements: Collection<Int>) = true
    override fun retainAll(elements: Collection<Int>) = true }
