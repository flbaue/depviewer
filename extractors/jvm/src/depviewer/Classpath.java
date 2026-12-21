package depviewer;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;
import java.util.stream.Collectors;

/** The classpath javac resolves the project's libraries with (spec FR-106). */
final class Classpath {

    private Classpath() {}

    /**
     * The classpath: the request's, then for each project (and each folder a
     * root names besides it) the entries of target/classpath.txt, which a
     * build wrote (spec FR-106), and the jars in target/dependency, lib and libs.
     */
    static String build(String cp, List<Root> roots) throws IOException {
        List<String> parts = new ArrayList<>();
        if (cp != null && !cp.isEmpty()) parts.add(cp);
        Set<Path> projects = roots.stream().flatMap(r -> r.builds.stream()).collect(Collectors.toCollection(LinkedHashSet::new));
        for (Path p : projects) {
            parts.addAll(file(p));
            for (Path libDir : List.of(p.resolve("target/dependency"), p.resolve("lib"), p.resolve("libs"))) {
                if (!Files.isDirectory(libDir)) continue;
                try (var s = Files.list(libDir)) {
                    s.filter(f -> f.toString().endsWith(".jar")).sorted().forEach(f -> parts.add(f.toString()));
                }
            }
        }
        return String.join(java.io.File.pathSeparator, parts);
    }

    /**
     * The entries of a project's target/classpath.txt, as `mvn dependency:build-classpath
     * -Dmdep.outputFile=target/classpath.txt` writes it: separated by the path separator or by lines,
     * a relative entry taken from the project's folder. Reading it runs nothing of the project.
     */
    static List<String> file(Path project) throws IOException {
        Path file = project.resolve("target/classpath.txt");
        List<String> out = new ArrayList<>();
        if (!Files.isRegularFile(file)) return out;
        // In UTF-8, else in the platform's encoding, which Maven may use for a folder with a non-ASCII name.
        byte[] bytes = Files.readAllBytes(file);
        String text;
        try {
            text = StandardCharsets.UTF_8.newDecoder().decode(java.nio.ByteBuffer.wrap(bytes)).toString();
        } catch (java.nio.charset.CharacterCodingException e) {
            java.nio.charset.Charset cs = StandardCharsets.ISO_8859_1;
            try {
                cs = java.nio.charset.Charset.forName(System.getProperty("native.encoding", "ISO-8859-1"));
            } catch (IllegalArgumentException x) {   // an unknown or illegal name
            }
            text = new String(bytes, cs);
        }
        for (String line : text.split("\\R")) {
            for (String e : line.split(java.util.regex.Pattern.quote(java.io.File.pathSeparator))) {
                if (e.isBlank()) continue;
                try {
                    out.add(project.resolve(e.strip()).toString());
                } catch (java.nio.file.InvalidPathException x) {
                    System.err.println("java: " + file + ": not a path, left out: " + e.strip());
                }
            }
        }
        return out;
    }
}
