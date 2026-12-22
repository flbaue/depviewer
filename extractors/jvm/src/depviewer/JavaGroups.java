package depviewer;

import com.sun.source.tree.ClassTree;
import com.sun.source.tree.CompilationUnitTree;
import com.sun.source.tree.Tree;
import com.sun.source.util.JavacTask;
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
 * module that see the same copies, and one for the places that see none. Every group holds all files
 * without a copy, so references between them stay exact. A project without such classes is compiled in one run, as before.
 */
final class JavaGroups {

    /** One javac run: the files it compiles and the files whose trees are scanned from it. */
    static final class Group {
        final Root.Place place;   // one of those whose files are scanned and whose copies this group holds, null if they see none
        final List<Path> files = new ArrayList<>();
        final Set<Path> scanned = new HashSet<>();

        Group(Root.Place place) { this.place = place; }
    }

    /** Diagnostics of one javac run, kept until it is known which of them count. */
    static final class Diags implements DiagnosticListener<JavaFileObject> {
        final List<Diagnostic<? extends JavaFileObject>> errors = new ArrayList<>();

        @Override
        public void report(Diagnostic<? extends JavaFileObject> d) {
            if (d.getKind() == Diagnostic.Kind.ERROR) errors.add(d);
        }

        /** Counts the errors in the given files (all with null), and those without a file if asked. */
        void count(Set<Path> files, boolean sourceless, int[] errors, List<String> firstErrors) {
            count(files, sourceless, errors, firstErrors, d -> false);
        }

        /** As count, without the errors the predicate ignores. */
        void count(Set<Path> files, boolean sourceless, int[] errors, List<String> firstErrors,
                   java.util.function.Predicate<Diagnostic<? extends JavaFileObject>> ignore) {
            for (Diagnostic<? extends JavaFileObject> d : this.errors) {
                Path src = d.getSource() == null ? null : Paths.get(d.getSource().toUri()).toAbsolutePath().normalize();
                if (src == null ? files != null && !sourceless : files != null && !files.contains(src)) continue;
                if (ignore.test(d)) continue;
                errors[0]++;
                if (firstErrors.size() < 5) {
                    String at = src == null ? "" : src.getFileName() + ":" + d.getLineNumber() + ": ";
                    firstErrors.add(at + d.getMessage(Locale.ENGLISH).lines().findFirst().orElse(""));
                }
            }
        }
    }

    static JavacTask task(JavaCompiler jc, Diags diags, List<String> opts, Collection<Path> files) {
        StandardJavaFileManager fm = jc.getStandardFileManager(diags, Locale.ENGLISH, StandardCharsets.UTF_8);
        return (JavacTask) jc.getTask(null, fm, diags, opts, null, fm.getJavaFileObjectsFromPaths(files));
    }

    static void analyze(JavacTask task) {
        try {
            task.analyze();
        } catch (Throwable t) {
            System.err.println("java: warning: analysis stopped early: " + t);
        }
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

    /** Whether a top-level type comes from a source file a processor wrote into `generated` (spec FR-105). */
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

    /** The groups to compile, given the names with copies: the places with copies first, in file order. */
    static List<Group> groups(List<CompilationUnitTree> units, Map<Path, Root> rootOfFile, Set<String> dups) {
        Map<Path, List<String>> copies = new LinkedHashMap<>();   // a file with a copy, and the names it declares twice
        Map<Root.Place, List<Object>> views = new LinkedHashMap<>();   // what the places see, those with a copy first
        for (CompilationUnitTree cu : units) {
            List<String> names = new ArrayList<>(declared(cu));
            names.retainAll(dups);
            if (names.isEmpty()) continue;
            copies.put(path(cu), names);
            views.computeIfAbsent(rootOfFile.get(path(cu)).place, p -> view(p, dups));
        }
        for (CompilationUnitTree cu : units) views.computeIfAbsent(rootOfFile.get(path(cu)).place, p -> view(p, dups));
        Map<List<Object>, Group> out = new LinkedHashMap<>();
        views.forEach((p, v) -> { if (!v.isEmpty()) out.computeIfAbsent(v, k -> group(p, units, rootOfFile, views, copies)); });
        List<Group> groups = new ArrayList<>(out.values());
        Group rest = group(null, units, rootOfFile, views, copies);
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

    static Group group(Root.Place place, List<CompilationUnitTree> units, Map<Path, Root> rootOfFile,
                       Map<Root.Place, List<Object>> views, Map<Path, List<String>> copies) {
        Group g = new Group(place);
        List<Object> view = place == null ? List.of() : views.get(place);
        for (CompilationUnitTree cu : units) if (view.equals(views.get(rootOfFile.get(path(cu)).place))) g.scanned.add(path(cu));
        // Files without a copy are in every group. Of the others come first the scanned ones, then those with
        // a copy the place sees, then one for each name it sees no copy of: the place then still compiles,
        // though its references to the name are left out. No file may bring a second copy of a name.
        Map<String, Root.Place> taken = new HashMap<>();
        Set<Path> in = new HashSet<>();
        for (int pass = 0; pass < 3; pass++) {
            for (Map.Entry<Path, List<String>> e : copies.entrySet()) {
                Root.Place p = rootOfFile.get(e.getKey()).place;
                boolean wanted = pass == 0 ? g.scanned.contains(e.getKey()) : pass == 1
                        ? e.getValue().stream().anyMatch(q -> p.equals(Copies.seen(q, place)))
                        : e.getValue().stream().anyMatch(q -> Copies.seen(q, place) == null);
                if (!wanted || e.getValue().stream().anyMatch(q -> !p.equals(taken.getOrDefault(q, p)))) continue;
                e.getValue().forEach(q -> taken.put(q, p));
                in.add(e.getKey());
            }
        }
        for (CompilationUnitTree cu : units) if (!copies.containsKey(path(cu)) || in.contains(path(cu))) g.files.add(path(cu));
        return g;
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
        return p != null ? p : Copies.java.get(q).get(0);
    }

    static List<String> declared(CompilationUnitTree cu) {
        String pkg = cu.getPackageName() == null ? "" : cu.getPackageName().toString();
        List<String> out = new ArrayList<>();
        for (Tree t : cu.getTypeDecls()) {
            if (t instanceof ClassTree) out.add(Model.qual(pkg, ((ClassTree) t).getSimpleName().toString()));
        }
        return out;
    }

    static Path path(CompilationUnitTree cu) {
        return Paths.get(cu.getSourceFile().toUri()).toAbsolutePath().normalize();
    }
}
