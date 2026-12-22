package depviewer;

import java.util.*;

/** The types of the local names of a declaration, each up to the end of the block that declares it. */
final class KotlinScopes {

    private final KotlinDeclarations parser;
    private final KotlinDeclarations.Span span;
    private final KotlinTokens.KtFile f;
    private final Map<String, Integer> types = new HashMap<>();
    /** Where the blocks around the current token end, innermost first. */
    private final Deque<Integer> blocks = new ArrayDeque<>();
    /** The declared names, last first, each with what it hides: null for nothing. */
    private final Deque<Local> locals = new ArrayDeque<>();

    private record Local(String name, Integer hidden, int end) { }

    KotlinScopes(KotlinDeclarations parser, KotlinDeclarations.Span span) {
        this.parser = parser;
        this.span = span;
        this.f = span.f;
    }

    /** Moves to a token: the names of the blocks that end before it go, and what they hid is back. */
    void at(int i) {
        while (!blocks.isEmpty() && blocks.peek() <= i) blocks.pop();
        while (!locals.isEmpty() && locals.peek().end <= i) {
            Local l = locals.pop();
            if (l.hidden == null) types.remove(l.name); else types.put(l.name, l.hidden);
        }
        if (f.is(i, "{") && f.match[i] > i) blocks.push(f.match[i]);
    }

    Integer get(String name) { return types.get(name); }

    /** Declares the name at a token with its type, -1 for an unknown one. */
    void put(int i, int type) {
        String name = f.t.get(i).s;
        locals.push(new Local(name, types.put(name, type), end(i)));
    }

    /** Where the name declared at a token ends: with the body of its loop, `catch`, `when` or local function, else with its block. */
    private int end(int i) {
        int block = blocks.isEmpty() ? span.e : blocks.peek();
        int open = i - 1;
        while (open > span.s && !(f.match[open] > i)) open--;
        if (!f.is(open, "(")) return block;
        int body = f.match[open] + 1;
        if (localFunction(open)) {
            if (f.is(body, ":")) body = parser.typeEnd(f, body + 1, span.e);
            if (f.is(body, "=")) return Math.min(block, lineEnd(body + 1));
        } else if (!f.word(open - 1, "for") && !(f.word(open - 1, "catch") && f.is(open - 2, "}")) && !f.word(open - 1, "when")) return block;
        return Math.min(block, f.is(body, "{") && f.match[body] > body ? f.match[body] : lineEnd(body));
    }

    /** Whether a parenthesis opens the parameters of a function inside the declaration, not of the declaration itself. */
    private boolean localFunction(int open) {
        if (open - 1 == span.skip) return false;
        int k = open - 1;
        while (k > span.s && !f.word(k, "fun") && (f.ident(k) || f.is(k, ".") || f.is(k, "<") || f.is(k, ">") || f.is(k, ",") || f.is(k, "?"))) k--;
        return f.word(k, "fun");
    }

    /** The end of a body without braces, which starts at a token: of its statement, on as many lines as that takes. */
    private int lineEnd(int body) {
        int k = body;
        while (k < span.e && !f.is(k, ";") && (k == body || !f.t.get(k).first || goesOn(k))) {
            k = f.match[k] > k ? f.match[k] + 1 : k + 1;
        }
        return k;
    }

    /** What a statement goes on with on a new line. */
    private static final Set<String> LEADING = Set.of(".", "?:", "&&", "||", "else", "catch", "finally", "as");
    /** What a line cannot end a statement with. The sign of a call such as `a!!` or `n++` can. */
    private static final Set<String> TRAILING = Set.of(".", "?:", "&&", "||", "else", "as", "is", "in", "do", "try", "=", "+", "-",
            "*", "/", "%", "<", "<=", ">=", "==", "!=", "+=", "-=", "*=", "/=", "%=", "..", "->", "::", ":", "!", ",");

    /** Whether the first token of a line goes on with the statement of the line before. */
    private boolean goesOn(int k) {
        String next = f.t.get(k).s, last = f.t.get(k - 1).s;
        return LEADING.contains(next) || TRAILING.contains(last) || greater(k - 1) || header(k - 1) || infix(k - 1);
    }

    /** Whether a token is the sign of a comparison, not the end of type arguments: it stands apart. */
    private boolean greater(int k) { return f.is(k, ">") && f.t.get(k - 1).end < f.t.get(k).start; }

    /** Whether a token closes the parenthesis after an `if` or another keyword whose body follows. */
    private boolean header(int close) {
        int open = f.is(close, ")") ? f.match[close] : -1;
        return open > 0 && f.t.get(open - 1).ident && Set.of("if", "for", "while", "when", "catch").contains(f.t.get(open - 1).s);
    }

    /** Whether a token is a function between two values, such as `shl` in `1 shl 2`: a name after a value on its line. */
    private boolean infix(int k) {
        if (!f.ident(k) || f.t.get(k).first || f.t.get(k - 1).line != f.t.get(k).line) return false;
        KotlinTokens.Tok before = f.t.get(k - 1);
        if (f.is(k - 1, ")")) return !header(k - 1);
        return f.ident(k - 1) ? !f.is(k - 2, "@") : before.str != null || Set.of("0", "'", "]", "}", "!!").contains(before.s)
                || f.word(k - 1, "this") || f.word(k - 1, "true") || f.word(k - 1, "false") || f.word(k - 1, "null");
    }
}
