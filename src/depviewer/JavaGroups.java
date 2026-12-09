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

import static depviewer.JvmExtractor.Root;

/**
 * Classes with the same qualified name in different modules (spec FR-099). One javac run cannot hold
 * both copies, so the files are compiled in groups: one per module that has a copy, which sees its own
 * copies, and one for the other modules. Every group holds all files without a copy, so references
 * between modules stay exact. A project without such classes is compiled in one run, as before.
 */
final class JavaGroups {

    /** One javac run: the files it compiles and the files whose trees are scanned from it. */
    static final class Group {
        final String module;   // the module whose copies this group holds, null for the other modules
        final List<Path> files = new ArrayList<>();
        final Set<Path> scanned = new HashSet<>();

        Group(String module) { this.module = module; }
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

    /** Qualified top-level type names declared in more than one module, each with those modules in file order. */
    static Map<String, List<String>> duplicates(List<CompilationUnitTree> units, Map<Path, Root> rootOfFile) {
        Map<String, List<String>> modules = new LinkedHashMap<>();
        for (CompilationUnitTree cu : units) {
            Root r = rootOfFile.get(path(cu));
            if (r == null) continue;
            for (String q : declared(cu)) {
                List<String> ms = modules.computeIfAbsent(q, k -> new ArrayList<>());
                if (!ms.contains(r.module)) ms.add(r.module);
            }
        }
        modules.values().removeIf(ms -> ms.size() < 2);
        return modules;
    }

    /** The groups to compile, given the duplicates: the modules with copies first, in file order. */
    static List<Group> groups(List<CompilationUnitTree> units, Map<Path, Root> rootOfFile, Map<String, List<String>> dups) {
        Map<Path, List<String>> copies = new LinkedHashMap<>();   // a file with a copy, and the names it declares twice
        Set<String> owners = new LinkedHashSet<>();
        for (CompilationUnitTree cu : units) {
            List<String> names = new ArrayList<>(declared(cu));
            names.retainAll(dups.keySet());
            if (names.isEmpty()) continue;
            copies.put(path(cu), names);
            owners.add(rootOfFile.get(path(cu)).module);
        }
        List<Group> out = new ArrayList<>();
        for (String m : owners) out.add(group(m, units, rootOfFile, dups, copies));
        Group rest = group(null, units, rootOfFile, dups, copies);
        if (!rest.scanned.isEmpty()) out.add(rest);
        return out;
    }

    static Group group(String module, List<CompilationUnitTree> units, Map<Path, Root> rootOfFile,
                       Map<String, List<String>> dups, Map<Path, List<String>> copies) {
        Group g = new Group(module);
        for (CompilationUnitTree cu : units) {
            Path file = path(cu);
            String m = rootOfFile.get(file).module;
            List<String> names = copies.get(file);
            // A copy is compiled in the group of its module, and in the other groups if its module has the
            // first copy: a module without one then still compiles, though its references to it are left out.
            if (names != null && names.stream().noneMatch(q -> m.equals(chosen(q, module, dups)))) continue;
            g.files.add(file);
            if (module == null ? !owns(m, dups) : module.equals(m)) g.scanned.add(file);
        }
        return g;
    }

    /**
     * Whether an error is on a line that names a class of which the file's module has no copy: the group
     * compiled another module's copy, so the error is not one of the project (its reference is left out).
     */
    static boolean foreign(Diagnostic<? extends JavaFileObject> d, String module, Map<String, List<String>> dups) {
        if (d.getSource() == null || d.getLineNumber() <= 0) return false;
        String line;
        try {
            List<String> lines = d.getSource().getCharContent(true).toString().lines().collect(java.util.stream.Collectors.toList());
            line = d.getLineNumber() <= lines.size() ? lines.get((int) d.getLineNumber() - 1) : "";
        } catch (java.io.IOException e) {
            return false;
        }
        for (Map.Entry<String, List<String>> q : dups.entrySet()) {
            if (q.getValue().contains(module)) continue;
            String simple = q.getKey().substring(q.getKey().lastIndexOf('.') + 1);
            if (java.util.regex.Pattern.compile("(?<![\\w$])" + java.util.regex.Pattern.quote(simple) + "(?![\\w$])").matcher(line).find()) return true;
        }
        return false;
    }

    /** The module whose copy of q a group of the given module compiles. */
    static String chosen(String q, String module, Map<String, List<String>> dups) {
        List<String> ms = dups.get(q);
        return ms.contains(module) ? module : ms.get(0);
    }

    static boolean owns(String module, Map<String, List<String>> dups) {
        for (List<String> ms : dups.values()) if (ms.contains(module)) return true;
        return false;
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
