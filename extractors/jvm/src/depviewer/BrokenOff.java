package depviewer;

import com.sun.source.tree.ClassTree;
import com.sun.source.tree.CompilationUnitTree;
import com.sun.source.tree.IdentifierTree;
import com.sun.source.tree.MemberReferenceTree;
import com.sun.source.tree.MethodInvocationTree;
import com.sun.source.tree.Tree;
import com.sun.source.util.TreePath;
import com.sun.source.util.TreePathScanner;
import com.sun.source.util.Trees;

import javax.lang.model.element.Element;
import javax.lang.model.element.TypeElement;
import javax.lang.model.type.DeclaredType;
import java.nio.file.Path;
import java.util.*;

/**
 * Finishes a javac run that an exception of javac ended early (spec FR-148). javac analyses a class it has not
 * reached when it is asked for a tree in it. That happens here, one class at a time and before the errors are
 * counted, so an exception costs the rest of one class. Each file with one counts as an error.
 */
final class BrokenOff extends TreePathScanner<Void, Void> {

    private final Trees trees;
    private final Map<Path, Root> rootOfFile;
    private final Errors errors;
    private final Set<Element> done = new HashSet<>();
    private final Set<Path> threw = new HashSet<>();
    private boolean named;   // whether a file of the project was

    private BrokenOff(Trees trees, Map<Path, Root> rootOfFile, Errors errors) {
        this.trees = trees; this.rootOfFile = rootOfFile; this.errors = errors;
    }

    /** Analyses what the run has left of the scanned files, all with null, and does nothing for a run that was not ended. */
    static void finish(JavaGroups.Pass pass, Set<Path> scanned, Map<Path, Root> rootOfFile, Errors errors) {
        if (pass.stopped == null) return;
        BrokenOff b = new BrokenOff(Trees.instance(pass.task), rootOfFile, errors);
        List<CompilationUnitTree> units = pass.units.stream().filter(u -> scanned == null || scanned.contains(JavaGroups.path(u))).toList();
        for (CompilationUnitTree u : units) b.scan(new TreePath(u), null);
        // The first exception does not say which file it is about: the one javac was at or that of a class it extends.
        // It is one that lacks something without an exception of its own, else nothing is lost and it is the former.
        List<CompilationUnitTree> lacking = units.stream().filter(u -> !b.threw.contains(JavaGroups.path(u)) && b.lacks(u)).toList();
        for (CompilationUnitTree u : lacking) b.name(u, pass.stopped);
        if (lacking.isEmpty() && pass.last != null) b.name(pass.last, pass.stopped);
        if (!b.named) errors.brokenOff(pass.stopped);
    }

    /** Whether javac did not get to a name in the classes of the file. One it cannot resolve has an element too, but super has none when the superclass is missing. */
    private boolean lacks(CompilationUnitTree unit) {
        boolean[] lacks = {false};
        TreePathScanner<Void, Void> names = new TreePathScanner<>() {
            @Override
            public Void visitMethodInvocation(MethodInvocationTree t, Void v) {
                boolean missing = t.getMethodSelect() instanceof IdentifierTree i && i.getName().contentEquals("super") && trees.getElement(getCurrentPath()) == null;
                return missing ? null : super.visitMethodInvocation(t, v);   // nor have the arguments of its constructor
            }

            /** Without its target type, which can be of a missing library, a method reference is not resolved. */
            @Override
            public Void visitMemberReference(MemberReferenceTree t, Void v) {
                return trees.getElement(getCurrentPath()) == null ? null : super.visitMemberReference(t, v);
            }

            @Override
            public Void visitIdentifier(IdentifierTree t, Void v) {
                if (!t.getName().contentEquals("super") && !t.getName().contentEquals("this")) lacks[0] |= trees.getElement(getCurrentPath()) == null;
                return null;
            }
        };
        for (Tree t : unit.getTypeDecls()) names.scan(new TreePath(new TreePath(unit), t), null);
        return lacks[0];
    }

    @Override
    public Void visitClass(ClassTree c, Void v) {
        analyse(getCurrentPath());
        return super.visitClass(c, v);
    }

    /** Analyses a class after those javac would analyse first, so that an exception is about this one. */
    private void analyse(TreePath path) {
        try {
            if (!(trees.getElement(path) instanceof TypeElement type) || !done.add(type)) return;
            before(type.getSuperclass() instanceof DeclaredType t ? t.asElement() : null);
            before(type.getEnclosingElement());
            // No element belongs to the modifiers, so javac analyses the class to look for one.
            trees.getElement(new TreePath(path, ((ClassTree) path.getLeaf()).getModifiers()));
        } catch (OutOfMemoryError e) {
            throw e;
        } catch (RuntimeException | Error e) {
            threw.add(JavaGroups.path(path.getCompilationUnit()));
            name(path.getCompilationUnit(), e);
        }
    }

    private void before(Element type) {
        TreePath path = type instanceof TypeElement ? trees.getPath(type) : null;
        if (path != null) analyse(path);
    }

    private void name(CompilationUnitTree unit, Throwable why) {
        Path file = JavaGroups.path(unit);
        Root root = rootOfFile.get(file);
        if (root == null) return;
        named = true;
        errors.brokenOff(file, root, why);
    }
}
