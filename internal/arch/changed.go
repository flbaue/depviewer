package arch

// Touches tells whether the violation's source is in a listed file (spec FR-050): the source of a
// rule between groups, any reference of a cycle, or the ungrouped element or a file below it. listed
// marks file nodes. Touches also marks the references of a cycle from listed files, so that the
// reports name the cycle at the first of them.
func Touches(v *Violation, g *Graph, listed []bool) bool {
	in := func(i int) bool { return i >= 0 && g.File[i] >= 0 && listed[g.File[i]] }
	touched := false
	for _, r := range v.Refs {
		r.Touched = v.Members != nil && in(r.From)
		touched = touched || r.Touched
	}
	switch {
	case v.Members != nil:
		return touched
	case v.To < 0:
		return in(v.From) || listedBelow(g, v.From, listed)
	}
	return in(v.From)
}

// listedBelow tells whether a listed file lies below the element.
func listedBelow(g *Graph, i int, listed []bool) bool {
	for j := i + 1; j < g.N; j++ {
		if listed[j] && g.IsAncestor(i, j) {
			return true
		}
	}
	return false
}
