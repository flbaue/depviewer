package j; import java.util.*;
public class J<T> { public T v; protected int p; public T getV() { return v; } public void run(List<? extends T> l) throws java.io.IOException { }
  public interface Cb<A> { void on(A a); default int d() { return 1; } }
  public static class Raw { public List raw() { return null; } public Map<String, List> map() { return null; } public List<? extends List> wild() { return null; } public List<? extends Number> plain() { return null; } public Map<String, ? extends List<? super Integer>> deep() { return null; } public List<String>[] array() { return null; } public Integer number() { return null; } } }
