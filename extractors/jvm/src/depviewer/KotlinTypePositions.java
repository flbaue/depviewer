package depviewer;

import java.util.*;

/** Which tokens of a Kotlin file stand where only a type can, such as after `:`. Elsewhere a name may be a value. */
final class KotlinTypePositions {

    private final KotlinTokens parser;
    private final KotlinTokens.KtFile f;
    private final BitSet types = new BitSet();
    /** The `by` of a property. The `by` of a class can stand before the class body, which is no lambda. */
    private final BitSet propertyBy = new BitSet();

    KotlinTypePositions(KotlinTokens parser, KotlinTokens.KtFile f) {
        this.parser = parser;
        this.f = f;
        for (int i = 0; i < f.t.size(); i++) {
            if (f.is(i, ":") || f.word(i, "is")) mark(i + 1, end(i + 1));
            else if (f.word(i, "as")) { int s = f.is(i + 1, "?") ? i + 2 : i + 1; mark(s, end(s)); }
            else if (f.is(i, "<")) mark(i, parser.angleEnd(f, i, f.t.size()));
            else if (f.word(i, "typealias")) { int s = typeParameters(i + 2); if (f.is(s, "=")) mark(s + 1, end(s + 1)); }
            else if (f.word(i, "fun") || f.word(i, "val") || f.word(i, "var")) declaration(i);
        }
    }

    /** Whether the name at a token can only be a class: capitalized and in a type, before `::`, called, or with such a class nested in it. */
    boolean isType(int i) {
        if (!Character.isUpperCase(f.t.get(i).s.charAt(0))) return false;
        if (types.get(i)) return true;
        int next = typeParameters(i + 1);
        return f.is(next, "(") || f.is(next, "::") || f.is(next, "{") && !classDelegate(i) || f.is(next, ".") && f.ident(next + 1) && isType(next + 1);
    }

    private boolean classDelegate(int i) {
        int k = i;
        while (f.is(k - 1, ".") && f.ident(k - 2)) k -= 2;
        return f.word(k - 1, "by") && !propertyBy.get(k - 1);
    }

    private void mark(int s, int e) { if (e > s) types.set(s, e); }

    /** The receiver of a function or property is a type. The last name is its own. */
    private void declaration(int i) {
        int s = typeParameters(i + 1), e = end(s);
        if (e > s && f.ident(e - 1)) mark(s, e - 1);
        int k = f.is(e, ":") ? end(e + 1) : e;
        if (!f.word(i, "fun") && f.word(k, "by")) propertyBy.set(k);
    }

    /** The token after the `<...>` at a token, or the token itself. */
    private int typeParameters(int k) {
        return f.is(k, "<") ? Math.max(k, parser.angleEnd(f, k, f.t.size()) + 1) : k;
    }

    /** The end of the type that starts at a token, which is the token itself if none does. */
    private int end(int s) {
        int k = modifiers(s), e = f.is(k, "(") && f.match[k] > k ? f.match[k] + 1 : f.ident(k) ? typeParameters(k + 1) : -1;
        if (e < 0) return s;
        boolean arguments = f.is(k, "(");   // the last part is `(...)`, the parameters of a function type if an arrow follows
        while (f.is(e, ".") && (f.ident(e + 1) || f.is(e + 1, "(") && f.match[e + 1] > e)) {   // a.b.Type, Receiver.(Parameters)
            arguments = f.is(e + 1, "(");
            e = arguments ? f.match[e + 1] + 1 : typeParameters(e + 2);
        }
        if (arguments && f.is(e, "->")) return end(e + 1);
        while (f.is(e, "?")) e++;
        return f.is(e, "&") ? end(e + 1) : e;
    }

    /** The token after annotations and `suspend`. The arguments of an annotation follow its name without a space. */
    private int modifiers(int s) {
        int k = s;
        while (f.is(k, "@") && f.ident(k + 1)) {
            k += 2;
            while (f.is(k, ".") && f.ident(k + 1)) k += 2;
            if (f.is(k, "(") && f.t.get(k).start == f.t.get(k - 1).end && f.match[k] > k) k = f.match[k] + 1;
        }
        return f.word(k, "suspend") && (f.ident(k + 1) || f.is(k + 1, "(")) ? k + 1 : k;
    }
}
