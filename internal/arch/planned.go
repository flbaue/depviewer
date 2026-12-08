package arch

import (
	"slices"
	"sort"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Breach is a rule that a planned dependency would break
// (spec/wiki/functional-requirements/FR-081-ask-whether-a-dependency-is-allowed.md).
type Breach struct {
	View, Rule, Kind, Severity string
	EdgeKinds                  []string    // the dependency kinds the rule looks at; nil: all
	Groups                     [][2]string // layers, forbid, allow-only, independent: the pairs of groups it would join, as the text report names them
	Members                    []int       // no-cycles: the elements of the cycle it would close or grow
}

// Planned checks a planned dependency from the nodes in from to the nodes in to against the rules of
// one view, and returns the rules it would break. A planned dependency has no kind yet, so a rule
// with edgeKinds looks at it too. no-ungrouped is about elements, not dependencies: it never breaks.
// keep, if not nil, is the edges a cycle may run through (query --no-tests leaves out test code).
func Planned(view *jsonv.Object, g *Graph, res *Resolution, from, to []bool, keep func(e int) bool) []*Breach {
	viewID := Show(view.Get("id"))
	parentGroup := parentGroups(view)
	var out []*Breach
	rs, _ := view.Get("rules").([]any)
	for _, o := range rs {
		rule, _ := o.(*jsonv.Object)
		c := newCheck(viewID, rule, g, res.Group, parentGroup)
		c.keep = keep
		if b := c.planned(from, to); b != nil {
			out = append(out, b)
		}
	}
	return out
}

func (c *check) planned(from, to []bool) *Breach {
	kind, _ := c.rule.Get("kind").(string)
	b := &Breach{View: c.viewID, Rule: ruleID(c.rule), Kind: kind, Severity: severity(c.rule), EdgeKinds: c.list("edgeKinds")}
	switch kind {
	case "no-ungrouped":
		return nil
	case "no-cycles":
		b.Members = c.plannedCycle(from, to)
		if len(b.Members) == 0 {
			return nil
		}
	default:
		b.Groups = c.plannedPairs(kind, from, to)
		if len(b.Groups) == 0 {
			return nil
		}
	}
	return b
}

// plannedPairs are the pairs of groups that the dependency would join against the rule, each once.
func (c *check) plannedPairs(kind string, from, to []bool) [][2]string {
	var out [][2]string
	seen := map[[2]string]bool{}
	targets := c.ends(to, true)
	for _, f := range c.ends(from, false) {
		for _, t := range targets {
			gf, gt := c.group[f], c.group[t]
			if gf != "" && gf == gt || !c.badEdge(kind, f, t, gf, gt) {
				continue // inside one group, or allowed
			}
			p := [2]string{groupLabel(f, c.g, c.group), groupLabel(t, c.g, c.group)}
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// ends are the nodes of a selection a dependency the rule looks at can start or end in: one per
// group of its code, and every external as a target, since an ext: endpoint matches by node.
func (c *check) ends(sel []bool, target bool) []int {
	var out []int
	byGroup := map[string]bool{}
	for i := 0; i < c.g.N; i++ {
		switch {
		case !sel[i] || !c.isEnd(i, target):
		case c.g.Ext[i]:
			out = append(out, i)
		case !byGroup[c.group[i]]:
			byGroup[c.group[i]] = true
			out = append(out, i)
		}
	}
	return out
}

// isEnd tells whether node i can be an end of a dependency the rule looks at: code (a file, type or
// member), or an external as the target; test code only with tests: true.
func (c *check) isEnd(i int, target bool) bool {
	switch k := c.g.Kind[i]; {
	case k == "module" || k == "package" || k == "ext-root":
		return false
	case c.g.Ext[i]:
		return target
	}
	return c.tests || !c.g.Test[i]
}

// plannedCycle is the elements of the cycle the dependency would close or grow at the rule's level,
// sorted as the rule sorts a cycle's members; nil when it closes none. A dependency closes a cycle
// when an element it would reach, and that is a partner of the element it starts in, already depends,
// directly or not, on that element. The search goes forward once from the elements it reaches and
// notes for each element a few of them that lead to it: one more than the most that any element it
// starts in has no partner in, so one of those noted is a partner whenever any is. Then it goes
// backward once from the elements that close a cycle.
func (c *check) plannedCycle(from, to []bool) []int {
	level, _ := c.rule.Get("level").(string)
	adj := c.cycleAdj(level)
	ends, starts := c.cycleUnits(to, level), c.cycleUnits(from, level)
	origins := leadingTo(adj, ends, c.noteLimit(starts, ends, level))
	var closing []int
	for _, uf := range starts {
		for _, o := range origins[uf] {
			if c.partner(uf, o, level) {
				closing = append(closing, uf)
				break
			}
		}
	}
	if len(closing) == 0 {
		return nil
	}
	// The members lie on a way from an end that is a partner of a closing element to that element.
	ahead := reachAll(adj, c.partnersOf(ends, closing, level))
	behind := reachAll(reversed(adj), closing)
	var out []int
	for u := range ahead {
		if behind[u] {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool { return c.lessUnit(out[i], out[j]) })
	return out
}

// noteLimit is one more than the most ends any start has no partner in: itself, and at type level the
// types nested in it or around it.
func (c *check) noteLimit(starts, ends []int, level string) int {
	isEnd := map[int]bool{}
	for _, e := range ends {
		isEnd[e] = true
	}
	inside := map[int]int{} // per type, the ends nested in it
	if level == "type" {
		for _, e := range ends {
			for a := c.g.Parent[e]; a >= 0; a = c.g.Parent[a] {
				inside[a]++
			}
		}
	}
	most := 0
	for _, uf := range starts {
		n := inside[uf]
		if isEnd[uf] {
			n++
		}
		for a := c.g.Parent[uf]; level == "type" && a >= 0; a = c.g.Parent[a] {
			if isEnd[a] {
				n++ // a type around it
			}
		}
		most = max(most, n)
	}
	return most + 1
}

// partnersOf are the ends that are a partner of at least one of the closing units.
func (c *check) partnersOf(ends, closing []int, level string) []int {
	var out []int
	for _, ut := range ends {
		for _, uf := range closing {
			if c.partner(uf, ut, level) {
				out = append(out, ut)
				break
			}
		}
	}
	return out
}

// leadingTo is, for each unit adj leads to from ends (ends included), up to limit of the ends that
// lead to it. A unit is searched again only when it gets another end, so at most limit+1 times.
func leadingTo(adj map[int]map[int][]int, ends []int, limit int) map[int][]int {
	origins := map[int][]int{}
	var queue []int
	for _, e := range ends {
		if addOrigin(origins, e, e, limit) {
			queue = append(queue, e)
		}
	}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for v := range adj[u] {
			changed := false
			for _, o := range origins[u] {
				changed = addOrigin(origins, v, o, limit) || changed
			}
			if changed {
				queue = append(queue, v)
			}
		}
	}
	return origins
}

// addOrigin notes that end o leads to unit u, as one of at most limit; it tells whether that is new.
func addOrigin(origins map[int][]int, u, o, limit int) bool {
	have := origins[u]
	if len(have) >= limit || slices.Contains(have, o) {
		return false
	}
	origins[u] = append(have, o)
	return true
}

// partner tells whether a dependency from unit uf to unit ut can close a cycle: they are not one unit
// and, at type level, not nested types.
func (c *check) partner(uf, ut int, level string) bool {
	if uf == ut {
		return false
	}
	return level != "type" || !c.g.IsAncestor(uf, ut) && !c.g.IsAncestor(ut, uf)
}

// cycleUnits are the units at the level of the code in a selection that the rule looks at.
func (c *check) cycleUnits(sel []bool, level string) []int {
	within, _ := c.rule.Get("within").(string)
	seen := map[int]bool{}
	var out []int
	for i := 0; i < c.g.N; i++ {
		if !sel[i] || c.g.Ext[i] || !c.isEnd(i, false) || within != "" && !c.in(c.group[i], within) {
			continue
		}
		if u := c.unit(i, level); u >= 0 && !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	return out
}

// reachAll is the units adj leads to from any of starts, starts included.
func reachAll(adj map[int]map[int][]int, starts []int) map[int]bool {
	seen := map[int]bool{}
	for _, s := range starts {
		seen[s] = true
	}
	queue := append([]int{}, starts...)
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for v := range adj[u] {
			if !seen[v] {
				seen[v] = true
				queue = append(queue, v)
			}
		}
	}
	return seen
}

// reversed is adj with every edge turned around.
func reversed(adj map[int]map[int][]int) map[int]map[int][]int {
	out := map[int]map[int][]int{}
	for u, tos := range adj {
		for v, es := range tos {
			addEdge(out, v, u, es[0])
		}
	}
	return out
}
