package depviewer;

import com.sun.source.tree.ClassTree;
import com.sun.source.tree.CompilationUnitTree;
import com.sun.source.tree.MethodTree;
import com.sun.source.tree.VariableTree;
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
    private final Set<Path> named = new HashSet<>();

    private BrokenOff(Trees trees, Map<Path, Root> rootOfFile, Errors errors) {
        this.trees = trees; this.rootOfFile = rootOfFile; this.errors = errors;
    }

    /** Analyses what the run has left of the scanned files, all with null, and does nothing for a run that was not ended. */
    static void finish(JavaGroups.Pass pass, Set<Path> scanned, Map<Path, Root> rootOfFile, Errors errors) {
        if (pass.stopped == null) return;
        BrokenOff b = new BrokenOff(Trees.instance(pass.task), rootOfFile, errors);
        // The exception does not say which file it is about: it is this one or that of a class it extends.
        if (pass.last != null && (scanned == null || scanned.contains(JavaGroups.path(pass.last)))) b.name(pass.last, pass.stopped);
        for (CompilationUnitTree u : pass.units) if (scanned == null || scanned.contains(JavaGroups.path(u))) b.scan(new TreePath(u), null);
    }

    @Override
    public Void visitClass(ClassTree c, Void v) {
        analyse(getCurrentPath());
        return super.visitClass(c, v);
    }

    /** The classes in a method or an initializer are analysed with the class around it. */
    @Override
    public Void visitMethod(MethodTree m, Void v) { return null; }

    @Override
    public Void visitVariable(VariableTree t, Void v) { return null; }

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
        while (why.getCause() != null && why.getCause() != why) why = why.getCause();
        if (root != null && named.add(file)) errors.brokenOff(file, root, why);
    }
}
