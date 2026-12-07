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
// when the elements it would reach already depend, directly or not, on those it starts in.
func (c *check) plannedCycle(from, to []bool) []int {
	level, _ := c.rule.Get("level").(string)
	adj := c.cycleAdj(level)
	back := reversed(adj)
	members := map[int]bool{}
	starts := c.cycleUnits(from, level)
	for _, ut := range c.cycleUnits(to, level) {
		ahead := reach(adj, ut)
		for _, uf := range starts {
			if c.closes(uf, ut, ahead, level) {
				for u := range reach(back, uf) { // on a way from ut to uf
					members[u] = members[u] || ahead[u]
				}
			}
		}
	}
	var out []int
	for u, in := range members {
		if in {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool { return c.lessUnit(out[i], out[j]) })
	return out
}

// closes tells whether a dependency from unit uf to unit ut closes a cycle: ut already leads to uf,
// and they are neither one unit nor, at type level, nested types.
func (c *check) closes(uf, ut int, ahead map[int]bool, level string) bool {
	if !ahead[uf] || uf == ut {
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
func reach(adj map[int]map[int][]int, start int) map[int]bool {
	seen := map[int]bool{start: true}
	queue := []int{start}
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
