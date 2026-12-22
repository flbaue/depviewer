package depviewer;

import java.util.*;
import static depviewer.Model.*;

/** The references JavaScanner recorded, resolved to nodes once the declarations of both languages are known. */
final class JavaRefs {

    /** A reference recorded during the scan. */
    static final class Raw {
        final int from, kind, line;
        final String memberKey;
        final Target type;
        final Root.Place place;
        List<String> guesses;   // for unresolvable types: qualified names suggested by the file's imports
        List<String> tail;      // ...and the member chain after the type name (NotificationService.INSTANCE.register)

        Raw(int from, String memberKey, Target type, int kind, int line, Root.Place place) {
            this.from = from; this.memberKey = memberKey; this.type = type; this.kind = kind; this.line = line; this.place = place;
        }
    }

    /**
     * The type a reference points to, taken from javac while its run is alive: the id of a project type,
     * else the external it is, or the name javac could not resolve.
     */
    static final class Target {
        String pkg, q, simple, kind;
        /** The type's id, then those of the types it is nested in: a nested class a processor generates has no node. */
        final List<String> ids = new ArrayList<>();
        boolean error;
    }

    final List<Raw> raws = new ArrayList<>();

    static int resolveType(Target t, Root.Place place) {
        if (t == null) return -1;
        if (t.error) {
            // javac does not see Kotlin code: match the name against Kotlin declarations
            // (types, and file facades such as UtilsKt for top-level functions).
            Node kt = Copies.type(t.q, place);
            if (kt != null && kt.kotlin) return kt.idx;
            if (Copies.hidden(t.q, place)) return -1;   // spec FR-131
            return external("(unresolved)", "?" + t.q, t.q.substring(t.q.lastIndexOf('.') + 1), null);
        }
        for (String id : t.ids) {
            Node n = byId.get(id);
            if (n != null) return n.idx;
        }
        return external(t.pkg, t.q, t.simple, t.kind);
    }

    /** Adds the dependencies; those on members of Kotlin types go to javaToKotlin, for KotlinScanner. */
    void resolve() {
        for (Raw r : raws) {
            Node m = r.memberKey == null ? null : byId.get(r.memberKey);
            int to = m == null ? -1 : m.idx;
            if (to < 0 && r.guesses != null) {
                boolean hidden = false;
                for (String g : r.guesses) {
                    Node n = Copies.type(g, r.place);
                    if (n != null && n.kotlin) { to = n.idx; break; }   // name matching only for Kotlin targets
                    if (hidden = Copies.hidden(g, r.place)) {   // spec FR-131: ambiguous
                        n = Copies.any(g);   // a function in a file with that name may still be the only one
                        if (n != null && n.kind.equals("file") && !r.tail.isEmpty()) javaToKotlin.add(new Object[]{r, n.idx, true});
                        break;
                    }
                }
                if (hidden) continue;
                if (to >= 0 && !r.tail.isEmpty()) { javaToKotlin.add(new Object[]{r, to, false}); continue; }   // needs the member index
            }
            if (to < 0) to = resolveType(r.type, r.place);
            addEdge(r.from, to, r.kind, r.line);
        }
    }
}
