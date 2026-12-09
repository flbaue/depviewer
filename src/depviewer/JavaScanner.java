package depviewer;

import com.sun.source.tree.*;
import com.sun.source.util.*;

import javax.lang.model.element.*;
import javax.lang.model.type.TypeKind;
import javax.lang.model.util.Elements;
import javax.lang.model.util.Types;
import javax.tools.*;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import java.util.stream.Collectors;
import static depviewer.JvmExtractor.*;
import static depviewer.Model.*;

/** Java: parsed and attributed by the JDK compiler (javac Trees API), so references are resolved exactly. */
final class JavaScanner {

    /** Name and version of this built-in extractor in the provenance (spec FR-011). */
    static final String EXTRACTOR = "depviewer-java", VERSION = "1.0.0";

    /** A reference recorded during the scan, resolved once all declarations are known. */
    static final class Raw {
        final int from, kind, line;
        final String memberKey;
        final Target type;
        List<String> guesses;   // for unresolvable types: qualified names suggested by the file's imports
        List<String> tail;      // ...and the member chain after the type name (NotificationService.INSTANCE.register)

        Raw(int from, String memberKey, Target type, int kind, int line) {
            this.from = from; this.memberKey = memberKey; this.type = type; this.kind = kind; this.line = line;
        }
    }

    /**
     * The type a reference points to, taken from javac while its run is alive: the id of a project type,
     * else the external it is, or the name javac could not resolve.
     */
    static final class Target {
        String pkg, q, simple, kind;
        /** The type's id, then those of the types it is nested in: a nested class a processor generates has no node. */
        final List<String> ids = new ArrayList<>();
        boolean error;
    }

    final List<Raw> raws = new ArrayList<>();
    Trees trees;
    Elements elements;
    Types types;

    /** The module whose copy a javac run compiles, for each class declared in several modules (spec FR-099). */
    Map<String, List<String>> dups = Map.of();
    String runModule;
    /** --trust-project: javac runs the annotation processors on the classpath (spec FR-105). */
    boolean trust;

    void scan(Map<Path, Root> rootOfFile, List<Root> roots, String cp, int[] errors, List<String> firstErrors) throws IOException {
        JavaCompiler jc = ToolProvider.getSystemJavaCompiler();
        if (jc == null) throw new Failed("no Java compiler available - run with a JDK, not a JRE");
        List<String> opts = new ArrayList<>(List.of("-encoding", "UTF-8", "-nowarn", "-Xlint:none",
                "-Xmaxerrs", "1000000", "-XDshould-stop.ifError=FLOW", "-XDshould-stop.ifNoError=FLOW"));
        String classpath = buildClasspath(cp, roots);
        if (!classpath.isEmpty()) { opts.add("-classpath"); opts.add(classpath); }
        // Annotation processors run code of the project: only with --trust-project (spec FR-105, CON-014).
        // Named as the processor path, as JDK 23 and later no longer look for them on the classpath.
        // Without a classpath there is nothing to run, and javac would look in the current folder.
        if (!trust || classpath.isEmpty()) {
            opts.add(0, "-proc:none");
            compile(jc, opts, rootOfFile, errors, firstErrors);
            return;
        }
        opts.add("-processorpath");
        opts.add(classpath);
        // What processors write goes to a temporary folder, not to the project or the current folder.
        Path out = Files.createTempDirectory("depviewer-javac");
        generated = out.toRealPath();
        try {
            opts.addAll(List.of("-s", Files.createDirectory(out.resolve("src")).toString(),
                    "-d", Files.createDirectory(out.resolve("classes")).toString()));
            compile(jc, opts, rootOfFile, errors, firstErrors);
        } finally {
            try (var walk = Files.walk(out)) {
                walk.sorted(Comparator.reverseOrder()).forEach(f -> f.toFile().delete());
            }
        }
    }

    /** Compiles the files, in groups where modules declare the same class, and scans their trees. */
    void compile(JavaCompiler jc, List<String> opts, Map<Path, Root> rootOfFile, int[] errors, List<String> firstErrors) throws IOException {
        JavaGroups.Diags diags = new JavaGroups.Diags();
        JavacTask task = JavaGroups.task(jc, diags, opts, rootOfFile.keySet());
        List<CompilationUnitTree> units = new ArrayList<>();
        for (CompilationUnitTree u : task.parse()) units.add(u);
        dups = JavaGroups.duplicates(units, rootOfFile);
        ambiguous.addAll(dups.keySet());
        if (dups.isEmpty()) {
            JavaGroups.analyze(task);
            diags.count(null, true, errors, firstErrors);
            scanUnits(units, task, null, null, rootOfFile);
            return;
        }
        // One group at a time, each scanned right after its javac run and then let go, so that only
        // one run is in memory. The model then lists the groups' files in turn.
        boolean first = true;
        for (JavaGroups.Group g : JavaGroups.groups(units, rootOfFile, dups)) {
            JavaGroups.Diags gd = new JavaGroups.Diags();
            JavacTask gt = JavaGroups.task(jc, gd, opts, g.files);
            List<CompilationUnitTree> own = new ArrayList<>();
            for (CompilationUnitTree u : gt.parse()) own.add(u);
            JavaGroups.analyze(gt);
            gd.count(g.scanned, first, errors, firstErrors,
                    d -> d.getSource() != null && JavaGroups.foreign(d, rootOfFile.get(Paths.get(d.getSource().toUri()).toAbsolutePath().normalize()).module, dups));
            first = false;
            scanUnits(own, gt, g.module, g.scanned, rootOfFile);
            targets.clear();   // its keys hold the run's elements
        }
    }

    /** Scans the trees of one javac run, in the order the files were found; only those in `scanned`, unless null. */
    void scanUnits(List<CompilationUnitTree> units, JavacTask task, String module, Set<Path> scanned, Map<Path, Root> rootOfFile) {
        JavaGroups.Run run = new JavaGroups.Run(task);
        trees = run.trees; elements = run.elements; types = run.types; runModule = module;
        for (CompilationUnitTree u : units) {
            Path file = JavaGroups.path(u);
            Root r = rootOfFile.get(file);
            if (r == null || scanned != null && !scanned.contains(file)) continue;
            new Scan(u, r, file).scan(new TreePath(u), null);
        }
    }

    static boolean isNamed(TypeElement te) {
        NestingKind nk = te.getNestingKind();
        if (nk == NestingKind.TOP_LEVEL) return true;
        return nk == NestingKind.MEMBER && te.getEnclosingElement() instanceof TypeElement
                && isNamed((TypeElement) te.getEnclosingElement());
    }

    String typeId(TypeElement te) {
        return "T:" + copy(te) + te.getQualifiedName();
    }

    /** For a class declared in several modules, the module of the copy this run compiles and "!", else "". */
    String copy(TypeElement te) {
        if (dups.isEmpty()) return "";
        String q = top(te).getQualifiedName().toString();
        return dups.containsKey(q) ? JavaGroups.chosen(q, runModule, dups) + "!" : "";
    }

    /** Whether the module has no copy of a class that several modules declare: a reference to it is ambiguous. */
    /** The folder processors write into with --trust-project, null without (spec FR-105). */
    Path generated;

    boolean ambiguous(TypeElement te, String module) {
        List<String> ms = dups.isEmpty() ? null : dups.get(top(te).getQualifiedName().toString());
        return ms != null && !ms.contains(module);
    }

    static TypeElement top(TypeElement te) {
        while (te.getEnclosingElement() instanceof TypeElement) te = (TypeElement) te.getEnclosingElement();
        return te;
    }

    static String typeKind(TypeElement te) {
        switch (te.getKind().name()) {
            case "INTERFACE": return "interface";
            case "ENUM": return "enum";
            case "ANNOTATION_TYPE": return "annotation";
            case "RECORD": return "record";
            default: return "class";
        }
    }

    String memberId(Element e) {
        TypeElement owner = (TypeElement) e.getEnclosingElement();
        StringBuilder sb = new StringBuilder("M:").append(copy(owner)).append(owner.getQualifiedName()).append('#');
        sb.append(e.getSimpleName());
        if (e instanceof ExecutableElement) {
            sb.append('(').append(((ExecutableElement) e).getParameters().stream()
                    .map(p -> types.erasure(p.asType()).toString()).collect(Collectors.joining(","))).append(')');
        }
        return sb.toString();
    }

    String memberName(Element e) {
        if (!(e instanceof ExecutableElement)) return e.getSimpleName().toString();
        ExecutableElement ee = (ExecutableElement) e;
        String name = ee.getKind() == ElementKind.CONSTRUCTOR
                ? ee.getEnclosingElement().getSimpleName().toString() : ee.getSimpleName().toString();
        String params = ee.getParameters().stream()
                .map(p -> QUALIFIED.matcher(p.asType().toString()).replaceAll("$1"))
                .collect(Collectors.joining(", "));
        return name + "(" + params + ")";
    }

    static void modifiers(Node n, Element e) {
        Set<Modifier> m = e.getModifiers();
        n.vis = m.contains(Modifier.PUBLIC) ? "+" : m.contains(Modifier.PROTECTED) ? "#" : m.contains(Modifier.PRIVATE) ? "-" : "~";
        n.isStatic = m.contains(Modifier.STATIC);
    }

    // ---------------------------------------------------------------- scanning

    final class Scan extends TreePathScanner<Void, Void> {
        final CompilationUnitTree cu;
        final Root root;
        final Path file;
        final LineMap lines;
        final SourcePositions pos;
        final Deque<Integer> ctx = new ArrayDeque<>();
        int kind = K_USES;

        Scan(CompilationUnitTree cu, Root root, Path file) {
            this.cu = cu; this.root = root; this.file = file;
            this.lines = cu.getLineMap();
            this.pos = trees.getSourcePositions();
        }

        int line(Tree t) {
            long p = pos.getStartPosition(cu, t);
            return p < 0 ? 0 : (int) lines.getLineNumber(p);
        }

        boolean generated(Tree t) {
            return pos.getEndPosition(cu, t) == Diagnostic.NOPOS;
        }

        String text;

        /**
         * Whether a declaration was generated: it has no position, or its source text does not declare its
         * name (SourceText), as for the members an annotation processor such as Lombok adds (spec FR-105).
         */
        boolean generated(Tree t, CharSequence name, char what) {
            if (generated(t)) return true;
            if (!trust) return false;   // without --trust-project no processor ran: the sources are as written
            long s = pos.getStartPosition(cu, t), e = pos.getEndPosition(cu, t);
            if (text == null) {
                try { text = cu.getSourceFile().getCharContent(true).toString(); } catch (IOException x) { text = ""; }
            }
            if (s < 0 || e > text.length() || s >= e) return false;
            return !SourceText.declares(text.substring((int) s, (int) e), name.toString(), what);
        }

        void place(Node n, Tree t) {
            long s = pos.getStartPosition(cu, t), e = pos.getEndPosition(cu, t);
            if (s >= 0) n.line = (int) lines.getLineNumber(s);
            if (s >= 0 && e >= 0) n.loc = (int) (lines.getLineNumber(e) - n.line + 1);
            n.test = root.test;
        }

        @Override
        public Void visitCompilationUnit(CompilationUnitTree unit, Void v) {
            String pkg = unit.getPackageName() == null ? "" : unit.getPackageName().toString();
            int pkgIdx = packageNode(root.module, pkg);
            String rel = root.projectDir.relativize(file).toString().replace('\\', '/');
            Node f = node("F:" + root.module + ":" + rel, file.getFileName().toString(), "file", pkgIdx);
            f.path = rel;
            f.test = root.test;
            f.line = 1;
            try {
                f.loc = (int) unit.getSourceFile().getCharContent(true).chars().filter(c -> c == '\n').count() + 1;
            } catch (IOException ignored) {
            }
            ctx.push(f.idx);
            for (Tree t : unit.getTypeDecls()) scan(t, v);
            ctx.pop();
            return null;
        }

        @Override
        public Void visitClass(ClassTree ct, Void v) {
            Element e = trees.getElement(getCurrentPath());
            if (!(e instanceof TypeElement) || !isNamed((TypeElement) e)) return super.visitClass(ct, v);
            if (generated(ct, ct.getSimpleName(), 'c')) return null;   // e.g. Lombok's @Builder class
            TypeElement te = (TypeElement) e;
            Node n = node(typeId(te), te.getSimpleName().toString(), typeKind(te), ctx.peek());
            n.q = te.getQualifiedName().toString();
            n.simple = n.name;
            n.java = true;
            n.supers = new ArrayList<>();
            for (var st : types.directSupertypes(te.asType())) {
                String q = typeName(st);
                if (q != null) n.supers.add(q);
            }
            modifiers(n, te);
            place(n, ct);
            ctx.push(n.idx);
            scan(ct.getModifiers(), v);
            scan(ct.getTypeParameters(), v);
            kind = K_EXTENDS;
            scan(ct.getExtendsClause(), v);
            kind = te.getKind() == ElementKind.INTERFACE ? K_EXTENDS : K_IMPLEMENTS;
            scan(ct.getImplementsClause(), v);
            kind = K_USES;
            scan(ct.getMembers(), v);
            ctx.pop();
            return null;
        }

        @Override
        public Void visitMethod(MethodTree mt, Void v) {
            if (generated(mt)) return null; // default constructors, record accessors...
            if (generated(mt, mt.getName().contentEquals("<init>") ? ((ClassTree) getCurrentPath().getParentPath().getLeaf()).getSimpleName() : mt.getName(), 'm')) return null;
            Element e = trees.getElement(getCurrentPath());
            if (!(e instanceof ExecutableElement) || !(e.getEnclosingElement() instanceof TypeElement)
                    || !isNamed((TypeElement) e.getEnclosingElement())) return super.visitMethod(mt, v);
            Node n = node(memberId(e), memberName(e), e.getKind() == ElementKind.CONSTRUCTOR ? "ctor" : "method", ctx.peek());
            n.q = ((TypeElement) e.getEnclosingElement()).getQualifiedName() + "." + n.name;
            n.simple = e.getSimpleName().toString();
            n.valueType = typeName(((ExecutableElement) e).getReturnType());
            n.java = true;
            modifiers(n, e);
            place(n, mt);
            ctx.push(n.idx);
            super.visitMethod(mt, v);
            ctx.pop();
            return null;
        }

        @Override
        public Void visitVariable(VariableTree vt, Void v) {
            if (getCurrentPath().getParentPath().getLeaf() instanceof ClassTree) {
                Element e = trees.getElement(getCurrentPath());
                if (e != null && e.getEnclosingElement() instanceof TypeElement && isNamed((TypeElement) e.getEnclosingElement())) {
                    if (generated(vt, vt.getName(), 'f')) return null;
                    Node n = node(memberId(e), e.getSimpleName().toString(),
                            e.getKind() == ElementKind.ENUM_CONSTANT ? "enumconst" : "field", ctx.peek());
                    n.q = ((TypeElement) e.getEnclosingElement()).getQualifiedName() + "." + n.name;
                    n.simple = n.name;
                    n.valueType = typeName(e.asType());
                    n.java = true;
                    modifiers(n, e);
                    place(n, vt);
                    ctx.push(n.idx);
                    super.visitVariable(vt, v);
                    ctx.pop();
                    return null;
                }
            }
            return super.visitVariable(vt, v);
        }

        @Override
        public Void visitIdentifier(IdentifierTree t, Void v) {
            ref(t);
            return super.visitIdentifier(t, v);
        }

        @Override
        public Void visitMemberSelect(MemberSelectTree t, Void v) {
            ref(t);
            return super.visitMemberSelect(t, v);
        }

        @Override
        public Void visitMemberReference(MemberReferenceTree t, Void v) {
            ref(t);
            return super.visitMemberReference(t, v);
        }

        @Override
        public Void visitNewClass(NewClassTree t, Void v) {
            ref(t);
            return super.visitNewClass(t, v);
        }

        /** Qualified names an unresolvable simple type name may stand for, from this file's imports and package. */
        List<String> guesses(String simple) {
            List<String> out = new ArrayList<>();
            if (simple.isEmpty()) return out;
            for (ImportTree it : cu.getImports()) {
                if (it.isStatic()) continue;
                String q = it.getQualifiedIdentifier().toString();
                if (q.endsWith("." + simple)) out.add(q);
                else if (q.endsWith(".*")) out.add(q.substring(0, q.length() - 1) + simple);
            }
            String pkg = cu.getPackageName() == null ? "" : cu.getPackageName().toString();
            out.add(qual(pkg, simple));
            return out;
        }

        void ref(Tree t) {
            if (ctx.size() <= 1 || generated(t)) return;
            Element e = trees.getElement(getCurrentPath());
            if (e == null) return;
            int from = ctx.peek(), line = line(t);
            ElementKind k = e.getKind();
            Element owner = k.isClass() || k.isInterface() ? e : e.getEnclosingElement();
            if (owner instanceof TypeElement && ambiguous((TypeElement) owner, root.module)) return;   // spec FR-099
            if (owner instanceof TypeElement && JavaGroups.written(trees, top((TypeElement) owner), generated)) return;   // spec FR-105
            if (k.isClass() || k.isInterface()) {
                Raw r = new Raw(from, null, target((TypeElement) e), kind, line);
                if (e.asType().getKind() == TypeKind.ERROR) {
                    // javac reports a chain on an unknown type as one error symbol: Foo.INSTANCE.bar
                    String q = ((TypeElement) e).getQualifiedName().toString();
                    if (q.isEmpty()) q = e.getSimpleName().toString();
                    List<String> parts = Arrays.asList(q.split("\\."));
                    int head = 0;   // first segment that looks like a type name (skip a package prefix)
                    while (head < parts.size() - 1 && !parts.get(head).isEmpty() && Character.isLowerCase(parts.get(head).charAt(0))) head++;
                    String type = String.join(".", parts.subList(0, head + 1));
                    r.guesses = head > 0 ? List.of(type) : guesses(type);
                    r.tail = new ArrayList<>(parts.subList(head + 1, parts.size()));
                }
                raws.add(r);
            } else if (k == ElementKind.METHOD || k == ElementKind.CONSTRUCTOR) {
                if (!(e.getEnclosingElement() instanceof TypeElement)) return;
                if (k == ElementKind.CONSTRUCTOR && ((TypeElement) e.getEnclosingElement()).getQualifiedName()
                        .contentEquals("java.lang.Object")) return; // implicit super()
                int rk =k == ElementKind.CONSTRUCTOR ? K_NEW : K_CALL;
                raws.add(new Raw(from, memberId(e), target((TypeElement) e.getEnclosingElement()), rk, line));
            } else if (k == ElementKind.FIELD || k == ElementKind.ENUM_CONSTANT) {
                String name = e.getSimpleName().toString();
                if (name.equals("this") || name.equals("super") || name.equals("class")) return;
                if (!(e.getEnclosingElement() instanceof TypeElement)) return;
                TypeElement type = (TypeElement) e.getEnclosingElement();
                if (type.getQualifiedName().toString().equals("Array")) return; // array.length
                raws.add(new Raw(from, memberId(e), target(type), K_ACCESS, line));
            }
        }
    }

    /** Qualified name of a declared (class/interface) type after erasure, else null. */
    String typeName(javax.lang.model.type.TypeMirror t) {
        if (t == null) return null;
        var erased = types.erasure(t);
        if (erased.getKind() != TypeKind.DECLARED) return null;
        return ((TypeElement) ((javax.lang.model.type.DeclaredType) erased).asElement()).getQualifiedName().toString();
    }

    final Map<TypeElement, Target> targets = new HashMap<>();

    Target target(TypeElement te) {
        return targets.computeIfAbsent(te, this::makeTarget);
    }

    Target makeTarget(TypeElement te) {
        Target t = new Target();
        if (te.asType().getKind() == TypeKind.ERROR) {
            String q = te.getQualifiedName().toString();
            if (q.isEmpty()) q = te.getSimpleName().toString();
            if (q.isEmpty()) return null;
            t.error = true;
            t.q = q;
            return t;
        }
        TypeElement cur = te;
        while (!isNamed(cur)) {
            Element enc = cur.getEnclosingElement();
            while (enc != null && !(enc instanceof TypeElement)) enc = enc.getEnclosingElement();
            if (enc == null) return null;
            cur = (TypeElement) enc;
        }
        for (Element x = cur; x instanceof TypeElement; x = x.getEnclosingElement()) t.ids.add(typeId((TypeElement) x));
        TypeElement top = top(cur);
        String pkg = elements.getPackageOf(top).getQualifiedName().toString();
        t.pkg = pkg.isEmpty() ? "(default package)" : pkg;
        t.q = top.getQualifiedName().toString();
        t.simple = top.getSimpleName().toString();
        t.kind = typeKind(top);
        return t;
    }

    static int resolveType(Target t) {
        if (t == null) return -1;
        if (t.error) {
            // javac does not see Kotlin code: match the name against Kotlin declarations
            // (types, and file facades such as UtilsKt for top-level functions).
            Node kt = byId.get("T:" + t.q);
            if (kt != null && kt.kotlin) return kt.idx;
            return external("(unresolved)", "?" + t.q, t.q.substring(t.q.lastIndexOf('.') + 1), null);
        }
        for (String id : t.ids) {
            Node n = byId.get(id);
            if (n != null) return n.idx;
        }
        return external(t.pkg, t.q, t.simple, t.kind);
    }

    void resolve() {
        for (Raw r : raws) {
            int to = -1;
            if (r.memberKey != null) {
                Node m = byId.get(r.memberKey);
                if (m != null) to = m.idx;
            }
            if (to < 0 && r.guesses != null) {
                for (String g : r.guesses) {
                    Node n = byId.get("T:" + g);
                    if (n != null && n.kotlin) { to = n.idx; break; }   // name matching only for Kotlin targets
                }
                if (to >= 0 && !r.tail.isEmpty()) { javaToKotlin.add(new Object[]{r, to}); continue; }   // needs the member index
            }
            if (to < 0) to = resolveType(r.type);
            addEdge(r.from, to, r.kind, r.line);
        }
    }
}
