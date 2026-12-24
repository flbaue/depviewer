package depviewer;

import javax.tools.Diagnostic;
import javax.tools.JavaFileObject;
import java.io.IOException;
import java.nio.file.Path;
import java.util.*;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import static depviewer.Model.*;

/**
 * The errors of the javac runs that count, and what causes them (spec FR-148). A failed import tells the
 * cause of a file's errors: a class of the project's Kotlin code, which javac does not see, or a library
 * that is not on the classpath. The file's other errors follow from it. Any other error has no known cause.
 */
final class Errors {

    static final String LIBRARY = "java-library-missing", KOTLIN = "java-kotlin-references",
            PROCESSOR = "processor-crashed", OTHER = "other-errors";

    private static final Pattern PACKAGE = Pattern.compile("(?m)^\\s*package\\s+([\\w$.]+)\\s*;");
    private static final Pattern IMPORT = Pattern.compile("^\\s*import\\s+(static\\s+)?([\\w$]+(?:\\.[\\w$]+)*)(\\.\\*)?\\s*;.*");
    private static final Pattern NO_PACKAGE = Pattern.compile("package ([\\w$.]+) does not exist");
    private static final Pattern SYMBOL = Pattern.compile("symbol:\\s+\\w+ ([\\w$]+)");

    int count;
    /** The first errors, as the scan prints them. */
    final List<String> first = new ArrayList<>();

    /** An error that names no import: it follows from one of its file, or has no known cause. */
    private final Map<Path, Root> open = new LinkedHashMap<>();
    private final Set<Path> explained = new HashSet<>();
    /** Module (null if not known) and code, with what is missing. */
    private final Map<List<String>, Set<String>> causes = new LinkedHashMap<>();
    private final Map<Path, List<String>> lines = new HashMap<>();
    private Set<String> kotlinPackages, javaPackages;

    /** Counts an error; src is its file, null without one, and root the source root of that file, null if it has none. */
    void add(Diagnostic<? extends JavaFileObject> d, Path src, Root root) {
        String message = d.getMessage(Locale.ENGLISH);
        add((src == null ? "" : src.getFileName() + ":" + d.getLineNumber() + ": ") + message.lines().findFirst().orElse(""));
        if (src == null || root == null) {
            cause(null, OTHER, null);
            return;
        }
        List<String> text = lines.computeIfAbsent(src, s -> read(d.getSource()));
        String line = d.getLineNumber() > 0 && d.getLineNumber() <= text.size() ? text.get((int) d.getLineNumber() - 1) : "";
        Matcher imp = IMPORT.matcher(line), missing = NO_PACKAGE.matcher(message), symbol = SYMBOL.matcher(message);
        String code = null, name = null;
        if (imp.matches()) {
            name = imp.group(2);
            if (imp.group(1) != null && imp.group(3) == null) name = packageOf(name);   // a static member's class
            code = of(name, imp.group(1) == null && imp.group(3) != null, root);
            if (code.equals(LIBRARY) && (imp.group(1) != null || imp.group(3) == null)) name = packageOf(name);
        } else if (missing.find() && missing.group(1).indexOf('.') > 0 && !Character.isUpperCase(missing.group(1).charAt(0))) {   // a qualified name in the code
            name = missing.group(1);
            code = of(name, true, root);
        } else {
            String simple = missing.reset().find() ? missing.group(1) : symbol.find() ? symbol.group(1) : null;
            if (simple != null && kotlin(qual(packageOf(text), simple), root)) code = KOTLIN;   // of its own package, without an import
        }
        if (code == null) {
            open.put(src, root);
            return;
        }
        explained.add(src);
        cause(root.module, code, code.equals(LIBRARY) ? name : null);
    }

    /** Counts the crash of an annotation processor, which is of no one module. */
    void crash(String what) {
        add("annotation processor: " + what);
        cause(null, PROCESSOR, null);
    }

    private void add(String text) {
        count++;
        if (first.size() < 5) first.add(text);
    }

    private void cause(String module, String code, String name) {
        Set<String> names = causes.computeIfAbsent(Arrays.asList(module, code), k -> new TreeSet<>());
        if (name != null) names.add(name);
    }

    /** What the failed reference to a class, or to a package, is about. */
    private String of(String name, boolean isPackage, Root root) {
        if (kotlin(name, root) || isPackage && kotlinPackages().contains(name)) return KOTLIN;
        for (String q = name; !q.isEmpty(); q = packageOf(q)) if (Copies.java.containsKey(q)) return OTHER;   // a member of a class of the project
        return javaPackages().contains(isPackage ? name : packageOf(name)) ? OTHER : LIBRARY;
    }

    /** Whether a name is a Kotlin type or file facade of the project, or in one. */
    private static boolean kotlin(String name, Root root) {
        for (String q = name; !q.isEmpty(); q = packageOf(q)) {
            Node n = Copies.type(q, root.place);
            if (n == null) n = Copies.any(q);
            if (n != null) return n.kotlin || n.path != null && n.path.endsWith(".kt");
        }
        return false;
    }

    private Set<String> kotlinPackages() {
        if (kotlinPackages == null) {
            kotlinPackages = new HashSet<>();
            for (Node n : nodes) if (n.kind.equals("file") && n.path.endsWith(".kt")) kotlinPackages.add(String.valueOf(nodes.get(n.parent).q));
        }
        return kotlinPackages;
    }

    private Set<String> javaPackages() {
        if (javaPackages == null) {
            javaPackages = new HashSet<>();
            for (String q : Copies.java.keySet()) javaPackages.add(packageOf(q));
        }
        return javaPackages;
    }

    private static String packageOf(String q) { return q.substring(0, Math.max(0, q.lastIndexOf('.'))); }

    private static String packageOf(List<String> text) {
        Matcher m = PACKAGE.matcher(String.join("\n", text));
        return m.find() ? m.group(1) : "";
    }

    private static List<String> read(JavaFileObject source) {
        try {
            return source.getCharContent(true).toString().lines().collect(java.util.stream.Collectors.toList());
        } catch (IOException e) {
            return List.of();
        }
    }

    /** The causes as the contract has them (CC-002). */
    List<Object> causes() {
        open.forEach((src, root) -> { if (!explained.contains(src)) cause(root.module, OTHER, null); });
        List<Object> out = new ArrayList<>();
        causes.forEach((key, names) -> {
            Map<String, Object> c = new LinkedHashMap<>();
            c.put("code", key.get(1));
            c.put("language", "java");
            if (key.get(0) != null) c.put("module", key.get(0));
            if (!names.isEmpty()) c.put("names", new ArrayList<Object>(names));
            out.add(c);
        });
        return out;
    }
}
