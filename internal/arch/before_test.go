package arch

import "testing"

// TestMarkNew: a dependency of a cycle is new when the earlier model has no dependency with the same
// two elements and kind, whatever its lines and the order of its nodes (spec FR-080).
func TestMarkNew(t *testing.T) {
	now := NewGraph(parseModelObject(t, `{"edgeKinds": ["uses", "call"], "nodes": [
	  {"n": "m", "k": "module"}, {"n": "a", "k": "package", "p": 0, "q": "a"}, {"n": "b", "k": "package", "p": 0, "q": "b"},
	  {"n": "A.java", "k": "file", "p": 1, "path": "a/A.java"}, {"n": "A", "k": "class", "p": 3, "q": "a.A"},
	  {"n": "run()", "k": "method", "p": 4, "q": "a.A.run()"},
	  {"n": "B.java", "k": "file", "p": 2, "path": "b/B.java"}, {"n": "B", "k": "class", "p": 6, "q": "b.B"}],
	  "edges": [[5, 7, 0, 1, [3]], [7, 4, 0, 1, [9]], [5, 7, 1, 1, [4]]]}`))
	// Before: the nodes in another order, A.run() -> B used on another line, B -> A missing, and a call
	// from A (not from run()) to B.
	before := NewGraph(parseModelObject(t, `{"edgeKinds": ["call", "uses"], "nodes": [
	  {"n": "m", "k": "module"}, {"n": "b", "k": "package", "p": 0, "q": "b"}, {"n": "B.java", "k": "file", "p": 1, "path": "b/B.java"},
	  {"n": "B", "k": "class", "p": 2, "q": "b.B"}, {"n": "a", "k": "package", "p": 0, "q": "a"},
	  {"n": "A.java", "k": "file", "p": 4, "path": "a/A.java"}, {"n": "A", "k": "class", "p": 5, "q": "a.A"},
	  {"n": "run()", "k": "method", "p": 6, "q": "a.A.run()"}],
	  "edges": [[7, 3, 1, 1, [30]], [6, 3, 0, 1, [4]]]}`))
	refs := func(edges ...int) []*Ref {
		var out []*Ref
		for _, e := range edges {
			out = append(out, &Ref{Edge: e, From: now.Edges[e][0], To: now.Edges[e][1], Kind: now.EdgeKind(e)})
		}
		return out
	}
	cycle := &Violation{Members: []int{1, 2}, Refs: refs(0, 1, 2)}
	other := &Violation{From: 5, To: 7, Refs: refs(0)}
	MarkNew([]*Violation{cycle, other}, now, before)
	if !cycle.Marked || other.Marked {
		t.Errorf("only a cycle is marked: %v %v", cycle.Marked, other.Marked)
	}
	for i, want := range []bool{false, true, true} { // uses run()->B is old; B->A and the call run()->B are new
		if cycle.Refs[i].New != want {
			t.Errorf("ref %d (%s): new %v, want %v", i, cycle.Refs[i].Kind, cycle.Refs[i].New, want)
		}
	}
	if other.Refs[0].New {
		t.Error("a violation that is not a cycle is left alone")
	}
}
