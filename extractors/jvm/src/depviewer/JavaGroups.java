package depviewer;

import com.sun.source.tree.AnnotatedTypeTree;
import com.sun.source.tree.ClassTree;
import com.sun.source.tree.CompilationUnitTree;
import com.sun.source.tree.IdentifierTree;
import com.sun.source.tree.MemberSelectTree;
import com.sun.source.tree.NewClassTree;
import com.sun.source.tree.ParameterizedTypeTree;
import com.sun.source.tree.Tree;
import com.sun.source.util.JavacTask;
import com.sun.source.util.SourcePositions;
import com.sun.source.util.TaskEvent;
import com.sun.source.util.TaskListener;
import com.sun.source.util.TreeScanner;
import com.sun.source.util.Trees;

import javax.lang.model.util.Elements;
import javax.lang.model.util.Types;

import javax.tools.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.*;


/**
 * Classes with the same qualified name in different modules (spec FR-099) or source sets (spec FR-131).
 * One javac run cannot hold both copies, so the files are compiled in groups: one for the places of a
 * module that see the same copies, and one for the places that see none. Every group holds everything but
 * the copies it does not see, so references between them stay exact. A project without such classes is compiled in one run, as before.
 */
final class JavaGroups {

    /** One javac run: the files it compiles and the files whose trees are scanned from it. */
    static final class Group {
        final Root.Place place;   // one of those whose files are scanned and whose copies this group holds, null if they see none
        final List<Path> files = new ArrayList<>();
        final Set<Path> scanned = new HashSet<>();
        final Map<Path, String> texts = new HashMap<>();   // what javac reads for a file that also declares a copy it leaves out

        Group(Root.Place place) { this.place = place; }
    }

    /** Diagnostics of one javac run, kept until it is known which of them count. */
    static final class Diags implements DiagnosticListener<JavaFileObject> {
        final List<Diagnostic<? extends JavaFileObject>> errors = new ArrayList<>();

        @Override
        public void report(Diagnostic<? extends JavaFileObject> d) {
            if (d.getKind() == Diagnostic.Kind.ERROR) errors.add(d);
        }
    }

    /** A javac run over the files, reading the given texts instead of what some of them hold. */
    static JavacTask task(JavaCompiler jc, Diags diags, List<String> opts, Collection<Path> files, Map<Path, String> texts) {
        StandardJavaFileManager fm = jc.getStandardFileManager(diags, Locale.ENGLISH, StandardCharsets.UTF_8);
        List<JavaFileObject> sources = new ArrayList<>();
        Iterator<Path> file = files.iterator();
        for (JavaFileObject o : fm.getJavaFileObjectsFromPaths(files)) {
            String text = texts.get(file.next());
            sources.add(text == null ? o : new ForwardingJavaFileObject<>(o) {
                @Override
                public CharSequence getCharContent(boolean ignoreEncodingErrors) { return text; }
            });
        }
        return (JavacTask) jc.getTask(null, fm, diags, opts, null, sources);
    }

    /** One javac run: its parsed files and what it reports. */
    static final class Pass {
        final Collection<Path> files;
        final Map<Path, String> texts;
        final Diags diags = new Diags();
        final JavacTask task;
        final List<CompilationUnitTree> units = new ArrayList<>();
        Throwable stopped;   // what ended the analysis early, null if nothing did
        CompilationUnitTree last;   // the file javac analysed last
        Throwable unloaded;   // why a run with annotation processors could not start, null if it did or had none

        Pass(JavaCompiler jc, List<String> opts, Collection<Path> files, Map<Path, String> texts) throws java.io.IOException {
            this.files = files; this.texts = texts;
            this.task = JavaGroups.task(jc, diags, opts, files, texts);
            for (CompilationUnitTree u : task.parse()) units.add(u);
        }

        /** Counts the errors in the given files (all with null), and those without a file if asked, but none the predicate ignores. */
        void count(Set<Path> files, boolean sourceless, Errors errors, Map<Path, Root> rootOfFile,
                   java.util.function.Predicate<Diagnostic<? extends JavaFileObject>> ignore) {
            for (Diagnostic<? extends JavaFileObject> d : diags.errors) {
                Path src = d.getSource() == null ? null : path(d.getSource());
                if (src == null ? files != null && !sourceless : files != null && !files.contains(src)) continue;
                if (!ignore.test(d)) errors.add(d, src, rootOfFile.get(src));
            }
        }

        /** Runs the processors and attributes the trees; returns what ended the run early, else null. */
        Throwable analyze() {
            task.addTaskListener(new TaskListener() {
                @Override
                public void started(TaskEvent e) { if (e.getKind() == TaskEvent.Kind.ANALYZE) last = e.getCompilationUnit(); }
            });
            try {
                task.analyze();
            } catch (Throwable t) {
                stopped = t;
            }
            return stopped;
        }

        /**
         * Whether javac itself ended the run while it analysed one of the files: every processor has run by then.
         * It wraps its own exceptions in this type, and those of a processor's listener in another one.
         */
        boolean brokeOffInProject() {
            return stopped instanceof IllegalStateException && last != null && files.contains(path(last));
        }
    }

    /** What an annotation processor threw and where: javac wraps it in exceptions of its own. */
    static String crash(Throwable t) {
        while (t.getCause() != null && t.getCause() != t) t = t.getCause();
        String what = String.valueOf(t).lines().findFirst().orElse("");
        return t.getStackTrace().length == 0 ? what : what + " at " + t.getStackTrace()[0];
    }

    /** What the scan of a file needs from the javac run that compiled it. */
    static final class Run {
        final Trees trees;
        final Elements elements;
        final Types types;

        Run(JavacTask task) {
            this.trees = Trees.instance(task); this.elements = task.getElements(); this.types = task.getTypes();
        }
    }

    /** Whether a top-level type comes from a source file a processor wrote into `generated` (spec FR-147). */
    static boolean written(Trees trees, javax.lang.model.element.TypeElement top, Path generated) {
        if (generated == null) return false;
        com.sun.source.util.TreePath p = trees.getPath(top);
        if (p == null) return false;
        try {
            return Paths.get(p.getCompilationUnit().getSourceFile().toUri()).toRealPath().startsWith(generated);
        } catch (java.io.IOException | RuntimeException e) {
            return false;
        }
    }

    /** Adds the qualified names of the files' top-level types to Copies. */
    static void names(List<CompilationUnitTree> units, Map<Path, Root> rootOfFile) {
        for (CompilationUnitTree cu : units) {
            Root r = rootOfFile.get(path(cu));
            if (r != null) for (String q : declared(cu)) Copies.add(q, r.place, true);
        }
    }

    /** The simple names of the types that the classes of the files extend or implement. */
    static Set<String> extended(List<CompilationUnitTree> units) {
        Set<String> out = new HashSet<>();
        TreeScanner<Void, Void> scanner = new TreeScanner<>() {
            @Override
            public Void visitClass(ClassTree c, Void v) {
                add(c.getExtendsClause());
                c.getImplementsClause().forEach(this::add);
                return super.visitClass(c, v);
            }

            @Override
            public Void visitNewClass(NewClassTree n, Void v) {
                if (n.getClassBody() != null) add(n.getIdentifier());
                return super.visitNewClass(n, v);
            }

            private void add(Tree type) {
                if (type instanceof AnnotatedTypeTree a) type = a.getUnderlyingType();
                if (type instanceof ParameterizedTypeTree p) type = p.getType();
                if (type instanceof AnnotatedTypeTree a) type = a.getUnderlyingType();
                if (type instanceof MemberSelectTree m) out.add(m.getIdentifier().toString());
                if (type instanceof IdentifierTree i) out.add(i.getName().toString());
            }
        };
        units.forEach(u -> scanner.scan(u, null));
        return out;
    }

    /** The words of the files, to tell which Kotlin classes they can name. */
    static Set<String> words(List<CompilationUnitTree> units) {
        Set<String> out = new HashSet<>();
        for (CompilationUnitTree cu : units) {
            try {
                var m = java.util.regex.Pattern.compile("[\\p{javaJavaIdentifierStart}][\\p{javaJavaIdentifierPart}]*").matcher(cu.getSourceFile().getCharContent(true));
                while (m.find()) out.add(m.group());
            } catch (java.io.IOException e) {
                throw new java.io.UncheckedIOException(e);
            }
        }
        return out;
    }

    /** The groups to compile, given the names with copies: the places with copies first, in file order. */
    static List<Group> groups(List<CompilationUnitTree> units, Map<Path, Root> rootOfFile, Set<String> dups, SourcePositions positions) {
        Map<Root.Place, List<Object>> views = new LinkedHashMap<>();   // what the places see, those with a copy first
        for (CompilationUnitTree cu : units) {
            List<String> names = new ArrayList<>(declared(cu));
            names.retainAll(dups);
            if (names.isEmpty()) continue;
            views.computeIfAbsent(rootOfFile.get(path(cu)).place, p -> view(p, dups));
        }
        for (CompilationUnitTree cu : units) views.computeIfAbsent(rootOfFile.get(path(cu)).place, p -> view(p, dups));
        Map<List<Object>, Group> out = new LinkedHashMap<>();
        views.forEach((p, v) -> { if (!v.isEmpty()) out.computeIfAbsent(v, k -> group(p, units, rootOfFile, views, dups, positions)); });
        List<Group> groups = new ArrayList<>(out.values());
        Group rest = group(null, units, rootOfFile, views, dups, positions);
        if (!rest.scanned.isEmpty()) groups.add(rest);
        return groups;
    }

    /** The module of a place and the copies it sees, empty if it sees none: places with the same view share a javac run. */
    static List<Object> view(Root.Place place, Set<String> dups) {
        List<Object> out = new ArrayList<>();
        for (String q : dups) {
            Root.Place p = Copies.seen(q, place);
            if (p != null) { out.add(q); out.add(p); }
        }
        if (!out.isEmpty()) out.add(place.module());
        return out;
    }

    /**
     * All files, less the copies the places of the group do not see. Of a name they see no copy of, the
     * first one is compiled: the files then still compile, though their references to it are left out.
     */
    static Group group(Root.Place place, List<CompilationUnitTree> units, Map<Path, Root> rootOfFile,
                       Map<Root.Place, List<Object>> views, Set<String> dups, SourcePositions positions) {
        Group g = new Group(place);
        List<Object> view = place == null ? List.of() : views.get(place);
        for (CompilationUnitTree cu : units) {
            Path file = path(cu);
            Root.Place p = rootOfFile.get(file).place;
            List<ClassTree> out = new ArrayList<>();
            for (ClassTree t : types(cu)) {
                String q = name(cu, t);
                if (dups.contains(q) && !p.equals(chosen(q, place))) out.add(t);
            }
            if (!out.isEmpty()) {
                if (out.size() == types(cu).size()) continue;
                g.texts.put(file, without(cu, out, positions));
            }
            g.files.add(file);
            if (view.equals(views.get(p))) g.scanned.add(file);
        }
        return g;
    }

    /** A file's text with spaces for some of its types, so that every line keeps its number. */
    static String without(CompilationUnitTree cu, List<ClassTree> types, SourcePositions positions) {
        try {
            StringBuilder s = new StringBuilder(cu.getSourceFile().getCharContent(true));
            for (ClassTree t : types) {
                int end = (int) positions.getEndPosition(cu, t);
                for (int i = (int) positions.getStartPosition(cu, t); i >= 0 && i < end; i++) {
                    if (s.charAt(i) != '\n' && s.charAt(i) != '\r') s.setCharAt(i, ' ');
                }
            }
            return s.toString();
        } catch (java.io.IOException e) {
            throw new java.io.UncheckedIOException(e);
        }
    }

    /**
     * Whether an error is on a line that names a class of which the file's place sees no copy: the group
     * compiled one all the same, so the error is not one of the project (its reference is left out).
     */
    static boolean foreign(Diagnostic<? extends JavaFileObject> d, Root.Place place, Set<String> dups) {
        if (d.getSource() == null || d.getLineNumber() <= 0) return false;
        String line;
        try {
            List<String> lines = d.getSource().getCharContent(true).toString().lines().collect(java.util.stream.Collectors.toList());
            line = d.getLineNumber() <= lines.size() ? lines.get((int) d.getLineNumber() - 1) : "";
        } catch (java.io.IOException e) {
            return false;
        }
        for (String q : dups) {
            if (Copies.seen(q, place) != null) continue;
            String simple = q.substring(q.lastIndexOf('.') + 1);
            if (java.util.regex.Pattern.compile("(?<![\\w$])" + java.util.regex.Pattern.quote(simple) + "(?![\\w$])").matcher(line).find()) return true;
        }
        return false;
    }

    /** The place whose copy of q the group of a place compiles: the one it sees, else the first. */
    static Root.Place chosen(String q, Root.Place place) {
        Root.Place p = Copies.seen(q, place);
        return p != null ? p : Copies.all.get(q).get(0);
    }

    static List<String> declared(CompilationUnitTree cu) {
        List<String> out = new ArrayList<>();
        for (ClassTree t : types(cu)) out.add(name(cu, t));
        return out;
    }

    private static List<ClassTree> types(CompilationUnitTree cu) {
        List<ClassTree> out = new ArrayList<>();
        for (Tree t : cu.getTypeDecls()) if (t instanceof ClassTree) out.add((ClassTree) t);
        return out;
    }

    private static String name(CompilationUnitTree cu, ClassTree t) {
        return Model.qual(cu.getPackageName() == null ? "" : cu.getPackageName().toString(), t.getSimpleName().toString());
    }

    static Path path(CompilationUnitTree cu) { return path(cu.getSourceFile()); }

    /** The path of a source file. One in a jar on the classpath gets a path below that of the jar, which no file of the project has. */
    static Path path(JavaFileObject file) {
        if ("file".equals(file.toUri().getScheme())) return Paths.get(file.toUri()).toAbsolutePath().normalize();
        String name = file.getName();   // l.jar(/p/A.java), as its address is not always a valid one
        int entry = name.lastIndexOf('(');
        return (entry < 0 ? Path.of(name) : Path.of(name.substring(0, entry), name.substring(entry + 1, name.length() - 1))).toAbsolutePath().normalize();
    }
}
