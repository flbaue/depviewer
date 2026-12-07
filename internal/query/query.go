// Package query answers depviewer query: the dependents and dependencies of selected code, a
// path between two selections, the cycles at a level and whether a planned dependency is allowed
// (spec/wiki/functional-requirements/FR-045-query-dependents-dependencies-paths-and-cycles.md,
// spec/wiki/functional-requirements/FR-081-ask-whether-a-dependency-is-allowed.md,
// spec/wiki/building-blocks/BB-014-query-commands.md).
package query

import (
	"fmt"
	"sort"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// Query is a model indexed for queries.
type Query struct {
	G       *arch.Graph
	noTests bool
	keep    []bool           // the edges the answers use: all, or those outside test code with --no-tests
	alive   []bool           // the nodes a scan with --no-tests would make too
	units   map[string][]int // the unit of each node, by level
}

// New indexes a model; noTests leaves test code out.
func New(g *arch.Graph, noTests bool) *Query {
	keep := make([]bool, len(g.Edges))
	for e, a := range g.Edges {
		keep[e] = !noTests || !g.Test[a[0]] && !g.Test[a[1]]
	}
	return &Query{G: g, noTests: noTests, keep: keep, alive: alive(g, keep), units: map[string][]int{}}
}

// isCode tells whether node i is a file, type or member outside test code.
func isCode(g *arch.Graph, i int) bool {
	return !g.Test[i] && !g.Ext[i] && g.Kind[i] != "package" && g.Kind[i] != "module"
}

// alive are the nodes that are there without test code: code that is not test code, a package or
// module with such code below it, an external that a dependency outside test code uses.
func alive(g *arch.Graph, keep []bool) []bool {
	a := make([]bool, g.N)
	for i := range a {
		a[i] = isCode(g, i)
	}
	for e, k := range keep {
		if t := g.Edges[e][1]; k && g.Ext[t] {
			a[t] = true
		}
	}
	for i := g.N - 1; i >= 0; i-- { // children come after their parents
		if p := g.Parent[i]; a[i] && p >= 0 {
			a[p] = true
		}
	}
	return a
}

// Selection is what a selector selects.
type Selection struct {
	Text  string
	Level string // the selector's level: module, package, file or type
	in    []int  // per node the selected node it belongs to, -1 for none
}

// has tells whether node i is in the selection.
func (s *Selection) has(i int) bool { return s.in[i] >= 0 }

// selectorLevel is the level of each selector kind.
var selectorLevel = map[string]string{"module": "module", "package": "package", "path": "file", "type": "type", "ext": "package"}

// Select reads a selector. A selected element takes in everything inside it, but a selected
// package only its own files: a subpackage is selected by .** (spec FR-045).
func (q *Query) Select(text string) (*Selection, error) {
	s, err := arch.Parse(text)
	if err != nil {
		return nil, err
	}
	if s.Exclude {
		return nil, fmt.Errorf("%q: a query selector cannot exclude", text)
	}
	in := make([]int, q.G.N)
	found := false
	for i := range in {
		in[i] = q.selectedBy(&s, in, i)
		found = found || in[i] == i
	}
	if !found {
		return nil, fmt.Errorf("%q selects nothing", text)
	}
	return &Selection{Text: text, Level: selectorLevel[s.Kind], in: in}, nil
}

// selectedBy is the selected node that node i belongs to, -1 for none; parents come before children.
func (q *Query) selectedBy(s *arch.Selector, in []int, i int) int {
	g := q.G
	if q.noTests && !q.alive[i] {
		return -1
	}
	if node, ok := g.Nodes[i].(*jsonv.Object); ok && s.Selects(node) {
		return i
	}
	p := g.Parent[i]
	if p < 0 || in[p] < 0 || g.Kind[i] == "package" && g.Kind[in[p]] == "package" {
		return -1
	}
	return in[p]
}

// fallbacks are the levels a node counts at when it has nothing of a level: a file in the default
// package counts as its module, a top-level function as its file.
var fallbacks = map[string][]string{"module": {"module"}, "package": {"package", "module"},
	"file": {"file", "module"}, "type": {"type", "file", "module"}}

// Unit is the element node i belongs to at the level. An external stays at package level, at type
// level it is its type where it has one.
func (q *Query) Unit(i int, level string) int {
	g := q.G
	for _, l := range fallbacks[level] {
		for a := i; a >= 0; a = g.Parent[a] {
			if isLevel(g.Kind[a], l, g.Ext[i]) {
				return a
			}
		}
	}
	for g.Parent[i] >= 0 { // a model without a module: its root
		i = g.Parent[i]
	}
	return i
}

func isLevel(kind, level string, ext bool) bool {
	switch {
	case ext:
		return kind == "ext-package" || level == "type" && kind == "ext-type"
	case level == "type":
		return arch.TypeKinds[kind]
	}
	return kind == level
}

// unitsAt is the unit of every node at the level.
func (q *Query) unitsAt(level string) []int {
	if u, ok := q.units[level]; ok {
		return u
	}
	u := make([]int, q.G.N)
	for i := range u {
		u[i] = q.Unit(i, level)
	}
	q.units[level] = u
	return u
}

// Element is one element of an answer with its dependencies (edge indices).
type Element struct {
	Node int
	Deps []int
	Test bool // the element is test code, or all its dependencies are
}

// DepTest tells whether a dependency comes from or goes to test code.
func (q *Query) DepTest(e int) bool { return q.G.Test[q.G.Edges[e][0]] || q.G.Test[q.G.Edges[e][1]] }

// Dependents are the elements at the level that depend on the selection; "" is the selector's level.
func (q *Query) Dependents(s *Selection, level string) []Element { return q.neighbours(s, level, 1, 0) }

// Dependencies are the elements at the level the selection depends on.
func (q *Query) Dependencies(s *Selection, level string) []Element {
	return q.neighbours(s, level, 0, 1)
}

// neighbours groups the dependencies between the selection (end inside) and the rest (end other).
func (q *Query) neighbours(s *Selection, level string, inside, other int) []Element {
	if level == "" {
		level = s.Level
	}
	units := q.unitsAt(level)
	byUnit := map[int]*Element{}
	var order []int
	for e, a := range q.G.Edges {
		if !q.keep[e] || !s.has(a[inside]) || s.has(a[other]) {
			continue
		}
		u := units[a[other]]
		el, ok := byUnit[u]
		if !ok {
			el = &Element{Node: u, Test: true}
			byUnit[u] = el
			order = append(order, u)
		}
		el.Deps = append(el.Deps, e)
		el.Test = el.Test && q.DepTest(e)
	}
	out := make([]Element, 0, len(order))
	for _, u := range q.sorted(order) {
		el := byUnit[u]
		el.Test = el.Test || q.G.Test[u]
		out = append(out, *el)
	}
	return out
}

// sorted orders nodes by name, then by key.
func (q *Query) sorted(nodes []int) []int {
	sort.SliceStable(nodes, func(i, j int) bool {
		a, b := nodes[i], nodes[j]
		if na, nb := q.G.Name(a), q.G.Name(b); na != nb {
			return na < nb
		}
		return q.G.ID[a] < q.G.ID[b]
	})
	return nodes
}

// Hop is one step of a path: from one element to the next, with the dependencies between them.
type Hop struct {
	From, To int
	Deps     []int
	Test     bool // all its dependencies come from or go to test code
	// FromTest and ToTest mark an element that is test code, or all of whose dependencies in the
	// path are test code.
	FromTest, ToTest bool
}

var levelRank = map[string]int{"module": 0, "package": 1, "file": 2, "type": 3}

// PathLevel is the finer of the two selections' levels.
func PathLevel(a, b *Selection) string {
	if levelRank[a.Level] >= levelRank[b.Level] {
		return a.Level
	}
	return b.Level
}

// Path is one shortest chain of dependencies from the selection a to the selection b, at the level
// ("" for the finer of the two), nil when there is none or a and b fall in the same element. The
// first hop starts in a, the last one ends in b, and the chain may pass back through the element a
// is in. Elements are visited by name, so the same input gives the same chain.
func (q *Query) Path(a, b *Selection, level string) []Hop {
	if level == "" {
		level = PathLevel(a, b)
	}
	p := &pathSearch{q: q, a: a, b: b, level: level, units: q.unitsAt(level), prev: map[int]int{}, depth: map[int]int{}}
	p.index()
	start := p.start()
	if p.overlap(start) {
		return nil
	}
	frontier := start
	for d := 0; len(frontier) > 0; d++ {
		var next []int
		for _, u := range frontier {
			if e, found := p.expand(u, d, &next); found {
				return p.hops(e, d)
			}
		}
		frontier = q.sorted(next)
	}
	return nil
}

type pathSearch struct {
	q     *Query
	a, b  *Selection
	level string
	units []int
	inA   map[int]bool  // the units of a
	out   map[int][]int // per unit the dependencies to other units, in model order
	prev  map[int]int   // per unit reached the dependency it was first reached by
	depth map[int]int   // per unit reached the number of hops to it
}

func (p *pathSearch) index() {
	p.out = map[int][]int{}
	for e, a := range p.q.G.Edges {
		if f, t := p.units[a[0]], p.units[a[1]]; p.q.keep[e] && f != t {
			p.out[f] = append(p.out[f], e)
		}
	}
}

// start are the units of the selection a.
func (p *pathSearch) start() []int {
	seen := map[int]bool{}
	var units []int
	for i, u := range p.units {
		if p.a.has(i) && p.counts(i) && !seen[u] {
			seen[u] = true
			units = append(units, u)
		}
	}
	return p.q.sorted(units)
}

// counts tells whether node i stands for its unit: a module or package node is in no unit at a
// finer level, where it would fall back to its module.
func (p *pathSearch) counts(i int) bool {
	k := p.q.G.Kind[i]
	return k != "module" && k != "package" || levelRank[k] >= levelRank[p.level]
}

// overlap tells whether every element of b is in a unit of a: a and b fall in the same element.
func (p *pathSearch) overlap(start []int) bool {
	p.inA = map[int]bool{}
	for _, u := range start {
		p.inA[u] = true
	}
	for i := range p.units {
		if p.goal(i) && p.counts(i) {
			return false
		}
	}
	return true
}

// goal tells whether node i is an element of b that a path can end in: one outside the units of a.
func (p *pathSearch) goal(i int) bool { return p.b.has(i) && !p.inA[p.units[i]] }

// expand follows the dependencies of unit u, reached in d hops; found with the last one when one
// ends in b. The first hop starts in a and leaves it.
func (p *pathSearch) expand(u, d int, next *[]int) (int, bool) {
	for _, e := range p.out[u] {
		f, t := p.q.G.Edges[e][0], p.q.G.Edges[e][1]
		if d == 0 && (!p.a.has(f) || p.a.has(t)) {
			continue
		}
		if p.goal(t) && !p.goal(f) {
			return e, true
		}
		if _, seen := p.prev[p.units[t]]; !seen {
			p.prev[p.units[t]], p.depth[p.units[t]] = e, d+1
			*next = append(*next, p.units[t])
		}
	}
	return 0, false
}

// hops is the chain of d+1 hops that ends with dependency last.
func (p *pathSearch) hops(last, d int) []Hop {
	chain := []int{p.units[p.q.G.Edges[last][1]]}
	u := p.units[p.q.G.Edges[last][0]]
	for k := d; k > 0; k-- {
		chain = append([]int{u}, chain...)
		u = p.units[p.q.G.Edges[p.prev[u]][0]]
	}
	chain = append([]int{u}, chain...)
	hops := make([]Hop, len(chain)-1)
	for i := range hops {
		hops[i] = Hop{From: chain[i], To: chain[i+1], Test: true}
		for _, e := range p.out[chain[i]] {
			if p.inHop(e, i, len(hops), chain[i+1]) {
				hops[i].Deps = append(hops[i].Deps, e)
				hops[i].Test = hops[i].Test && p.q.DepTest(e)
			}
		}
	}
	p.markTests(hops)
	return hops
}

// markTests marks the elements of the chain that are there only through test code: test code
// itself, or an element all of whose dependencies in the chain are test code.
func (p *pathSearch) markTests(hops []Hop) {
	g := p.q.G
	main := map[int]bool{}
	for _, h := range hops {
		if !h.Test {
			main[h.From], main[h.To] = true, true
		}
	}
	for i := range hops {
		hops[i].FromTest = g.Test[hops[i].From] || !main[hops[i].From]
		hops[i].ToTest = g.Test[hops[i].To] || !main[hops[i].To]
	}
}

// inHop tells whether dependency e belongs to hop i of n, which ends in unit to.
func (p *pathSearch) inHop(e, i, n, to int) bool {
	f, t := p.q.G.Edges[e][0], p.q.G.Edges[e][1]
	return p.units[t] == to && (i > 0 || p.a.has(f) && !p.a.has(t)) && (i < n-1 || p.goal(t) && !p.goal(f))
}

// Cycle is one set of elements that depend on each other, with the dependencies that close it.
type Cycle struct {
	Members, Deps []int
	Test          []bool // per member: it is test code, or all its dependencies in the cycle are
}

// Cycles are the cycles at package, file or type level, as the no-cycles rule finds them.
func (q *Query) Cycles(level string) []Cycle {
	var out []Cycle
	for _, v := range arch.Cycles(q.G, level, func(e int) bool { return q.keep[e] }) {
		c := Cycle{Members: v.Members}
		for _, r := range v.Refs {
			c.Deps = append(c.Deps, r.Edge)
		}
		main := q.mainUnits(c.Deps, level)
		for _, m := range c.Members {
			c.Test = append(c.Test, q.G.Test[m] || !main[m])
		}
		out = append(out, c)
	}
	return out
}

// mainUnits are the units at the level that a dependency outside test code starts or ends in.
func (q *Query) mainUnits(deps []int, level string) map[int]bool {
	units := q.unitsAt(level)
	main := map[int]bool{}
	for _, e := range deps {
		if !q.DepTest(e) {
			main[units[q.G.Edges[e][0]]], main[units[q.G.Edges[e][1]]] = true, true
		}
	}
	return main
}
