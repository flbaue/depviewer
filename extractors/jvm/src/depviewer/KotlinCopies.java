package depviewer;

import static depviewer.Model.*;

/** Reads the declarations of Kotlin files for the names of the top-level ones, and adds nothing to the model (spec FR-131). */
final class KotlinCopies extends KotlinDeclarations {

    void read(KtFile f) {
        Node file = new Node(-1, "", f.name, "file", -1);
        Copies.add(qual(f.pkg, f.facade) + "#", f.root.place, false);
        decls(f, f.start, f.t.size(), java.util.List.of(), file);
    }

    @Override
    Node declare(KtFile f, String id, String name, String kind, Node owner) {
        if (owner.kind.equals("file")) Copies.add(key(f, id), f.root.place, false);
        return new Node(-1, id, name, kind, -1);
    }
}
