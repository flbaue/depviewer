package depviewer;

import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.*;
import java.util.stream.Collectors;
import java.util.stream.Stream;

import static depviewer.Model.*;

/**
 * Reads a project's compiled classes and links what their code uses to the source-based model (spec
 * FR-070), with `--classes`. A use is placed by its line: it comes from the innermost declaration of its
 * source file that holds the line, and goes to the declaration that holds the first line of the method
 * it calls, else to the member of that name and parameter count. So lambdas, companions, file facades,
 * `WhenMappings` and default-argument methods map back to their source declarations.
 *
 * Two changes to the model: a call the name-based Kotlin resolution linked to the wrong overload
 * (spec FR-061) is linked to the overload the compiler chose, and a use between declarations of the
 * project that the scan of the sources missed is added. Uses inside one top-level declaration are not
 * added, as the compiler generates many of them (data classes, enum switches). Nothing is removed
 * otherwise, and uses of libraries stay as the sources give them.
 */
final class ClassMode {

    /** Where a build tool puts the classes of a module: Maven, then Gradle's Kotlin and Java output. */
    static final List<String> DIRS = List.of("target/classes", "target/test-classes", "build/classes/kotlin/main",
            "build/classes/kotlin/test", "build/classes/java/main", "build/classes/java/test");

    /** A class read from a module, with its source file in the model. */
    static final class Read {
        final ClassFiles.ClassInfo info;
        final Node file;
        final Root.Place place;

        Read(ClassFiles.ClassInfo info, Node file) { this.info = info; this.file = file; this.place = file.place; }
    }

    final Map<Integer, List<Node>> children = new HashMap<>();
    final Map<String, List<Read>> classes = new LinkedHashMap<>();   // by internal name; one per source set
    int read, stale, corrected, added;

    /** Reads the classes of the roots' projects and changes the model; returns a line for the log. The
     *  sources are the files of the scan, leftOut the ones another file with their path stands for. */
    String apply(List<Root> roots, Set<Path> sources, Map<Root, Set<String>> leftOut) throws IOException {
        for (Node n : nodes) if (n.parent >= 0) children.computeIfAbsent(n.parent, k -> new ArrayList<>()).add(n);
        List<Claim> claims = claims(roots, sources);
        List<Claim> all = new ArrayList<>(claims);
        leftOut.forEach((r, keys) -> r.builds.forEach(b -> all.add(new Claim(r, b, false, keys))));
        for (Claim c : claims) {
            Map<String, List<Node>> files = owned(c, all);
            for (String dir : DIRS) if (dir.contains("test") == c.test) readDir(c.project, c.build.resolve(dir), files);
        }
        link();
        return String.format("compiled classes: %d read, %d older than their source and left out; %d dependencies"
                + " linked to the overload the compiler chose, %d added", read, stale, corrected, added);
    }

    /** A source file by its package folder and name, as a class file names it. */
    static String key(String pkg, String name) {
        return (pkg == null || pkg.isEmpty() ? "" : pkg.replace('.', '/') + "/") + name;
    }

    /** The files of one project that the classes below one folder may come from. */
    static final class Claim {
        final Path project, build;
        final String module;
        final boolean test;
        final int rank;   // whose the folder is: 0 a project's own, 1 a plain root's own or the one above its src, 2 only near a plain root
        final Map<String, List<Node>> files = new HashMap<>();   // empty for a file that is not in the scan

        /** The claim of files that are not in the scan: it keeps their classes from the others. */
        Claim(Root r, Path build, boolean test, Set<String> keys) {
            this(r, build, test);
            for (String k : keys) files.put(k, List.of());
        }

        Claim(Root r, Path build, boolean test) {
            this.project = r.projectDir; this.build = build; this.module = r.module; this.test = test;
            this.rank = !r.dir.equals(r.projectDir) ? 0 : build.equals(r.projectDir)
                    || r.dir.endsWith("src") && build.equals(r.dir.getParent()) ? 1 : 2;
        }
    }

    /** Each project's claims on its folders: main classes for main files, test classes for test files. */
    List<Claim> claims(List<Root> roots, Set<Path> sources) throws IOException {
        List<Claim> out = new ArrayList<>();
        Set<List<Object>> done = new HashSet<>();   // the roots of one project share its folders
        for (Root r : roots) {
            for (Path build : r.builds) {
                if (!done.add(List.of(r.projectDir, r.module, build))) continue;
                for (boolean test : new boolean[]{false, true}) {
                    Claim c = new Claim(r, build, test);
                    // The classes of a project with source sets are theirs, also when they are not scanned.
                    if (c.rank == 0 || !hasSourceSets(build)) c.files.putAll(filesOf(r.projectDir, r.module, test, sources));
                    out.add(c);
                }
            }
        }
        return out;
    }

    /** Whether a folder is a project with src/<set>/{java,kotlin} folders, scanned or not. */
    static boolean hasSourceSets(Path project) {
        Path src = project.resolve("src");
        if (!Files.isDirectory(src)) return false;
        try (Stream<Path> sets = Files.list(src)) {
            return sets.anyMatch(s -> Files.isDirectory(s.resolve("java")) || Files.isDirectory(s.resolve("kotlin")));
        } catch (IOException | java.io.UncheckedIOException e) {
            return true;   // unreadable: what it holds is unknown
        }
    }

    /**
     * The files of a claim without those another project has a better or equal claim to: several plain
     * roots may lie near one folder, and copies of a class would else each get the uses of the same
     * compiled one (spec FR-118).
     */
    static Map<String, List<Node>> owned(Claim c, List<Claim> claims) {
        Map<String, List<Node>> out = new HashMap<>(c.files);
        if (c.rank == 0) return out;
        for (Claim o : claims) {
            if (o != c && o.test == c.test && o.rank <= c.rank && o.build.equals(c.build)) out.keySet().removeAll(o.files.keySet());
        }
        return out;
    }

    /**
     * The project's main or test file nodes by package folder and file name, as a class file names its
     * source. The files of another project with the same module name are not its own.
     */
    Map<String, List<Node>> filesOf(Path project, String module, boolean test, Set<Path> sources) {
        Map<String, List<Node>> out = new HashMap<>();
        for (Node n : nodes) {
            if (!n.kind.equals("file") || n.test != test || !n.id.startsWith("F:" + module + ":")) continue;
            if (!sources.contains(project.resolve(n.path).normalize())) continue;
            List<Node> same = out.computeIfAbsent(key(nodes.get(n.parent).q, n.name), k -> new ArrayList<>(1));
            if (same.stream().noneMatch(o -> o.place.equals(n.place))) same.add(n);
        }
        return out;
    }

    /**
     * The file a compiled class comes from, of those with its source's package and name in several source
     * sets (spec FR-131): the only one that declares the class or is its facade, else the one in main or test, as the
     * folders of compiled classes are named. Without one it can come from any of them: null.
     */
    Node source(ClassFiles.ClassInfo c, List<Node> files) {
        if (files == null || files.size() < 2) return files == null || files.isEmpty() ? null : files.get(0);
        String top = c.name.split("\\$", 2)[0].replace('/', '.');
        List<Node> own = new ArrayList<>(files);
        own.removeIf(f -> children.getOrDefault(f.idx, List.of()).stream().noneMatch(n -> top.equals(n.q)));
        if (own.isEmpty()) {   // a file facade, for the functions and properties of a file
            own = new ArrayList<>(files);
            own.removeIf(f -> children.getOrDefault(f.idx, List.of()).stream().noneMatch(n -> n.id.startsWith("M:")));
        }
        if (own.size() == 1) return own.get(0);
        for (Node f : own) if (f.place.set().equals(f.test ? "test" : "main")) return f;
        return null;
    }

    void readDir(Path project, Path dir, Map<String, List<Node>> files) throws IOException {
        if (!Files.isDirectory(dir)) return;
        List<Path> found;
        try (Stream<Path> s = Files.walk(dir)) {
            found = s.filter(f -> f.toString().endsWith(".class") && Files.isRegularFile(f)).sorted().collect(Collectors.toList());
        }
        for (Path f : found) {
            ClassFiles.ClassInfo c;
            try (InputStream in = Files.newInputStream(f)) {
                c = ClassFiles.read(in);
            } catch (IOException | RuntimeException e) {
                continue;   // not a class file this reader understands
            }
            if (c == null || c.sourceFile == null) continue;
            int slash = c.name.lastIndexOf('/');
            Node file = source(c, files.get((slash < 0 ? "" : c.name.substring(0, slash + 1)) + c.sourceFile));
            if (file == null || own(classes.get(c.name), file.place) != null) continue;
            Path source = project.resolve(file.path);
            if (Files.exists(source) && Files.getLastModifiedTime(source).compareTo(Files.getLastModifiedTime(f)) > 0) {
                stale++;   // the lines would not match the source
                continue;
            }
            classes.computeIfAbsent(c.name, k -> new ArrayList<>()).add(new Read(c, file));
            read++;
        }
    }

    /** The uses of all classes read, as edges between nodes, then the two changes to the model. */
    void link() {
        Map<String, int[]> uses = new LinkedHashMap<>();   // "from>to" -> {kind, count}
        Map<String, List<Integer>> lines = new HashMap<>();
        for (Read r : all()) {
            for (ClassFiles.Method m : r.info.methods) {
                if ((m.access & ClassFiles.ACC_BRIDGE) != 0 || m.name.startsWith("access$")) continue;
                for (ClassFiles.Ref ref : m.refs) {
                    if (ref.line <= 0 || ref.line > r.file.loc) continue;   // inlined from another file
                    if (m.name.equals("<init>") && ref.name.equals("<init>")
                            && (ref.owner.equals(r.info.superName) || ref.owner.equals(r.info.name))) continue;   // super(), this()
                    Node from = innermost(r.file, ref.line, null, n -> true);
                    Node to = target(ref, r.place);
                    if (from == null || to == null || from == to) continue;
                    String key = from.idx + ">" + to.idx;
                    uses.computeIfAbsent(key, k -> new int[]{kindOf(to), 0})[1]++;
                    List<Integer> l = lines.computeIfAbsent(key, k -> new ArrayList<>());
                    if (l.size() < 30 && !l.contains(ref.line)) l.add(ref.line);
                }
            }
        }
        Set<Integer> covered = new HashSet<>();
        for (Read r : all()) covered.add(r.file.idx);
        Map<Integer, Set<Integer>> byFrom = new HashMap<>();
        for (String k : uses.keySet()) {
            String[] p = k.split(">");
            byFrom.computeIfAbsent(Integer.parseInt(p[0]), x -> new LinkedHashSet<>()).add(Integer.parseInt(p[1]));
        }
        overloads(covered, byFrom, uses, lines);
        Set<String> linked = new HashSet<>();
        for (Edge e : edges.values()) linked.add(e.from + ">" + e.to);
        for (Map.Entry<String, int[]> u : uses.entrySet()) {
            if (linked.contains(u.getKey())) continue;
            String[] p = u.getKey().split(">");
            Node from = nodes.get(Integer.parseInt(p[0])), to = nodes.get(Integer.parseInt(p[1]));
            if (top(from) == top(to)) continue;
            put(from.idx, to.idx, u.getValue(), lines.get(u.getKey()));
            added++;
        }
    }

    /**
     * Calls linked by name to an overload, where the compiled code calls other overloads of that name:
     * replaced by the calls the compiler chose, with their counts.
     */
    void overloads(Set<Integer> covered, Map<Integer, Set<Integer>> byFrom, Map<String, int[]> uses, Map<String, List<Integer>> lines) {
        for (Edge e : new ArrayList<>(edges.values())) {
            if (e.kind != K_CALL && e.kind != K_NEW || !edges.containsKey(e.from + ">" + e.to + ">" + e.kind)) continue;
            Node from = nodes.get(e.from), to = nodes.get(e.to);
            if (to.simple == null || !covered.contains(fileOf(from)) || !overloaded(to)) continue;
            List<Integer> alts = new ArrayList<>();
            for (int t : byFrom.getOrDefault(e.from, Set.of())) {
                Node n = nodes.get(t);
                if (sibling(n, to)) alts.add(t);
            }
            // Only where the compiled code calls an overload the sources do not link to: otherwise the
            // names were right (as for Java, which javac resolves), and the counts of the sources stay.
            boolean missed = false;
            for (int t : alts) missed |= !edges.containsKey(e.from + ">" + t + ">" + K_CALL) && !edges.containsKey(e.from + ">" + t + ">" + K_NEW);
            if (!missed) continue;
            for (Edge o : new ArrayList<>(edges.values())) {   // every call of that name from this declaration
                Node n = nodes.get(o.to);
                if (o.from == e.from && (o.kind == K_CALL || o.kind == K_NEW) && sibling(n, to)) {
                    edges.remove(o.from + ">" + o.to + ">" + o.kind);
                }
            }
            for (int t : alts) put(e.from, t, uses.get(e.from + ">" + t), lines.get(e.from + ">" + t));
            corrected++;
        }
    }

    boolean overloaded(Node m) {
        int same = 0;
        for (Node n : children.getOrDefault(m.parent, List.of())) if (sibling(n, m)) same++;
        return same > 1;
    }

    /** Whether n is an overload of m: a method or constructor of the same type and name (or m itself). */
    static boolean sibling(Node n, Node m) {
        return n.parent == m.parent && m.simple.equals(n.simple) && (n.kind.equals("method") || n.kind.equals("ctor"));
    }

    /** Sets the edge of a use to the compiled code's count and lines. */
    static void put(int from, int to, int[] use, List<Integer> lines) {
        Edge e = edges.computeIfAbsent(from + ">" + to + ">" + use[0], x -> new Edge(from, to, use[0]));
        e.count = use[1];
        e.lines.clear();
        e.lines.addAll(lines.subList(0, Math.min(30, lines.size())));
    }

    static int kindOf(Node to) {
        switch (to.kind) {
            case "ctor": return K_NEW;
            case "field": case "enumconst": return K_ACCESS;
            case "method": return K_CALL;
            default: return K_NEW;   // a type without a declared constructor
        }
    }

    /** The declaration a use from a class of the place goes to, or null for a library, an ambiguous class or what the model has no node for. */
    Node target(ClassFiles.Ref ref, Root.Place place) {
        Read owner = read(ref.owner, place);
        if (owner == null) return null;
        String name = base(ref.name);
        if (ref.kind == ClassFiles.FIELD) return member(typeNode(owner), name, -1, true);
        for (Read r = owner; r != null; r = read(r.info.superName, r.place)) {   // a method may be inherited
            for (ClassFiles.Method m : r.info.methods) {
                if (!m.name.equals(ref.name) || !m.desc.equals(ref.desc)) continue;
                // The declaration at the method's first line, if it has the method's name: a field initializer
                // or a lambda may come first.
                Node t = m.firstLine > 0 ? innermost(r.file, m.firstLine, typeNode(r), n -> named(n, name)) : null;
                return t != null ? t : member(typeNode(r), name, params(ref.desc), false);
            }
        }
        return member(typeNode(owner), name, params(ref.desc), false);
    }

    /**
     * The class of that name a use from the place sees: its own copy, else the only one of its module,
     * else the only one read. A class with copies is only seen as its sources are (spec FR-099, FR-131).
     */
    Read read(String name, Root.Place place) {
        List<Read> rs = name == null ? null : classes.get(name);
        if (rs == null) return null;
        String top = name.split("\\$", 2)[0].replace('/', '.');
        if (Copies.sets.contains(top)) return own(rs, Copies.seen(top, place));
        List<Read> near = new ArrayList<>();
        for (Read r : rs) if (r.place.module().equals(place.module())) near.add(r);
        Read r = own(near, place);
        if (r != null || near.size() > 1) return r;
        if (near.size() == 1) return near.get(0);
        return rs.size() == 1 && !Copies.betweenModules(top) ? rs.get(0) : null;
    }

    static Read own(List<Read> rs, Root.Place place) {
        if (rs != null) for (Read r : rs) if (r.place.equals(place)) return r;
        return null;
    }

    List<Read> all() {
        List<Read> out = new ArrayList<>();
        for (List<Read> rs : classes.values()) out.addAll(rs);
        return out;
    }

    /** A JVM name without what Kotlin appends: foo$default for default arguments, foo$module for internal. */
    static String base(String name) {
        int d = name.indexOf('$');
        return d > 0 ? name.substring(0, d) : name;
    }

    /** Whether a node declares a method of that name: a method or constructor, or the property of a getter or setter. */
    static boolean named(Node n, String name) {
        if (n.kind.equals("method") || n.kind.equals("ctor")) return name.equals(n.simple);
        return n.kind.equals("field") && n.simple != null && n.simple.equals(property(name));
    }

    /** The property of getX, isX or setX, else null. */
    static String property(String name) {
        int p = name.startsWith("is") ? 2 : name.startsWith("get") || name.startsWith("set") ? 3 : -1;
        if (p < 0 || name.length() <= p || !Character.isUpperCase(name.charAt(p))) return null;
        return Character.toLowerCase(name.charAt(p)) + name.substring(p + 1);
    }

    /** The type node of a class: its qualified name, with $ for nesting, or a file facade; null if none. */
    static Node typeNode(Read r) {
        String q = r.info.name.replace('/', '.').replace('$', '.');
        return Copies.compiled(q, r.place);
    }

    /** The one member of a type with this name (and parameter count, unless -1), else null. */
    Node member(Node type, String name, int params, boolean field) {
        if (type == null) return null;
        List<Node> hits = new ArrayList<>();
        String property = property(name);
        for (Node n : children.getOrDefault(type.idx, List.of())) {
            boolean isField = n.kind.equals("field") || n.kind.equals("enumconst");
            if (field ? isField && name.equals(n.simple)
                    : (n.kind.equals("method") || n.kind.equals("ctor")) && name.equals(n.simple) && (params < 0 || params == count(n.name))) hits.add(n);
        }
        if (hits.isEmpty() && property != null) {
            for (Node n : children.getOrDefault(type.idx, List.of())) if (n.kind.equals("field") && property.equals(n.simple)) hits.add(n);
        }
        if (hits.isEmpty() && name.equals("<init>")) return type.kind.equals("file") ? null : type;
        return hits.size() == 1 ? hits.get(0) : null;
    }

    /** The innermost declaration of a file that holds the line and is accepted, inside the given node if not null. */
    Node innermost(Node file, int line, Node within, java.util.function.Predicate<Node> accept) {
        Node best = null;
        boolean tie = false;
        Deque<Node> todo = new ArrayDeque<>(children.getOrDefault(file.idx, List.of()));
        while (!todo.isEmpty()) {
            Node n = todo.pop();
            if (n.line <= 0 || line < n.line || line > n.line + Math.max(n.loc, 1) - 1) continue;
            todo.addAll(children.getOrDefault(n.idx, List.of()));
            if (within != null && n != within && !inside(n, within) || !accept.test(n)) continue;
            if (best == null || Math.max(n.loc, 1) < Math.max(best.loc, 1) || n.loc == best.loc && inside(n, best)) {
                best = n;
                tie = false;
            } else if (Math.max(n.loc, 1) == Math.max(best.loc, 1) && !inside(best, n)) {
                tie = true;   // two declarations on one line: the line does not tell which
            }
        }
        return tie ? null : best;
    }

    static boolean inside(Node n, Node outer) {
        for (int p = n.parent; p >= 0; p = nodes.get(p).parent) if (p == outer.idx) return true;
        return false;
    }

    /** The outermost declaration below the file. */
    static Node top(Node n) {
        while (n.parent >= 0 && !nodes.get(n.parent).kind.equals("file")) n = nodes.get(n.parent);
        return n;
    }

    static int fileOf(Node n) {
        while (n.parent >= 0 && !n.kind.equals("file")) n = nodes.get(n.parent);
        return n.idx;
    }

    /** The number of parameters in a node's name, "f(A, B)". */
    static int count(String name) {
        int open = name.indexOf('('), close = name.lastIndexOf(')');
        if (open < 0 || close <= open + 1) return 0;
        int depth = 0, n = 1;
        for (char c : name.substring(open + 1, close).toCharArray()) {
            if (c == '<' || c == '(') depth++;
            else if (c == '>' || c == ')') depth--;
            else if (c == ',' && depth == 0) n++;
        }
        return n;
    }

    /** The number of parameters in a method descriptor, "(ILjava/lang/String;[J)V". */
    static int params(String desc) {
        if (desc == null) return -1;
        int n = 0;
        for (int i = 1; i < desc.length() && desc.charAt(i) != ')'; i++) {
            char c = desc.charAt(i);
            if (c == '[') continue;
            if (c == 'L') i = desc.indexOf(';', i);
            n++;
        }
        return n;
    }
}
