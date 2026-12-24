package depviewer;

import java.util.*;
import static depviewer.Model.*;

/** The references JavaScanner recorded, resolved to nodes once the declarations of both languages are known (spec FR-062). */
final class JavaRefs {

    /** A reference recorded during the scan. */
    static final class Raw {
        final int from, kind, line;
        final String memberKey;
        final Target type;
        final Root.Place place;
        /** The Java method that a member the Kotlin compiler adds to a class stands for. */
        Raw original;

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
            if (Copies.hidden(t.q, place)) return -1;   // spec FR-131
            return external("(unresolved)", "?" + t.q, t.q.substring(t.q.lastIndexOf('.') + 1), null);
        }
        for (String id : t.ids) {
            Node n = byId.get(id);
            if (n != null) return n.idx;
        }
        return external(t.pkg, t.q, t.simple, t.kind);
    }

    /** Adds the dependencies. */
    void resolve() {
        for (Raw raw : raws) {
            Raw r = raw.original != null && !byId.containsKey(raw.memberKey) ? raw.original : raw;
            int copy = r.memberKey == null ? -1 : r.memberKey.indexOf('!');
            boolean facade = copy > 0 && Copies.facade(r.memberKey.substring(copy + 1).split("#")[0]);
            Node m = facade ? Copies.facadeMember(r.memberKey.substring(copy + 1), r.place) : r.memberKey == null ? null : byId.get(r.memberKey);
            if (m == null && r.type != null && r.type.q != null && Copies.facade(r.type.q) && Copies.seen(r.type.q, r.place) == null) continue;   // ambiguous
            int to = m == null ? resolveType(r.type, r.place) : m.idx, kind = r.kind;
            // Java calls a Kotlin property through its getter or setter, and names an object by a field in its class.
            if (m != null && kind == K_CALL && (m.kind.equals("field") || m.kind.equals("enumconst"))) kind = K_ACCESS;
            if (m != null && kind == K_ACCESS && m.id.startsWith("T:")) kind = K_USES;
            addEdge(r.from, to, kind, r.line);
        }
    }
}
