package depviewer;

import java.util.*;

/** Which tokens of a Kotlin file stand where only a type can, such as after `:`. Elsewhere a name may be a value. */
final class KotlinTypePositions {

    private final KotlinTokens parser;
    private final KotlinTokens.KtFile f;
    private final BitSet types = new BitSet();

    KotlinTypePositions(KotlinTokens parser, KotlinTokens.KtFile f) {
        this.parser = parser;
        this.f = f;
        for (int i = 0; i < f.t.size(); i++) {
            int from = start(i);
            if (from > 0) types.set(from, Math.max(from, end(from)));
            if (f.is(i, "<")) types.set(i, Math.max(i, parser.angleEnd(f, i, f.t.size())));
        }
    }

    /** Whether the name at a token can only be a class: capitalized and in a type, before `::`, called, or with such a class nested in it. */
    boolean isType(int i) {
        if (!Character.isUpperCase(f.t.get(i).s.charAt(0))) return false;
        if (types.get(i)) return true;
        int next = i + 1;
        if (f.is(next, "<")) next = Math.max(next, parser.angleEnd(f, next, f.t.size()) + 1);
        return f.is(next, "(") || f.is(next, "{") || f.is(next, "::") || f.is(next, ".") && f.ident(next + 1) && isType(next + 1);
    }

    /** Where the type starts that a token announces, or -1. */
    private int start(int i) {
        if (f.is(i, ":") || f.word(i, "is") || f.word(i, "fun") || f.word(i, "val") || f.word(i, "var")) return i + 1;
        if (f.word(i, "as")) return f.is(i + 1, "?") ? i + 2 : i + 1;
        if (!f.word(i, "typealias")) return -1;
        int k = i + 2;
        if (f.is(k, "<")) k = parser.angleEnd(f, k, f.t.size()) + 1;
        return f.is(k, "=") ? k + 1 : -1;
    }

    /** The end of the type that starts at a token. The arrow after a lambda's parameters or a `when` condition is not part of it. */
    private int end(int s) {
        int open = 0;
        for (int k = s; k < f.t.size(); k++) {
            String c = f.t.get(k).s;
            boolean inside = open > 0;
            if (!inside && k > s && f.t.get(k).first && !c.equals(".") && !c.equals("->")) return k;
            if (c.equals("(")) {
                if (k > s && (f.ident(k - 1) && !f.word(k - 1, "suspend") || f.is(k - 1, ">"))) return k;   // arguments
                open++;
            } else if (c.equals("<")) open++;
            else if (c.equals(")") || c.equals(">")) { if (!inside) return k; open--; }
            else if (c.equals(",") ? !inside : c.equals("->") ? !inside && !f.is(k - 1, ")") : !part(k)) return k;
        }
        return f.t.size();
    }

    private boolean part(int k) {
        String c = f.t.get(k).s;
        return f.t.get(k).ident ? f.ident(k) && !c.equals("by") && !c.equals("where") || c.equals("in")
                : Set.of(".", ",", "->", "?", "*", ":", "@", "&").contains(c);
    }
}
