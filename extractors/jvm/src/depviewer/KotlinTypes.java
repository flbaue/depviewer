package depviewer;

import java.util.*;
import static depviewer.Copies.*;
import static depviewer.Model.*;

/** Kotlin type names: which type a name or a type expression means at a place (spec/wiki/functional-requirements/FR-061-resolve-kotlin-names-in-a-fixed-order.md). */
abstract class KotlinTypes extends KotlinDeclarations {

    /** The type aliases without copies: their entry in typeRefs. */
    final Map<Integer, Object[]> aliases = new HashMap<>();
    /** Those with extensions that name no project type: the extensions are found only through them or by import. */
    final Set<Integer> library = new HashSet<>();

    /** The type with a qualified name at a place. */
    int typeAt(String q, Root.Place place) {
        Node n = type(q, place), any = n == null && hidden(q, place) ? any(q) : null;
        return n != null && isType(n) ? n.idx : any != null && isType(any) ? hidden(any.idx) : -1;
    }

    boolean isType(Node n) {
        switch (n.kind) {
            case "class": case "interface": case "enum": case "record": case "annotation": case "object":
            case "typealias": case "ext-type": return true;
            default: return false;
        }
    }

    /** Type of a declared type expression: the outer type, or for collections/nullable wrappers the first project type argument. */
    int declaredType(Span sp, int s, int e) {
        int t = qualifiedType(sp, s, e);
        if (t < -1 || t >= 0 && !nodes.get(t).kind.startsWith("ext")) return t;
        int inner = firstProjectType(new Span(sp.f, sp.from, s, e, sp.types, -1));
        return inner != -1 ? inner : t;
    }

    int firstProjectType(Span sp) {
        int s = sp.s;
        while (s < sp.e && sp.f.is(s, "@")) s = annotationEnd(sp.f, s, sp.e);   // of the value, not its type
        for (int i = s; i < sp.e; i++) {
            boolean label = i > s && sp.f.t.get(i - 1).ident && sp.f.t.get(i - 1).end == sp.f.t.get(i).start;   // this@Outer
            if (sp.f.is(i, "@") && !label) { i = annotationEnd(sp.f, i, sp.e) - 1; continue; }
            if (!sp.f.ident(i) || (i > s && (sp.f.is(i - 1, ".") || sp.f.is(i - 1, "::")))) continue;
            int t = typeName(sp, sp.f.t.get(i).s);
            if (t < -1) return t;
            if (t >= 0 && !nodes.get(t).kind.startsWith("ext")) return valued(t);
        }
        return -1;
    }

    /** The type an alias names, which may be an alias too; any other type itself. */
    int aliasTarget(int t) {
        Node n = nodes.get(t);
        if (n.kind.equals("typealias")) { Integer a = valueType.get(t); if (a != null && a != t) return a; }
        return t;
    }

    /** The type at the end of a chain of aliases, or the alias where the chain turns back on itself. */
    int aliasEnd(int t) {
        Set<Integer> passed = new HashSet<>();
        while (passed.add(t)) t = aliasTarget(t);
        return t;
    }

    /** The type of a value declared with a type: an alias's target, unless extensions may be on the alias alone. */
    int valued(int t) { return nodes.get(t).copy.isEmpty() && !library.contains(t) ? aliasTarget(t) : t; }

    /** Finds the aliases, and which of them are in `library`: before valued() is asked, and without new externals for other receivers. */
    void readAliases() {
        Set<String> names = new HashSet<>();
        for (Object[] r : typeRefs) {
            Node n = nodes.get((int) r[0]);
            if (n.kind.equals("typealias") && n.copy.isEmpty()) { aliases.put(n.idx, r); names.add(n.name); }
        }
        for (Object[] r : receivers) attempt((KtFile) r[1], () -> {
            KtFile f = (KtFile) r[1];
            for (int i = (int) r[2]; i < (int) r[3]; i++) {
                String fq = f.imports.getOrDefault(f.t.get(i).s, f.t.get(i).s);
                if (names.contains(fq.substring(fq.lastIndexOf('.') + 1))) { extended(written(r)); break; }
            }
        });
    }

    /** The type written in the tokens of an entry of typeRefs or receivers. */
    int written(Object[] r) {
        @SuppressWarnings("unchecked") List<Integer> ts = (List<Integer>) r[4];
        return qualifiedType(new Span((KtFile) r[1], (int) r[0], (int) r[2], (int) r[3], ts, -1), (int) r[2], (int) r[3]);
    }

    /** Whether the type written in an entry of typeRefs is a function type, such as Foo.(Int) -> Unit, and not its receiver. */
    static boolean functionType(Object[] r) {
        List<Tok> t = ((KtFile) r[1]).t;
        int angle = 0;
        for (int i = (int) r[2]; i < (int) r[3]; i++) {
            String s = t.get(i).s;
            if (s.equals("<")) angle++;
            else if (s.equals(">")) angle--;
            else if (s.equals("->") && angle == 0) return true;
        }
        return false;
    }

    /** Whether the type written in an entry of typeRefs or receivers has a project type as an argument, such as List<Item>. */
    boolean ofProjectType(Object[] r) {
        KtFile f = (KtFile) r[1];
        int s = (int) r[2], e = (int) r[3];
        while (s < e && !f.is(s, "<")) s++;
        @SuppressWarnings("unchecked") List<Integer> ts = (List<Integer>) r[4];
        Span sp = new Span(f, (int) r[0], s, e, ts, -1);
        if (firstProjectType(sp) != -1) return true;
        for (int i = s; i < e; i++) {   // named with its package: List<a.Item>
            if (!f.ident(i) || !f.is(i + 1, ".") || f.is(i - 1, ".")) continue;
            int t = qualifiedType(sp, i, e);
            if (t < -1 || t >= 0 && !nodes.get(t).kind.startsWith("ext")) return true;
        }
        return false;
    }

    /**
     * The qualified name of the library class a type is or an alias names, over other aliases, else null. It is null too
     * for a function type and for a library type of a project type, such as List<Item>: the scanner reads both as that
     * type, so their values look like its values.
     */
    String libraryName(int type) {
        Set<Integer> passed = new HashSet<>();
        while (type >= 0 && passed.add(type)) {
            if (nodes.get(type).kind.equals("ext-type")) return nodes.get(type).q;
            Object[] r = aliases.get(type);
            if (r == null || functionType(r) || ofProjectType(r)) return null;
            int target = written(r), read = valueType.getOrDefault(type, -1);
            if (target == -1 && read == -1) {   // named with its package
                dotted((KtFile) r[1], (int) r[2]);
                return lastDotted.contains(".") ? lastDotted : null;
            }
            type = target;
        }
        return null;
    }

    /**
     * The types an extension on a type belongs to: the type and, for an alias, the project types it stands for. If the
     * chain ends in a library class, it stops at an alias that gives another one a project type, such as Box<Item>.
     */
    List<Integer> extended(int type) {
        List<Integer> out = new ArrayList<>();
        int given = -1;
        while (type != -1 && !out.contains(type)) {
            out.add(type);
            Object[] alias = aliases.get(known(type));
            if (alias == null) break;
            int target = written(alias);
            if (target == -1 || functionType(alias) || target >= 0 && nodes.get(target).kind.equals("ext-type")) {
                if (given >= 0) out.subList(given + 1, out.size()).clear();
                library.add(out.get(out.size() - 1));
                break;
            }
            if (given < 0 && ofProjectType(alias)) given = out.size() - 1;
            type = target;
        }
        return out;
    }

    /** Resolves a (possibly qualified) type name in tokens [s, e). */
    int qualifiedType(Span sp, int s, int e) {
        KtFile f = sp.f;
        if (!f.ident(s)) return -1;
        int t = typeName(sp, f.t.get(s).s);
        int i = s;
        if (t == -1) {   // package-qualified: a.b.Type
            StringBuilder q = new StringBuilder(f.t.get(s).s);
            while (i + 2 < e && f.is(i + 1, ".") && f.ident(i + 2)) {
                q.append('.').append(f.t.get(i + 2).s);
                i += 2;
                if ((t = typeAt(q.toString(), f.root.place)) != -1) break;
            }
            if (t == -1) return -1;
        }
        boolean hidden = t < 0;
        t = known(t);
        while (i + 2 < e && f.is(i + 1, ".") && f.ident(i + 2)) {   // nested: Outer.Inner
            int nt = nodes.get(t).kind.equals("ext-type") ? nestedExternal(t, f.t.get(i + 2).s) : nested(t, f.t.get(i + 2).s);
            if (nt < 0) break;
            t = nt;
            i += 2;
        }
        return hidden ? hidden(t) : t;
    }

    int nested(int type, String name) {
        Node n = nodes.get(type);
        if (n.q == null) return -1;
        Node c = byId.get(n.kind.equals("ext-type") ? "XT:" + n.q + "." + name : "T:" + n.copy + n.q + "." + name);
        return c != null && isType(c) ? c.idx : -1;
    }

    /** The outermost class of each nested library class. */
    final Map<Integer, Integer> outermost = new HashMap<>();

    /** A nested class of a library class, such as Map.Entry: an external of its own, as its members are not
     *  those of the outer class. -1 for a name without a lower-case letter, which is a constant such as RegexOption.IGNORE_CASE. */
    int nestedExternal(int outer, String name) {
        if (name.equals(name.toUpperCase(Locale.ROOT))) return -1;
        Node o = nodes.get(outer), pkg = nodes.get(o.parent);
        int t = external(pkg.q, o.q + "." + name, o.name + "." + name, null);
        outermost.put(t, outermost.getOrDefault(outer, outer));
        return t;
    }

    /** Resolves a simple type name in the context of a span. */
    int typeName(Span sp, String name) {
        KtFile f = sp.f;
        for (int k = sp.types.size() - 1; k >= 0; k--) {
            int t = sp.types.get(k);
            if (nodes.get(t).name.equals(name)) return t;
            int nt = nested(t, name);
            if (nt >= 0) return nt;
            for (int st : supers.getOrDefault(t, List.of())) {
                st = see(st, f.root.place);
                nt = st < 0 ? -1 : nested(st, name);
                if (nt >= 0) return nt;
            }
        }
        String fq = f.imports.get(name);
        if (fq != null) {
            int t = typeAt(fq, f.root.place);
            if (t != -1) return t;
            if (betweenModules(fq) || hidden(fq, f.root.place)) return -1;   // ambiguous: left out (spec FR-099, FR-131)
            int dot = fq.lastIndexOf('.');
            String pkg = dot < 0 ? "" : fq.substring(0, dot), simple = fq.substring(dot + 1);
            if (topLevel.getOrDefault(pkg, Map.of()).containsKey(simple)) return -1;   // imported function
            if (simple.isEmpty() || !Character.isUpperCase(simple.charAt(0))) return -1;
            // nested class of an imported type, e.g. import a.b.Outer.Inner
            int d2 = pkg.lastIndexOf('.');
            if (d2 > 0 && d2 + 1 < pkg.length() && Character.isUpperCase(pkg.charAt(d2 + 1))) {
                Node outer = type(pkg, f.root.place);
                if (outer == null) {
                    int o = external(pkg.substring(0, d2), pkg, pkg.substring(d2 + 1), null), inner = nestedExternal(o, simple);
                    return inner < 0 ? o : inner;
                }
            }
            return external(pkg.isEmpty() ? "(default package)" : pkg, fq, simple, null);
        }
        int t = typeAt(qual(f.pkg, name), f.root.place);
        if (t != -1) return t;
        for (String p : f.starImports) {
            t = typeAt(qual(p, name), f.root.place);
            if (t != -1) return t;
        }
        String bp = KT_BUILTINS.get(name);
        if (bp != null) return external(bp, bp + "." + name, name, null);
        return -1;
    }
}
