package arch

import (
	"fmt"
	"testing"
)

// TestFoldKeepsAllReferences: references to a type, to one of its members and to a nested member from
// one element are one violation with all of them, in whatever order the model lists them (FR-029).
func TestFoldKeepsAllReferences(t *testing.T) {
	for _, order := range [][3]int{{4, 5, 6}, {4, 6, 5}, {5, 4, 6}, {5, 6, 4}, {6, 4, 5}, {6, 5, 4}} {
		g := NewGraph(parseModelObject(t, fmt.Sprintf(`{"edgeKinds": ["uses"], "nodes": [
	  {"n": "m", "k": "module"}, {"n": "a", "k": "package", "p": 0, "q": "a"}, {"n": "A.java", "k": "file", "p": 1, "path": "a/A.java"},
	  {"n": "A", "k": "class", "p": 2, "q": "a.A"}, {"n": "B", "k": "class", "p": 2, "q": "a.B"},
	  {"n": "In", "k": "class", "p": 4, "q": "a.B.In"}, {"n": "x", "k": "field", "p": 5, "q": "a.B.In.x"}],
	  "edges": [[3, %d, 0, 1, [1]], [3, %d, 0, 1, [2]], [3, %d, 0, 1, [3]]]}`, order[0], order[1], order[2])))
		c := &check{g: g}
		var vs []*Violation
		for e, to := range order {
			vs = append(vs, &Violation{From: 3, To: to, Refs: []*Ref{{Edge: e, From: 3, To: to, Kind: "uses"}}})
		}
		got := c.fold(vs)
		if len(got) != 1 || len(got[0].Refs) != 3 {
			t.Errorf("order %v: %d violations, the first with %d references, want 1 with 3", order, len(got), len(got[0].Refs))
		}
	}
}

// TestTypeUnitOfGoMethod: a method that Go declares in another file than its type is a child of that
// file, and still counts for the type at type level (FR-111). A function does not.
func TestTypeUnitOfGoMethod(t *testing.T) {
	c := &check{g: NewGraph(parseModelObject(t, `{"edgeKinds": ["uses"], "nodes": [
	  {"n": "m", "k": "module"}, {"n": "cart", "k": "package", "p": 0, "q": "x/cart", "sep": "/"},
	  {"n": "a.go", "k": "file", "p": 1, "path": "cart/a.go"}, {"n": "Cart", "k": "class", "p": 2, "q": "x/cart.Cart"},
	  {"n": "b.go", "k": "file", "p": 1, "path": "cart/b.go"}, {"n": "Cart.Reset()", "k": "method", "p": 4, "q": "x/cart.Cart.Reset"},
	  {"n": "New()", "k": "method", "p": 4, "q": "x/cart.New"},
	  {"n": "n", "k": "module"}, {"n": "c.go", "k": "file", "p": 7, "path": "c.go"}, {"n": "Cart.Other()", "k": "method", "p": 8, "q": "x/cart.Cart.Other"}],
	  "edges": []}`))}
	for i, want := range map[int]int{3: 3, 5: 3, 6: -1, 9: -1} {
		if got := c.unit(i, "type"); got != want {
			t.Errorf("type unit of node %d: %d, want %d", i, got, want)
		}
	}
	if got := c.unit(5, "file"); got != 4 {
		t.Errorf("file unit of the method: %d, want 4", got)
	}
}
