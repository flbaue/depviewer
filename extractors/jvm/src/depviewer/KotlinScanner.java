package depviewer;

import java.util.*;
import static depviewer.JavaRefs.*;
import static depviewer.Model.*;

/** Kotlin: built-in lexer and declaration parser, references resolved by name (spec/wiki/functional-requirements/FR-004-analyse-kotlin-by-name.md). */
final class KotlinScanner extends KotlinDeclarations {

    /** Name and version of this built-in parser in the provenance (spec FR-011); it resolves by name. */
    static final String EXTRACTOR = "depviewer-kotlin", VERSION = "1.0.0";

    // ------------------------------------------------ resolution

    boolean isType(Node n) {
        switch (n.kind) {
            case "class": case "interface": case "enum": case "record": case "annotation": case "object":
            case "typealias": case "ext-type": return true;
            default: return false;
        }
    }

    void index(Map<String, List<Integer>> m, String name, int idx) {
        List<Integer> l = m.computeIfAbsent(name, x -> new ArrayList<>());
        if (!l.contains(idx)) l.add(idx);
    }

    void resolveAll() {
        // Members of all types (Java and Kotlin), top-level Kotlin functions/properties per package.
        for (Node n : List.copyOf(nodes)) {
            if (n.simple == null || !n.id.startsWith("M:") || n.parent < 0) continue;
            Node p = nodes.get(n.parent);
            if (p.kind.equals("file")) {
                index(topLevel.computeIfAbsent(filePkg.getOrDefault(p.idx, ""), x -> new HashMap<>()), n.simple, n.idx);
                continue;
            }
            Map<String, List<Integer>> m = members.computeIfAbsent(p.idx, x -> new HashMap<>());
            index(m, n.simple, n.idx);
            // Kotlin sees Java getters as properties: getStatus()/isOpen() -> status/open
            if (n.java && n.kind.equals("method") && n.name.endsWith("()")) {
                String s = n.simple;
                String prop = s.startsWith("get") && s.length() > 3 && Character.isUpperCase(s.charAt(3)) ? s.substring(3)
                        : s.startsWith("is") && s.length() > 2 && Character.isUpperCase(s.charAt(2)) ? s.substring(2) : null;
                if (prop != null) index(m, Character.toLowerCase(prop.charAt(0)) + prop.substring(1), n.idx);
            }
            if (n.java && n.valueType != null) { Node vt = Copies.type(n.valueType, Copies.place(n)); if (vt != null) valueType.put(n.idx, vt.idx); }
        }
        for (Node n : List.copyOf(nodes)) {
            if (n.java && n.supers != null) for (String s : n.supers) {
                Node st = Copies.type(s, Copies.place(n));
                if (st != null) supers.computeIfAbsent(n.idx, x -> new ArrayList<>()).add(st.idx);
            }
        }
        // Supertypes of Kotlin types (+ extends/implements edges).
        for (Object[] r : superRefs) {
            int type = (int) r[0];
            KtFile f = (KtFile) r[1];
            @SuppressWarnings("unchecked") List<Integer> ts = (List<Integer>) r[5];
            Span sp = new Span(f, type, (int) r[2], (int) r[3], ts, -1);
            int st = qualifiedType(sp, (int) r[2], (int) r[3]);
            if (st < 0) continue;
            supers.computeIfAbsent(type, x -> new ArrayList<>()).add(st);
            Node self = nodes.get(type), target = nodes.get(st);
            boolean ext = (boolean) r[4] || self.kind.equals("interface") || target.kind.equals("class") || target.kind.equals("enum");
            addEdge(type, st, ext ? K_EXTENDS : K_IMPLEMENTS, f.t.get((int) r[2]).line);
        }
        // Declared (or simply inferred) types of properties, return types, alias targets.
        for (Object[] r : typeRefs) {
            KtFile f = (KtFile) r[1];
            @SuppressWarnings("unchecked") List<Integer> ts = (List<Integer>) r[4];
            Span sp = new Span(f, (int) r[0], (int) r[2], (int) r[3], ts, -1);
            int t = (boolean) r[5] ? firstProjectType(sp) : declaredType(sp, (int) r[2], (int) r[3]);
            if (t >= 0) valueType.put((int) r[0], t);
        }
        // Extension functions/properties are found as members of their receiver type.
        for (Object[] r : receivers) {
            KtFile f = (KtFile) r[1];
            @SuppressWarnings("unchecked") List<Integer> ts = (List<Integer>) r[4];
            int t = qualifiedType(new Span(f, (int) r[0], (int) r[2], (int) r[3], ts, -1), (int) r[2], (int) r[3]);
            if (t >= 0) {
                index(members.computeIfAbsent(t, x -> new HashMap<>()), nodes.get((int) r[0]).simple, (int) r[0]);
                if (expected.contains(t)) for (int actual : actuals(t)) index(members.computeIfAbsent(actual, x -> new HashMap<>()), nodes.get((int) r[0]).simple, (int) r[0]);
            }
        }
        for (Object[] p : javaToKotlin) javaMemberRef((Raw) p[0], (int) p[1]);
        for (Span sp : spans) refs(sp);
    }

    /** The other copies of an `expect` type in its module: what extends it extends them too (spec FR-131). */
    List<Integer> actuals(int type) {
        Node n = nodes.get(type);
        List<Integer> out = new ArrayList<>();
        if (n.copy.isEmpty() || n.copyOf == null) return out;
        for (Root.Place p : Copies.all.get(n.copyOf)) {
            Node a = byId.get("T:" + Copies.prefix(p) + n.q);
            if (a != null && a != n && p.module().equals(Copies.place(n).module())) out.add(a.idx);
        }
        return out;
    }

    /** The functions or properties a place sees (spec FR-131). */
    static List<Integer> seen(List<Integer> ms, Root.Place place) {
        if (Copies.sets.isEmpty()) return ms;
        List<Integer> out = new ArrayList<>(ms);
        out.removeIf(m -> !Copies.sees(nodes.get(m), place));
        return out;
    }

    /** The top-level functions and properties of a package with a name, or null if there are none. */
    List<Integer> topLevel(String pkg, String name) { return topLevel.getOrDefault(pkg, Map.of()).get(name); }

    /** Java reference Foo.INSTANCE.bar / Foo.<init> / FooKt.fn on a Kotlin type (javac sees an error symbol). */
    void javaMemberRef(Raw r, int type) {
        String name = null;
        for (String s : r.tail) if (!s.equals("INSTANCE") && !s.equals("Companion")) { name = s; break; }
        if (name == null) { addEdge(r.from, type, K_USES, r.line); return; }   // the object itself
        if (name.equals("<init>")) {
            List<Integer> ctors = members.getOrDefault(type, Map.of()).getOrDefault("<init>", List.of());
            addEdge(r.from, ctors.size() == 1 ? ctors.get(0) : type, K_NEW, r.line);
            return;
        }
        List<Integer> ms = lookup(type, name, r.place);
        Node fileFacade = nodes.get(type);
        if (ms.isEmpty() && fileFacade.kind.equals("file")) {
            List<Integer> all = topLevel(filePkg.getOrDefault(type, ""), name);
            ms = all == null ? ms : seen(all, r.place);
            if (all != null && ms.isEmpty()) return;   // several source sets declare it: ambiguous (spec FR-131)
        }
        if (ms.isEmpty()) { addEdge(r.from, type, K_USES, r.line); return; }
        int m = pick(ms, true);
        String k = nodes.get(m).kind;
        addEdge(r.from, m, k.equals("ctor") ? K_NEW : k.equals("method") ? K_CALL : K_ACCESS, r.line);
    }

    /** Type of a declared type expression: the outer type, or for collections/nullable wrappers the first project type argument. */
    int declaredType(Span sp, int s, int e) {
        int t = qualifiedType(sp, s, e);
        if (t >= 0 && !nodes.get(t).kind.startsWith("ext")) return t;
        int inner = firstProjectType(new Span(sp.f, sp.from, s, e, sp.types, -1));
        return inner >= 0 ? inner : t;
    }

    int firstProjectType(Span sp) {
        for (int i = sp.s; i < sp.e; i++) {
            if (!sp.f.ident(i) || (i > sp.s && (sp.f.is(i - 1, ".") || sp.f.is(i - 1, "::")))) continue;
            int t = typeName(sp, sp.f.t.get(i).s);
            if (t >= 0 && !nodes.get(t).kind.startsWith("ext")) return aliasTarget(t);
        }
        return -1;
    }

    int aliasTarget(int t) {
        Node n = nodes.get(t);
        if (n.kind.equals("typealias")) { Integer a = valueType.get(t); if (a != null && a != t) return a; }
        return t;
    }

    /** Resolves a (possibly qualified) type name in tokens [s, e). */
    int qualifiedType(Span sp, int s, int e) {
        KtFile f = sp.f;
        if (!f.ident(s)) return -1;
        int t = typeName(sp, f.t.get(s).s);
        int i = s;
        if (t < 0) {   // package-qualified: a.b.Type
            StringBuilder q = new StringBuilder(f.t.get(s).s);
            while (i + 2 < e && f.is(i + 1, ".") && f.ident(i + 2)) {
                q.append('.').append(f.t.get(i + 2).s);
                i += 2;
                Node n = Copies.type(q.toString(), f.root.place);
                if (n != null && isType(n)) { t = n.idx; break; }
            }
            if (t < 0) return -1;
        }
        while (i + 2 < e && f.is(i + 1, ".") && f.ident(i + 2)) {   // nested: Outer.Inner
            int nt = nested(t, f.t.get(i + 2).s);
            if (nt < 0) break;
            t = nt;
            i += 2;
        }
        return t;
    }

    int nested(int type, String name) {
        Node n = nodes.get(type);
        if (n.q == null) return -1;
        Node c = byId.get("T:" + n.copy + n.q + "." + name);
        return c != null && isType(c) ? c.idx : -1;
    }

    /** Resolves a simple type name in the context of a span. */
    int typeName(Span sp, String name) {
        KtFile f = sp.f;
        for (int k = sp.types.size() - 1; k >= 0; k--) {
            int t = sp.types.get(k);
            if (nodes.get(t).name.equals(name)) return t;
            int nt = nested(t, name);
            if (nt >= 0) return nt;
            for (int st : supers.getOrDefault(t, List.of())) { nt = nested(st, name); if (nt >= 0) return nt; }
        }
        String fq = f.imports.get(name);
        if (fq != null) {
            Node n = Copies.type(fq, f.root.place);
            if (n != null && isType(n)) return n.idx;
            if (Copies.betweenModules(fq) || Copies.hidden(fq, f.root.place)) return -1;   // ambiguous: left out (spec FR-099, FR-131)
            int dot = fq.lastIndexOf('.');
            String pkg = dot < 0 ? "" : fq.substring(0, dot), simple = fq.substring(dot + 1);
            if (topLevel.getOrDefault(pkg, Map.of()).containsKey(simple)) return -1;   // imported function
            if (!Character.isUpperCase(simple.charAt(0))) return -1;
            // nested class of an imported type, e.g. import a.b.Outer.Inner
            int d2 = pkg.lastIndexOf('.');
            if (d2 > 0 && Character.isUpperCase(pkg.charAt(d2 + 1))) {
                Node outer = Copies.type(pkg, f.root.place);
                if (outer == null) return external(pkg.substring(0, d2), pkg, pkg.substring(d2 + 1), null);
            }
            return external(pkg.isEmpty() ? "(default package)" : pkg, fq, simple, null);
        }
        Node n = Copies.type(qual(f.pkg, name), f.root.place);
        if (n != null && isType(n)) return n.idx;
        if (Copies.hidden(qual(f.pkg, name), f.root.place)) return -1;
        for (String p : f.starImports) {
            n = Copies.type(qual(p, name), f.root.place);
            if (n != null && isType(n)) return n.idx;
            if (Copies.hidden(qual(p, name), f.root.place)) return -1;
        }
        String bp = KT_BUILTINS.get(name);
        if (bp != null) return external(bp, bp + "." + name, name, null);
        return -1;
    }

    /** The members of a type with a name, as a place sees them: its own, its companion's, then its supertypes'. */
    List<Integer> lookup(int type, String name, Root.Place place) { return lookup(type, name, place, new HashSet<>()); }

    List<Integer> lookup(int type, String name, Root.Place place, Set<Integer> seen) {
        type = aliasTarget(type);
        if (!seen.add(type)) return List.of();
        List<Integer> m = seen(members.getOrDefault(type, Map.of()).getOrDefault(name, List.of()), place);
        if (!m.isEmpty()) return m;
        Integer c = companion.get(type);
        if (c != null) { List<Integer> r = lookup(c, name, place, seen); if (!r.isEmpty()) return r; }
        for (int st : supers.getOrDefault(type, List.of())) {
            List<Integer> r = lookup(st, name, place, seen);
            if (!r.isEmpty()) return r;
        }
        return List.of();
    }

    int pick(List<Integer> ms, boolean call) {
        for (int m : ms) {
            String k = nodes.get(m).kind;
            if (call == (k.equals("method") || k.equals("ctor"))) return m;
        }
        return ms.isEmpty() ? -1 : ms.get(0);
    }

    /** Index of the '(' if the identifier at i is called (also foo<T>(...)), else -1. */
    int callParen(KtFile f, int i) {
        if (f.is(i + 1, "(") && f.t.get(i + 1).start == f.t.get(i).end) return i + 1;
        if (f.is(i + 1, "(")) return i + 1;
        if (f.is(i + 1, "<")) {
            int g = angleEnd(f, i + 1, f.t.size());
            if (g > 0 && f.is(g + 1, "(")) return g + 1;
        }
        return -1;
    }

    /** A name without receiver: member of an enclosing type, top-level in this package, or imported. */
    int bare(Span sp, String name, boolean call) {
        for (int k = sp.types.size() - 1; k >= 0; k--) {
            List<Integer> ms = lookup(sp.types.get(k), name, sp.f.root.place);
            if (!ms.isEmpty()) return pick(ms, call);
        }
        KtFile f = sp.f;
        Root.Place place = f.root.place;
        List<Integer> l = topLevel(f.pkg, name);
        if (l != null) return pick(seen(l, place), call);
        String fq = f.imports.get(name);
        if (fq != null) {
            int dot = fq.lastIndexOf('.');
            l = topLevel(dot < 0 ? "" : fq.substring(0, dot), fq.substring(dot + 1));
            if (l != null) return pick(seen(l, place), call);
            if (dot > 0) {   // import of a member of a type (Java static import style / object member)
                Node owner = Copies.type(fq.substring(0, dot), place);
                if (owner != null) { List<Integer> ms = lookup(owner.idx, fq.substring(dot + 1), place); if (!ms.isEmpty()) return pick(ms, call); }
            }
        }
        for (String p : f.starImports) {
            l = topLevel(p, name);
            if (l != null) return pick(seen(l, place), call);
        }
        return -1;
    }

    /** Member with unknown receiver: unique match among the types this declaration / its class uses. */
    int guess(Span sp, String name, Set<Integer> used, boolean call) {
        int r = unique(used, name, call, sp.f.root.place);
        if (r >= 0 || sp.types.isEmpty()) return r;
        Set<Integer> wider = new LinkedHashSet<>();
        int t = sp.types.get(sp.types.size() - 1);
        for (List<Integer> ms : members.getOrDefault(t, Map.of()).values())
            for (int m : ms) { Integer vt = valueType.get(m); if (vt != null) wider.add(vt); }
        wider.removeAll(used);
        return unique(wider, name, call, sp.f.root.place);
    }

    int unique(Set<Integer> cands, String name, boolean call, Root.Place place) {
        int found = -1;
        for (int c : cands) {
            List<Integer> ms = lookup(c, name, place);
            if (ms.isEmpty()) continue;
            int m = pick(ms, call);
            if (found >= 0 && found != m) return -1;   // ambiguous
            found = m;
        }
        return found;
    }

    void refs(Span sp) {
        KtFile f = sp.f;
        List<Tok> t = f.t;
        Map<String, Integer> vars = new HashMap<>();
        Set<Integer> used = new LinkedHashSet<>();
        Map<Integer, Integer> typeOf = new HashMap<>();
        int self = sp.types.isEmpty() ? -1 : sp.types.get(sp.types.size() - 1);
        for (int i = sp.s; i < sp.e; i++) {
            Tok k = t.get(i);
            if (!k.ident || i == sp.skip) continue;
            String s = k.s;
            if (KT_HARD.contains(s) && t.get(i).end - t.get(i).start == s.length()) {
                if ((s.equals("this") || s.equals("super")) && self >= 0) typeOf.put(i, self);
                continue;
            }
            if (f.is(i - 1, "@") && i >= 2 && t.get(i - 2).end == t.get(i - 1).start) continue;   // label: return@forEach
            if (f.is(i + 1, "=") && (f.is(i - 1, "(") || f.is(i - 1, ","))) continue;                // named argument
            int line = k.line;
            // declarations of local names: (x: T, val x: T, { x: T -> }, val x = T(...)
            if (f.is(i + 1, ":") && (f.is(i - 1, "(") || f.is(i - 1, ",") || f.word(i - 1, "val") || f.word(i - 1, "var") || f.is(i - 1, "{"))) {
                int ty = declaredType(sp, i + 2, typeEnd(f, i + 2, sp.e));
                vars.put(s, ty);
                continue;
            }
            if ((f.word(i - 1, "val") || f.word(i - 1, "var")) && i - 1 > sp.s) {   // local: val x = Foo(...)
                vars.put(s, f.is(i + 1, "=") && f.ident(i + 2) ? typeName(sp, t.get(i + 2).s) : -1);
                continue;
            }
            if (f.word(i - 1, "for") || (f.is(i - 1, "(") && f.word(i - 2, "for"))) { vars.put(s, -1); continue; }
            boolean afterDot = i > sp.s && (f.is(i - 1, ".") || f.is(i - 1, "::"));
            int call = callParen(f, i);
            boolean isCall = call >= 0 || f.is(i + 1, "{");
            if (afterDot) {
                Integer recv = i - 2 >= sp.s ? typeOf.get(i - 2) : null;
                if (recv == null && i - 2 >= sp.s && t.get(i - 2).ident) recv = vars.get(t.get(i - 2).s);
                int target = -1;
                if (recv != null && recv >= 0) {
                    int nt = nested(recv, s);
                    if (nt >= 0) { addEdge(sp.from, nt, K_USES, line); used.add(nt); typeOf.put(i, nt); continue; }
                    List<Integer> ms = lookup(recv, s, f.root.place);
                    if (!ms.isEmpty()) target = pick(ms, isCall);
                    else if (!nodes.get(recv).kind.startsWith("ext")) continue;   // project type without such member
                }
                if (target < 0) target = guess(sp, s, used, isCall);
                if (target >= 0) edgeTo(sp, target, isCall, line, i, call, typeOf, used);
                continue;
            }
            Integer vt = vars.get(s);
            if (vt != null) { if (vt >= 0) { typeOf.put(i, vt); used.add(vt); } continue; }
            int ty = typeName(sp, s), at = i;
            if (ty < 0 && Character.isLowerCase(s.charAt(0)) && f.is(i + 1, ".")) {   // a.b.Type
                StringBuilder q = new StringBuilder(s);
                int j = i;
                while (j + 2 < sp.e && f.is(j + 1, ".") && f.ident(j + 2)) {
                    q.append('.').append(t.get(j + 2).s);
                    j += 2;
                    Node n = Copies.type(q.toString(), f.root.place);
                    if (n != null && isType(n)) { ty = n.idx; at = j; break; }
                }
            }
            if (ty >= 0) {
                int c2 = callParen(f, at);
                int target = ty, kind = sp.kind >= 0 ? sp.kind : K_USES;
                if (c2 >= 0 && sp.kind < 0) {
                    kind = K_NEW;
                    List<Integer> ctors = members.getOrDefault(aliasTarget(ty), Map.of()).get("<init>");
                    if (ctors != null && !ctors.isEmpty()) target = ctors.get(0);
                }
                addEdge(sp.from, target, kind, t.get(at).line);
                int at2 = aliasTarget(ty);
                used.add(at2);
                typeOf.put(at, at2);
                if (c2 >= 0 && f.match[c2] > c2) typeOf.put(f.match[c2], at2);
                i = at;
                continue;
            }
            int target = bare(sp, s, isCall);
            if (target >= 0) edgeTo(sp, target, isCall, line, i, call, typeOf, used);
        }
    }

    void edgeTo(Span sp, int target, boolean isCall, int line, int i, int call, Map<Integer, Integer> typeOf, Set<Integer> used) {
        String k = nodes.get(target).kind;
        boolean fn = k.equals("method") || k.equals("ctor");
        addEdge(sp.from, target, fn ? K_CALL : K_ACCESS, line);
        Integer vt = valueType.get(target);
        if (vt != null) {
            used.add(vt);
            typeOf.put(i, vt);
            if (call >= 0 && sp.f.match[call] > call) typeOf.put(sp.f.match[call], vt);
        }
    }
}
