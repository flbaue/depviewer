package depviewer;

import java.util.List;

/**
 * Whether the source text of a declaration declares its name (spec FR-105). An annotation processor such
 * as Lombok places the members it generates at its annotation, whose text holds no such declaration.
 */
final class SourceText {

    private SourceText() {}

    /**
     * Whether src declares name as a word: a method or constructor ('m') before "(", a class ('c') after
     * its keyword, anything else ('f') anywhere. Text with a backslash, as of a Unicode escape, always does.
     */
    static boolean declares(String src, String name, char what) {
        if (src.indexOf('\\') >= 0) return true;
        for (int i = src.indexOf(name); i >= 0; i = src.indexOf(name, i + 1)) {
            int end = i + name.length();
            if ((i == 0 || !Character.isJavaIdentifierPart(src.charAt(i - 1)))
                    && (end == src.length() || !Character.isJavaIdentifierPart(src.charAt(end)))
                    && at(src, i, end, what)) return true;
        }
        return false;
    }

    /**
     * Whether the word at i..end is declared there. A method's name is followed by "(" or a comment, a
     * compact record constructor's by "{"; a class's name follows its keyword, comments aside.
     */
    static boolean at(String src, int i, int end, char what) {
        if (what == 'm') {
            String after = src.substring(end).stripLeading();
            return after.startsWith("(") || after.startsWith("/") || after.startsWith("{");
        }
        if (what != 'c') return true;
        String before = src.substring(0, i).replaceAll("(?s)/\\*.*?\\*/|//[^\\n]*", " ").stripTrailing();
        for (String k : List.of("class", "interface", "enum", "record")) {
            if (before.endsWith(k) && (before.length() == k.length() || !Character.isJavaIdentifierPart(before.charAt(before.length() - k.length() - 1)))) return true;
        }
        return false;
    }
}
