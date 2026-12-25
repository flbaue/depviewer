package depviewer;

import java.io.IOException;
import java.io.OutputStream;
import java.nio.file.*;
import java.util.*;
import javax.lang.model.element.TypeElement;
import java.util.zip.ZipEntry;
import java.util.zip.ZipOutputStream;

/**
 * The classes of the project's Kotlin code as javac needs them, without code (spec FR-052). Those of each source
 * set go into a jar, so that a javac run finds the copies it is for first.
 */
final class KotlinClasses {

    private final Map<Root.Place, Map<String, byte[]>> classes = new LinkedHashMap<>();
    private final Map<Root.Place, Path> jars = new LinkedHashMap<>();
    private Path dir;
    /** The simple names of the types that the project's Java classes extend. */
    Set<String> extended = Set.of();

    void add(Root.Place place, String name, byte[] bytes) { classes.computeIfAbsent(place, k -> new LinkedHashMap<>()).putIfAbsent(name, bytes); }

    /** Whether Kotlin code declares the class, which is not nested. */
    boolean has(TypeElement top) {
        String name = top.getQualifiedName().toString().replace('.', '/');
        return classes.values().stream().anyMatch(c -> c.containsKey(name));
    }

    boolean isEmpty() { return classes.isEmpty(); }

    void clear() { classes.clear(); }

    void clear(Root.Place place) { classes.remove(place); }

    /** The options of a javac run for the place, null for one that sees no copies: these classes come before the project's libraries. */
    List<String> before(List<String> opts, Root.Place place) throws IOException {
        if (isEmpty()) return opts;
        List<Root.Place> order = new ArrayList<>(classes.keySet());
        if (place != null) order.sort(Comparator.comparingInt(p -> p.equals(place) ? 0 : p.module().equals(place.module()) ? 1 : 2));
        List<String> cp = new ArrayList<>();
        for (Root.Place p : order) cp.add(jar(p).toString());
        List<String> out = new ArrayList<>(opts);
        int at = out.indexOf("-classpath");
        if (at >= 0) cp.add(out.remove(at + 1));
        if (at >= 0) out.remove(at);
        out.add("-classpath");
        out.add(String.join(java.io.File.pathSeparator, cp));
        return out;
    }

    private Path jar(Root.Place place) throws IOException {
        if (jars.containsKey(place)) return jars.get(place);
        if (dir == null) {
            dir = Files.createTempDirectory("depviewer-kotlin-classes");
            dir.toFile().deleteOnExit();   // before its files, as the last one named goes first
        }
        Path jar = dir.resolve(jars.size() + ".jar");
        try (OutputStream out = Files.newOutputStream(jar); ZipOutputStream zip = new ZipOutputStream(out)) {
            zip.setLevel(0);
            for (Map.Entry<String, byte[]> c : classes.get(place).entrySet()) {
                zip.putNextEntry(new ZipEntry(c.getKey() + ".class"));
                zip.write(c.getValue());
                zip.closeEntry();
            }
        }
        jars.put(place, jar);
        return jar;
    }

    void delete() {
        for (Path jar : jars.values()) delete(jar);
        if (dir != null) delete(dir);
    }

    /** On Windows javac can still hold a jar open: then it goes when the process ends. */
    private static void delete(Path file) { if (!file.toFile().delete()) file.toFile().deleteOnExit(); }
}
