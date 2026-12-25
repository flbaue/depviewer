package depviewer;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.HashSet;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

import static depviewer.Model.*;

/**
 * The jvm extractor: Java with javac, Kotlin with the Kotlin compiler, in one run so that Java and
 * Kotlin link to each other (spec BB-011). It runs in its own process and speaks the extractor
 * contract (spec CC-002) like the TypeScript and Dart extractors:
 *
 * <pre>
 *   java -cp &lt;classes&gt; depviewer.JvmExtractor &lt;request.json&gt;
 *   java -cp &lt;classes&gt; depviewer.JvmExtractor --describe &lt;source&gt;
 * </pre>
 *
 * The request's options carry `sourceRoots` ({dir, project, module, test, builds?}, every root the core
 * found; `builds` are folders besides the project's whose jars and compiled classes count),
 * `classpath`, `classes` (read the compiled classes, spec FR-070) and `leftOut` ({name,
 * package, dir, module, builds}, files not in the scan because another has their path, spec FR-118);
 * each file names its root by index in `sourceRoot` and its place among all files in
 * `order`. The fragment lists the
 * model this process built in its order, packages included, so the core rebuilds it exactly
 * (spec QR-006): nodes, externals and aggregated edges.
 */
final class JvmExtractor {

    static final String NAME = "depviewer-jvm-extractor", VERSION = "1.2.0";
    static final int MIN_JAVA = 17;
    /** The version of the extractor contract this extractor speaks (spec CC-002). */
    static final int CONTRACT = 1;

    public static void main(String[] args) throws Exception {
        if (args.length > 0 && args[0].equals("--describe")) {
            System.out.println(Json.write(describe(args.length > 1 ? args[1] : "path")));
            return;
        }
        if (args.length != 1) {
            System.err.println("java: usage: JvmExtractor <request.json> | --describe <source>");
            System.exit(2);
        }
        // The fragment alone goes to stdout: an annotation processor may print there (spec FR-147).
        java.io.PrintStream out = System.out;
        System.setOut(System.err);
        String fragment;
        try {
            fragment = run((Map<?, ?>) Json.parse(Files.readString(Path.of(args[0]))));
        } catch (Failed e) {   // e.g. no Java compiler: a note for the core's log, not a stack trace
            System.err.println("java: " + e.getMessage());
            System.exit(1);
            return;
        }
        out.write(fragment.getBytes(StandardCharsets.UTF_8));
        out.flush();
        System.exit(0);   // also when a processor left a thread running
    }

    static Map<String, Object> describe(String source) {
        int feature = Runtime.version().feature();
        // A JRE has no javac. It could read Kotlin, but --describe does not know the files, so the
        // next candidate (a JDK) is tried instead.
        boolean compiler = javax.tools.ToolProvider.getSystemJavaCompiler() != null;
        Map<String, Object> t = new LinkedHashMap<>();
        t.put("tool", "java");
        t.put("version", System.getProperty("java.version"));
        t.put("source", source);
        t.put("path", Path.of(System.getProperty("java.home"), "bin", "java").toString());
        t.put("supported", feature >= MIN_JAVA && compiler);
        t.put("range", ">=" + MIN_JAVA + " (a JDK)");
        if (feature < MIN_JAVA) t.put("problem", "version not supported");
        else if (!compiler) t.put("problem", "a JRE without the Java compiler");
        Map<String, Object> d = new LinkedHashMap<>();
        d.put("name", NAME);
        d.put("version", VERSION);
        d.put("contract", CONTRACT);
        d.put("languages", List.of("java", "kotlin"));
        d.put("exact", true);
        d.put("toolchain", t);
        return d;
    }

    /** Scans the request's files and returns the fragment. */
    static String run(Map<?, ?> request) throws IOException {
        Map<?, ?> options = request.get("options") instanceof Map ? (Map<?, ?>) request.get("options") : Map.of();
        List<Root> roots = new ArrayList<>();
        if (options.get("sourceRoots") instanceof List) {
            for (Object o : (List<?>) options.get("sourceRoots")) {
                Map<?, ?> r = (Map<?, ?>) o;
                Path project = Path.of((String) r.get("project"));
                List<Path> builds = new ArrayList<>(List.of(project));
                if (r.get("builds") instanceof List) for (Object b : (List<?>) r.get("builds")) builds.add(Path.of((String) b));
                roots.add(new Root(Path.of((String) r.get("dir")), project, (String) r.get("module"),
                        Boolean.TRUE.equals(r.get("test")), builds));
            }
        }
        String cp = options.get("classpath") instanceof String ? (String) options.get("classpath") : null;
        Map<Path, Root> rootOfFile = new LinkedHashMap<>(), rootOfKt = new LinkedHashMap<>();
        List<Map<?, ?>> files = new ArrayList<>();
        for (Object o : (List<?>) request.get("files")) files.add((Map<?, ?>) o);
        // The files in the order the core found them (`order`), which the model's order follows.
        files.sort(java.util.Comparator.comparingLong(f -> f.get("order") == null ? Long.MAX_VALUE : Long.parseLong(String.valueOf(f.get("order")))));
        for (Map<?, ?> f : files) {
            Root root = roots.get(Integer.parseInt(String.valueOf(f.get("sourceRoot"))));
            Path file = Path.of((String) f.get("root")).resolve((String) f.get("path")).normalize();
            (file.toString().endsWith(".kt") ? rootOfKt : rootOfFile).put(file, root);
        }

        // Kotlin first: javac needs its classes, and its declarations come first in the model.
        KotlinScanner kotlin = new KotlinScanner();
        Errors errors = new Errors();
        JavaScanner java = new JavaScanner();
        List<KotlinCompiler.Found> compilers = compilers(options);
        String classpath = Classpath.build(cp, roots);
        java.kotlin = () -> {   // once the names of the Java classes are known (spec FR-131)
            kotlin.declareAll(rootOfKt, compilers, rootOfFile, classpath);
            errors.outOfMemory = kotlin.outOfMemory;
            if (kotlin.compiler == null) errors.kotlin = new SkippedKotlin(kotlin.files());
        };
        java.classes = kotlin.classes;
        try {
            if (rootOfFile.isEmpty()) java.kotlin.run();
            else java.scan(rootOfFile, classpath, errors);
        } finally {
            kotlin.classes.delete();
        }
        java.refs.resolve();
        kotlin.resolveAll();
        // With --classes: what the compiled classes use, linked to the model (spec FR-070).
        Set<Path> sources = new HashSet<>(rootOfFile.keySet());
        sources.addAll(rootOfKt.keySet());
        Map<Root, Set<String>> leftOut = new LinkedHashMap<>();
        if (options.get("leftOut") instanceof List) {
            for (Object o : (List<?>) options.get("leftOut")) {
                Map<?, ?> f = (Map<?, ?>) o;
                Path dir = Path.of((String) f.get("dir"));
                List<Path> builds = new ArrayList<>(List.of(dir));
                for (Object b : (List<?>) f.get("builds")) builds.add(Path.of((String) b));
                leftOut.put(new Root(dir, dir, (String) f.get("module"), false, builds),
                        Set.of(ClassMode.key((String) f.get("package"), (String) f.get("name"))));
            }
        }
        if (Boolean.TRUE.equals(options.get("classes"))) System.err.println("java: " + new ClassMode().apply(roots, sources, leftOut));
        if (errors.count > 0) {
            System.err.printf("java: %d compile errors; unresolved references are listed under External > (unresolved).%n", errors.count);
            errors.first.forEach(e -> System.err.println("java:   " + e));
        }
        int ktErrors = kotlin.errors.count;
        if (ktErrors > 0) {
            System.err.printf("java: %d errors in the Kotlin code; dependencies on what is unresolved are missing.%n", ktErrors);
            kotlin.errors.first.forEach(e -> System.err.println("java:   " + e));
        }

        List<Object> languages = new ArrayList<>();
        Set<String> javaModules = new LinkedHashSet<>();
        for (Root r : roots) if (rootOfFile.containsValue(r)) javaModules.add(r.module);
        if (!javaModules.isEmpty()) languages.add(language("java", javaModules, "javac", System.getProperty("java.version"), null, errors.count));
        List<Object> causes = errors.count > 0 ? errors.causes() : new ArrayList<>(), skipped = new ArrayList<>();
        KotlinCompiler.Found used = kotlin.compiler;
        if (used != null) {
            Map<String, Object> l = language("kotlin", kotlin.modules(), "kotlinc", used.version(), used.source(), ktErrors);
            l.put("range", KotlinCompiler.RANGE);   // the core compares the declared versions with it (spec FR-164)
            Set<Object> supported = new LinkedHashSet<>();
            for (KotlinCompiler.Found c : compilers) if (KotlinCompiler.inRange(c.version())) supported.add(c.version());
            l.put("supported", new ArrayList<>(supported));
            l.put("read", new ArrayList<Object>(kotlin.readModules()));
            languages.add(l);
        } else for (String m : kotlin.modules()) {
            Map<String, Object> s = new LinkedHashMap<>();
            s.put("module", m);
            s.put("language", "kotlin");
            s.put("reason", kotlin.outOfMemory ? Errors.OUT_OF_MEMORY : "no supported Kotlin compiler found (" + KotlinCompiler.NEEDED + ")");
            skipped.add(s);
            causes.add(kotlin.outOfMemory ? Errors.cause("kotlin", m, Errors.FAILED, Set.of(Errors.OUT_OF_MEMORY)) : Errors.cause("kotlin", m, Errors.TOOLCHAIN, Set.of(KotlinCompiler.NEEDED)));
        }
        causes.addAll(kotlin.errors.causes());
        return fragment(errors.count + ktErrors, causes, languages, skipped);
    }

    /** The Kotlin compilers the core found, the first choice first. */
    private static List<KotlinCompiler.Found> compilers(Map<?, ?> options) {
        List<KotlinCompiler.Found> out = new ArrayList<>();
        if (options.get("kotlin") instanceof List) {
            for (Object o : (List<?>) options.get("kotlin")) {
                Map<?, ?> k = (Map<?, ?>) o;
                List<Path> jars = new ArrayList<>();
                for (Object j : (List<?>) k.get("jars")) jars.add(Path.of((String) j));
                out.add(new KotlinCompiler.Found((String) k.get("version"), (String) k.get("source"), (String) k.get("path"), jars));
            }
        }
        return out;
    }

    static Map<String, Object> language(String language, Set<String> modules, String tool, String version, String source, int errors) {
        Map<String, Object> a = new LinkedHashMap<>();
        a.put("language", language);
        a.put("modules", new ArrayList<Object>(modules));
        a.put("tool", tool);
        a.put("version", version);
        a.put("exact", true);
        if (source != null) a.put("source", source);
        if (errors > 0) a.put("errors", errors);
        return a;
    }

    /** The model of this process as a fragment, in an order the core's merge rebuilds exactly. */
    static String fragment(int errors, List<Object> causes, List<Object> languages, List<Object> left) {
        Map<String, Object> f = new LinkedHashMap<>();
        f.put("contract", CONTRACT);
        f.put("language", "java");
        f.put("errors", errors);
        if (!causes.isEmpty()) f.put("causes", causes);
        if (!left.isEmpty()) f.put("skipped", left);
        f.put("packageSep", ".");
        f.put("languages", languages);
        List<Object> ns = new ArrayList<>(), xs = new ArrayList<>(), es = new ArrayList<>();
        int skipped = 0;
        for (Node n : nodes) {
            String kind = n.kind;
            if (kind.equals("module") || kind.equals("ext-root") || kind.equals("ext-package")) continue;
            if (kind.equals("package")) {   // created here, as the scanners created it (before its files)
                Map<String, Object> p = new LinkedHashMap<>();
                String module = moduleOf(n);
                p.put("kind", "package");
                p.put("module", module);
                p.put("package", n.id.substring(("P:" + module + ":").length()));
                ns.add(p);
                continue;
            }
            if (kind.equals("ext-type")) {
                Map<String, Object> x = new LinkedHashMap<>();
                x.put("id", "x" + n.idx);
                Node pkg = nodes.get(n.parent);
                x.put("package", pkg.q != null ? pkg.q : pkg.name);
                x.put("name", n.name);
                x.put("q", n.q);
                if (n.vis != null) x.put("kind", n.vis);
                xs.add(x);
                continue;
            }
            Node parent = n.parent >= 0 ? nodes.get(n.parent) : null;
            Map<String, Object> o = new LinkedHashMap<>();
            o.put("id", "n" + n.idx);
            o.put("kind", kind);
            if (kind.equals("file")) {
                if (parent == null || !parent.kind.equals("package")) { skipped++; continue; }
                String module = moduleOf(n);
                o.put("path", n.path);
                o.put("lang", String.valueOf(n.path).endsWith(".kt") ? "kotlin" : "java");
                o.put("module", module);
                o.put("package", parent.id.substring(("P:" + module + ":").length()));
                o.put("test", n.test);
                o.put("loc", n.loc);
            } else {
                if (parent == null || parent.kind.equals("module") || parent.kind.equals("package")) { skipped++; continue; }
                o.put("name", n.name);
                o.put("parent", "n" + parent.idx);
                o.put("line", n.line);
                o.put("loc", n.loc);
                if (n.vis != null) o.put("vis", n.vis);
                if (n.isStatic) o.put("static", true);
                o.put("q", n.q);
            }
            ns.add(o);
        }
        for (Edge e : edges.values()) {
            String from = ref(e.from), to = ref(e.to);
            if (from == null || to == null) { skipped++; continue; }
            Map<String, Object> o = new LinkedHashMap<>();
            o.put("from", from);
            o.put("to", to);
            o.put("kind", EDGE_KINDS.get(e.kind));
            o.put("count", e.count);
            o.put("lines", new ArrayList<Object>(e.lines));
            es.add(o);
        }
        if (skipped > 0) System.err.printf("java: %d nodes or dependencies have no place in a fragment and were left out%n", skipped);
        f.put("nodes", ns);
        f.put("externals", xs);
        f.put("edges", es);
        return Json.write(f);
    }

    /** The fragment id of a node an edge may point to: declarations, files and external types. */
    static String ref(int i) {
        Node n = nodes.get(i);
        if (n.kind.equals("ext-type")) return "x" + i;
        if (n.kind.equals("module") || n.kind.equals("package") || n.kind.startsWith("ext")) return null;
        return "n" + i;
    }

    static String moduleOf(Node n) {
        while (n.parent >= 0) n = nodes.get(n.parent);
        return n.name;
    }
}
