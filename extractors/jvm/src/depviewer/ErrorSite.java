package depviewer;

import com.sun.source.tree.*;
import com.sun.source.util.*;

import javax.lang.model.element.Element;
import javax.lang.model.element.TypeElement;
import javax.lang.model.type.TypeKind;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.*;

/**
 * Where in the parsed code of a javac run an error is (spec FR-148). javac's message does not always say in
 * which type it looked for a member, so the types come from the code around the error.
 */
final class ErrorSite {

    /**
     * The types in which javac looked for a member: their qualified names, or as the code writes them when
     * javac does not know them. `bare`: the name stands alone, so it can also be a static import.
     */
    record Site(String member, List<String> types, boolean bare) { }

    private final Trees trees;
    private final Map<Path, CompilationUnitTree> units = new HashMap<>();

    ErrorSite(JavacTask task, List<CompilationUnitTree> parsed) {
        trees = Trees.instance(task);
        for (CompilationUnitTree u : parsed) units.put(Paths.get(u.getSourceFile().toUri()).toAbsolutePath().normalize(), u);
    }

    /** The site of a member that javac does not find at a position; in names the type of what stands before the dot, or null. */
    Site member(Path src, long position, String name, String in) {
        CompilationUnitTree unit = units.get(src);
        TreePath at = unit == null ? null : at(unit, position);
        if (at == null) return new Site(name, List.of(), false);
        for (TreePath p = at; p != null; p = p.getParentPath()) {
            if (p.getLeaf() instanceof MemberSelectTree s && s.getIdentifier().contentEquals(name)) {
                String before = s.getExpression().toString();
                if (before.equals("this") || before.equals("super")) return new Site(name, supertypes(p, false), false);
                if (before.endsWith(".this") || before.endsWith(".super")) return new Site(name, supertypes(named(p, before), false), false);
                return new Site(name, in == null ? List.of() : List.of(in), false);
            }
            if (p.getLeaf() instanceof MemberReferenceTree) return new Site(name, in == null ? List.of() : List.of(in), false);
            if (p.getLeaf() instanceof MethodTree || p.getLeaf() instanceof ClassTree) break;
        }
        return new Site(name, supertypes(at, true), true);
    }

    /** The site of the method whose @Override is at a position. */
    Site override(Path src, long position) {
        CompilationUnitTree unit = units.get(src);
        for (TreePath p = unit == null ? null : at(unit, position); p != null; p = p.getParentPath()) {
            if (p.getLeaf() instanceof MethodTree m) return new Site(m.getName().toString(), supertypes(p, false), false);
        }
        return new Site("", List.of(), false);
    }

    /** The class around a path that X.this or X.super names; without one, X is an interface of the innermost class. */
    private static TreePath named(TreePath path, String qualified) {
        String name = qualified.substring(0, qualified.lastIndexOf('.'));
        name = name.substring(name.lastIndexOf('.') + 1);
        for (TreePath p = path; p != null; p = p.getParentPath()) {
            if (p.getLeaf() instanceof ClassTree c && c.getSimpleName().contentEquals(name)) return p;
        }
        return path;
    }

    /** What the class around a path extends and implements, or all classes around it. */
    private List<String> supertypes(TreePath path, boolean all) {
        List<String> out = new ArrayList<>();
        for (TreePath p = path; p != null; p = p.getParentPath()) {
            if (!(p.getLeaf() instanceof ClassTree c)) continue;
            List<Tree> bases = new ArrayList<>(c.getImplementsClause());
            if (c.getExtendsClause() != null) bases.add(c.getExtendsClause());
            // An anonymous class names its base before its body; javac moves it into the class once it knows it.
            if (p.getParentPath().getLeaf() instanceof NewClassTree n && n.getClassBody() == c) bases.add(n.getIdentifier());
            for (Tree base : bases) out.add(name(p, base));
            if (!all) break;
        }
        return out;
    }

    private String name(TreePath at, Tree type) {
        while (true) {
            if (type instanceof ParameterizedTypeTree t) type = t.getType();
            else if (type instanceof AnnotatedTypeTree t) type = t.getUnderlyingType();
            else break;
        }
        Element e = trees.getElement(new TreePath(at, type));
        return e instanceof TypeElement t && e.asType().getKind() != TypeKind.ERROR ? t.getQualifiedName().toString() : type.toString();
    }

    /** The innermost tree around a position. */
    private TreePath at(CompilationUnitTree unit, long position) {
        SourcePositions positions = trees.getSourcePositions();
        TreePath[] found = {null};
        new TreePathScanner<Void, Void>() {
            @Override
            public Void scan(Tree tree, Void p) {
                if (tree == null) return null;
                long start = positions.getStartPosition(unit, tree), end = positions.getEndPosition(unit, tree);
                if (start >= 0 && end >= 0 && (position < start || position > end)) return null;
                super.scan(tree, p);
                if (found[0] == null && start >= 0 && end >= 0 && getCurrentPath() != null)   // a constructor javac adds has no end
                     found[0] = new TreePath(getCurrentPath(), tree);
                return null;
            }
        }.scan(new TreePath(unit), null);
        return found[0];
    }
}
