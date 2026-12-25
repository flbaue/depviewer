package depviewer;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.*;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/** The errors of the Kotlin compiler that count, and what causes them (spec FR-148). */
final class KotlinErrors {

    static final String LIBRARY = "kotlin-library-missing";

    /** Errors that come from the settings of the build, which depviewer does not read. They lose no reference. */
    private static final Pattern SETTINGS = Pattern.compile("OPT_IN_.*|EXPERIMENTAL_.*|UNSUPPORTED_FEATURE|NO_ACTUAL_FOR_EXPECT|ACTUAL_WITHOUT_EXPECT|"
            + "AMBIGUOUS_ACTUALS|AMBIGUOUS_EXPECTS|EXPECT_ACTUAL_.*|NO_EXPLICIT_.*|DEPRECATION_ERROR|INLINE_FROM_HIGHER_PLATFORM|.*_JVM_TARGET.*|.*_BYTECODE_TARGET");
    private static final Pattern IMPORT = Pattern.compile("^[\\s;]*import\\s+([\\w.`$]+?)(\\.\\*)?(\\s+as\\s.*|[\\s;].*)?$");
    private static final Pattern UNRESOLVED = Pattern.compile("Unresolved reference '([^']+)'");
    private static final Pattern NO_CLASS = Pattern.compile("(?:Cannot access|missing).*?'(?:class |interface )?([\\w.]+)");

    /** The files of the scan, which has them all before the first error comes. */
    private final Map<Path, KotlinNames> files;
    private final Map<Path, List<String>> texts = new HashMap<>();
    private final Map<Path, Set<String>> libraries = new LinkedHashMap<>();
    private final Set<Path> others = new LinkedHashSet<>();
    private Set<String> packages;
    private boolean noFile;

    int count;
    /** The first errors, as the scan prints them. */
    final List<String> first = new ArrayList<>();

    KotlinErrors(Map<Path, KotlinNames> files) { this.files = files; }

    /** Counts an error of the compiler. */
    void add(KotlinCompiler.Problem p) {
        if (SETTINGS.matcher(p.name()).matches()) return;
        KotlinNames f = p.file() == null ? null : files.get(p.file());
        String message = p.message().lines().findFirst().orElse("");
        count(f == null ? message : f.path() + ":" + p.line() + ": " + message);
        if (f == null) { noFile = true; return; }
        String library = library(p, f);
        if (library == null) others.add(f.file);
        else libraries.computeIfAbsent(f.file, k -> new TreeSet<>()).add(library);
    }

    /** Counts the files that could not be read as they are. */
    void files() {
        for (KotlinNames f : files.values()) {
            String why = f.problem != null ? f.problem : f.warning;
            if (why == null) continue;
            count(f.path() + ": " + why);
            others.add(f.file);
        }
    }

    private void count(String text) {
        count++;
        if (first.size() < 5) first.add(text);
    }

    /** The package of a library that the error misses, or null. */
    private String library(KotlinCompiler.Problem p, KotlinNames f) {
        Matcher needed = NO_CLASS.matcher(p.message());
        if (p.name().startsWith("MISSING_DEPENDENCY") && needed.find()) return foreign(packageOf(needed.group(1)));
        List<String> text = texts.computeIfAbsent(f.file, KotlinErrors::read);
        String line = p.line() > 0 && p.line() <= text.size() ? text.get(p.line() - 1) : "";
        Matcher name = UNRESOLVED.matcher(p.message());
        if (!name.find()) return null;
        Matcher imp = IMPORT.matcher(line);
        if (imp.matches()) {
            String q = imp.group(1).replace("`", "");
            return foreign(imp.group(2) != null ? q : packageOf(q));
        }
        // A qualified name in the code: its first part is a package that no code declares.
        Matcher q = Pattern.compile("(?<![\\w.])" + Pattern.quote(name.group(1)) + "((?:\\.[a-z]\\w*)*)\\.[A-Z]").matcher(line);
        return Character.isLowerCase(name.group(1).charAt(0)) && q.find() && !q.group(1).isEmpty() ? foreign(name.group(1) + q.group(1)) : null;
    }

    /** The package, less a class it seems to end with, or null if it is one of the project. */
    private String foreign(String name) {
        while (name.contains(".") && Character.isUpperCase(name.charAt(name.lastIndexOf('.') + 1))) name = packageOf(name);
        return name.isEmpty() || packages().contains(name) ? null : name;
    }

    private Set<String> packages() {
        if (packages == null) {
            packages = new HashSet<>();
            for (KotlinNames f : files.values()) packages.add(f.pkg);
            for (String q : Copies.java.keySet()) packages.add(packageOf(q));
        }
        return packages;
    }

    private static String packageOf(String q) { return q.substring(0, Math.max(0, q.lastIndexOf('.'))); }

    private static List<String> read(Path file) {
        try {
            return new String(Files.readAllBytes(file), StandardCharsets.UTF_8).lines().toList();
        } catch (IOException e) {
            return List.of();
        }
    }

    /** The causes as the contract has them (CC-002). The other errors of a file that misses a library follow from that. */
    List<Object> causes() {
        Map<String, Set<String>> missing = new LinkedHashMap<>();
        libraries.forEach((f, names) -> missing.computeIfAbsent(files.get(f).root.module, k -> new TreeSet<>()).addAll(names));
        Set<String> other = new LinkedHashSet<>();
        for (Path f : others) if (!libraries.containsKey(f)) other.add(files.get(f).root.module);
        List<Object> out = new ArrayList<>();
        missing.forEach((module, names) -> out.add(Errors.cause("kotlin", module, LIBRARY, names)));
        other.forEach(module -> out.add(Errors.cause("kotlin", module, Errors.OTHER, Set.of())));
        if (noFile) out.add(Errors.cause("kotlin", null, Errors.OTHER, Set.of()));
        return out;
    }
}
