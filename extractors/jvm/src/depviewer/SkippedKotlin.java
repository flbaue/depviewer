package depviewer;

import java.util.*;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import static depviewer.Model.*;

/**
 * Tells which errors of javac come from Kotlin code that no compiler analysed (spec FR-052): they name one of
 * its declarations, or a Java type that extends one. Only the names in the files are known, so an error that
 * happens to name the same counts too.
 */
final class SkippedKotlin {

    private static final Pattern WORD = Pattern.compile("[\\p{javaJavaIdentifierStart}][\\p{javaJavaIdentifierPart}]*");

    private final Set<String> packages = new HashSet<>(), names = new HashSet<>(), types = new HashSet<>(), words = new HashSet<>();

    SkippedKotlin(Collection<KotlinNames> files) {
        for (KotlinNames f : files) {
            packages.add(f.pkg);
            words.addAll(f.words);
            String facade = f.file.getFileName().toString().replaceFirst("\\.kt$", "").replaceAll("[^\\p{javaJavaIdentifierPart}]", "_") + "Kt";
            facade = Character.toUpperCase(facade.charAt(0)) + facade.substring(1);
            List<String> own = new ArrayList<>(f.types);
            if (!f.members.isEmpty()) own.add(facade);
            types.addAll(own);
            for (String t : own) names.add(qual(f.pkg, t));
        }
    }

    boolean isEmpty() { return packages.isEmpty(); }

    /** Whether an import or a qualified name is one of the Kotlin code. */
    boolean declares(String name, boolean isPackage) {
        if (isPackage && packages.contains(name)) return true;
        for (String q = name; !q.isEmpty(); q = q.substring(0, Math.max(0, q.lastIndexOf('.')))) if (names.contains(q)) return true;
        return false;
    }

    /** Whether the class a name in the code stands for can be a Kotlin one. */
    boolean isType(String name) { return types.contains(name); }

    /** Whether Kotlin code has a member that Java code calls by this name. */
    boolean isMember(String name) {
        if (name.equals("INSTANCE") || name.equals("Companion") || words.contains(name)) return true;
        Matcher m = Pattern.compile("(get|set|is)(\\p{Lu})(.*)").matcher(name);
        return m.matches() && (words.contains(m.group(2).toLowerCase(Locale.ROOT) + m.group(3)) || words.contains(m.group(2) + m.group(3)));
    }

    /** The simple names of the Java types with a Kotlin type among their supertypes; the edges are complete once every file is scanned. */
    Set<String> heirs() {
        Map<Integer, Set<Integer>> below = new HashMap<>();
        Deque<Integer> open = new ArrayDeque<>();
        for (Edge e : edges.values()) {
            if (!EDGE_KINDS.get(e.kind).matches("extends|implements")) continue;
            below.computeIfAbsent(e.to, k -> new LinkedHashSet<>()).add(e.from);
            Node to = nodes.get(e.to);
            if (to.kind.equals("ext-type") && isType(to.name)) open.add(e.to);
        }
        Set<String> out = new HashSet<>();
        Set<Integer> seen = new HashSet<>(open);
        while (!open.isEmpty()) for (int n : below.getOrDefault(open.poll(), Set.of())) {
            out.add(nodes.get(n).name);
            if (seen.add(n)) open.add(n);
        }
        return out;
    }

    static boolean names(String text, Set<String> any) {
        for (Matcher m = WORD.matcher(text); m.find(); ) if (any.contains(m.group())) return true;
        return false;
    }
}
