package depviewer;

import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.lang.reflect.InvocationTargetException;
import java.net.URL;
import java.net.URLClassLoader;
import java.nio.file.*;
import java.util.*;
import java.util.function.BiConsumer;
import java.util.function.Consumer;
import java.util.function.Function;

/**
 * Runs the project's Kotlin compiler in this process, with the plugin that reports what it knows (spec FR-052).
 * The plugin is built once for each group of Kotlin versions it links with; its jars lie in this extractor's own.
 */
final class KotlinCompiler {

    /** The supported versions, as messages name them. */
    static final String RANGE = "2.2 to 2.5";

    /** What is missing without one of them, as the cause names it. */
    static final String NEEDED = "Kotlin " + RANGE + " is needed";

    /** A compiler the core found: its version, how and where it was found, and its jars. */
    record Found(String version, String source, String path, List<Path> jars) { }

    /** An error of the compiler: its file (null without one), line, diagnostic name ("" without one) and message. */
    record Problem(Path file, int line, String name, String message) { }

    /** A file and the rows of the plugin about it, or a class for javac. */
    interface Output {
        void row(String[] row);
        void javaClass(Path file, String name, byte[] bytes);
    }

    /** The compiler ran out of memory; another one would too. */
    static final class OutOfMemory extends Exception {
        private static final long serialVersionUID = 1;
    }

    /** The compiler cannot be used; the message says why. */
    static final class Unusable extends Exception {
        private static final long serialVersionUID = 1;

        Unusable(String message, Throwable cause) { super(message, cause); }
    }

    /** Whether a version is in the range; its patch does not count. */
    static boolean inRange(String version) { return version.matches("2\\.[2-5](\\D.*)?"); }

    /** The build of the plugin for a version, or null if it is outside the range. */
    static String build(String version) {
        if (!inRange(version)) return null;
        String[] p = version.split("[.-]");
        try {
            int minor = Integer.parseInt(p[1]), patch = p.length > 2 ? Integer.parseInt(p[2]) : 0;
            return minor >= 4 ? "2.4" : minor == 3 && patch >= 20 ? "2.3" : "2.2";
        } catch (NumberFormatException e) {
            return null;
        }
    }

    private final Found found;

    private final Path dir, plugin;
    private final URLClassLoader loader;

    KotlinCompiler(Found found) throws IOException, Unusable {
        this.found = found;
        dir = Files.createTempDirectory("depviewer-kotlin");
        dir.toFile().deleteOnExit();   // before its files, as the last one named goes first
        plugin = dir.resolve("plugin.jar");
        try (InputStream in = KotlinCompiler.class.getResourceAsStream("/kotlin/plugin-" + build(found.version) + ".jar")) {
            if (in == null) {
                Files.delete(dir);
                throw new Unusable("this build has no plugin for Kotlin " + found.version, null);
            }
            Files.copy(in, plugin);
        }
        List<URL> urls = new ArrayList<>(List.of(plugin.toUri().toURL()));
        for (Path jar : found.jars) urls.add(jar.toUri().toURL());
        // Nothing of this process: the compiler brings its own libraries.
        loader = new URLClassLoader(urls.toArray(new URL[0]), ClassLoader.getPlatformClassLoader());
    }

    void close() throws IOException {
        loader.close();
        try (var walk = Files.walk(dir)) {
            walk.sorted(Comparator.reverseOrder()).forEach(f -> { if (!f.toFile().delete()) f.toFile().deleteOnExit(); });
        }
    }

    private Path end() throws Unusable {
        Path file = dir.resolve("depviewer-end.kt");
        try {
            return Files.write(file, new byte[0]);
        } catch (IOException e) {
            throw new Unusable("no temporary file can be written", e);
        }
    }

    /** Analyses the fragments. Java classes extend types with the names in extended. */
    List<Problem> run(List<KotlinFragments.Fragment> fragments, List<Path> javaRoots, String classpath, Function<Path, String> module, Set<String> extended, Output out) throws Unusable, OutOfMemory {
        List<String> args = new ArrayList<>(List.of("-no-stdlib", "-no-reflect", "-nowarn", "-Xrender-internal-diagnostic-names",
                "-Xcontext-parameters", "-Xexpect-actual-classes", "-Xskip-metadata-version-check", "-Xskip-prerelease-check",
                "-d", dir.resolve("out").toString()));   // nothing is written there
        // The project's Kotlin library first, else the compiler's.
        List<String> cp = new ArrayList<>(classpath.isEmpty() ? List.of() : List.of(classpath));
        for (Path jar : found.jars) if (jar.getFileName().toString().matches("kotlin-stdlib(-\\d.*)?\\.jar")) cp.add(jar.toString());
        args.add("-cp");
        args.add(String.join(File.pathSeparator, cp));
        List<String> names = new ArrayList<>(), refines = new ArrayList<>(), sources = new ArrayList<>();
        if (fragments.size() > 1) {
            args.add("-Xmulti-platform");
            // The compiler checks what classes inherit with the view of the last fragment, so an empty one that sees all of them ends the run.
            int last = fragments.size();
            for (int i = 0; i < last; i++) {
                refines.add("f" + last + ":f" + i);
                names.add("f" + i);
                for (int j : fragments.get(i).uses()) refines.add("f" + i + ":f" + j);
                for (KotlinNames f : fragments.get(i).files()) sources.add("f" + i + ":" + f.file);
            }
            names.add("f" + last);
            sources.add("f" + last + ":" + end());
            args.add(end().toString());
        }
        for (KotlinFragments.Fragment f : fragments) for (KotlinNames n : f.files()) args.add(n.file.toString());
        // The command line would split these at each comma, which a path can have.
        List<List<String>> lists = List.of(List.of(plugin.toString()), javaRoots.stream().map(Path::toString).toList(), names, refines, sources, List.copyOf(extended));
        return run(args, lists, module, out);
    }

    private List<Problem> run(List<String> args, List<List<String>> lists, Function<Path, String> module, Output out) throws Unusable, OutOfMemory {
        List<Problem> problems = new ArrayList<>();
        Consumer<String[]> rows = out::row;
        BiConsumer<String, byte[]> classes = (name, bytes) -> {
            int n = name.lastIndexOf('\n');
            out.javaClass(Path.of(name.substring(0, n)), name.substring(n + 1), bytes);
        };
        Consumer<String[]> errors = e -> problems.add(problem(e));
        Function<String, String> moduleOf = f -> module.apply(Path.of(f));
        Throwable[] failed = {null};
        Object[] unfit = {""};
        // Deeply nested code needs a deep stack.
        Thread t = new Thread(null, () -> {
            try {
                unfit[0] = loader.loadClass("depviewer.kotlin.Run").getMethod("run", String[].class, List.class, Consumer.class, BiConsumer.class, Consumer.class, Function.class)
                        .invoke(null, args.toArray(new String[0]), lists, rows, classes, errors, moduleOf);
            } catch (InvocationTargetException e) {
                failed[0] = e.getCause();
            } catch (ReflectiveOperationException | LinkageError e) {
                failed[0] = e;
            }
        }, "kotlin", 256L << 20);
        t.setContextClassLoader(loader);
        t.start();
        try {
            t.join();
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        String memory = OutOfMemoryError.class.getName();
        if (failed[0] instanceof OutOfMemoryError || problems.stream().anyMatch(p -> p.file == null && p.message.contains(memory))) throw new OutOfMemory();
        if (failed[0] != null || !unfit[0].equals("")) throw new Unusable(String.valueOf(failed[0] != null ? failed[0] : unfit[0]), failed[0]);
        return problems;
    }

    private static final java.util.regex.Pattern NAMED = java.util.regex.Pattern.compile("^\\[([A-Z_0-9]+)\\] (.*)", java.util.regex.Pattern.DOTALL);
    private static final java.util.regex.Pattern GAVE_UP = java.util.regex.Pattern.compile("Somewhere in file (.+?\\.kt): ");

    private static Problem problem(String[] e) {
        var m = NAMED.matcher(e[2]);
        boolean named = m.matches();
        String message = named ? m.group(2) : e[2];
        var gaveUp = GAVE_UP.matcher(message);
        if (e[0].isEmpty() && gaveUp.find()) return new Problem(Path.of(gaveUp.group(1)).normalize(), 0, CRASH, message);
        return new Problem(e[0].isEmpty() ? null : Path.of(e[0]).normalize(), Integer.parseInt(e[1]), named ? m.group(1) : "", message);
    }

    /** The name of the problem of a file that ended the compiler's run. */
    static final String CRASH = "CRASH";
}
