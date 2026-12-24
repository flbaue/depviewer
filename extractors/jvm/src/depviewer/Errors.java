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
    /** Where javac looked for a name: a class, an anonymous one of a type, or the type of a variable. */
    private static final Pattern LOCATION = Pattern.compile("location:\\s+\\w+ (?:\\w+ of type |<anonymous )?([\\w$.]+)");
    private static final Pattern NO_LAMBDA = Pattern.compile("incompatible types: ([\\w$.]+) is not a functional interface");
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
    /** The Kotlin types and facades of which it imports static members. */
    private final Map<Path, Set<Node>> statics = new HashMap<>();
    private final List<Member> members = new ArrayList<>();

    /** A member that javac does not find in a type; at is null when it does not say in which. */
    private record Member(String name, String at, Path src, Root root) { }

    /** Module (null if not known) and code, with what is missing. */
    private final Map<List<String>, Set<String>> causes = new LinkedHashMap<>();
    private final Map<Path, List<String>> lines = new HashMap<>();
    private Set<String> kotlinPackages, javaPackages;
    private Map<Integer, Set<Integer>> bases;

    /** Counts an error; src is its file, null without one, and root the source root of that file, null if it has none. */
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
        Matcher location = LOCATION.matcher(message), lambda = NO_LAMBDA.matcher(message);
        if (needed.find()) {   // a library needs another one
            reference(needed.group(1), false, src, root);
        } else if (imp.matches()) {
            boolean isStatic = imp.group(1) != null, all = imp.group(3) != null;
            Node owner = isStatic ? kotlin(imp.group(2), root) : null;
            if (owner != null) statics.computeIfAbsent(src, k -> new HashSet<>()).add(owner);
            reference(isStatic && !all ? packageOf(imp.group(2)) : imp.group(2), all && !isStatic, src, root);
        } else if (missing.find()) {
            String name = missing.group(1);
            if (name.indexOf('.') > 0 && !Character.isUpperCase(name.charAt(0))) reference(name, true, src, root);   // a qualified name in the code
            else if (!type(name.split("\\.")[0], text, src, root)) others.put(src, root);
        } else if (symbol.find()) {
            String kind = symbol.group(1), name = symbol.group(2);
            if (!kind.equals("method") && type(name, text, src, root) || name.equals("super")) return;   // super: its class has an error of its own
            if (kind.equals("class")) others.put(src, root);
            else members.add(new Member(name, location.find() ? location.group(1) : null, src, root));
        } else if (d.getCode().endsWith("does.not.override.superclass")) {
            Matcher method = METHOD.matcher(String.join("\n", text.subList(at, Math.min(at + 5, text.size()))).replaceFirst("^\\s*@\\w+", ""));
            members.add(new Member(method.find() ? method.group(1) : "", null, src, root));
        } else if (!lambda.find() || !type(lambda.group(1), text, src, root)) {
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
        Node n = kotlin(name.indexOf('.') > 0 ? name : qual(packageOf(text), name), root);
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

    /** Whether the project's Kotlin code has the member: one the type inherits, or a static one the file imports. */
    private boolean kotlin(Member m) {
        Set<Node> found = new HashSet<>();
        if (m.at == null) {   // super.name() or an override: of one of the Kotlin types the file names
            for (Node n : kotlinTypes.getOrDefault(m.src, Set.of())) supertypes(n, true, found);
        } else {
            found.addAll(statics.getOrDefault(m.src, Set.of()));
            Node n = Copies.type(m.at, m.root.place);
            if (n == null) n = kotlinTypes.getOrDefault(m.src, Set.of()).stream().filter(k -> k.name.equals(m.at)).findFirst().orElse(null);
            for (; n != null && !n.kind.equals("file") && !n.kind.equals("package"); n = nodes.get(n.parent)) supertypes(n, false, found);   // also the enclosing types
        }
        return declares(found, m.name);
    }

    /** Adds the Kotlin types among a type and its supertypes, and all supertypes of those. */
    private void supertypes(Node n, boolean below, Set<Node> found) {
        below = below || isKotlin(n);
        if (below && !found.add(n)) return;
        for (int s : bases().getOrDefault(n.idx, Set.of())) supertypes(nodes.get(s), below, found);
    }

    /** The direct supertypes of each type; the edges are complete once every file is scanned. */
    private Map<Integer, Set<Integer>> bases() {
        if (bases == null) {
            bases = new HashMap<>();
            for (Edge e : edges.values()) if (EDGE_KINDS.get(e.kind).matches("extends|implements")) bases.computeIfAbsent(e.from, k -> new LinkedHashSet<>()).add(e.to);
        }
        return bases;
    }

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
            if (n != null) return isKotlin(n) ? n : null;
        }
        return null;
    }

    private static boolean isKotlin(Node n) { return n.kotlin || n.path != null && n.path.endsWith(".kt"); }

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
        for (Member m : members) {
            if (libraries.contains(m.src) || others.containsKey(m.src)) continue;   // the file's cause is known
            if (kotlin(m)) cause(m.root.module, KOTLIN, null);
            else others.put(m.src, m.root);
        }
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
