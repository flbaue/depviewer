package depviewer;

import java.util.*;
import java.util.function.Predicate;

/**
 * Splits the Kotlin files into fragments (spec FR-052). The compiler sees all files of a fragment and of those it
 * refines. All source sets are one fragment, except those that declare a name another one has too, and those that use
 * them. Each of these is a fragment and refines the common one and those whose names it uses, as depviewer does not
 * read the dependencies of the build.
 */
final class KotlinFragments {

    /** The files of a fragment and the fragments it refines, by index. */
    record Fragment(List<KotlinNames> files, Set<Integer> uses) { }

    private final List<Root.Place> places = new ArrayList<>();
    private final Map<Root.Place, List<KotlinNames>> files = new LinkedHashMap<>();
    /** The places that declare a name; a name of a Java class counts too. */
    private final Map<String, Set<Root.Place>> declared = new HashMap<>();
    /** The places with an operator in a package. */
    private final Map<String, Set<Integer>> operators = new HashMap<>();

    /** The places that declare a name with expect. */
    private final Map<String, Set<Root.Place>> expected = new HashMap<>();

    /** The weights of a use: of a name with copies, and of the expect declaration by the actual one. */
    private static final int COPY = 5, ACTUAL = 50_000;

    /** The fragments, each after those it refines; only one if nothing has to be kept apart. */
    static List<Fragment> of(List<KotlinNames> names, Map<String, List<Root.Place>> java) {
        return new KotlinFragments(names, java).split();
    }

    /** The fragments with a wanted file and those they refine, which is all the compiler needs for the wanted ones. */
    static List<Fragment> needed(List<Fragment> all, Predicate<KotlinNames> wanted) {
        BitSet in = new BitSet();
        for (int i = all.size() - 1; i >= 0; i--) {   // each comes after those it refines
            if (all.get(i).files.stream().anyMatch(wanted)) in.set(i);
            if (in.get(i)) all.get(i).uses.forEach(in::set);
        }
        List<Fragment> out = new ArrayList<>();
        for (int i = in.nextSetBit(0); i >= 0; i = in.nextSetBit(i + 1)) {
            Set<Integer> uses = new TreeSet<>();
            for (int u : all.get(i).uses) uses.add(in.get(0, u).cardinality());
            out.add(new Fragment(all.get(i).files, uses));
        }
        return out;
    }

    private KotlinFragments(List<KotlinNames> names, Map<String, List<Root.Place>> java) {
        for (KotlinNames n : names) {
            files.computeIfAbsent(n.root.place, k -> new ArrayList<>()).add(n);
            for (String d : n.declared()) declared.computeIfAbsent(d, k -> new LinkedHashSet<>()).add(n.root.place);
            for (String d : n.expected) expected.computeIfAbsent(d, k -> new HashSet<>()).add(n.root.place);
        }
        places.addAll(files.keySet());
        places.sort(Comparator.comparing(Root.Place::module).thenComparing(Root.Place::set));   // the scan has them in the order of the file system
        for (int i = 0; i < places.size(); i++) for (KotlinNames n : files.get(places.get(i))) if (n.operator) operators.computeIfAbsent(n.pkg, k -> new TreeSet<>()).add(i);
        java.forEach((name, in) -> { if (declared.containsKey(name)) declared.get(name).addAll(in); });
    }

    private List<Fragment> split() {
        if (places.size() < 2 || declared.values().stream().allMatch(p -> p.size() == 1)) {
            return List.of(new Fragment(files.values().stream().flatMap(List::stream).toList(), Set.of()));
        }
        int n = places.size();
        BitSet[] copies = new BitSet[n], unsure = new BitSet[n];   // the places that declare the same name, and those with a copy the first one uses, but maybe not that one
        for (int a = 0; a < n; a++) { copies[a] = new BitSet(); unsure[a] = new BitSet(); }
        BitSet apart = new BitSet();
        for (Set<Root.Place> in : declared.values()) {
            if (in.size() == 1) continue;
            int[] of = in.stream().mapToInt(places::indexOf).filter(i -> i >= 0).toArray();
            for (int a : of) { apart.set(a); for (int b : of) if (a != b) copies[a].set(b); }
        }
        int[][] weight = new int[n][n];   // how surely, and how often, the first one uses the second one
        for (int a = 0; a < n; a++) for (KotlinNames f : files.get(places.get(a))) uses(a, f, weight, unsure[a]);
        operators(weight, order(weight), copies, unsure);
        List<Integer> order = order(weight);
        for (int a : order) for (int b = apart.nextSetBit(0); b >= 0; b = apart.nextSetBit(b + 1)) if (weight[a][b] > 0) apart.set(a);
        List<Fragment> out = new ArrayList<>();
        List<KotlinNames> common = order.stream().filter(a -> !apart.get(a)).sorted().flatMap(a -> files.get(places.get(a)).stream()).toList();
        if (!common.isEmpty()) out.add(new Fragment(common, Set.of()));
        Map<Integer, Integer> at = new HashMap<>();
        for (int a : order) {
            if (!apart.get(a)) continue;
            Set<Integer> refined = new TreeSet<>();
            if (!common.isEmpty()) refined.add(0);
            for (int b : at.keySet()) if (weight[a][b] > 0) refined.add(at.get(b));
            at.put(a, out.size());
            out.add(new Fragment(files.get(places.get(a)), refined));
        }
        return out;
    }

    private void uses(int a, KotlinNames f, int[][] weight, BitSet unsure) {
        for (Map.Entry<String, Integer> use : f.used().entrySet()) {
            Set<Root.Place> in = declared.getOrDefault(use.getKey(), Set.of());
            // A copy of its own is meant, except by an actual declaration, whose expect one it refines.
            boolean own = in.contains(places.get(a));
            for (Root.Place p : in) {
                int b = places.indexOf(p);
                if (b >= 0 && b != a && own && f.actual && p.module().equals(places.get(a).module()) && expected.getOrDefault(use.getKey(), Set.of()).contains(p)) {
                    add(weight, a, b, ACTUAL);
                    continue;
                }
                if (b < 0 || b == a || own && !(p.set().equals("commonMain") && p.module().equals(places.get(a).module()))) continue;
                if (in.size() == 1 || own || sees(places.get(a), p, in) || tested(places.get(a).set()).equals(p.set()) && p.module().equals(places.get(a).module())) add(weight, a, b, in.size() == 1 ? use.getValue() : COPY);
                else unsure.set(b);
            }
        }
    }

    /**
     * Adds the uses of operators, which the text does not name: of the places that declare some in a package the files import
     * with a star or are in. Only a guess, so none that closes a cycle or lets a place see another copy of a name than before.
     */
    private void operators(int[][] weight, List<Integer> order, BitSet[] copies, BitSet[] unsure) {
        int n = places.size();
        BitSet[] seen = new BitSet[n];   // by each place, with itself, directly or through others
        for (int a : order) {
            seen[a] = new BitSet();
            seen[a].set(a);
            for (int b = 0; b < n; b++) if (weight[a][b] > 0) seen[a].or(seen[b]);
        }
        for (int a = 0; a < n; a++) {
            Set<String> names = new TreeSet<>();
            for (KotlinNames f : files.get(places.get(a))) { names.add(f.pkg); names.addAll(f.stars); }
            for (String name : names) for (int b : operators.getOrDefault(name, Set.of())) {
                if (seen[a].get(b) || seen[b].get(a) || base(places.get(b), places.get(a)) || test(places.get(b))) continue;
                List<Integer> users = new ArrayList<>();
                for (int u = 0; u < n; u++) if (seen[u].get(a)) users.add(u);
                boolean clear = users.stream().allMatch(u -> seen[b].stream().filter(x -> !seen[u].get(x)).noneMatch(x -> unsure[u].get(x) || copies[x].intersects(seen[u])));
                if (!clear) continue;
                weight[a][b] = 1;
                for (int u : users) seen[u].or(seen[b]);
            }
        }
    }

    private static boolean test(Root.Place p) { return p.set().toLowerCase(Locale.ROOT).contains("test"); }

    private static void add(int[][] weight, int a, int b, int use) { weight[a][b] = Math.min(weight[a][b] + use, Integer.MAX_VALUE / 2); }

    /** Whether a name with copies is the one of the given place: the only copy of the module, or none of them is in the module. */
    private static boolean sees(Root.Place from, Root.Place to, Set<Root.Place> in) {
        long near = in.stream().filter(p -> p.module().equals(from.module())).count();
        return near == 1 && to.module().equals(from.module());
    }

    /** The source set that a set of tests is for by the names the build tools give them, or "". */
    private static String tested(String set) {
        if (set.endsWith("Test")) return set.substring(0, set.length() - 4) + "Main";   // jvmTest
        return set.startsWith("test") && set.length() > 4 ? set.substring(4, 5).toLowerCase(Locale.ROOT) + set.substring(5) : "";   // testDebug
    }

    /** An order in which each place comes after those it uses. In a cycle, the least sure use is dropped. */
    private List<Integer> order(int[][] weight) {
        int n = places.size();
        for (int a = 0; a < n; a++) for (int b = 0; b < n; b++) if (base(places.get(a), places.get(b))) weight[b][a] = 0;
        List<Integer> out = new ArrayList<>(), left = new ArrayList<>();
        for (int a = 0; a < n; a++) left.add(a);
        while (!left.isEmpty()) {
            Integer next = left.stream().filter(a -> left.stream().noneMatch(b -> weight[a][b] > 0)).findFirst().orElse(null);
            if (next == null) { breakCycle(weight, left); continue; }
            out.add(next);
            left.remove(next);
        }
        return out;
    }

    /** Drops the least of the uses on a cycle. Each place left uses another one that is left. */
    private static void breakCycle(int[][] weight, List<Integer> left) {
        List<Integer> path = new ArrayList<>();
        int at = left.get(0);
        while (!path.contains(at)) {
            path.add(at);
            int from = at;
            at = Collections.max(left, Comparator.comparingInt(b -> weight[from][b]));
        }
        List<Integer> cycle = path.subList(path.indexOf(at), path.size());
        int least = 0;
        for (int i = 1; i < cycle.size(); i++) if (weight(weight, cycle, i) < weight(weight, cycle, least)) least = i;
        weight[cycle.get(least)][cycle.get((least + 1) % cycle.size())] = 0;
    }

    /** How surely the i-th place of a cycle uses the next one. */
    private static int weight(int[][] weight, List<Integer> cycle, int i) { return weight[cycle.get(i)][cycle.get((i + 1) % cycle.size())]; }

    /** Whether place a uses nothing of b by the rules of the build tools: main code no tests, common code no platform's of any module. */
    private static boolean base(Root.Place b, Root.Place a) {
        if (test(a) != test(b)) return test(b);
        if (a.set().equals("commonMain") || a.set().equals("commonTest")) return !b.set().startsWith("common");
        return a.module().equals(b.module()) && !a.set().equals(b.set()) && (a.set().equals("main") || a.set().equals("test"));
    }
}
