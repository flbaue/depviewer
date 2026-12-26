package depviewer;

import com.sun.source.tree.CompilationUnitTree;
import com.sun.source.tree.MethodTree;
import com.sun.source.util.SourcePositions;
import com.sun.source.util.TreeScanner;

import javax.tools.Diagnostic;
import javax.tools.JavaFileObject;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.net.URL;
import java.net.URLClassLoader;
import java.nio.file.Path;
import java.util.*;

/**
 * Leaves out the method bodies of the files that a javac run compiles only for the others to refer to (spec
 * FR-099, FR-131). No declaration depends on a method's body, and javac spends most of its time on them. But javac
 * resolves less at the first use of a library class that needs a missing one, wherever that is: then they stay.
 */
final class Bodies {

    /** What replaces a body: it is valid for every return type. A shorter body stays. */
    private static final String NONE = "{throw null;}";

    private final List<CompilationUnitTree> units;
    private final SourcePositions positions;
    private Set<Path> whole;   // files whose bodies stay, null for all
    private final Map<Path, String> texts = new HashMap<>();   // shared by the runs, so that there is one copy of each

    private Bodies(List<CompilationUnitTree> units, SourcePositions positions, Set<Path> whole) {
        this.units = units; this.positions = positions; this.whole = whole;
    }

    /**
     * For the files of a parsed run. Those with a syntax error stay whole, as javac then runs no annotation
     * processors. All do if the classpath has a processor or a plugin of javac, which can read the bodies.
     */
    static Bodies of(JavaGroups.Pass pass, SourcePositions positions, String classpath) throws IOException {
        if (processor(classpath)) return new Bodies(pass.units, positions, null);
        Set<Path> whole = new HashSet<>();
        pass.diags.errors.forEach(d -> { if (d.getSource() != null) whole.add(JavaGroups.path(d.getSource())); });
        return new Bodies(pass.units, positions, whole);
    }

    private static boolean processor(String classpath) throws IOException {
        List<URL> urls = new ArrayList<>();
        for (String entry : classpath.split(java.io.File.pathSeparator)) if (!entry.isEmpty()) urls.add(new java.io.File(entry).toURI().toURL());
        try (URLClassLoader jars = new URLClassLoader(urls.toArray(new URL[0]), null)) {
            return jars.findResource("META-INF/services/javax.annotation.processing.Processor") != null
                    || jars.findResource("META-INF/services/com.sun.source.util.Plugin") != null;   // javac can start these too
        }
    }

    /** What javac reads instead of some files of the group. */
    Map<Path, String> texts(JavaGroups.Group g) {
        if (whole == null) return g.texts;
        Map<Path, String> out = new HashMap<>(g.texts);
        Set<Path> compiled = new HashSet<>(g.files);
        for (CompilationUnitTree cu : units) {
            Path file = JavaGroups.path(cu);
            if (!compiled.contains(file) || g.scanned.contains(file) || whole.contains(file)) continue;
            String text = g.texts.get(file);   // what is left of a file that also declares a copy
            out.put(file, text != null ? without(cu, text) : texts.computeIfAbsent(file, f -> without(cu, read(cu))));
        }
        return out;
    }

    /**
     * Whether the run has to be repeated with all bodies, which then stay in the next ones too. When javac broke
     * off, a missing class can be behind what it did not reach.
     */
    boolean missed(JavaGroups.Pass pass) {
        if (whole == null || pass.stopped == null && pass.diags.errors.stream().noneMatch(Bodies::missing)) return false;
        whole = null;
        return true;
    }

    private static boolean missing(Diagnostic<? extends JavaFileObject> d) {
        return "compiler.err.cant.access".equals(d.getCode()) || d.getMessage(Locale.ENGLISH).contains("class file for ");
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
