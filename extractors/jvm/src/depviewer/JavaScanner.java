package depviewer;

import com.sun.source.tree.*;
import com.sun.source.util.*;

import javax.lang.model.element.*;
import javax.lang.model.type.TypeKind;
import javax.lang.model.type.TypeMirror;
import javax.lang.model.util.ElementFilter;
import javax.lang.model.util.Elements;
import javax.lang.model.util.Types;
import javax.tools.*;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import java.util.stream.Collectors;
import static depviewer.JavaRefs.*;
import static depviewer.Model.*;

/** Java: parsed and attributed by the JDK compiler (javac Trees API), so references are resolved exactly. */
final class JavaScanner {

    /** Name and version of this built-in extractor in the provenance (spec FR-011). */
    static final String EXTRACTOR = "depviewer-java", VERSION = "1.0.0";

    final JavaRefs refs = new JavaRefs();
    Trees trees;
    Elements elements;
    Types types;

    /** Classes several modules or source sets declare (spec FR-099, FR-131), and the place whose copies a javac run compiles. */
    Set<String> dups = Set.of();
    Root.Place runPlace;
    /** Analyses the Kotlin files, once the names of the Java classes are known. */
    interface Declare { void run() throws IOException; }
    Declare kotlin = () -> { };
    /** The classes of the Kotlin code, which javac needs to see. */
    KotlinClasses classes = new KotlinClasses();
    /** The options with which a javac run looks for annotation processors, empty when there is no classpath to look on. */
    List<String> processing = List.of();
    /** Whether processors could run in the javac run that is scanned: the trees may then hold what they generated. */
    boolean processed;

    Errors errors;

    void scan(Map<Path, Root> rootOfFile, String classpath, Errors errors) throws IOException {
        this.errors = errors;
        JavaCompiler jc = ToolProvider.getSystemJavaCompiler();
        if (jc == null) throw new Failed("no Java compiler available - run with a JDK, not a JRE");
        List<String> opts = new ArrayList<>(List.of("-encoding", "UTF-8", "-nowarn", "-Xlint:none",
                "-Xmaxerrs", "1000000", "-XDshould-stop.ifError=FLOW", "-XDshould-stop.ifNoError=FLOW"));
        if (!classpath.isEmpty()) { opts.add("-classpath"); opts.add(classpath); }
        // As in the build, the annotation processors on the classpath run (spec FR-147). They are named as the
        // processor path, as JDK 23 and later no longer look for them on the classpath. Without a
        // classpath there is nothing to run, and javac would look in the current folder.
        if (classpath.isEmpty()) {
            compile(jc, opts, rootOfFile, errors);
            return;
        }
        // What processors write goes to a temporary folder, not to the project or the current folder.
        Path out = Files.createTempDirectory("depviewer-javac");
        generated = out.toRealPath();
        try {
            processing = List.of("-processorpath", classpath, "-s", Files.createDirectory(out.resolve("src")).toString(),
                    "-d", Files.createDirectory(out.resolve("classes")).toString());
            compile(jc, opts, rootOfFile, errors);
        } finally {
            try (var walk = Files.walk(out)) {
                walk.sorted(Comparator.reverseOrder()).forEach(f -> f.toFile().delete());
            }
        }
    }

    /** Compiles the files, in groups where modules or source sets declare the same class, and scans their trees. */
    void compile(JavaCompiler jc, List<String> opts, Map<Path, Root> rootOfFile, Errors errors) throws IOException {
        JavaGroups.Pass pass = parse(jc, opts, rootOfFile.keySet(), Map.of());
        JavaGroups.names(pass.units, rootOfFile);
        classes.extended = JavaGroups.extended(pass.units);
        kotlin.run();   // before any Java declaration, whose nodes follow
        dups = Copies.inJava(classes.isEmpty() ? Set.of() : JavaGroups.words(pass.units));
        if (dups.isEmpty()) {
            if (!classes.isEmpty()) pass = parse(jc, classes.before(opts, null), rootOfFile.keySet(), Map.of());
            pass = analyze(jc, classes.before(opts, null), pass, errors);
            BrokenOff.finish(pass, null, rootOfFile, errors);
            pass.count(null, true, errors, rootOfFile, d -> false);
            scanUnits(pass.units, pass.task, null, null, rootOfFile);
            return;
        }
        // One group at a time, each scanned right after its javac run and then let go, so that only
        // one run is in memory. The model then lists the groups' files in turn.
        boolean first = true;
        SourcePositions positions = Trees.instance(pass.task).getSourcePositions();
        Bodies bodies = Bodies.of(pass, positions, processing.isEmpty() ? "" : processing.get(1));
        for (JavaGroups.Group g : JavaGroups.groups(pass.units, rootOfFile, dups, positions)) {
            List<String> seen = classes.before(opts, g.place);
            JavaGroups.Pass gp = analyze(jc, seen, parse(jc, seen, g.files, bodies.texts(g)), errors);
            if (bodies.missed(gp)) gp = analyze(jc, seen, parse(jc, seen, g.files, g.texts), errors);
            BrokenOff.finish(gp, g.scanned, rootOfFile, errors);
            gp.count(g.scanned, first, errors, rootOfFile,
                    d -> d.getSource() != null && JavaGroups.foreign(d, rootOfFile.get(Paths.get(d.getSource().toUri()).toAbsolutePath().normalize()).place, dups));
            first = false;
            scanUnits(gp.units, gp.task, g.place, g.scanned, rootOfFile);
            targets.clear();   // its keys hold the run's elements
            written.clear();
        }
    }

    /**
     * Starts a javac run over the files, with the annotation processors if there are any to look for. javac
     * loads their classes here: when one does not load, the run starts without processors and holds why.
     */
    JavaGroups.Pass parse(JavaCompiler jc, List<String> opts, Collection<Path> files, Map<Path, String> texts) throws IOException {
        processed = !processing.isEmpty();
        if (!processed) return plain(jc, opts, files, texts);
        List<String> all = new ArrayList<>(opts);
        all.addAll(processing);
        try {
            return new JavaGroups.Pass(jc, all, files, texts);
        } catch (RuntimeException | Error e) {
            JavaGroups.Pass pass = plain(jc, opts, files, texts);
            pass.unloaded = e;
            return pass;
        }
    }

    /** Starts a javac run without annotation processors. */
    JavaGroups.Pass plain(JavaCompiler jc, List<String> opts, Collection<Path> files, Map<Path, String> texts) throws IOException {
        processed = false;
        List<String> all = new ArrayList<>(opts);
        all.add(0, "-proc:none");
        return new JavaGroups.Pass(jc, all, files, texts);
    }

    /**
     * Attributes the run. An exception of an annotation processor ends the whole run: then this one is
     * repeated without processors, and the crash counts as an error (spec FR-147). When javac also breaks
     * off without processors, no processor is to blame.
     */
    JavaGroups.Pass analyze(JavaCompiler jc, List<String> opts, JavaGroups.Pass pass, Errors errors) throws IOException {
        Throwable crash = pass.unloaded, stopped = pass.analyze();
        if (stopped != null && processed) {
            crash = stopped;
            pass = plain(jc, opts, pass.files, pass.texts);
            stopped = pass.analyze();
            if (stopped != null) crash = null;
        }
        if (stopped != null) Log.line("java: warning: analysis stopped early: " + stopped);
        if (crash == null) return pass;
        String what = JavaGroups.crash(crash);
        Log.line("java: an annotation processor crashed, so its javac run is repeated without processors: " + what);
        errors.crash(what);
        return pass;
    }

    /** Scans the trees of one javac run, in the order the files were found; only those in `scanned`, unless null. */
    void scanUnits(List<CompilationUnitTree> units, JavacTask task, Root.Place place, Set<Path> scanned, Map<Path, Root> rootOfFile) {
        JavaGroups.Run run = new JavaGroups.Run(task);
        trees = run.trees; elements = run.elements; types = run.types; runPlace = place;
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

    /** For a class with copies, what the ids of the copy this run compiles hold, else "". */
    String copy(TypeElement te) {
        String q = top(te).getQualifiedName().toString();
        return Copies.has(q) ? Copies.prefix(JavaGroups.chosen(q, runPlace)) : "";
    }

    /** The folder processors write into, null when none can run (spec FR-147). */
    Path generated;

    /** Whether a class has copies and the place sees none of them: a reference to it is ambiguous. */
    boolean ambiguous(TypeElement te, Root.Place place) {
        String q = top(te).getQualifiedName().toString();
        return Copies.has(q) && Copies.seen(q, place) == null && !Copies.facade(q);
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

        /** The element of the current tree. BrokenOff has javac analyse every class before; should one be left, an exception costs only this tree. */
        Element element() {
            try {
                return trees.getElement(getCurrentPath());
            } catch (RuntimeException | AssertionError | StackOverflowError e) {
                errors.brokenOff(file, root, e);
                return null;
            }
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
         * name (SourceText), as for the members an annotation processor such as Lombok adds (spec FR-147).
         */
        boolean generated(Tree t, CharSequence name, char what) {
            if (generated(t)) return true;
            if (!processed) return false;   // no processor ran: the sources are as written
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
            f.place = root.place;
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
            Element e = element();
            if (!(e instanceof TypeElement) || !isNamed((TypeElement) e)) return super.visitClass(ct, v);
            if (generated(ct, ct.getSimpleName(), 'c')) return null;   // e.g. Lombok's @Builder class
            TypeElement te = (TypeElement) e;
            Node n = node(typeId(te), te.getSimpleName().toString(), typeKind(te), ctx.peek());
            n.q = te.getQualifiedName().toString();
            n.simple = n.name;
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
            scan(ct.getPermitsClause(), v);   // only what the source names, not what javac infers
            scan(ct.getMembers(), v);
            ctx.pop();
            return null;
        }

        /** Only the type itself is extended or implemented, its arguments are used. */
        @Override
        public Void visitParameterizedType(ParameterizedTypeTree t, Void v) {
            scan(t.getType(), v);
            int outer = kind;
            kind = K_USES;
            scan(t.getTypeArguments(), v);
            kind = outer;
            return null;
        }

        @Override
        public Void visitMethod(MethodTree mt, Void v) {
            if (generated(mt)) return null; // default constructors, record accessors...
            if (generated(mt, mt.getName().contentEquals("<init>") ? ((ClassTree) getCurrentPath().getParentPath().getLeaf()).getSimpleName() : mt.getName(), 'm')) return null;
            Element e = element();
            if (!(e instanceof ExecutableElement) || !(e.getEnclosingElement() instanceof TypeElement)
                    || !isNamed((TypeElement) e.getEnclosingElement())) return super.visitMethod(mt, v);
            Node n = node(memberId(e), memberName(e), e.getKind() == ElementKind.CONSTRUCTOR ? "ctor" : "method", ctx.peek());
            n.q = ((TypeElement) e.getEnclosingElement()).getQualifiedName() + "." + n.name;
            n.simple = e.getSimpleName().toString();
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
                Element e = element();
                if (e != null && e.getEnclosingElement() instanceof TypeElement && isNamed((TypeElement) e.getEnclosingElement())) {
                    if (generated(vt, vt.getName(), 'f')) return null;
                    Node n = node(memberId(e), e.getSimpleName().toString(),
                            e.getKind() == ElementKind.ENUM_CONSTANT ? "enumconst" : "field", ctx.peek());
                    n.q = ((TypeElement) e.getEnclosingElement()).getQualifiedName() + "." + n.name;
                    n.simple = n.name;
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

        void ref(Tree t) {
            if (ctx.size() <= 1 || generated(t)) return;
            Element e = element();
            if (e == null) return;
            int from = ctx.peek(), line = line(t);
            ElementKind k = e.getKind();
            Element owner = k.isClass() || k.isInterface() ? e : e.getEnclosingElement();
            if (owner instanceof TypeElement && ambiguous((TypeElement) owner, root.place)) return;   // spec FR-099, FR-131
            if (owner instanceof TypeElement && written.computeIfAbsent(top((TypeElement) owner), c -> JavaGroups.written(trees, c, generated))) return;   // spec FR-147
            if (k.isClass() || k.isInterface()) {
                refs.raws.add(new Raw(from, null, target((TypeElement) e), kind, line, root.place));
            } else if (k == ElementKind.METHOD || k == ElementKind.CONSTRUCTOR) {
                if (!(e.getEnclosingElement() instanceof TypeElement)) return;
                if (k == ElementKind.CONSTRUCTOR && ((TypeElement) e.getEnclosingElement()).getQualifiedName()
                        .contentEquals("java.lang.Object")) return; // implicit super()
                int rk =k == ElementKind.CONSTRUCTOR ? K_NEW : K_CALL;
                Raw raw = new Raw(from, memberId(e), target((TypeElement) e.getEnclosingElement()), rk, line, root.place);
                ExecutableElement original = rk == K_CALL && classes.has(top((TypeElement) owner)) ? original((ExecutableElement) e, (TypeElement) owner) : null;
                if (original != null) raw.original = new Raw(from, memberId(original), target((TypeElement) original.getEnclosingElement()), rk, line, root.place);
                refs.raws.add(raw);
            } else if (k == ElementKind.FIELD || k == ElementKind.ENUM_CONSTANT) {
                String name = e.getSimpleName().toString();
                if (name.equals("this") || name.equals("super") || name.equals("class")) return;
                if (!(e.getEnclosingElement() instanceof TypeElement)) return;
                TypeElement type = (TypeElement) e.getEnclosingElement();
                if (type.getQualifiedName().toString().equals("Array")) return; // array.length
                refs.raws.add(new Raw(from, memberId(e), target(type), K_ACCESS, line, root.place));
            }
        }
    }

    /** The method of the nearest Java supertype that a method of a Kotlin class overrides, or null. */
    private ExecutableElement original(ExecutableElement e, TypeElement owner) {
        Deque<TypeMirror> open = new ArrayDeque<>(types.directSupertypes(owner.asType()));
        Set<TypeElement> seen = new HashSet<>();
        while (!open.isEmpty()) {
            TypeMirror t = open.poll();
            if (!(types.asElement(t) instanceof TypeElement s) || !seen.add(s)) continue;
            if (!classes.has(top(s))) for (ExecutableElement m : ElementFilter.methodsIn(s.getEnclosedElements())) if (elements.overrides(e, m, owner)) return m;
            open.addAll(types.directSupertypes(t));
        }
        return null;
    }

    final Map<TypeElement, Target> targets = new HashMap<>();
    /** Whether a processor wrote a top-level type: asked for each reference, and the answer reads the file system. */
    final Map<TypeElement, Boolean> written = new HashMap<>();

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
}
