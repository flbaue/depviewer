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
 * The errors of the javac runs that count, and what causes them (spec FR-148): a library that is not on the
 * classpath, from which the file's other errors follow, or the project's Kotlin code, which javac does not
 * see. Nothing has to be done about Kotlin, so an error counts towards it only when what it names is Kotlin.
 * Any other error has no known cause.
 */
final class Errors {

    static final String LIBRARY = "java-library-missing", KOTLIN = "java-kotlin-references",
            PROCESSOR = "processor-crashed", OTHER = "other-errors";

    private static final Pattern PACKAGE = Pattern.compile("(?m)^\\s*package\\s+([\\w$.]+)\\s*;");
    private static final Pattern IMPORT = Pattern.compile("^\\s*import\\s+(static\\s+)?([\\w$]+(?:\\.[\\w$]+)*)(\\.\\*)?\\s*;.*");
    private static final Pattern NO_PACKAGE = Pattern.compile("package ([\\w$.]+) does not exist");
    private static final Pattern SYMBOL = Pattern.compile("symbol:\\s+(\\w+) ([\\w$]+)");
    private static final Pattern NO_CLASS_FILE = Pattern.compile("class file for ([\\w$.]+) not found");
    private static final Pattern METHOD = Pattern.compile("([\\w$]+)\\s*\\(");

    int count;
    /** The first errors, as the scan prints them. */
    final List<String> first = new ArrayList<>();

    /** The files with an error that has no known cause, with their roots, and those that miss a library. */
    private final Map<Path, Root> others = new LinkedHashMap<>();
    private final Set<Path> libraries = new HashSet<>();
    /** The Kotlin types a file's errors name, and the members it does not find, which can be theirs. */
    private final Map<Path, Set<Node>> kotlinTypes = new HashMap<>();
    private final Map<Path, Set<String>> members = new LinkedHashMap<>();
    private final Map<Path, Root> rootOf = new HashMap<>();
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
        rootOf.put(src, root);
        List<String> text = lines.computeIfAbsent(src, s -> read(d.getSource()));
        int at = (int) Math.max(0, Math.min(d.getLineNumber() - 1, text.size()));
        String line = at < text.size() ? text.get(at) : "";
        Matcher imp = IMPORT.matcher(line), missing = NO_PACKAGE.matcher(message), symbol = SYMBOL.matcher(message), needed = NO_CLASS_FILE.matcher(message);
        if (needed.find()) {   // a library needs another one
            reference(needed.group(1), false, src, root);
        } else if (imp.matches()) {
            boolean isStatic = imp.group(1) != null, all = imp.group(3) != null;
            reference(isStatic && !all ? packageOf(imp.group(2)) : imp.group(2), all && !isStatic, src, root);
        } else if (missing.find()) {
            String name = missing.group(1);
            if (name.indexOf('.') > 0 && !Character.isUpperCase(name.charAt(0))) reference(name, true, src, root);   // a qualified name in the code
            else if (!type(name.split("\\.")[0], text, src, root)) others.put(src, root);
        } else if (symbol.find()) {
            String kind = symbol.group(1), name = symbol.group(2);
            if (!kind.equals("method") && type(name, text, src, root) || name.equals("super")) return;   // super: its class has an error of its own
            if (kind.equals("class")) others.put(src, root);
            else member(name, src);
        } else if (d.getCode().endsWith("does.not.override.superclass")) {
            Matcher method = METHOD.matcher(String.join("\n", text.subList(at, Math.min(at + 5, text.size()))).replaceFirst("^\\s*@\\w+", ""));
            member(method.find() ? method.group(1) : "", src);
        } else {
            others.put(src, root);
        }
    }

    /** A class or package that an import, a qualified name or a library names and javac does not find. */
    private void reference(String name, boolean isPackage, Path src, Root root) {
        Node n = kotlin(name, root);
        if (n != null) kotlinTypes.computeIfAbsent(src, k -> new HashSet<>()).add(n);
        if (n != null || isPackage && kotlinPackages().contains(name)) {
            cause(root.module, KOTLIN, null);
        } else if (ours(name, isPackage)) {
            others.put(src, root);
        } else {
            libraries.add(src);
            cause(root.module, LIBRARY, isPackage ? name : packageOf(name));
        }
    }

    /** Whether a simple name is a Kotlin type that the file imports or has in its package, which is then the cause. */
    private boolean type(String name, List<String> text, Path src, Root root) {
        Node n = kotlin(qual(packageOf(text), name), root);
        for (String line : text) {
            Matcher imp = IMPORT.matcher(line);
            if (n != null || !imp.matches()) continue;
            if (imp.group(3) != null) n = kotlin(imp.group(2) + "." + name, root);
            else if (imp.group(2).endsWith("." + name)) n = kotlin(imp.group(2), root);
        }
        if (n == null) return false;
        kotlinTypes.computeIfAbsent(src, k -> new HashSet<>()).add(n);
        cause(root.module, KOTLIN, null);
        return true;
    }

    private void member(String name, Path src) { members.computeIfAbsent(src, k -> new HashSet<>()).add(name); }

    /** Whether one of the Kotlin types declares a member that Java code calls by this name. */
    private static boolean declares(Set<Node> types, String name) {
        if (!types.isEmpty()) for (Node n : nodes) {
            if (n.parent < 0 || !types.contains(nodes.get(n.parent))) continue;
            String member = n.name.replaceFirst("\\(.*", "");
            if (member.equals(name) || name.matches("(get|set|is)" + Pattern.quote(member.isEmpty() ? "" : Character.toUpperCase(member.charAt(0)) + member.substring(1)))) return true;
        }
        return false;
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

    /** Whether a class or package that is not Kotlin belongs to the project's code. */
    private boolean ours(String name, boolean isPackage) {
        for (String q = name; !q.isEmpty(); q = packageOf(q)) if (Copies.java.containsKey(q)) return true;   // a member of a class of the project
        String p = isPackage ? name : packageOf(name);
        return javaPackages().contains(p) || kotlinPackages().contains(p);
    }

    /** The Kotlin type or file facade of the project that a name is, or is in, else null. */
    private static Node kotlin(String name, Root root) {
        for (String q = name; !q.isEmpty(); q = packageOf(q)) {
            Node n = Copies.type(q, root.place);
            if (n == null) n = Copies.any(q);
            if (n != null) return n.kotlin || n.path != null && n.path.endsWith(".kt") ? n : null;
        }
        return null;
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
        members.forEach((src, names) -> {
            Set<Node> types = kotlinTypes.getOrDefault(src, Set.of());
            for (String name : names) if (!declares(types, name)) others.put(src, rootOf.get(src));
        });
        others.forEach((src, root) -> { if (!libraries.contains(src)) cause(root.module, OTHER, null); });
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
