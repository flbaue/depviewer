package depviewer;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.IOException;
import java.io.PrintStream;
import java.lang.reflect.Modifier;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.*;
import java.util.function.Predicate;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import java.util.stream.Collectors;
import java.util.stream.Stream;
import org.jetbrains.kotlin.cli.common.ExitCode;
import org.jetbrains.kotlin.cli.jvm.K2JVMCompiler;
import org.jetbrains.org.objectweb.asm.AnnotationVisitor;
import org.jetbrains.org.objectweb.asm.ClassReader;
import org.jetbrains.org.objectweb.asm.ClassVisitor;
import org.jetbrains.org.objectweb.asm.FieldVisitor;
import org.jetbrains.org.objectweb.asm.MethodVisitor;
import org.jetbrains.org.objectweb.asm.Opcodes;
import org.jetbrains.org.objectweb.asm.Type;

/**
 * Compares the class files the extractor writes for javac with those of kotlinc (spec FR-052), in what Java code can
 * see of them. Run with the extractor's classes and kotlin-compiler.jar on the classpath:
 * KotlinStubs &lt;version&gt; &lt;kotlinc folder&gt; &lt;project&gt;..., each with src/main/{java,kotlin} and lib/*.jar.
 */
final class KotlinStubs {

    private KotlinStubs() { }

    public static void main(String[] args) throws Exception {
        Path home = Path.of(args[1]);
        List<Path> jars = files(home.resolve("lib"), f -> f.toString().endsWith(".jar") && !f.toString().endsWith("-sources.jar"));
        boolean same = true;
        KotlinCompiler ours = new KotlinCompiler(new KotlinCompiler.Found(args[0], "override", args[1], jars));
        try {
            for (String project : List.of(args).subList(2, args.length)) same &= same(Path.of(project).toAbsolutePath().normalize(), home, ours);
        } finally {
            ours.close();
        }
        if (!same) System.exit(1);
    }

    private static boolean same(Path project, Path home, KotlinCompiler ours) throws Exception {
        Path java = project.resolve("src/main/java"), kotlin = project.resolve("src/main/kotlin");
        List<String> cp = new ArrayList<>();
        if (Files.isDirectory(project.resolve("lib"))) for (Path jar : files(project.resolve("lib"), f -> f.toString().endsWith(".jar"))) cp.add(jar.toString());
        cp.add(home.resolve("lib/kotlin-stdlib.jar").toString());
        String classpath = String.join(File.pathSeparator, cp);
        Map<String, String> written = ours(project, java, kotlin, classpath, ours), real = kotlinc(java, kotlin, classpath);
        List<String> out = new ArrayList<>();
        Set<String> all = new TreeSet<>(real.keySet());
        all.addAll(written.keySet());
        // The entries of an enum with code, which are no types for other code, and the class of a file without declarations.
        all.removeIf(key -> entry(key, real) || !written.containsKey(key) && key.endsWith("Kt") && real.keySet().stream().noneMatch(k -> k.startsWith(key + ".")));
        for (String key : all) {
            String r = real.get(key), w = written.get(key);
            if (Objects.equals(r, w) || r != null && w != null && lessFinal(r, w)) continue;
            if ((r == null || w == null) && (r == null ? inherited(key, written, real, false) : inherited(key, real, written, true))) continue;
            out.add(key + "\n    kotlinc:   " + (r == null ? "-" : r) + "\n    depviewer: " + (w == null ? "-" : w));
        }
        System.out.println((out.isEmpty() ? "OK " : "DIFFERENT ") + project.getParent().getFileName() + ": " + real.size() + " classes and members");
        out.forEach(o -> System.out.println("  " + o));
        return out.isEmpty() && !real.isEmpty();
    }

    private static boolean entry(String key, Map<String, String> all) {
        String type = key.contains(".") ? key.substring(0, key.indexOf('.')) : key, head = all.get(type);
        return head != null && supers(head).anyMatch(t -> all.containsKey(t) && all.get(t).contains("enum "));
    }

    /** Less final than kotlinc says: valid Java code does not notice. */
    private static boolean lessFinal(String real, String written) {
        return !FINAL.matcher(written).find() && FINAL.matcher(real).replaceAll("").equals(written);
    }

    private static final Pattern FINAL = Pattern.compile("\\bfinal ");

    /**
     * Whether a supertype has the member too, so that a caller finds it and a subclass has to write the same methods.
     * With missing the extractor does not write it: an abstract one of a supertype then asks a subclass for the same.
     * A member of the other side with the same parameters has another result, which is a difference.
     */
    private static boolean inherited(String key, Map<String, String> all, Map<String, String> others, boolean missing) {
        int paren = key.indexOf('('), dot = paren < 0 ? -1 : key.lastIndexOf('.', paren);
        if (dot < 0 || all.get(key).contains("static ") || key.startsWith("<init>", dot + 1)) return false;
        String type = key.substring(0, dot), head = all.get(type), same = key.substring(0, key.indexOf(')') + 1), name = key.substring(dot + 1, paren);
        if (!others.containsKey(type) || others.keySet().stream().anyMatch(k -> k.startsWith(same))) return false;
        int count = Type.getArgumentTypes(key.substring(paren)).length;
        boolean open = all.get(key).contains("abstract ");
        if (open && missing && supers(head).anyMatch(t -> all.entrySet().stream().anyMatch(e -> e.getKey().startsWith(t + same.substring(dot)) && e.getValue().contains("abstract ")))) return true;
        boolean code = supers(head).anyMatch(t -> has(t, name, count, false, all)), any = code || supers(head).anyMatch(t -> has(t, name, count, true, all));
        return open ? any && !code : FINAL.matcher(head).find() ? any : code;
    }

    private static Stream<String> supers(String head) {
        Matcher m = SUPERS.matcher(head);
        if (!m.find()) throw new IllegalStateException(head);
        return Stream.concat(Stream.of(m.group(1)), Stream.of(m.group(2).split(", ")).filter(t -> !t.isEmpty()));
    }

    private static final Pattern SUPERS = Pattern.compile(" extends (\\S+) implements \\[(.*?)\\]");

    /** Whether a type has a method with so many parameters: one with code, or any. */
    private static boolean has(String type, String name, int count, boolean any, Map<String, String> all) {
        if (all.containsKey(type)) {
            return all.entrySet().stream().anyMatch(e -> e.getKey().startsWith(type + "." + name + "(") && (any || !e.getValue().contains("abstract "))
                && Type.getArgumentTypes(e.getKey().substring(e.getKey().indexOf('('))).length == count) || supers(all.get(type)).anyMatch(t -> has(t, name, count, any, all));
        }
        try {
            return Stream.of(Class.forName(type.replace('/', '.'), false, KotlinStubs.class.getClassLoader()).getMethods())
                .anyMatch(m -> m.getName().equals(name) && m.getParameterCount() == count && (any || !Modifier.isAbstract(m.getModifiers())));
        } catch (ClassNotFoundException e) {
            return false;
        }
    }

    /** The classes the extractor gives to javac. */
    private static Map<String, String> ours(Path project, Path java, Path kotlin, String classpath, KotlinCompiler compiler) throws Exception {
        Root root = new Root(kotlin, project, "app", false, List.of());
        List<KotlinNames> names = new ArrayList<>();
        for (Path f : files(kotlin, f -> f.toString().endsWith(".kt"))) names.add(new KotlinNames(f, root));
        Map<String, byte[]> classes = new TreeMap<>();
        List<KotlinCompiler.Problem> problems = compiler.run(List.of(new KotlinFragments.Fragment(names, Set.of())),
                Files.isDirectory(java) ? List.of(java) : List.of(), classpath, f -> "app", Set.of(), new KotlinCompiler.Output() {
                    @Override public void row(String[] row) { }
                    @Override public void javaClass(Path file, String name, byte[] bytes) { classes.put(name, bytes); }
                });
        problems.removeIf(p -> p.name().equals("JVM_RECORDS_ILLEGAL_BYTECODE_TARGET"));   // the extractor sets no target
        if (!problems.isEmpty()) throw new IllegalStateException("errors of the extractor's run: " + problems);
        return visible(classes);
    }

    /**
     * The classes kotlinc writes. From JVM target 17 on it names the subclasses of a sealed type. Its default repeats
     * inherited default methods for old callers, in each class and in DefaultImpls: a call links the same without them.
     */
    private static Map<String, String> kotlinc(Path java, Path kotlin, String classpath) throws IOException {
        Path dir = Files.createTempDirectory("depviewer-kotlinc");
        try {
            List<String> args = new ArrayList<>(List.of("-no-stdlib", "-no-reflect", "-nowarn", "-Xcontext-parameters", "-jvm-target", "17", "-jvm-default", "no-compatibility", "-module-name", "app", "-cp", classpath, "-d", dir.toString(), kotlin.toString()));
            if (Files.isDirectory(java)) args.add(java.toString());
            ByteArrayOutputStream log = new ByteArrayOutputStream();
            ExitCode code = new K2JVMCompiler().exec(new PrintStream(log, true, StandardCharsets.UTF_8), args.toArray(new String[0]));
            if (code != ExitCode.OK) throw new IllegalStateException("kotlinc: " + code + "\n" + log.toString(StandardCharsets.UTF_8));
            Map<String, byte[]> classes = new TreeMap<>();
            for (Path f : files(dir, f -> f.toString().endsWith(".class"))) {
                String name = dir.relativize(f).toString().replace('\\', '/');
                classes.put(name.substring(0, name.length() - ".class".length()), Files.readAllBytes(f));
            }
            return visible(classes);
        } finally {
            try (var walk = Files.walk(dir)) {
                for (Path f : walk.sorted(Comparator.reverseOrder()).toList()) Files.delete(f);
            }
        }
    }

    private static List<Path> files(Path dir, Predicate<Path> wanted) throws IOException {
        try (var walk = Files.walk(dir)) {
            return walk.filter(Files::isRegularFile).filter(wanted).sorted().toList();
        }
    }

    /** Interfaces for Kotlin code: whether a collection can change, and that a class is a suspend function. */
    private static final Pattern MARKER = Pattern.compile("kotlin/(jvm/internal/markers/[\\w$]+|coroutines/jvm/internal/SuspendFunction)");
    private static final int API = Opcodes.ASM9;
    private static final int HIDDEN = Opcodes.ACC_PRIVATE | Opcodes.ACC_SYNTHETIC;

    /** What Java code can see of the classes: class or member, and its access, types and exceptions. */
    private static Map<String, String> visible(Map<String, byte[]> classes) {
        Map<String, String> out = new TreeMap<>();
        classes.forEach((name, bytes) -> new ClassReader(bytes).accept(new Reader(name, out), ClassReader.SKIP_CODE | ClassReader.SKIP_DEBUG));
        return out;
    }

    private static final class Reader extends ClassVisitor {
        private final String name;
        private final Map<String, String> all;
        private final Map<String, String> members = new TreeMap<>();
        private final Set<String> permitted = new TreeSet<>(), annotations = new TreeSet<>();
        private String head;
        private boolean hidden;

        Reader(String name, Map<String, String> all) {
            super(API);
            this.name = name; this.all = all;
        }

        @Override public void visit(int version, int access, String n, String signature, String superName, String[] interfaces) {
            hidden = (access & Opcodes.ACC_SYNTHETIC) != 0;
            List<String> types = Stream.of(interfaces).filter(i -> !MARKER.matcher(i).matches()).toList();
            if (signature != null) signature = signature.replaceAll("L" + MARKER + ";", "");
            head = words(access, true) + " extends " + superName + " implements " + types + generic(signature, "L" + superName + ";" + types.stream().map(i -> "L" + i + ";").collect(Collectors.joining()));
        }

        @Override public void visitOuterClass(String owner, String method, String descriptor) { hidden = true; }   // local or anonymous

        @Override public void visitInnerClass(String n, String outer, String simple, int access) {
            if (!n.equals(name)) return;
            if (outer == null || simple == null || (access & HIDDEN) != 0) hidden = true;
            head += " nested: " + words(access, true);
        }

        @Override public void visitPermittedSubclass(String n) { permitted.add(n); }

        @Override public AnnotationVisitor visitAnnotation(String descriptor, boolean seen) {
            return descriptor.startsWith("Ljava/lang/annotation/") && !descriptor.endsWith("/Documented;") ? values(descriptor, annotations) : null;
        }

        @Override public FieldVisitor visitField(int access, String n, String descriptor, String signature, Object value) {
            if ((access & HIDDEN) == 0) members.put(n, words(access, false) + descriptor + generic(signature, descriptor) + (value == null ? "" : " = " + value));
            return null;
        }

        @Override public MethodVisitor visitMethod(int access, String n, String descriptor, String signature, String[] exceptions) {
            if ((access & HIDDEN) != 0 || n.equals("<clinit>") || n.contains("-")) return null;   // no Java code can name a-b
            String key = n + descriptor;
            // The signature of an inner class's constructor leaves out the object around it. Newer versions write none that says no more.
            boolean inner = n.equals("<init>") && !descriptor.startsWith("()") && signature != null
                && signature.equals("(" + descriptor.substring(1 + Type.getArgumentTypes(descriptor)[0].getDescriptor().length()));
            members.put(key, words(access, false) + (inner ? "" : generic(signature, descriptor)) + (exceptions == null ? "" : " throws " + new TreeSet<>(List.of(exceptions))));
            return new MethodVisitor(API) {
                @Override public AnnotationVisitor visitAnnotationDefault() {
                    members.merge(key, " default", String::concat);
                    return null;
                }
            };
        }

        @Override public void visitEnd() {
            if (hidden) return;
            all.put(name, head + (permitted.isEmpty() ? "" : " permits " + permitted) + (annotations.isEmpty() ? "" : " " + annotations));
            members.forEach((key, value) -> all.put(name + "." + key, value));
        }
    }

    /** An annotation with its values, which decide where Java code may write it. */
    private static AnnotationVisitor values(String descriptor, Set<String> to) {
        Set<String> found = new TreeSet<>();
        return new AnnotationVisitor(API) {
            @Override public void visit(String n, Object value) { found.add(n + "=" + value); }
            @Override public void visitEnum(String n, String d, String value) { found.add(value); }
            @Override public AnnotationVisitor visitArray(String n) { return this; }
            @Override public void visitEnd() {
                to.removeIf(a -> a.startsWith(descriptor));
                to.add(descriptor + found);
            }
        };
    }

    /** kotlinc leaves out a signature that says no more than the types. */
    private static String generic(String signature, String types) { return signature == null || signature.equals(types) ? "" : " " + signature; }

    private static String words(int access, boolean type) {
        List<String> out = new ArrayList<>();
        String[] names = {"public", "private", "protected", "static", "final", null, null, type ? null : "varargs", null, type ? "interface" : null, "abstract",
            null, null, type ? "annotation" : null, type ? "enum" : null};
        for (int i = 0; i < names.length; i++) if (names[i] != null && (access & 1 << i) != 0) out.add(names[i]);
        return out.stream().map(w -> w + " ").collect(Collectors.joining());
    }
}
