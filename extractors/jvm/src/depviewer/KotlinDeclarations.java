package depviewer;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import static depviewer.Model.*;

/** Kotlin declarations: reads the declarations of each file and remembers the spans KotlinScanner resolves. */
abstract class KotlinDeclarations extends KotlinTokens {

    /** Far below what the stack holds, so that such a file gives the same model on every run. */
    private static final int MAX_NESTING = 200;

    final List<Span> spans = new ArrayList<>();
    final List<Object[]> typeRefs = new ArrayList<>();     // {memberIdx, KtFile, start, end, types, isInit}
    final List<Object[]> superRefs = new ArrayList<>();    // {typeIdx, KtFile, headStart, headEnd, hasArgs, types}
    final List<Object[]> receivers = new ArrayList<>();    // {funIdx, KtFile, start, end, types}
    final Map<Integer, Integer> companion = new HashMap<>();
    final Map<Integer, String> filePkg = new HashMap<>();
    final Map<Integer, KtFile> fileOf = new HashMap<>();
    // lookup tables, built in resolveAll()
    final Map<Integer, Map<String, List<Integer>>> members = new HashMap<>();
    final Map<String, Map<String, List<Integer>>> topLevel = new HashMap<>();
    final Map<Integer, List<Integer>> supers = new HashMap<>();
    final Map<Integer, Integer> valueType = new HashMap<>();
    final Set<Integer> expected = new HashSet<>();         // the `expect` types
    Node last;   // declaration created by the most recent declare* call
    /** The files that were not read or not in full, with the reason: one error each (spec FR-119). */
    final Map<Path, String> bad = new LinkedHashMap<>();
    /** The modules of these files: each gets the cause (spec FR-148). */
    final Set<String> badModules = new LinkedHashSet<>();

    // ------------------------------------------------ declarations

    KtFile read(Path file, Root root) throws IOException {
        byte[] bytes = Files.readAllBytes(file);
        String src = new String(bytes, StandardCharsets.UTF_8);   // another encoding gives replacement characters
        if (!Arrays.equals(src.getBytes(StandardCharsets.UTF_8), bytes)) bad(root, file, "not valid UTF-8");
        List<Tok> toks = new ArrayList<>();
        ktLex(src, 0, src.length(), 1, toks);
        KtFile f = new KtFile(root, toks);
        f.name = file.getFileName().toString();
        f.path = relative(root, file);
        f.loc = (int) src.chars().filter(c -> c == '\n').count() + 1;
        f.start = header(f);
        if (f.facade == null) {
            String base = f.name.substring(0, f.name.length() - 3);
            f.facade = base.isEmpty() ? "Kt" : Character.toUpperCase(base.charAt(0)) + base.substring(1) + "Kt";
        }
        return f;
    }

    void bad(Root root, Path file, String why) {
        bad.putIfAbsent(file, relative(root, file) + ": " + why);
        badModules.add(root.module);
    }

    static String relative(Root root, Path file) { return root.projectDir.relativize(file).toString().replace('\\', '/'); }

    /** Runs a step on a file. One that the parser gives up on is an error of that file and stops no scan. */
    void attempt(KtFile f, Runnable step) {
        try {
            step.run();
        } catch (RuntimeException | StackOverflowError e) {
            bad(f.root, f.root.projectDir.resolve(f.path), notInFull(e));
        }
    }

    static String notInFull(Throwable e) { return "not read in full (" + e.getClass().getSimpleName() + ")"; }

    void declare(KtFile f) {
        Node fn = node("F:" + f.root.module + ":" + f.path, f.name, "file", packageNode(f.root.module, f.pkg));
        fn.kotlin = true;
        fn.path = f.path;
        fn.test = f.root.test;
        fn.place = f.root.place;
        fn.line = 1;
        fn.loc = f.loc;
        f.node = fn;
        filePkg.put(fn.idx, f.pkg);
        fileOf.put(fn.idx, f);
        String facade = qual(f.pkg, f.facade);   // Java sees top-level functions as FileKt.fn()
        byId.putIfAbsent("T:" + facade, fn);
        byId.putIfAbsent("T:" + Copies.prefix(f.root.place) + facade, fn);
        decls(f, f.start, f.t.size(), List.of(), fn);
    }

    /** The node of a declaration, which has an id of its own in each source set that declares it (spec FR-131). */
    Node declare(KtFile f, String id, String name, String kind, Node owner) {
        String top = owner.kind.equals("file") ? key(f, id) : null;
        String copy = top == null ? owner.copy : Copies.sets.contains(top) ? Copies.prefix(f.root.place) : "";
        Node n = node(id.substring(0, 2) + copy + id.substring(2), name, kind, owner.idx);
        n.copy = copy;
        n.copyOf = top;
        return n;
    }

    /** The name in Copies of a top-level declaration: a function or property goes without its file's facade. */
    static String key(KtFile f, String id) {
        return id.startsWith("T:") ? id.substring(2) : f.pkg + id.substring(id.indexOf('#'));
    }

    int header(KtFile f) {
        List<Tok> t = f.t;
        int i = 0;
        while (i < t.size()) {
            if (f.is(i, "@") && f.word(i + 1, "file") && f.is(i + 2, ":")) {
                if (f.word(i + 3, "JvmName") && f.is(i + 4, "(") && f.is(i + 5, "\"")) f.facade = t.get(i + 5).str;
                i = annotationEnd(f, i, t.size());
            } else if (f.word(i, "package")) {
                i = dotted(f, i + 1);
                f.pkg = lastDotted;
                if (f.is(i, ";")) i++;
            } else if (f.word(i, "import")) {
                int line = t.get(i).line, j = i + 1;
                StringBuilder sb = new StringBuilder();
                boolean star = false;
                while (j < t.size() && t.get(j).line == line && (t.get(j).ident || f.is(j, ".") || f.is(j, "*"))
                        && !(f.word(j, "as") && !f.is(j - 1, "."))) {
                    if (f.is(j, "*")) star = true; else sb.append(t.get(j).s);
                    j++;
                }
                String fq = sb.toString();
                if (star) f.starImports.add(fq.endsWith(".") ? fq.substring(0, fq.length() - 1) : fq);
                else if (!fq.isEmpty()) {
                    String alias = fq.substring(fq.lastIndexOf('.') + 1);
                    if (f.word(j, "as") && j + 1 < t.size()) { alias = t.get(j + 1).s; j += 2; }
                    f.imports.put(alias, fq);
                }
                i = f.is(j, ";") ? j + 1 : j;
            } else break;
        }
        return i;
    }

    void span(KtFile f, Node from, int s, int e, List<Integer> types, int kind) {
        if (from != null && s < e) spans.add(new Span(f, from.idx, s, e, types, kind));
    }

    List<Integer> plus(List<Integer> types, int t) {
        List<Integer> l = new ArrayList<>(types);
        l.add(t);
        return l;
    }

    String ownerQ(KtFile f, Node owner) { return owner.kind.equals("file") ? qual(f.pkg, f.facade) : owner.q; }

    void mods(Node n, Set<String> mods, KtFile f) {
        n.vis = mods.contains("private") ? "-" : mods.contains("protected") ? "#" : mods.contains("internal") ? "~" : "+";
        n.test = f.root.test;
    }

    void place(Node n, KtFile f, int s, int e) {
        n.line = f.t.get(s).line;
        n.loc = f.t.get(Math.max(s, Math.min(e, f.t.size()) - 1)).line - n.line + 1;
    }

    void decls(KtFile f, int s, int e, List<Integer> types, Node owner) {
        int i = s;
        while (i < e) {
            int start = i;
            Set<String> mods = new HashSet<>();
            List<int[]> anns = new ArrayList<>();
            while (i < e) {
                if (f.is(i, "@")) { int a = annotationEnd(f, i, e); anns.add(new int[]{i, a}); i = a; continue; }
                if (f.t.get(i).ident && KT_MODS.contains(f.t.get(i).s) && i + 1 < e && (f.t.get(i + 1).ident || f.is(i + 1, "@"))) {
                    mods.add(f.t.get(i).s);
                    i++;
                    continue;
                }
                break;
            }
            if (i >= e) { for (int[] a : anns) span(f, owner, a[0], a[1], types, -1); break; }
            last = null;
            String w = f.t.get(i).ident ? f.t.get(i).s : "";
            switch (w) {
                case "class": case "interface": i = declareClass(f, i, e, types, owner, mods, w); break;
                case "object": i = declareClass(f, i, e, types, owner, mods, w); break;
                case "fun":
                    i = f.word(i + 1, "interface") ? declareClass(f, i + 1, e, types, owner, mods, "interface")
                            : declareFun(f, i, e, types, owner, mods);
                    break;
                case "val": case "var": i = declareProp(f, i, e, types, owner, mods); break;
                case "constructor": i = declareCtor(f, i, e, types, owner, mods); break;
                case "typealias": i = declareAlias(f, i, e, types, owner, mods); break;
                case "init":
                    if (f.is(i + 1, "{")) {
                        int c = f.close(i + 1, e);
                        span(f, owner, i + 1, c + 1, types, -1);
                        i = c + 1;
                    } else i++;
                    break;
                default:
                    if (f.is(i, "{") || f.is(i, "(")) i = f.close(i, e) + 1;   // stray block: skip
                    else i++;
            }
            Node target = last != null ? last : owner;
            for (int[] a : anns) span(f, target, a[0], a[1], types, -1);
            if (i <= start) i = start + 1;
        }
    }

    int declareClass(KtFile f, int i, int e, List<Integer> types, Node owner, Set<String> mods, String kw) {
        int k = i + 1;
        String name;
        if (f.ident(k)) name = f.t.get(k++).s;
        else if (kw.equals("object") && mods.contains("companion")) name = "Companion";
        else return k;
        if (types.size() >= MAX_NESTING) throw new IllegalStateException("classes nested too deep");
        String q = owner.kind.equals("file") ? qual(f.pkg, name) : owner.q + "." + name;
        String kind = kw.equals("interface") ? "interface" : kw.equals("object") ? "object"
                : mods.contains("enum") ? "enum" : mods.contains("annotation") ? "annotation" : "class";
        Node n = declare(f, "T:" + q, name, kind, owner);
        n.kotlin = true;
        n.q = q;
        n.simple = name;
        mods(n, mods, f);
        n.isStatic = kind.equals("object");
        place(n, f, i, k);   // for a body that is not read in full
        if (mods.contains("expect")) expected.add(n.idx);
        if (mods.contains("companion") && !owner.kind.equals("file")) companion.put(owner.idx, n.idx);
        List<Integer> inner = plus(types, n.idx);
        if (f.is(k, "<")) { int g = angleEnd(f, k, e); if (g > 0) { span(f, n, k, g + 1, inner, -1); k = g + 1; } }
        // primary constructor
        int c = k;
        while (c < e && (f.is(c, "@") || (f.t.get(c).ident && KT_MODS.contains(f.t.get(c).s)))) c = f.is(c, "@") ? annotationEnd(f, c, e) : c + 1;
        if (f.word(c, "constructor")) c++;
        if (f.is(c, "(")) {
            int close = f.close(c, e);
            primaryCtor(f, n, k, c, close, inner);
            k = close + 1;
        }
        // supertypes
        if (f.is(k, ":")) {
            k++;
            while (k < e) {
                int head = k;
                k = dotted(f, k);
                if (k == head) break;
                int headEnd = k;
                int restStart = k;
                if (f.is(k, "<")) { int g = angleEnd(f, k, e); if (g > 0) k = g + 1; }
                boolean args = false;
                if (f.is(k, "(")) { args = true; k = f.close(k, e) + 1; }
                if (f.word(k, "by")) k = declEndSupers(f, k + 1, e);
                superRefs.add(new Object[]{n.idx, f, head, headEnd, args, inner});
                span(f, n, restStart, k, inner, -1);
                if (f.is(k, ",")) k++; else break;
            }
        }
        if (f.word(k, "where")) { int w = k; while (k < e && !f.is(k, "{") && !(k > w && f.t.get(k).first && declStart(f, k, e))) k++; span(f, n, w, k, inner, -1); }
        if (f.is(k, "{")) {
            int close = f.close(k, e);
            int body = k + 1;
            if (kind.equals("enum")) body = enumEntries(f, n, body, close, inner);
            decls(f, body, close, inner, n);
            place(n, f, i, close + 1);
            last = n;
            return close + 1;
        }
        place(n, f, i, k);
        last = n;
        return k;
    }

    void primaryCtor(KtFile f, Node type, int s, int open, int close, List<Integer> inner) {
        List<int[]> ps = params(f, open, close);
        Node ctor = declare(f, "M:" + type.q + "#<init>(" + signature(f, ps, false) + ")",
                type.name + "(" + signature(f, ps, true) + ")", "ctor", type);
        ctor.simple = "<init>";
        ctor.q = type.q + "." + ctor.name;
        ctor.vis = "+";
        ctor.test = f.root.test;
        place(ctor, f, open, close + 1);
        for (int[] r : ps) {
            int[] p = param(f, r);
            if (p[4] == 1 && f.ident(p[0])) {
                String name = f.t.get(p[0]).s;
                Node fld = declare(f, "M:" + type.q + "#" + name, name, "field", type);
                fld.simple = name;
                fld.q = type.q + "." + name;
                fld.vis = p[5] == 1 ? "-" : "+";
                fld.test = f.root.test;
                place(fld, f, r[0], r[1]);
                if (p[1] > 0) { span(f, fld, p[1], p[2], inner, -1); typeRefs.add(new Object[]{fld.idx, f, p[1], p[2], inner, false}); }
                if (p[3] > 0) span(f, ctor, p[3], r[1], inner, -1);
            } else span(f, ctor, r[0], r[1], inner, -1);
        }
        span(f, ctor, s, open, inner, -1);   // annotations / visibility of the constructor
    }

    int enumEntries(KtFile f, Node type, int s, int close, List<Integer> inner) {
        int i = s;
        while (i < close) {
            while (f.is(i, "@")) i = annotationEnd(f, i, close);
            if (f.is(i, ";")) return i + 1;
            if (!f.ident(i) || declStart(f, i, close)) return i;
            String name = f.t.get(i).s;
            Node c = declare(f, "M:" + type.q + "#" + name, name, "enumconst", type);
            c.simple = name;
            c.q = type.q + "." + name;
            c.vis = "+";
            c.isStatic = true;
            c.test = f.root.test;
            valueType.put(c.idx, type.idx);
            int k = i + 1;
            if (f.is(k, "(")) { int cl = f.close(k, close); span(f, c, k, cl + 1, inner, -1); k = cl + 1; }
            if (f.is(k, "{")) { int cl = f.close(k, close); span(f, c, k, cl + 1, inner, -1); k = cl + 1; }
            place(c, f, i, k);
            if (f.is(k, ",")) i = k + 1;
            else if (f.is(k, ";")) return k + 1;
            else return k;
        }
        return i;
    }

    int declareFun(KtFile f, int i, int e, List<Integer> types, Node owner, Set<String> mods) {
        int k = i + 1;
        if (f.is(k, "<")) { int g = angleEnd(f, k, e); if (g > 0) k = g + 1; }
        int j = k, recvEnd = -1;
        while (j < e && !f.is(j, "(") && j < k + 60) {
            if (f.is(j, "<")) { int g = angleEnd(f, j, e); if (g < 0) break; j = g + 1; continue; }
            if (f.is(j, ".")) recvEnd = j;
            j++;
        }
        if (!f.is(j, "(") || !f.t.get(j - 1).ident) return j;
        String name = f.t.get(j - 1).s;
        int open = j, close = f.close(open, e);
        List<int[]> ps = params(f, open, close);
        int k2 = close + 1, retStart = -1, retEnd = -1;
        if (f.is(k2, ":")) { retStart = k2 + 1; retEnd = typeEnd(f, retStart, e); k2 = retEnd; }
        if (f.word(k2, "where")) { while (k2 < e && !f.is(k2, "{") && !f.is(k2, "=") && !(f.t.get(k2).first && declStart(f, k2, e))) k2++; }
        int end;
        boolean exprBody = false;
        if (f.is(k2, "{")) end = f.close(k2, e) + 1;
        else if (f.is(k2, "=")) { end = declEnd(f, k2 + 1, e); exprBody = true; }
        else end = k2;
        String recv = recvEnd > 0 ? typeText(f, k, recvEnd, false) + "." : "";
        String recvSimple = recvEnd > 0 ? typeText(f, k, recvEnd, true) + "." : "";
        String oq = ownerQ(f, owner);
        Node m = declare(f, "M:" + oq + "#" + recv + name + "(" + signature(f, ps, false) + ")",
                recvSimple + name + "(" + signature(f, ps, true) + ")", "method", owner);
        m.simple = name;
        m.q = oq + "." + m.name;
        mods(m, mods, f);
        m.isStatic = owner.kind.equals("object") || owner.kind.equals("file");
        place(m, f, i, end);
        span(f, m, i, end, types, -1);
        Span named = spans.isEmpty() ? null : spans.get(spans.size() - 1);
        if (named != null && named.from == m.idx) named.skip = j - 1;   // the name is no call of another overload
        if (retStart > 0) typeRefs.add(new Object[]{m.idx, f, retStart, retEnd, types, false});
        else if (exprBody) typeRefs.add(new Object[]{m.idx, f, k2 + 1, end, types, true});
        if (recvEnd > 0) receivers.add(new Object[]{m.idx, f, k, recvEnd, types});
        last = m;
        return end;
    }

    int declareProp(KtFile f, int i, int e, List<Integer> types, Node owner, Set<String> mods) {
        int k = i + 1;
        if (f.is(k, "<")) { int g = angleEnd(f, k, e); if (g > 0) k = g + 1; }
        if (f.is(k, "(")) return declEnd(f, k, e);   // destructuring declaration
        int recvStart = k, recvEnd = -1;
        while (f.ident(k) && f.is(k + 1, ".") && f.ident(k + 2)) { recvEnd = k + 1; k += 2; }
        if (k >= f.t.size() || !f.t.get(k).ident) return k;
        String name = f.t.get(k).s;
        k++;
        int ts = -1, te = -1;
        if (f.is(k, ":")) { ts = k + 1; te = typeEnd(f, ts, e); k = te; }
        // without an initialiser or accessor it ends here, as a declaration on the next line is the next one
        int end = k < e && f.t.get(k).first && declStart(f, k, e) ? k : declEnd(f, f.word(k, "by") ? k + 1 : k, e);
        String recv = recvEnd > 0 ? typeText(f, recvStart, recvEnd, true) + "." : "";
        String oq = ownerQ(f, owner);
        Node p = declare(f, "M:" + oq + "#" + recv + name, recv + name, "field", owner);
        p.simple = name;
        p.q = oq + "." + p.name;
        mods(p, mods, f);
        p.isStatic = mods.contains("const") || owner.kind.equals("object") || owner.kind.equals("file");
        place(p, f, i, end);
        span(f, p, i, end, types, -1);
        if (ts > 0) typeRefs.add(new Object[]{p.idx, f, ts, te, types, false});
        else if (f.is(k, "=") || f.word(k, "by")) typeRefs.add(new Object[]{p.idx, f, k + 1, end, types, true});
        if (recvEnd > 0) receivers.add(new Object[]{p.idx, f, recvStart, recvEnd, types});
        last = p;
        return end;
    }

    int declareCtor(KtFile f, int i, int e, List<Integer> types, Node owner, Set<String> mods) {
        int k = i + 1;
        if (!f.is(k, "(") || owner.kind.equals("file")) return k;
        int close = f.close(k, e);
        List<int[]> ps = params(f, k, close);
        int end = close + 1;
        if (f.is(end, ":") && end + 1 < f.t.size() && f.t.get(end + 1).ident && f.is(end + 2, "(")) end = f.close(end + 2, e) + 1;
        if (f.is(end, "{")) end = f.close(end, e) + 1;
        Node c = declare(f, "M:" + owner.q + "#<init>(" + signature(f, ps, false) + ")",
                owner.name + "(" + signature(f, ps, true) + ")", "ctor", owner);
        c.simple = "<init>";
        c.q = owner.q + "." + c.name;
        mods(c, mods, f);
        place(c, f, i, end);
        span(f, c, i, end, types, -1);
        last = c;
        return end;
    }

    int declareAlias(KtFile f, int i, int e, List<Integer> types, Node owner, Set<String> mods) {
        if (!f.ident(i + 1)) return i + 1;
        String name = f.t.get(i + 1).s;
        int k = i + 2;
        if (f.is(k, "<")) { int g = angleEnd(f, k, e); if (g > 0) k = g + 1; }
        int end = f.is(k, "=") ? declEnd(f, k + 1, e) : k;
        String q = owner.kind.equals("file") ? qual(f.pkg, name) : owner.q + "." + name;
        Node a = declare(f, "T:" + q, name, "typealias", owner);
        a.kotlin = true;
        a.q = q;
        a.simple = name;
        mods(a, mods, f);
        place(a, f, i, end);
        if (f.is(k, "=")) {
            span(f, a, k + 1, end, types, -1);
            typeRefs.add(new Object[]{a.idx, f, k + 1, end, types, false});
        }
        last = a;
        return end;
    }
}
