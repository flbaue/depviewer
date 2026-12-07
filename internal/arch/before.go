package arch

// MarkNew marks each dependency of a no-cycles violation that the model from before the change did
// not have (spec/wiki/functional-requirements/FR-080-mark-the-new-dependencies-of-a-grown-cycle.md).
// A dependency is the same when its two elements, named as in fingerprints, and its kind are; its
// lines do not count, since a change moves the lines below it.
func MarkNew(vs []*Violation, g, before *Graph) {
	had := map[string]bool{}
	for e, a := range before.Edges {
		had[dependencyID(before, a[0], a[1], before.EdgeKind(e))] = true
	}
	for _, v := range vs {
		if v.Members == nil {
			continue
		}
		v.Marked = true
		for _, r := range v.Refs {
			r.New = !had[dependencyID(g, r.From, r.To, r.Kind)]
		}
	}
}

func dependencyID(g *Graph, from, to int, kind string) string {
	return g.ID[from] + "\x00" + g.ID[to] + "\x00" + kind
}
