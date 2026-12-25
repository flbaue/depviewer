package depviewer;

import java.io.IOException;
import java.nio.file.*;
import java.nio.file.attribute.BasicFileAttributes;
import java.util.*;
import java.util.function.Predicate;
import java.util.regex.Pattern;
import static depviewer.Model.*;

/** Kotlin: analysed by the project's own compiler, so references are resolved exactly (spec FR-052). */
final class KotlinScanner {

    /** The files that are in the scan, in the order of the model. */
    private final Map<Path, KotlinNames> files = new LinkedHashMap<>();
    private final Map<Path, List<String[]>> rows = new HashMap<>();
    /** The nodes of declarations by the key the plugin gives them. */
    private final Map<String, Node> byKey = new HashMap<>();
    /** Members of the project's Java classes by class and name. */
    private Map<String, List<Node>> javaMembers;

    /** How often the files are analysed again without one in which the compiler broke off. */
    private static final int MAX_CRASHES = 5;

    final KotlinClasses classes = new KotlinClasses();
    final KotlinErrors errors = new KotlinErrors(files);
    /** The compiler that analysed the files, or null if none could. */
    KotlinCompiler.Found compiler;
    /** Whether the compiler ran out of memory, so that no other one was tried. */
    boolean outOfMemory;

    /** Analyses the files with the first compiler that is supported and starts, and adds their declarations to the model; without one, nothing is added. */
    void declareAll(Map<Path, Root> rootOfFile, List<KotlinCompiler.Found> found, Map<Path, Root> java, String classpath) throws IOException {
        rootOfFile.forEach((file, root) -> files.put(file, new KotlinNames(file, root)));
        if (files.isEmpty()) return;
        for (KotlinCompiler.Found c : found) {
            String where = "java: Kotlin " + c.version() + " (" + c.source() + ": " + c.path() + ")";
            if (c.jars().isEmpty()) {
                System.err.println(c.source().equals("override") ? "java: DEPVIEWER_KOTLIN names no Kotlin compiler: " + c.path()
                        : "java: Kotlin " + c.version() + " (project) is not in the caches of Gradle and Maven, or not completely");
                continue;
            }
            if (KotlinCompiler.build(c.version()) == null) {
                System.err.println(where + " is not supported (needs " + KotlinCompiler.RANGE + "), trying the next one");
                continue;
            }
            try {
                KotlinCompiler k = new KotlinCompiler(c);
                try {
                    compile(k, java, classpath);
                } finally {
                    k.close();
                }
            } catch (KotlinCompiler.Unusable e) {
                System.err.println(where + " cannot be used: " + e.getMessage() + ", trying the next one");
                continue;
            } catch (KotlinCompiler.OutOfMemory e) {
                System.err.println(where + " ran out of memory");
                outOfMemory = true;
                break;
            }
            System.err.println(where + " for " + String.join(", ", modules()));
            compiler = c;
            break;
        }
        if (compiler == null) return;
        errors.files();
        for (KotlinNames f : files.values()) names(f);
        for (KotlinNames f : files.values()) declare(f);
        for (KotlinNames f : files.values()) javaNames(f);   // a delegated member can be declared in a later file
    }

    /** The modules with Kotlin files, in the order of the files. */
    Set<String> modules() {
        Set<String> out = new LinkedHashSet<>();
        for (KotlinNames f : files.values()) out.add(f.root.module);
        return out;
    }

    /** Those with a file the compiler read. */
    Set<String> readModules() {
        Set<String> out = new LinkedHashSet<>();
        for (KotlinNames f : files.values()) if (f.problem == null) out.add(f.root.module);
        return out;
    }

    private void compile(KotlinCompiler compiler, Map<Path, Root> java, String classpath) throws IOException, KotlinCompiler.Unusable, KotlinCompiler.OutOfMemory {
        Set<Root.Place> alone = new LinkedHashSet<>();
        for (KotlinNames f : files.values()) if (f.problem == null && f.used().keySet().stream().anyMatch(n -> javaCopy(n, f.root.place))) alone.add(f.root.place);
        for (int left = MAX_CRASHES; ; left--) {
            List<KotlinNames> good = files.values().stream().filter(f -> f.problem == null).toList();
            if (good.isEmpty()) return;
            rows.clear();
            classes.clear();
            List<KotlinFragments.Fragment> fragments = KotlinFragments.of(good, Copies.java);
            List<KotlinCompiler.Problem> problems = new ArrayList<>();
            List<Root.Place> runs = new ArrayList<>(alone);
            if (good.stream().anyMatch(f -> !alone.contains(f.root.place))) runs.add(null);
            for (int i = 0; i < runs.size(); i++) {
                Root.Place place = runs.get(i);
                Predicate<Path> counts = f -> files.containsKey(f) && (place == null ? !alone.contains(files.get(f).root.place) : files.get(f).root.place.equals(place));
                List<KotlinFragments.Fragment> needed = KotlinFragments.needed(fragments, f -> counts.test(f.file));
                for (KotlinCompiler.Problem p : compiler.run(needed, javaRoots(java, place), classpath, f -> module(files.get(f)), classes.extended, output(counts))) {
                    if (p.name().equals(KotlinCompiler.CRASH) || (p.file() == null ? place == runs.get(0) : counts.test(p.file()))) problems.add(p);
                }
                if (place != null) continue;
                for (Root.Place again : inherited(problems, fragments)) {
                    problems.removeIf(p -> p.file() != null && files.get(p.file()).root.place.equals(again));
                    files.values().stream().filter(f -> f.root.place.equals(again)).forEach(f -> rows.remove(f.file));
                    classes.clear(again);
                    runs.add(again);
                }
            }
            boolean again = false;
            if (rows.isEmpty() && problems.stream().noneMatch(p -> p.name().equals(KotlinCompiler.CRASH))) {   // such as options it does not take
                throw new KotlinCompiler.Unusable(problems.isEmpty() ? "it analysed no file" : cause(problems.get(0).message()), null);
            }
            for (KotlinCompiler.Problem p : problems) {
                KotlinNames f = p.file() == null ? null : files.get(p.file());
                if (!p.name().equals(KotlinCompiler.CRASH) || f == null || f.problem != null) continue;
                System.err.println("java: the Kotlin compiler broke off in " + f.path() + ": " + cause(p.message()));
                f.problem = "not read: the compiler broke off";
                again = true;
            }
            if (again && left > 0) continue;   // without the file
            if (again) throw new KotlinCompiler.Unusable("it broke off in " + (MAX_CRASHES + 1) + " files", null);
            problems.forEach(errors::add);
            return;
        }
    }

    /** The compiler's names of errors in what a class inherits. */
    private static final Pattern INHERITED = Pattern.compile("SUPERTYPE|OVERRID|NOT_IMPLEMENTED|INHERITED|ACCESS_PRIVILEGE|VIRTUAL_MEMBER");

    /**
     * The places with an error in what a class inherits. The compiler checks that with one view for all places, which has only one
     * of the copies of a type. So a place that is a fragment of its own needs a run of its own to tell.
     */
    private Set<Root.Place> inherited(List<KotlinCompiler.Problem> problems, List<KotlinFragments.Fragment> fragments) {
        Set<Root.Place> out = new LinkedHashSet<>();
        if (fragments.size() == 1 || problems.stream().anyMatch(p -> p.name().equals(KotlinCompiler.CRASH))) return out;
        for (KotlinCompiler.Problem p : problems) if (p.file() != null && INHERITED.matcher(p.name()).find()) out.add(files.get(p.file()).root.place);
        for (KotlinFragments.Fragment f : fragments) if (f.files().stream().map(k -> k.root.place).distinct().count() > 1) f.files().forEach(k -> out.remove(k.root.place));
        return out;
    }

    /** Whether the Java class has copies of which the place sees a certain one. The compiler takes the first it finds, so the place needs a run of its own. */
    private static boolean javaCopy(String name, Root.Place place) { return Copies.java.getOrDefault(name, List.of()).size() > 1 && Copies.seen(name, place) != null; }

    /** Keeps what the compiler says about the files that count. */
    private KotlinCompiler.Output output(Predicate<Path> counts) {
        return new KotlinCompiler.Output() {
            @Override
            public void row(String[] row) {
                Path file = Path.of(row[0].equals("jvm") || row[0].equals("file") ? row[1] : row[1].substring(0, row[1].lastIndexOf('@'))).normalize();
                if (!counts.test(file)) return;
                List<String[]> of = rows.computeIfAbsent(file, k -> new ArrayList<>());
                of.add(row[0].equals("file") ? 0 : of.size(), row);
            }

            @Override
            public void javaClass(Path file, String name, byte[] bytes) { if (counts.test(file)) classes.add(files.get(file).root.place, name, bytes); }
        };
    }

    /** The first cause of the exception in a message, which has its stack trace. */
    private static String cause(String message) {
        List<String> lines = message.lines().filter(l -> l.startsWith("Caused by: ")).toList();
        return lines.isEmpty() ? message.lines().findFirst().orElse("") : lines.get(lines.size() - 1).substring(11);
    }

    /** The name Gradle gives the module of a file, which is part of the names of internal members. */
    private static String module(KotlinNames f) {
        String set = f.root.place.set();
        return set.isEmpty() || set.equals("main") ? f.root.module : f.root.module + "_" + set;
    }

    /**
     * Where the compiler finds the Java code: the folders of the source sets, and single files outside of them. Of a folder with files
     * that are not in the scan, such as excluded ones, only the others count. Those of the place come first, then those of its module.
     */
    private List<Path> javaRoots(Map<Path, Root> java, Root.Place place) throws IOException {
        List<Map.Entry<Path, Root>> sorted = new ArrayList<>(java.entrySet());
        if (place != null) sorted.sort(Comparator.comparingInt(e -> e.getValue().place.equals(place) ? 0 : e.getValue().place.module().equals(place.module()) ? 1 : 2));
        Set<Path> out = new LinkedHashSet<>();
        for (var e : sorted) out.add(e.getValue().place.set().isEmpty() || !whole(e.getValue().dir, java.keySet()) ? e.getKey() : e.getValue().dir);
        return List.copyOf(out);
    }

    private final Map<Path, Boolean> whole = new HashMap<>();

    private boolean whole(Path dir, Set<Path> scanned) throws IOException {
        Boolean known = whole.get(dir);
        if (known != null) return known;
        boolean[] all = {true};
        Files.walkFileTree(dir, new SimpleFileVisitor<>() {
            @Override
            public FileVisitResult visitFile(Path f, BasicFileAttributes a) {
                String name = f.getFileName().toString();
                if (name.endsWith(".java") && !name.contains("-") && !scanned.contains(f.normalize())) all[0] = false;   // not package-info.java
                return all[0] ? FileVisitResult.CONTINUE : FileVisitResult.TERMINATE;
            }

            @Override
            public FileVisitResult visitFileFailed(Path f, IOException e) { return FileVisitResult.CONTINUE; }
        });
        whole.put(dir, all[0]);
        return all[0];
    }

    // ---------------------------------------------------------------- declarations

    private void names(KotlinNames f) {
        boolean members = false;
        for (String[] r : rows.getOrDefault(f.file, List.of())) {
            if (!r[0].equals("decl") || !r[2].isEmpty()) continue;
            if (isMember(r[3])) members = true;
            else Copies.add(qual(f.pkg, r[4]), f.root.place, false);
        }
        if (members) Copies.add(qual(f.pkg, facade(f)), f.root.place, false);
    }

    private static boolean isMember(String kind) { return Set.of("method", "field", "ctor", "enumconst").contains(kind); }

    /** The class that holds the functions and properties of a file, as the compiler says. */
    private String facade(KotlinNames f) {
        List<String[]> r = rows.getOrDefault(f.file, List.of());
        return r.isEmpty() ? "" : r.get(0)[3];
    }

    private void declare(KotlinNames f) {
        List<String[]> own = rows.getOrDefault(f.file, List.of());
        String pkg = own.isEmpty() ? f.pkg : own.get(0)[2];
        Node file = node("F:" + f.root.module + ":" + f.path(), f.file.getFileName().toString(), "file", packageNode(f.root.module, pkg));
        file.path = f.path();
        file.test = f.root.test;
        file.place = f.root.place;
        file.line = 1;
        file.loc = Math.max(1, f.lines);
        if (own.isEmpty()) return;
        String facade = qual(pkg, facade(f)), facadeCopy = Copies.prefix(facade, f.root.place);
        byId.putIfAbsent("T:" + facadeCopy + facade, file);
        Map<String, String> copyOf = new HashMap<>();   // by key: what the ids of a type's members hold
        for (String[] r : own) {
            if (!r[0].equals("decl")) continue;
            Node parent = r[2].isEmpty() ? file : byKey.get(r[2]);
            if (parent == null) continue;
            String q = parent == file ? qual(isMember(r[3]) ? facade : pkg, "") : parent.q + ".";
            if (parent == file && isMember(r[3])) q = facade + ".";
            else if (parent == file) q = pkg.isEmpty() ? "" : pkg + ".";
            String copy = parent != file ? copyOf.get(r[2]) : isMember(r[3]) ? facadeCopy : Copies.prefix(q + r[4], f.root.place);
            copyOf.put(r[1], copy);
            byKey.put(r[1], isMember(r[3]) ? member(r, parent, copy, q) : type(r, parent, copy, q));
        }
    }

    /** What javac calls the declarations of a file, and those its classes delegate. */
    private void javaNames(KotlinNames f) {
        for (String[] r : rows.getOrDefault(f.file, List.of())) {
            if (!r[0].equals("jvm") || !byKey.containsKey(r[4])) continue;
            String owner = r[2].replace('$', '.'), top = Copies.top(owner);
            int open = r[3].indexOf('(');
            String name = open < 0 ? r[3] : r[3].substring(0, open) + r[3].substring(open).replace('$', '.');
            byId.putIfAbsent("M:" + (top == null ? "" : Copies.prefix(top, f.root.place)) + owner + "#" + name, byKey.get(r[4]));
        }
    }

    private static Node type(String[] r, Node parent, String copy, String q) {
        Node n = node("T:" + copy + q + r[4], r[4], r[3], parent.idx);
        n.q = q + r[4];
        return place(n, r, parent);
    }

    /** A member is named by its source: the receiver, the name and the types of the parameters as they are written. */
    private static Node member(String[] r, Node parent, String copy, String q) {
        String receiver = r[9].isEmpty() ? "" : r[9] + ".", name = r[4], id = receiver + name;
        List<String> params = Arrays.asList(r).subList(10, r.length);
        String shown = simple(receiver) + (name.equals("<init>") ? parent.name : name);
        if (r[3].equals("method") || r[3].equals("ctor")) {
            id += "(" + String.join(",", params) + ")";
            shown += "(" + simple(String.join(", ", params)) + ")";
        }
        Node n = node("M:" + copy + q.substring(0, q.length() - 1) + "#" + id, shown, r[3], parent.idx);
        n.q = q + shown;
        return place(n, r, parent);
    }

    private static Node place(Node n, String[] r, Node parent) {
        n.simple = r[4];
        n.vis = r[5];
        n.isStatic = !r[6].isEmpty();
        n.line = Integer.parseInt(r[7]);
        n.loc = Integer.parseInt(r[8]);
        n.test = parent.test;
        return n;
    }

    private static String simple(String type) { return QUALIFIED.matcher(type).replaceAll("$1"); }

    // ---------------------------------------------------------------- references

    /** Adds the dependencies, once the declarations of both languages are known. */
    void resolveAll() {
        for (KotlinNames f : files.values()) {
            for (String[] r : rows.getOrDefault(f.file, List.of())) {
                if (!r[0].equals("ref") || !byKey.containsKey(r[1])) continue;
                int from = byKey.get(r[1]).idx, kind = EDGE_KINDS.indexOf(r[2]), line = Integer.parseInt(r[3]);
                switch (r[4]) {
                    case "k" -> {
                        Node to = byKey.getOrDefault(r[5], byKey.get(r[6]));
                        if (to != null && Copies.meant(to.id, f.root.place)) addEdge(from, to.idx, kind, line);
                    }
                    case "j" -> {
                        Node to = java(r[5], r[6], r[7], f.root.place);
                        if (to != null) addEdge(from, to.idx, kind, line);
                    }
                    case "u" -> addEdge(from, external("(unresolved)", "?" + r[5], r[5], null), kind, line);
                    default -> library(from, r[5], r[6], kind, line);
                }
            }
        }
    }

    /** A class of a library. A nested one counts for its outermost class too, as for Java. */
    private static void library(int from, String pkg, String name, int kind, int line) {
        String p = pkg.isEmpty() ? "(default package)" : pkg, top = name.split("\\.")[0];
        addEdge(from, external(p, qual(pkg, top), top, null), kind, line);
        if (!top.equals(name)) addEdge(from, external(p, qual(pkg, name), name.substring(name.lastIndexOf('.') + 1), null), kind, line);
    }

    /** The Java class, or its member with these parameters; null if several copies of the class are in question. */
    private Node java(String q, String member, String descriptor, Root.Place place) {
        Node type = Copies.type(q, place);
        if (type == null || member.isEmpty()) return type;
        List<Node> named = javaMembers().getOrDefault(type.idx + "#" + member, List.of()).stream()
                .filter(n -> n.kind.equals("field") || n.kind.equals("enumconst") ? descriptor.isEmpty() : !descriptor.isEmpty()).toList();
        if (descriptor.isEmpty()) return named.isEmpty() ? type : named.get(0);
        String params = String.join(",", types(descriptor));
        for (Node n : named) if (params(n).equals(params)) return n;
        // The compiler does not tell a boxed type from a primitive one.
        List<Node> same = named.stream().filter(n -> unboxed(params(n)).equals(unboxed(params))).toList();
        return same.size() == 1 ? same.get(0) : type;
    }

    private Map<String, List<Node>> javaMembers() {
        if (javaMembers == null) {
            javaMembers = new HashMap<>();
            for (Node n : nodes) if (n.id.startsWith("M:") && n.simple != null) javaMembers.computeIfAbsent(n.parent + "#" + n.simple, k -> new ArrayList<>(1)).add(n);
        }
        return javaMembers;
    }

    private static String params(Node n) { return n.id.substring(n.id.lastIndexOf('(') + 1, n.id.length() - 1); }

    private static final Map<String, String> BOXES = Map.of("Integer", "int", "Long", "long", "Short", "short", "Byte", "byte",
            "Character", "char", "Boolean", "boolean", "Float", "float", "Double", "double");

    private static String unboxed(String params) {
        List<String> out = new ArrayList<>();
        for (String p : params.split(",")) out.add(p.startsWith("java.lang.") ? BOXES.getOrDefault(p.substring(10), p) : p);
        return String.join(",", out);
    }

    /** The parameter types of a method descriptor as Java writes them. */
    static List<String> types(String descriptor) {
        List<String> out = new ArrayList<>();
        for (int i = 1; i < descriptor.length() && descriptor.charAt(i) != ')'; i++) {
            int array = 0;
            while (descriptor.charAt(i) == '[') { array++; i++; }
            String t;
            if (descriptor.charAt(i) == 'L') {
                int end = descriptor.indexOf(';', i);
                t = descriptor.substring(i + 1, end).replace('/', '.').replace('$', '.');
                i = end;
            } else {
                t = Map.of('I', "int", 'J', "long", 'S', "short", 'B', "byte", 'C', "char", 'Z', "boolean", 'F', "float", 'D', "double").get(descriptor.charAt(i));
            }
            out.add(t + "[]".repeat(array));
        }
        return out;
    }

    /** The files, analysed or not. */
    Collection<KotlinNames> files() { return files.values(); }
}
