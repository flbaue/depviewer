package depviewer;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.*;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * The names a Kotlin file declares outside classes, imports and mentions. They say which files go into one
 * fragment of the compiler's run (KotlinFragments), and what Java code misses when Kotlin is skipped. The
 * model comes from the compiler alone.
 */
final class KotlinNames {

    /** Far below what the compiler takes, so that such a file gives the same model on every run. */
    static final int MAX_NESTING = 200;
    /** The compiler's time grows with the square of such a chain. */
    static final int MAX_CHAIN = 200;

    /** What is longer is a chain of calls, and no name of a class with its package. */
    private static final int MAX_NAME = 2000;

    private static final Pattern PACKAGE = Pattern.compile("(?m)^[ \\t;]*package\\s+([\\w.`$]+)");
    private static final Pattern IMPORT = Pattern.compile("(?m)^[ \\t;]*import\\s+([\\w.`$]+?)(\\.\\*)?(?:\\s+as\\s+[\\w`$]+)?[ \\t;]*$");
    private static final Pattern TYPE = Pattern.compile("\\b(class|interface|object|typealias)\\s+([\\w$]+|`[^`]+`)");
    private static final Pattern SUPER = Pattern.compile("\\b(?:class|interface|object)\\s+([\\w$]+)\\s*(?:<[^={:]*>\\s*)?:\\s*([\\w$]+)");
    private static final Pattern MEMBER = Pattern.compile("\\b(?:fun|va[lr])\\b\\s*(?:<[^={]*?>\\s*)?(?:[\\w.<>?,*\\s$]+\\.)?([\\w$]+|`[^`]+`)\\s*(?=[(:=\\n;]|by\\b|get\\b|$)");
    private static final Pattern LOCAL = Pattern.compile("\\bfun\\s+([\\w$]+)|(?:\\bva[lr]\\s+|[(,]\\s*(?=[\\w$]+\\s*:))([\\w$]+)");
    private static final Pattern CALL = Pattern.compile("(?<!\\bfun\\s{1,9})(?<![\\w$])([\\w$]+)\\s*\\(");
    // {0,9}: a long infix chain can follow such a word, and each further round takes stack.
    private static final Pattern EXPECT_TYPE = Pattern.compile("\\bexpect\\s+(?:[a-z]+\\s+){0,9}?(?:class|interface|object)\\s+([\\w$]+|`[^`]+`)");
    private static final Pattern EXPECT_MEMBER = Pattern.compile("\\bexpect\\s+(?:[a-z]+\\s+){0,9}?(?:fun(?!\\s+interface\\b)|va[lr])\\s+(?:<[^={]*?>\\s*)?(?:[\\w.<>?,*\\s$]+\\.)?([\\w$]+|`[^`]+`)");
    private static final Pattern ACTUAL = Pattern.compile("\\bactual\\s+(?:[a-z]+\\s+){0,9}?(?:fun|va[lr]|class|interface|object|typealias)\\b");
    private static final Pattern OPERATOR = Pattern.compile("\\boperator\\s+(?:[a-z]+\\s+){0,9}?fun\\b");
    // ++: without going back, which takes a call of the matcher for each part of a long chain.
    private static final Pattern QUALIFIED = Pattern.compile("[\\w$]+(?:\\s*\\.\\s*[\\w`$]+)++");
    private static final Pattern QUOTED = Pattern.compile("`([^`\\n]+)`");
    private static final Pattern WORD = Pattern.compile("[\\p{javaJavaIdentifierStart}][\\p{javaJavaIdentifierPart}]*");

    final Path file;
    final Root root;
    String pkg = "";
    final Set<String> types = new LinkedHashSet<>(), members = new LinkedHashSet<>(), words = new HashSet<>();
    /** Variables, parameters and functions the file declares, also inside others. */
    private final Set<String> locals = new HashSet<>();
    /** Names with dots in the code, which can be those of a class with its package. */
    private final Set<String> qualified = new HashSet<>();
    final Set<String> imports = new LinkedHashSet<>(), stars = new LinkedHashSet<>();
    /** Whether it declares an operator outside classes, which code uses without its name. */
    boolean operator;
    /** Whether it has actual declarations. */
    boolean actual;
    /** The names it declares with expect, as declared() has them. */
    final Set<String> expected = new HashSet<>();
    int lines;
    /** Why the compiler does not get the file, or null. */
    String problem;
    /** What was wrong with it all the same, or null. */
    String warning;

    KotlinNames(Path file, Root root) {
        this.file = file; this.root = root;
        String text;
        try {
            byte[] bytes = Files.readAllBytes(file);
            text = new String(bytes, StandardCharsets.UTF_8);   // another encoding gives replacement characters
            if (!Arrays.equals(text.getBytes(StandardCharsets.UTF_8), bytes)) warning = "not valid UTF-8";
        } catch (IOException e) {
            problem = "cannot be read (" + e.getClass().getSimpleName() + ")";
            return;
        }
        if (text.startsWith("\uFEFF")) text = text.substring(1);
        lines = (int) text.chars().filter(c -> c == '\n').count() + 1;
        StringBuilder top = new StringBuilder(), all = new StringBuilder();
        if (code(text, top, all) > MAX_NESTING) problem = "not read: nested too deep";
        else if (chained(top) > MAX_CHAIN) problem = "not read: too long a chain of supertypes";
        Matcher m = PACKAGE.matcher(top);
        if (m.find()) pkg = m.group(1).replace("`", "");
        for (m = IMPORT.matcher(top); m.find(); ) (m.group(2) == null ? imports : stars).add(m.group(1).replace("`", ""));
        for (m = TYPE.matcher(top); m.find(); ) types.add(m.group(2).replace("`", ""));
        for (m = MEMBER.matcher(top); m.find(); ) members.add(m.group(1).replace("`", ""));
        for (m = EXPECT_TYPE.matcher(top); m.find(); ) expected.add(Model.qual(pkg, m.group(1).replace("`", "")));
        for (m = EXPECT_MEMBER.matcher(top); m.find(); ) expected.add(pkg + "#" + m.group(1).replace("`", ""));
        actual = ACTUAL.matcher(top).find();
        operator = OPERATOR.matcher(top).find();
        for (m = LOCAL.matcher(all); m.find(); ) if (m.group(2) != null) locals.add(m.group(2));
        for (m = CALL.matcher(all); m.find(); ) locals.remove(m.group(1));   // val logger = logger()
        for (m = LOCAL.matcher(all); m.find(); ) if (m.group(1) != null) locals.add(m.group(1));
        for (m = WORD.matcher(all); m.find(); ) words.add(m.group());
        for (m = QUALIFIED.matcher(all); m.find(); ) {
            String q = m.group();
            qualified.add((q.length() > MAX_NAME ? q.substring(0, MAX_NAME) : q).replaceAll("[`\\s]", ""));
        }
        for (m = QUOTED.matcher(all); m.find(); ) words.add(m.group(1));
    }

    /** The longest chain of types where each one names the next first among its supertypes. */
    private static int chained(CharSequence top) {
        Map<String, String> above = new HashMap<>();
        for (Matcher m = SUPER.matcher(top); m.find(); ) above.put(m.group(1), m.group(2));
        Map<String, Integer> lengths = new HashMap<>();
        for (String type : above.keySet()) {
            Deque<String> path = new ArrayDeque<>();
            for (String t = type; t != null && !lengths.containsKey(t); t = above.get(t)) {
                lengths.put(t, 0);   // ends a cycle
                path.push(t);
            }
            for (String t : path) lengths.put(t, 1 + lengths.getOrDefault(above.getOrDefault(t, ""), 0));
        }
        return lengths.values().stream().mapToInt(Integer::intValue).max().orElse(0);
    }

    /** Writes the code outside all brackets to top and all code without comments and texts to all; returns the deepest nesting. */
    private static int code(String s, StringBuilder top, StringBuilder all) {
        int depth = 0, deepest = 0;
        Deque<Integer> templates = new ArrayDeque<>();   // the depth at which each open ${ of a text stands
        Deque<String> quotes = new ArrayDeque<>();
        for (int i = 0; i < s.length(); ) {
            char c = s.charAt(i);
            if (s.startsWith("//", i)) { while (i < s.length() && s.charAt(i) != '\n') i++; continue; }
            if (s.startsWith("/*", i)) { i = comment(s, i); all.append(' '); if (depth == 0) top.append(' '); continue; }
            boolean ends = c == '}' && !templates.isEmpty() && templates.peek() == depth;
            if (c == '"' || ends) {
                String quote = ends ? quotes.peek() : s.startsWith("\"\"\"", i) ? "\"\"\"" : "\"";
                if (ends) { templates.pop(); depth--; i++; } else { quotes.push(quote); i += quote.length(); }
                i = text(s, i, quote);
                if (s.startsWith("${", i)) { templates.push(++depth); i += 2; } else { quotes.pop(); i += s.startsWith(quote, i) ? quote.length() : 0; }
                all.append(' ');
                deepest = Math.max(deepest, depth);
                continue;
            }
            int name = c == '`' ? s.indexOf('`', i + 1) + 1 : 0;   // such a name can have any character
            if (name > 0 && s.substring(i, name).indexOf('\n') < 0) {
                if (depth == 0) top.append(s, i, name);
                all.append(s, i, name);
                i = name;
                continue;
            }
            if (c == '\'') { i = Math.min(s.length(), s.indexOf('\'', i + (s.startsWith("\\", i + 1) ? 3 : 1)) + 1); if (i == 0) i = s.length(); continue; }
            if (c == '}' || c == ')' || c == ']') depth = Math.max(0, depth - 1);
            if (depth == 0) top.append(c);
            all.append(c);
            if (c == '{' || c == '(' || c == '[') deepest = Math.max(deepest, ++depth);
            i++;
        }
        return deepest;
    }

    /** The place where a text ends or a ${ starts. */
    private static int text(String s, int i, String quote) {
        boolean raw = quote.length() == 3;
        while (i < s.length() && !s.startsWith(quote, i) && !s.startsWith("${", i)) {
            if (!raw && s.charAt(i) == '\n') return i;   // not closed
            i += !raw && s.charAt(i) == '\\' ? 2 : 1;
        }
        while (raw && s.startsWith("\"", i + 3)) i++;   // the text ends with quotes
        return Math.min(i, s.length());
    }

    private static int comment(String s, int i) {
        int depth = 0;
        do {
            if (s.startsWith("/*", i)) { depth++; i += 2; } else if (s.startsWith("*/", i)) { depth--; i += 2; } else i++;
        } while (depth > 0 && i < s.length());
        return i;
    }

    /** The names outside classes, with the package. Members have a # in front, so that they are not mixed up with types. */
    Set<String> declared() {
        Set<String> out = new LinkedHashSet<>();
        for (String t : types) out.add(Model.qual(pkg, t));
        for (String m : members) out.add(pkg + "#" + m);
        return out;
    }

    /** How sure the use of a name is: a word that the file declares too is hardly one, such as a local variable. */
    private static final int LOCAL_USE = 1, WORD_USE = 1000, NAMED_USE = 50_000;

    /** The names of declarations outside classes that the file may use, as declared() has them, and how sure that is: those of its imports, its packages and full names. */
    Map<String, Integer> used() {
        Map<String, Integer> out = new HashMap<>();
        Set<String> named = new HashSet<>(imports);
        named.addAll(qualified);
        for (String i : named) {
            int dot = i.lastIndexOf('.');
            out.put(i, NAMED_USE);
            out.put(i.substring(0, Math.max(0, dot)) + "#" + i.substring(dot + 1), NAMED_USE);
            for (int d = dot; d > 0; d = i.lastIndexOf('.', d - 1)) out.put(i.substring(0, d), NAMED_USE);   // a member of an object or a nested class
        }
        Set<String> packages = new LinkedHashSet<>(stars);
        packages.add(pkg);
        for (String w : words) for (String p : packages) { out.putIfAbsent(Model.qual(p, w), WORD_USE); out.putIfAbsent(p + "#" + w, locals.contains(w) ? LOCAL_USE : WORD_USE); }
        return out;
    }

    String path() { return root.projectDir.relativize(file).toString().replace('\\', '/'); }
}
