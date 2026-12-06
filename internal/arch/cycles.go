package arch

import (
	"github.com/flbaue/depviewer/internal/jsonv"
	"sort"
)

// cycles checks no-cycles: one violation per strongly connected component of more than one unit.
func (c *check) cycles(out *[]*Violation) {
	level, _ := c.rule.Get("level").(string)
	adj := c.cycleAdj(level)
	for _, comp := range scc(adj) {
		if v := c.cycleViolation(comp, adj); v != nil {
			*out = append(*out, v)
		}
	}
}

// Cycles are the cycles a no-cycles rule at the level finds, test code included, over the edges keep
// lets through (spec FR-045).
func Cycles(g *Graph, level string, keep func(e int) bool) []*Violation {
	rule := jsonv.NewObject().Set("kind", "no-cycles").Set("level", level).Set("tests", true)
	c := newCheck("", rule, g, make([]string, g.N), nil)
	c.keep = keep
	var out []*Violation
	c.cycles(&out)
	return out
}

// cycleAdj is the unit-level adjacency of the rule's edges.
func (c *check) cycleAdj(level string) map[int]map[int][]int {
	within, _ := c.rule.Get("within").(string)
	adj := map[int]map[int][]int{}
	for e := 0; e < len(c.g.Edges); e++ {
		f, t, ok := c.cycleEdge(e, level, within)
		if !ok {
			continue
		}
		addEdge(adj, f, t, e)
		if _, ok := adj[t]; !ok {
			adj[t] = map[int][]int{} // the node exists even without outgoing edges
		}
	}
	return adj
}

func (c *check) cycleEdge(e int, level, within string) (int, int, bool) {
	if !c.applies(e) {
		return 0, 0, false
	}
	f, t := c.g.Edges[e][0], c.g.Edges[e][1]
	if c.g.Ext[f] || c.g.Ext[t] {
		return 0, 0, false
	}
	if within != "" && (!c.in(c.group[f], within) || !c.in(c.group[t], within)) {
		return 0, 0, false
	}
	return c.units(f, t, level)
}

// units are the two units of an edge at the rule's level, ok when they are distinct and not nested types.
func (c *check) units(f, t int, level string) (int, int, bool) {
	uf, ut := c.unit(f, level), c.unit(t, level)
	if uf < 0 || ut < 0 || uf == ut {
		return 0, 0, false
	}
	if level == "type" && (c.g.IsAncestor(uf, ut) || c.g.IsAncestor(ut, uf)) {
		return 0, 0, false // nested types
	}
	return uf, ut, true
}

func (c *check) cycleViolation(comp []int, adj map[int]map[int][]int) *Violation {
	if len(comp) < 2 {
		return nil
	}
	members := map[int]bool{}
	for _, u := range comp {
		members[u] = true
	}
	v := &Violation{View: c.viewID, Rule: ruleID(c.rule), Kind: "no-cycles", Severity: severity(c.rule),
		From: -1, To: -1, Members: append([]int{}, comp...), Exact: true}
	sort.SliceStable(v.Members, func(i, j int) bool { return c.lessUnit(v.Members[i], v.Members[j]) })
	for _, u := range v.Members {
		for _, to := range sortedKeys(adj[u]) {
			if members[to] {
				c.addCycleRefs(v, adj[u][to])
			}
		}
	}
	return v
}

func (c *check) lessUnit(a, b int) bool {
	if na, nb := c.g.Name(a), c.g.Name(b); na != nb {
		return na < nb
	}
	return c.g.ID[a] < c.g.ID[b]
}

func (c *check) addCycleRefs(v *Violation, edges []int) {
	for _, e := range edges {
		f := c.g.Edges[e][0]
		v.Refs = append(v.Refs, c.ref(e))
		if !c.g.Exact(f) {
			v.Exact = false
		}
	}
}

func addEdge(adj map[int]map[int][]int, from, to, e int) {
	m, ok := adj[from]
	if !ok {
		m = map[int][]int{}
		adj[from] = m
	}
	m[to] = append(m[to], e)
}

func sortedKeys[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

// scc is Tarjan's algorithm without recursion, so deep graphs cannot overflow the stack.
func scc(adj map[int]map[int][]int) [][]int {
	t := &tarjan{adj: adj, index: map[int]int{}, low: map[int]int{}, on: map[int]bool{}, succ: map[int][]int{}}
	for _, start := range sortedKeys(adj) {
		if _, ok := t.index[start]; ok {
			continue
		}
		t.visit(start)
	}
	return t.comps
}

type workItem struct{ v, pos int }

type tarjan struct {
	adj   map[int]map[int][]int
	index map[int]int
	low   map[int]int
	on    map[int]bool
	stack []int
	succ  map[int][]int
	next  int
	comps [][]int
}

func (t *tarjan) visit(start int) {
	work := []workItem{{start, 0}}
	for len(work) > 0 {
		top := &work[len(work)-1]
		t.initNode(top.v, top.pos)
		var more bool
		work, more = t.follow(top, work)
		if more {
			continue
		}
		work = work[:len(work)-1]
		t.finish(top.v, work)
	}
}

// initNode indexes a node when the walk reaches it the first time.
func (t *tarjan) initNode(v int, pos int) {
	if pos == 0 {
		if _, ok := t.index[v]; !ok {
			t.index[v] = t.next
			t.low[v] = t.next
			t.next++
			t.stack = append(t.stack, v)
			t.on[v] = true
			t.succ[v] = sortedKeys(t.adj[v])
		}
	}
}

// follow walks one successor of the node on top of the stack; false when it is done with them.
func (t *tarjan) follow(top *workItem, work []workItem) ([]workItem, bool) {
	v := top.v
	s := t.succ[v]
	if top.pos >= len(s) {
		return work, false
	}
	w := s[top.pos]
	top.pos++
	if _, ok := t.index[w]; !ok {
		work = append(work, workItem{w, 0})
	} else if t.on[w] && t.index[w] < t.low[v] {
		t.low[v] = t.index[w]
	}
	return work, true
}

// finish pops a node whose subtree is done and extracts its component when it is a root.
func (t *tarjan) finish(v int, work []workItem) {
	if len(work) > 0 {
		u := work[len(work)-1].v
		if t.low[v] < t.low[u] {
			t.low[u] = t.low[v]
		}
	}
	if t.low[v] == t.index[v] {
		var comp []int
		for {
			w := t.stack[len(t.stack)-1]
			t.stack = t.stack[:len(t.stack)-1]
			t.on[w] = false
			comp = append(comp, w)
			if w == v {
				break
			}
		}
		t.comps = append(t.comps, comp)
	}
}
