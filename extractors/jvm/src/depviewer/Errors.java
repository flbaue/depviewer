package depviewer;

import javax.tools.Diagnostic;
import javax.tools.JavaFileObject;
import java.io.IOException;
import java.nio.file.Path;
import java.util.*;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * The errors of the javac runs that count, and what causes them (spec FR-148): a library that is not on the
 * classpath, or Kotlin code that was skipped for want of a compiler (spec FR-052). The file's other errors follow
 * from these. Any other error has no known cause.
 */
final class Errors {

    static final String LIBRARY = "java-library-missing", TOOLCHAIN = "toolchain-missing", FAILED = "extractor-failed",
            PROCESSOR = "processor-crashed", OTHER = "other-errors";
    /** What a cause names then. */
    static final String OUT_OF_MEMORY = "the Kotlin compiler ran out of memory, set DEPVIEWER_JAVA_OPTS=-Xmx4g or more";

    private static final Pattern IMPORT = Pattern.compile("^\\s*import\\s+(static\\s+)?([\\w$]+(?:\\.[\\w$]+)*)(\\.\\*)?\\s*;.*");
    private static final Pattern NO_PACKAGE = Pattern.compile("package ([\\w$.]+) does not exist");
    private static final Pattern SYMBOL = Pattern.compile("symbol:\\s+(\\w+) ([\\w$]+)");
    private static final Pattern NO_CLASS_FILE = Pattern.compile("class file for ([\\w$.]+) not found");

    int count;
    /** The first errors, as the scan prints them. */
    final List<String> first = new ArrayList<>();
    /** The Kotlin code that no compiler analysed; without any, no error comes from it. */
    SkippedKotlin kotlin = new SkippedKotlin(List.of());
    /** Whether that is so because the Kotlin compiler ran out of memory. */
    boolean outOfMemory;

    /** The files with an error that has no known cause, with their roots, and those that miss a library or skipped Kotlin code. */
    private final Map<Path, Root> others = new LinkedHashMap<>();
    private final Set<Path> known = new HashSet<>();
    /** What the errors without a cause in those files say, to tell once every file is scanned whether skipped Kotlin code is behind them. */
    private final Map<Path, List<String>> unclear = new HashMap<>();

    /** Module (null if not known) and code, with what is missing. */
    private final Map<List<String>, Set<String>> causes = new LinkedHashMap<>();
    private final Map<Path, List<String>> lines = new HashMap<>();
    private Set<String> packages;

    /** Counts an error; src is its file, null without one, and root its source root, null if it has none. */
    void add(Diagnostic<? extends JavaFileObject> d, Path src, Root root) {
        String message = d.getMessage(Locale.ENGLISH);
        add((src == null ? "" : src.getFileName() + ":" + d.getLineNumber() + ": ") + message.lines().findFirst().orElse(""));
        if (src == null || root == null) {
            cause(null, OTHER, null);
            return;
        }
        List<String> text = lines.computeIfAbsent(src, s -> read(d.getSource()));
        int at = (int) Math.max(0, Math.min(d.getLineNumber() - 1, text.size()));
        String line = at < text.size() ? text.get(at) : "";
        Matcher imp = IMPORT.matcher(line), missing = NO_PACKAGE.matcher(message), symbol = SYMBOL.matcher(message), needed = NO_CLASS_FILE.matcher(message);
        boolean explained = false;
        if (needed.find()) {   // a library needs another one
            explained = reference(needed.group(1), false, src, root);
        } else if (imp.matches()) {
            boolean isStatic = imp.group(1) != null, all = imp.group(3) != null;
            explained = reference(isStatic && !all ? packageOf(imp.group(2)) : imp.group(2), all && !isStatic, src, root);
        } else if (missing.find()) {
            String name = missing.group(1);
            if (name.indexOf('.') > 0 && !Character.isUpperCase(name.charAt(0))) explained = reference(name, true, src, root);   // a qualified name in the code
            else explained = (kotlin.isType(name.split("\\.")[0]) || kotlin.declares(name, true)) && skipped(src, root);
        } else if (symbol.find()) {
            String kind = symbol.group(1), name = symbol.group(2);
            if (name.equals("super")) return;   // its class has an error of its own
            explained = (kotlin.isType(name) || !kind.equals("class") && kotlin.isMember(name)) && skipped(src, root);
        }
        if (explained) return;
        others.put(src, root);
        unclear.computeIfAbsent(src, k -> new ArrayList<>()).add(line + "\n" + message);
    }

    /** Whether a class or package that an import, a qualified name or a library names and javac does not find has a known cause. */
    private boolean reference(String name, boolean isPackage, Path src, Root root) {
        if (kotlin.declares(name, isPackage)) return skipped(src, root);
        if (ours(name, isPackage) || kotlin.declares(isPackage ? name : packageOf(name), true)) return false;
        known.add(src);
        cause(root.module, LIBRARY, isPackage ? name : packageOf(name));
        return true;
    }

    private boolean skipped(Path src, Root root) {
        if (kotlin.isEmpty()) return false;
        known.add(src);
        cause(root.module, outOfMemory ? FAILED : TOOLCHAIN, outOfMemory ? OUT_OF_MEMORY : KotlinCompiler.NEEDED);
        return true;
    }

    /** Counts the crash of an annotation processor, which is of no one module. */
    void crash(String what) {
        add("annotation processor: " + what);
        cause(null, PROCESSOR, null);
    }

    private final Set<Path> broken = new HashSet<>();

    /** Counts once a file in which javac threw an exception: what follows there can be missing (spec FR-148). */
    void brokenOff(Path src, Root root, Throwable why) {
        if (!broken.add(src)) return;
        String text = root.projectDir.relativize(src).toString().replace('\\', '/') + ": " + first(why);
        System.err.println("java: javac broke off in " + text);
        add(text);
        others.put(src, root);
        unclear.computeIfAbsent(src, k -> new ArrayList<>()).add("");
    }

    /** Counts once that javac broke off in no file of the project, such as in a Java file on the classpath: errors can be missing. */
    void brokenOff(Throwable why) {
        if (!broken.add(null)) return;
        add("javac broke off outside the project's files: " + first(why));
        cause(null, OTHER, null);
    }

    /** The first line of the innermost cause. */
    private static String first(Throwable why) {
        while (why.getCause() != null && why.getCause() != why) why = why.getCause();
        return String.valueOf(why).lines().findFirst().orElse("");
    }

    private void add(String text) {
        count++;
        if (first.size() < 5) first.add(text);
    }

    private void cause(String module, String code, String name) {
        Set<String> names = causes.computeIfAbsent(Arrays.asList(module, code), k -> new TreeSet<>());
        if (name != null) names.add(name);
    }

    /** Whether a class or package belongs to the project, or would if it existed. */
    private boolean ours(String name, boolean isPackage) {
        for (String q = name; !q.isEmpty(); q = packageOf(q)) if (Copies.all.containsKey(q)) return true;   // a member of a class of the project
        return packages().contains(isPackage ? name : packageOf(name));
    }

    private Set<String> packages() {
        if (packages == null) {
            packages = new HashSet<>();
            for (String q : Copies.all.keySet()) packages.add(packageOf(q));
        }
        return packages;
    }

    private static String packageOf(String q) { return q.substring(0, Math.max(0, q.lastIndexOf('.'))); }

    private static List<String> read(JavaFileObject source) {
        try {
            return source.getCharContent(true).toString().lines().collect(java.util.stream.Collectors.toList());
        } catch (IOException e) {
            return List.of();
        }
    }

    /** The causes as the contract has them (CC-002). */
    List<Object> causes() {
        Set<String> heirs = kotlin.isEmpty() || others.isEmpty() ? Set.of() : kotlin.heirs();
        others.forEach((src, root) -> {
            if (known.contains(src)) return;
            if (unclear.get(src).stream().allMatch(e -> SkippedKotlin.names(e, heirs))) skipped(src, root);
            else cause(root.module, OTHER, null);
        });
        List<Object> out = new ArrayList<>();
        causes.forEach((key, names) -> out.add(cause("java", key.get(0), key.get(1), names)));
        return out;
    }

    static Map<String, Object> cause(String language, String module, String code, Set<String> names) {
        Map<String, Object> c = new LinkedHashMap<>();
        c.put("code", code);
        c.put("language", language);
        if (module != null) c.put("module", module);
        if (!names.isEmpty()) c.put("names", new ArrayList<Object>(names));
        return c;
    }
}
