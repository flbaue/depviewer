package depviewer;

import java.util.*;
import static depviewer.Model.*;

/**
 * Names that several modules (spec FR-099) or several source sets of one module (spec FR-131) declare at
 * the top level, and which of the copies a place sees. A name is a type's qualified name, a top-level
 * Kotlin function or property as KotlinDeclarations writes it, or a file facade's name and "#". The nodes of a copy have its place in their
 * id, and so do those of what it declares.
 */
final class Copies {

    /** The places that declare a name, in file order: in Java, and in either language. */
    static final Map<String, List<Root.Place>> java = new LinkedHashMap<>(), all = new HashMap<>();
    /** The names several source sets of one module declare. */
    static final Set<String> sets = new HashSet<>();

    static void add(String name, Root.Place place, boolean isJava) {
        if (isJava) put(java, name, place);
        put(all, name, place);
    }

    private static void put(Map<String, List<Root.Place>> m, String name, Root.Place place) {
        List<Root.Place> l = m.computeIfAbsent(name, k -> new ArrayList<>(1));
        if (!l.contains(place)) l.add(place);
    }

    /** Finds the names of `sets`, once every file's names are added. */
    static void settle() {
        for (Map.Entry<String, List<Root.Place>> e : all.entrySet()) {
            Set<String> modules = new HashSet<>();
            for (Root.Place p : e.getValue()) if (!modules.add(p.module())) sets.add(e.getKey());
        }
    }

    /** The names whose Java copies need javac runs of their own. */
    static Set<String> inJava() {
        Set<String> out = new LinkedHashSet<>();
        for (Map.Entry<String, List<Root.Place>> e : java.entrySet()) if (e.getValue().size() > 1 || sets.contains(e.getKey())) out.add(e.getKey());
        return out;
    }

    /**
     * The place whose copy of a name is meant at the given place: its own, else the only one of its
     * module; null where neither decides, so that a reference to it is left out as ambiguous.
     */
    static Root.Place seen(String name, Root.Place from) {
        List<Root.Place> places = (sets.contains(name) ? all : java).getOrDefault(name, List.of());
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

    /** The outermost name in q, a type's qualified name, that is in the set, or null. */
    private static String top(String q, Set<String> names) {
        if (names.isEmpty()) return null;
        for (int dot = q.indexOf('.'); dot >= 0; dot = q.indexOf('.', dot + 1)) {
            if (names.contains(q.substring(0, dot))) return q.substring(0, dot);
        }
        return names.contains(q) ? q : null;
    }

    /** The type or file facade a qualified name stands for at a place, or null if there is none or it is hidden. */
    static Node type(String q, Root.Place from) {
        String top = top(q, sets);
        if (top != null) return at(top, q, from);
        Node n = byId.get("T:" + q);
        return sets.contains(q + "#") ? at(q + "#", q, from) : n;   // a facade
    }

    private static Node at(String top, String q, Root.Place from) {
        Root.Place p = seen(top, from);
        return p == null ? null : byId.get("T:" + prefix(p) + q);
    }

    /** A copy of a type or facade that several source sets declare, for a place that sees none; else null. */
    static Node any(String q) {
        String top = top(q, sets);
        if (top == null && sets.contains(q + "#")) top = q + "#";
        if (top != null) for (Root.Place p : all.get(top)) {
            Node n = byId.get("T:" + prefix(p) + q);
            if (n != null) return n;
        }
        return null;
    }

    /** The other copies of a type in its module. */
    static List<Integer> others(Node n) {
        List<Integer> out = new ArrayList<>();
        String top = top(n.q, sets);
        if (top != null) for (Root.Place p : all.get(top)) {
            Node o = byId.get("T:" + prefix(p) + n.q);
            if (o != null && o != n && p.module().equals(place(n).module())) out.add(o.idx);
        }
        return out;
    }

    /** As type, for a compiled class: also a copy that only another module has beside it. */
    static Node compiled(String q, Root.Place from) {
        String top = top(q, java.keySet());
        Node n = top == null ? null : at(top, q, from);
        return n != null ? n : type(q, from);
    }

    /** Whether several source sets declare the type or facade, and the place sees none of the copies. */
    static boolean hidden(String q, Root.Place from) {
        String top = top(q, sets);
        if (top == null && sets.contains(q + "#")) top = q + "#";
        return top != null && seen(top, from) == null;
    }

    /** Whether only Java classes of several modules have the name: a reference by name is left out (spec FR-099). */
    static boolean betweenModules(String q) {
        return !sets.contains(q) && java.getOrDefault(q, List.of()).size() > 1;
    }

    /** Whether a place sees a function or property: it is no copy, or the one meant there. */
    static boolean sees(Node n, Root.Place from) {
        return n.copyOf == null || !sets.contains(n.copyOf) || place(n).equals(seen(n.copyOf, from));
    }

    /** The place of the file a node is in. */
    static Root.Place place(Node n) {
        while (n.place == null && n.parent >= 0) n = nodes.get(n.parent);
        return n.place;
    }

    // A type is a node's index, or -1. For a name whose copies the place does not see (spec FR-131) it is
    // hidden(a copy's index): no edge goes there, but the type of a value is known, so that no other type is
    // guessed, and a use in a source set with a copy finds its own.

    /** The type of a value whose copies disagree on it. */
    static final int LOST = Integer.MIN_VALUE;

    static int hidden(int copy) { return -2 - copy; }

    /** The node a type is known by: for a hidden one any copy, which `see` exchanges at the place of use. */
    static int known(int type) { return type < -1 ? -2 - type : type; }

    /** The type as a place sees it: its own copy, hidden without one, and any other type as it is. */
    static int see(int type, Root.Place place) {
        type = known(type);
        if (type < 0) return -1;
        Node n = nodes.get(type);
        if (n.copy.isEmpty() || any(n.q) == null) return type;
        Node own = type(n.q, place);
        return own != null ? own.idx : hidden(type);
    }

    /** The functions or properties a place sees (spec FR-131). */
    static List<Integer> seen(List<Integer> ms, Root.Place place) {
        if (sets.isEmpty()) return ms;
        List<Integer> out = new ArrayList<>(ms);
        out.removeIf(m -> !sees(nodes.get(m), place));
        return out;
    }
}
