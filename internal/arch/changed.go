package arch

// Touches tells whether the violation's source is in a listed file (spec FR-050): the source of a
// rule between groups, any reference of a cycle, or the ungrouped element or a file below it that
// the rule checks (test code only with "tests": true). listed marks file nodes. The violation keeps
// the list, so that the reports name a cycle at its first reference from a listed file and an
// ungrouped element at its first listed file.
func Touches(v *Violation, g *Graph, listed []bool) bool {
	v.listed = listed
	switch {
	case v.Members != nil:
		for _, r := range v.Refs {
			if v.lists(g, r.From) {
				return true
			}
		}
		return false
	case v.To < 0:
		return v.lists(g, v.From) || v.firstListed(g, v.From) >= 0
	}
	return v.lists(g, v.From)
}

// lists tells whether node i is in a listed file.
func (v *Violation) lists(g *Graph, i int) bool {
	return v.listed != nil && i >= 0 && g.File[i] >= 0 && v.listed[g.File[i]]
}

// firstListed is the first listed file below the element by path that the rule checks, -1 if there
// is none.
func (v *Violation) firstListed(g *Graph, i int) int {
	best := -1
	for j := i + 1; j < g.N; j++ {
		if v.listed[j] && (v.tests || !g.Test[j]) && (best < 0 || g.Path(j) < g.Path(best)) && g.IsAncestor(i, j) {
			best = j
		}
	}
	return best
}
