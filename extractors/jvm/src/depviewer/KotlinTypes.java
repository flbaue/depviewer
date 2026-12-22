package depviewer;

import java.util.*;
import static depviewer.Copies.*;
import static depviewer.Model.*;

/** Kotlin type names: which type a name or a type expression means at a place (spec/wiki/functional-requirements/FR-061-resolve-kotlin-names-in-a-fixed-order.md). */
abstract class KotlinTypes extends KotlinDeclarations {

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
        for (int i = sp.s; i < sp.e; i++) {
            if (!sp.f.ident(i) || (i > sp.s && (sp.f.is(i - 1, ".") || sp.f.is(i - 1, "::")))) continue;
            int t = typeName(sp, sp.f.t.get(i).s);
            if (t < -1) return t;
            if (t >= 0 && !nodes.get(t).kind.startsWith("ext")) return valued(t);
        }
        return -1;
    }

    int aliasTarget(int t) {
        Node n = nodes.get(t);
        if (n.kind.equals("typealias")) { Integer a = valueType.get(t); if (a != null && a != t) return a; }
        return t;
    }

    /** The type of a value declared with a type: an alias's target, unless extensions may be on a copy of the alias. */
    int valued(int t) { return nodes.get(t).copy.isEmpty() ? aliasTarget(t) : t; }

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
            int nt = nested(t, f.t.get(i + 2).s);
            if (nt < 0) break;
            t = nt;
            i += 2;
        }
        return hidden ? hidden(t) : t;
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
            if (!Character.isUpperCase(simple.charAt(0))) return -1;
            // nested class of an imported type, e.g. import a.b.Outer.Inner
            int d2 = pkg.lastIndexOf('.');
            if (d2 > 0 && Character.isUpperCase(pkg.charAt(d2 + 1))) {
                Node outer = type(pkg, f.root.place);
                if (outer == null) return external(pkg.substring(0, d2), pkg, pkg.substring(d2 + 1), null);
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
