package j;
import java.util.*;
public interface Sv { Integer c(); int d(); Object e(); Comparable<Integer> f(); long g(); Boolean isH();
  abstract class Coll<A> implements Collection<A> { }
  abstract class Coll1<A> implements Collection<A> { @Override public Object[] toArray() { return null; } }
  abstract class Coll2<A> extends AbstractCollection<A> { }
  abstract class Coll3<A> extends Coll<A> { @Override public <T> T[] toArray(T[] a) { return a; } } }
