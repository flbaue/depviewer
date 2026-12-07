package arch

import (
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
// when an element it would reach, other than the one it starts in, already depends, directly or not,
// on the one it starts in. The search follows each edge a few times: forward from all the elements it
// reaches, noting up to two of them that lead to each element, and backward once from the elements it
// starts in that close a cycle.
func (c *check) plannedCycle(from, to []bool) []int {
	level, _ := c.rule.Get("level").(string)
	adj := c.cycleAdj(level)
	back := reversed(adj)
	ends := c.cycleUnits(to, level)
	origins := leadingTo(adj, ends)
	var closing []int
	for _, uf := range c.cycleUnits(from, level) {
		if c.closes(uf, origins[uf], ends, back, level) {
			closing = append(closing, uf)
		}
	}
	if len(closing) == 0 {
		return nil
	}
	// The members lie on a way from an end that is a partner of a closing element to that element.
	ahead := reachAll(adj, c.partnersOf(ends, closing, level))
	behind := reachAll(back, closing)
	var out []int
	for u := range ahead {
		if behind[u] {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool { return c.lessUnit(out[i], out[j]) })
	return out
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

// closes tells whether a dependency from uf closes a cycle, from the ends that lead to uf (up to two).
// Only when both are no partner of uf may a third one be, and only then the search asks each end.
func (c *check) closes(uf int, origins, ends []int, back map[int]map[int][]int, level string) bool {
	for _, o := range origins {
		if c.partner(uf, o, level) {
			return true
		}
	}
	return len(origins) == 2 && c.closesWithoutItself(uf, ends, back, level)
}

// leadingTo is, for each unit adj leads to from ends (ends included), up to two of the ends that lead
// to it. A unit is searched again only when it gets another end, so at most three times.
func leadingTo(adj map[int]map[int][]int, ends []int) map[int][]int {
	origins := map[int][]int{}
	var queue []int
	for _, e := range ends {
		if addOrigin(origins, e, e) {
			queue = append(queue, e)
		}
	}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for v := range adj[u] {
			changed := false
			for _, o := range origins[u] {
				changed = addOrigin(origins, v, o) || changed
			}
			if changed {
				queue = append(queue, v)
			}
		}
	}
	return origins
}

// addOrigin notes that end o leads to unit u, as one of at most two; it tells whether that is new.
func addOrigin(origins map[int][]int, u, o int) bool {
	have := origins[u]
	if len(have) == 2 || len(have) == 1 && have[0] == o {
		return false
	}
	origins[u] = append(have, o)
	return true
}

// closesWithoutItself tells whether an end other than uf, and at type level not nested with it, leads to uf.
func (c *check) closesWithoutItself(uf int, ends []int, back map[int]map[int][]int, level string) bool {
	led := reach(back, uf)
	for _, ut := range ends {
		if led[ut] && c.partner(uf, ut, level) {
			return true
		}
	}
	return false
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

// reach is the units adj leads to from start, start included.
func reach(adj map[int]map[int][]int, start int) map[int]bool { return reachAll(adj, []int{start}) }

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
