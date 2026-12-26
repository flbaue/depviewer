package depviewer;

import com.sun.source.tree.CompilationUnitTree;
import com.sun.source.tree.MethodTree;
import com.sun.source.util.SourcePositions;
import com.sun.source.util.TreeScanner;

import java.io.IOException;
import java.io.UncheckedIOException;
import java.net.URL;
import java.net.URLClassLoader;
import java.nio.file.Path;
import java.util.*;

/**
 * Leaves out the method bodies of the files that a javac run compiles only for the others to refer to (spec
 * FR-099, FR-131). Nothing outside a method depends on its body, and javac spends most of its time on them.
 */
final class Bodies {

    /** What replaces a body: it is valid for every return type. A shorter body stays. */
    private static final String NONE = "{throw null;}";

    private final SourcePositions positions;
    private final Set<Path> whole;   // files whose bodies stay, null for all
    private final Map<Path, String> texts = new HashMap<>();   // shared by the runs, so that there is one copy of each

    private Bodies(SourcePositions positions, Set<Path> whole) { this.positions = positions; this.whole = whole; }

    /**
     * For the files of a parsed run. Those with a syntax error stay whole, as javac then runs no annotation
     * processors. All do if the classpath has a processor, which can read the bodies.
     */
    static Bodies of(JavaGroups.Pass pass, SourcePositions positions, String classpath) throws IOException {
        if (processor(classpath)) return new Bodies(positions, null);
        Set<Path> whole = new HashSet<>();
        pass.diags.errors.forEach(d -> { if (d.getSource() != null) whole.add(JavaGroups.path(d.getSource())); });
        return new Bodies(positions, whole);
    }

    private static boolean processor(String classpath) throws IOException {
        List<URL> urls = new ArrayList<>();
        for (String entry : classpath.split(java.io.File.pathSeparator)) if (!entry.isEmpty()) urls.add(new java.io.File(entry).toURI().toURL());
        try (URLClassLoader jars = new URLClassLoader(urls.toArray(new URL[0]), null)) {
            return jars.findResource("META-INF/services/javax.annotation.processing.Processor") != null;
        }
    }

    /** Has the group read the file without its bodies. */
    void leaveOut(CompilationUnitTree cu, JavaGroups.Group g) {
        Path file = JavaGroups.path(cu);
        if (whole == null || whole.contains(file)) return;
        String text = g.texts.get(file);   // what is left of a file that also declares a copy
        g.texts.put(file, text != null ? without(cu, text) : texts.computeIfAbsent(file, f -> without(cu, read(cu))));
    }

    private static String read(CompilationUnitTree cu) {
        try {
            return cu.getSourceFile().getCharContent(true).toString();
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    /** The text with every body replaced. Constructors keep theirs, which can have to call another one. */
    private String without(CompilationUnitTree cu, String text) {
        StringBuilder s = new StringBuilder(text);
        new TreeScanner<Void, Void>() {
            @Override
            public Void visitMethod(MethodTree m, Void v) {
                if (m.getBody() == null || m.getName().contentEquals("<init>")) return null;
                int from = (int) positions.getStartPosition(cu, m.getBody()), to = (int) positions.getEndPosition(cu, m.getBody());
                if (from < 0 || to - from < NONE.length() || s.charAt(from) != '{' || s.charAt(to - 1) != '}') return null;
                for (int i = from; i < to; i++) if (s.charAt(i) != '\n' && s.charAt(i) != '\r') s.setCharAt(i, ' ');
                s.replace(from, from + NONE.length(), NONE);
                return null;
            }
        }.scan(cu, null);
        return s.toString();
    }
}
