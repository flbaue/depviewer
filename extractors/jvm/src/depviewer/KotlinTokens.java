package depviewer;

import java.util.*;
import static depviewer.Model.*;

/** Kotlin tokens: the lexer, a parsed file and the token helpers of KotlinScanner (spec/wiki/functional-requirements/FR-004-analyse-kotlin-by-name.md). */
abstract class KotlinTokens {

    //
    // A lightweight reader for Kotlin sources (no Kotlin compiler needed). It is deliberately
    // simpler than javac:
    //  1. lex the file (comments, strings with ${templates}, `backticked` names),
    //  2. declare()  : read declarations - classes, objects, companions, enums, constructors,
    //                  functions (incl. extensions), properties, type aliases - and remember the
    //                  token spans that belong to each of them,
    //  3. resolveAll(): after all Java and Kotlin declarations are known, resolve the names in
    //                  each span: types via enclosing classes, imports, same package, star imports
    //                  and a list of Kotlin built-ins; members via the receiver's declared type
    //                  (variables, parameters, properties, call results), falling back to a unique
    //                  match among the types the declaration uses.
    // Anything it cannot resolve is ignored rather than guessed.

    static final Set<String> KT_HARD = Set.of("as", "break", "class", "continue", "do", "else", "false", "for", "fun",
            "if", "in", "interface", "is", "null", "object", "package", "return", "super", "this", "throw", "true", "try",
            "typealias", "typeof", "val", "var", "when", "while");
    static final Set<String> KT_MODS = Set.of("public", "private", "protected", "internal", "open", "final", "abstract",
            "sealed", "data", "enum", "annotation", "inner", "value", "inline", "override", "lateinit", "const", "suspend",
            "tailrec", "operator", "infix", "external", "companion", "expect", "actual", "vararg", "noinline",
            "crossinline", "reified");
    static final Set<String> KT_DECL = Set.of("fun", "val", "var", "class", "interface", "object", "typealias",
            "constructor", "init");
    static final Map<String, String> KT_BUILTINS = new HashMap<>();
    static {
        for (String s : ("Any Unit Nothing String Int Long Short Byte Double Float Boolean Char Number Array IntArray LongArray "
                + "DoubleArray FloatArray BooleanArray CharArray ByteArray Pair Triple Comparable Throwable Exception Error "
                + "RuntimeException IllegalArgumentException IllegalStateException UnsupportedOperationException "
                + "NullPointerException IndexOutOfBoundsException NoSuchElementException ArithmeticException Lazy Result "
                + "Enum Annotation Deprecated Suppress Function").split(" ")) KT_BUILTINS.put(s, "kotlin");
        for (String s : ("List MutableList Set MutableSet Map MutableMap Collection MutableCollection Iterable Iterator "
                + "ArrayList HashMap HashSet LinkedHashMap LinkedHashSet").split(" ")) KT_BUILTINS.put(s, "kotlin.collections");
        KT_BUILTINS.put("Sequence", "kotlin.sequences");
        for (String s : "Regex StringBuilder".split(" ")) KT_BUILTINS.put(s, "kotlin.text");
        for (String s : "JvmStatic JvmField JvmOverloads JvmName Throws".split(" ")) KT_BUILTINS.put(s, "kotlin.jvm");
    }

    static final class Tok {
        final String s;
        final int line, start, end;
        final boolean ident;
        boolean first;   // first token on its line
        String str;      // content of a string literal token

        Tok(String s, int line, int start, int end, boolean ident) {
            this.s = s; this.line = line; this.start = start; this.end = end; this.ident = ident;
        }
    }

    static final Set<String> KT_OPS = Set.of("?.", "::", "->", "..", "!!", "==", "!=", "<=", ">=", "&&", "||", "+=",
            "-=", "*=", "/=", "%=", "?:", "++", "--");

    static int ktLex(String s, int from, int to, int line, List<Tok> out) {
        int i = from;
        while (i < to) {
            char c = s.charAt(i);
            if (c == '\n') { line++; i++; continue; }
            if (Character.isWhitespace(c)) { i++; continue; }
            if (c == '/' && i + 1 < to && s.charAt(i + 1) == '/') { while (i < to && s.charAt(i) != '\n') i++; continue; }
            if (c == '/' && i + 1 < to && s.charAt(i + 1) == '*') {
                int depth = 1;
                i += 2;
                while (i < to && depth > 0) {
                    if (s.startsWith("/*", i)) { depth++; i += 2; }
                    else if (s.startsWith("*/", i)) { depth--; i += 2; }
                    else { if (s.charAt(i) == '\n') line++; i++; }
                }
                continue;
            }
            if (c == '"') {
                int startLine = line, start = i;
                boolean raw = s.startsWith("\"\"\"", i);
                i += raw ? 3 : 1;
                StringBuilder text = new StringBuilder();
                while (i < to) {
                    char d = s.charAt(i);
                    if (raw ? s.startsWith("\"\"\"", i) : d == '"') {
                        i += raw ? 3 : 1;
                        if (raw) while (i < to && s.charAt(i) == '"') i++;
                        break;
                    }
                    if (!raw && d == '\\') { if (i + 1 < to) text.append(s.charAt(i + 1)); i += 2; continue; }
                    if (d == '\n') line++;
                    if (d == '$' && i + 1 < to) {
                        char e = s.charAt(i + 1);
                        if (e == '{') {
                            int j = i + 2, depth = 1;
                            while (j < to) {
                                char f = s.charAt(j);
                                if (f == '{') depth++;
                                else if (f == '}' && --depth == 0) break;
                                j++;
                            }
                            line = ktLex(s, i + 2, Math.min(j, to), line, out);
                            i = j + 1;
                            continue;
                        }
                        if (Character.isJavaIdentifierStart(e)) {
                            int j = i + 1;
                            while (j < to && Character.isJavaIdentifierPart(s.charAt(j))) j++;
                            out.add(new Tok(s.substring(i + 1, j), line, i + 1, j, true));
                            i = j;
                            continue;
                        }
                    }
                    text.append(d);
                    i++;
                }
                Tok t = new Tok("\"", startLine, start, i, false);
                t.str = text.toString();
                out.add(t);
                continue;
            }
            if (c == '\'') {
                int start = i;
                i++;
                if (i < to && s.charAt(i) == '\\') i += 2; else i++;
                while (i < to && s.charAt(i) != '\'' && s.charAt(i) != '\n') i++;
                i++;
                out.add(new Tok("'", line, start, i, false));
                continue;
            }
            if (c == '`') {
                int j = s.indexOf('`', i + 1);
                if (j < 0 || j > to) j = to;
                out.add(new Tok(s.substring(i + 1, j), line, i, j + 1, true));
                i = j + 1;
                continue;
            }
            if (Character.isJavaIdentifierStart(c)) {
                int j = i + 1;
                while (j < to && Character.isJavaIdentifierPart(s.charAt(j))) j++;
                out.add(new Tok(s.substring(i, j), line, i, j, true));
                i = j;
                continue;
            }
            if (Character.isDigit(c)) {
                int j = i + 1;
                while (j < to && (Character.isLetterOrDigit(s.charAt(j)) || s.charAt(j) == '_'
                        || (s.charAt(j) == '.' && j + 1 < to && Character.isDigit(s.charAt(j + 1))))) j++;
                out.add(new Tok("0", line, i, j, false));
                i = j;
                continue;
            }
            String op = i + 1 < to ? s.substring(i, i + 2) : "";
            if (KT_OPS.contains(op)) {
                out.add(new Tok(op.equals("?.") ? "." : op, line, i, i + 2, false));
                i += 2;
                continue;
            }
            out.add(new Tok(String.valueOf(c), line, i, i + 1, false));
            i++;
        }
        return line;
    }

    /** One parsed .kt file. */
    final class KtFile {
        final Root root;
        final List<Tok> t;
        final int[] match;
        final Map<String, String> imports = new HashMap<>();   // simple name or alias -> qualified name
        final List<String> starImports = new ArrayList<>();
        String name, path, pkg = "", facade;
        int start, loc;   // the token after the imports, and the file's lines
        Node node;
        private KotlinTypePositions types;

        KotlinTypePositions typePositions(KotlinTokens parser) {
            if (types == null) types = new KotlinTypePositions(parser, this);
            return types;
        }

        KtFile(Root root, List<Tok> t) {
            this.root = root;
            this.t = t;
            match = new int[t.size()];
            Arrays.fill(match, -1);
            Deque<Integer> stack = new ArrayDeque<>();
            for (int i = 0; i < t.size(); i++) {
                String s = t.get(i).s;
                if (s.equals("(") || s.equals("[") || s.equals("{")) stack.push(i);
                else if (s.equals(")") || s.equals("]") || s.equals("}")) {
                    String open = s.equals(")") ? "(" : s.equals("]") ? "[" : "{";
                    if (!stack.isEmpty() && t.get(stack.peek()).s.equals(open)) {
                        int o = stack.pop();
                        match[o] = i;
                        match[i] = o;
                    }
                }
                t.get(i).first = i == 0 || t.get(i - 1).line != t.get(i).line;
            }
        }

        boolean is(int i, String s) { return i >= 0 && i < t.size() && t.get(i).s.equals(s) && !t.get(i).s.isEmpty(); }
        boolean word(int i, String s) { return is(i, s) && t.get(i).ident; }
        boolean ident(int i) { return i >= 0 && i < t.size() && t.get(i).ident && !KT_HARD.contains(t.get(i).s); }
        int close(int open, int limit) { int m = match[open]; return m > open ? m : limit - 1; }
    }

    /** A token range whose names are resolved as dependencies of `from`. */
    static final class Span {
        final KtFile f;
        final int from, s, e, kind;       // kind: forced edge kind for type references, or -1
        final List<Integer> types;        // enclosing types, outermost first
        int skip = -1;                    // a token that is no reference: a function's own name

        Span(KtFile f, int from, int s, int e, List<Integer> types, int kind) {
            this.f = f; this.from = from; this.s = s; this.e = e; this.types = types; this.kind = kind;
        }
    }

    String lastDotted = "";

    /** Reads a dotted name starting at i (a.b.c); returns the index after it, text in lastDotted. */
    int dotted(KtFile f, int i) {
        StringBuilder sb = new StringBuilder();
        while (i < f.t.size() && f.t.get(i).ident) {
            sb.append(f.t.get(i).s);
            if (f.is(i + 1, ".") && i + 2 < f.t.size() && f.t.get(i + 2).ident) { sb.append('.'); i += 2; }
            else { i++; break; }
        }
        lastDotted = sb.toString();
        return i;
    }

    int annotationEnd(KtFile f, int i, int e) {
        int k = i + 1;
        if (f.is(k, "[")) return f.close(k, e) + 1;
        if (f.ident(k) && f.is(k + 1, ":")) k += 2;   // use-site target, e.g. @field:Ann
        k = dotted(f, k);
        if (f.is(k, "<")) { int g = angleEnd(f, k, e); if (g > 0) k = g + 1; }
        if (f.is(k, "(") && f.t.get(k).start == f.t.get(k - 1).end) k = f.close(k, e) + 1;
        return Math.max(k, i + 1);
    }

    /** Matching '>' for a '<' at i in a type context, or -1. */
    int angleEnd(KtFile f, int i, int e) {
        int depth = 0;
        for (int k = i; k < e && k < i + 200; k++) {
            String s = f.t.get(k).s;
            if (s.equals("<")) depth++;
            else if (s.equals(">")) { if (--depth == 0) return k; }
            else if (s.equals("(")) { k = f.close(k, e); continue; }
            else if (!(f.t.get(k).ident || s.equals(".") || s.equals(",") || s.equals("?") || s.equals("*")
                    || s.equals(":") || s.equals("->") || s.equals("@") || s.equals(")"))) return -1;
        }
        return -1;
    }

    boolean declStart(KtFile f, int i, int e) {
        int j = i;
        while (j < e) {
            if (f.is(j, "@")) { j = annotationEnd(f, j, e); continue; }
            if (f.t.get(j).ident && KT_MODS.contains(f.t.get(j).s)) { j++; continue; }
            break;
        }
        if (j >= e || !f.t.get(j).ident) return false;
        String w = f.t.get(j).s;
        if (w.equals("init")) return f.is(j + 1, "{");
        if (w.equals("constructor")) return f.is(j + 1, "(");
        return KT_DECL.contains(w);
    }

    /** End of an expression body / initializer starting at s: next declaration on a new line, ';' or e. What follows a `=` is a value, also after annotations. */
    int declEnd(KtFile f, int s, int e) {
        int i = s, value = s;
        while (i < e) {
            if (i > s && f.is(i - 1, "=")) value = i;
            if (i == value && f.is(i, "@")) { i = value = annotationEnd(f, i, e); continue; }
            if (i > value && f.t.get(i).first && declStart(f, i, e)) return i;
            if (f.is(i, ";")) return i;
            String c = f.t.get(i).s;
            if ((c.equals("(") || c.equals("[") || c.equals("{")) && f.match[i] > i) { i = f.match[i] + 1; continue; }
            if (c.equals("}") || c.equals(")") || c.equals("]")) return i;   // closes an enclosing scope
            i++;
        }
        return e;
    }

    /** End of a type starting at s (stops at = { , ) by where ; or a new line). */
    int typeEnd(KtFile f, int s, int e) {
        int i = s, angle = 0;
        while (i < e) {
            String c = f.t.get(i).s;
            if (i > s && f.t.get(i).first && angle == 0 && !c.equals(".") && !c.equals("->")) return i;
            if (c.equals("<")) angle++;
            else if (c.equals(">")) { if (angle == 0) return i; angle--; }
            else if (c.equals("(") && f.match[i] > i) { i = f.match[i] + 1; continue; }
            else if (angle == 0 && (c.equals("=") || c.equals("{") || c.equals(",") || c.equals(")") || c.equals(";")
                    || (f.t.get(i).ident && (c.equals("where") || c.equals("by"))))) return i;
            i++;
        }
        return e;
    }

    int declEndSupers(KtFile f, int s, int e) {
        int i = s;
        while (i < e && !f.is(i, ",") && !f.is(i, "{") && !(i > s && f.t.get(i).first && declStart(f, i, e))) {
            if (f.is(i, "(") || f.is(i, "[")) i = f.close(i, e);
            i++;
        }
        return i;
    }

    /** Splits a parenthesised parameter list into parameter ranges. */
    List<int[]> params(KtFile f, int open, int close) {
        List<int[]> out = new ArrayList<>();
        int s = open + 1, angle = 0;
        for (int i = open + 1; i < close; i++) {
            String c = f.t.get(i).s;
            if ((c.equals("(") || c.equals("[") || c.equals("{")) && f.match[i] > i) { i = f.match[i]; continue; }
            if (c.equals("<") && i > 0 && f.t.get(i - 1).ident) angle++;
            else if (c.equals(">") && angle > 0) angle--;
            else if (c.equals(",") && angle == 0) { if (i > s) out.add(new int[]{s, i}); s = i + 1; }
        }
        if (close > s) out.add(new int[]{s, close});
        return out;
    }

    /** For a parameter range: {nameIdx, typeStart, typeEnd, defaultStart, isProperty(0/1), modsStart} */
    int[] param(KtFile f, int[] r) {
        int i = r[0];
        boolean prop = false;
        Set<String> mods = new HashSet<>();
        while (i < r[1]) {
            if (f.is(i, "@")) { i = annotationEnd(f, i, r[1]); continue; }
            String w = f.t.get(i).s;
            if (f.t.get(i).ident && (w.equals("val") || w.equals("var"))) { prop = true; i++; continue; }
            if (f.t.get(i).ident && KT_MODS.contains(w) && i + 1 < r[1] && f.t.get(i + 1).ident) { mods.add(w); i++; continue; }
            break;
        }
        int name = i, ts = -1, te = -1, def = -1;
        if (f.is(i + 1, ":")) { ts = i + 2; te = typeEnd(f, ts, r[1]); }
        int k = te > 0 ? te : i + 1;
        if (f.is(k, "=")) def = k + 1;
        return new int[]{name, ts, te, def, prop ? 1 : 0, mods.contains("private") ? 1 : 0};
    }

    String typeText(KtFile f, int s, int e, boolean simple) {
        StringBuilder sb = new StringBuilder();
        for (int i = s; i >= 0 && i < e; i++) sb.append(f.t.get(i).s);
        String t = sb.toString();
        return simple ? QUALIFIED.matcher(t).replaceAll("$1") : t;
    }

    String signature(KtFile f, List<int[]> ps, boolean simple) {
        StringBuilder sb = new StringBuilder();
        for (int[] r : ps) {
            int[] p = param(f, r);
            if (sb.length() > 0) sb.append(simple ? ", " : ",");
            sb.append(p[1] > 0 ? typeText(f, p[1], p[2], simple) : "?");
        }
        return sb.toString();
    }
}
