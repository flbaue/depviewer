package depviewer;

import java.util.*;
import static depviewer.Model.*;

/**
 * Classes that several modules (spec FR-099) or several source sets of one module (spec FR-131) declare, in Java
 * or Kotlin, and which of the copies a place sees. A name is the qualified name of a top-level type or of the class
 * that holds a Kotlin file's functions and properties. The nodes of a copy have its place in their id, and so do
 * those of what it declares.
 */
final class Copies {

    /** The places that declare a name, in file order: in Java, and in either language. */
    static final Map<String, List<Root.Place>> java = new LinkedHashMap<>(), all = new LinkedHashMap<>();

    static void add(String name, Root.Place place, boolean isJava) {
        if (isJava) put(java, name, place);
        put(all, name, place);
    }

    private static void put(Map<String, List<Root.Place>> m, String name, Root.Place place) {
        List<Root.Place> l = m.computeIfAbsent(name, k -> new ArrayList<>(1));
        if (!l.contains(place)) l.add(place);
    }

    /** Whether several places declare the name. */
    static boolean has(String name) { return all.getOrDefault(name, List.of()).size() > 1; }

    /** The names with copies for which Java code needs javac runs of its own: one is in Java, or Java code mentions it. */
    static Set<String> inJava(Set<String> mentioned) {
        Set<String> out = new LinkedHashSet<>();
        for (String name : all.keySet()) if (has(name) && (java.containsKey(name) || mentioned.contains(name.substring(name.lastIndexOf('.') + 1)))) out.add(name);
        return out;
    }

    /**
     * The place whose copy of a name is meant at the given place: its own, else the only one of its
     * module; null where neither decides, so that a reference to it is left out as ambiguous.
     */
    static Root.Place seen(String name, Root.Place from) {
        List<Root.Place> places = all.getOrDefault(name, List.of());
        if (from == null || places.contains(from)) return from;
        Root.Place found = null;
        for (Root.Place p : places) {
            if (!p.module().equals(from.module())) continue;
            if (found != null) return null;
            found = p;
        }
        return found;
    }

    /** What the ids of a copy's nodes hold after "T:" or "M:". */
    static String prefix(Root.Place p) { return p.module() + "@" + p.set() + "!"; }

    /** The same for what a place declares under a name: "" without copies. */
    static String prefix(String name, Root.Place p) { return has(name) ? prefix(p) : ""; }

    /** Whether a place means this declaration of Kotlin code and not a copy of it, by the rule of seen(). A member counts by itself, as the files of a facade class can differ. */
    static boolean meant(String id, Root.Place from) {
        int end = id.indexOf('!');
        if (end < 0) return true;
        List<Root.Place> places = having(id.substring(0, 2), id.substring(end + 1));
        return places.size() < 2 || places.contains(from) || places.stream().filter(p -> p.module().equals(from.module())).count() == 1;
    }

    /** The places that have a declaration, by its id without the place. */
    private static List<Root.Place> having(String kind, String name) {
        String top = top(name.split("#")[0]);
        return all.getOrDefault(top, List.of()).stream().filter(p -> byId.containsKey(kind + prefix(p) + name)).toList();
    }

    /** The member of a facade class with copies that a place means: its own, the only one of its module, or the only one at all. */
    static Node facadeMember(String name, Root.Place from) {
        List<Root.Place> in = having("M:", name), near = in.stream().filter(p -> p.module().equals(from.module())).toList();
        Root.Place p = in.contains(from) ? from : near.size() == 1 ? near.get(0) : in.size() == 1 ? in.get(0) : null;
        return p == null ? null : byId.get("M:" + prefix(p) + name);
    }

    /** Whether the name is a class with copies that holds functions and properties of Kotlin files. */
    static boolean facade(String name) {
        return has(name) && all.get(name).stream().map(p -> byId.get("T:" + prefix(p) + name)).anyMatch(n -> n != null && n.kind.equals("file"));
    }

    /** The outermost class of a qualified name that the project declares, or null. */
    static String top(String q) {
        for (int dot = q.indexOf('.'); dot >= 0; dot = q.indexOf('.', dot + 1)) {
            if (all.containsKey(q.substring(0, dot))) return q.substring(0, dot);
        }
        return all.containsKey(q) ? q : null;
    }

    /** The type or file a qualified name stands for at a place, or null if there is none or it is hidden. */
    static Node type(String q, Root.Place from) {
        String top = top(q);
        if (top == null || !has(top)) return byId.get("T:" + q);
        Root.Place p = seen(top, from);
        return p == null ? null : byId.get("T:" + prefix(p) + q);
    }

    /** Whether several places declare the class, and this one sees none of the copies. */
    static boolean hidden(String q, Root.Place from) {
        String top = top(q);
        return top != null && has(top) && seen(top, from) == null;
    }
}
