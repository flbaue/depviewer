package arch

import (
	"math"
	"strconv"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// ModelProblem tells what makes a parsed model unusable for check, "" if nothing: nodes with a name
// and a kind, a string q, parents before children, file paths that are non-empty strings, string
// edge kinds each named once, edges between nodes, and in a model with a format the keys (FR-160)
// (spec FR-036: a broken model is invalid input).
func ModelProblem(root any) string {
	m, ok := root.(*jsonv.Object)
	if !ok {
		return "expected a JSON object"
	}
	nodes, ok1 := m.Get("nodes").([]any)
	edges, ok2 := m.Get("edges").([]any)
	if !ok1 || !ok2 {
		return `"nodes" and "edges" must be arrays`
	}
	if p := kindsProblem(m.Get("edgeKinds")); p != "" {
		return p
	}
	for i, n := range nodes {
		if p := nodeProblem(n, i, m.Has("format")); p != "" {
			return p
		}
	}
	for i, e := range edges {
		if p := edgeProblem(e, i, len(nodes)); p != "" {
			return p
		}
	}
	return ""
}

// kindsProblem tells what is wrong with the edge kinds, "" if nothing: a kind named twice would
// let a rule on that kind see only some of its edges (spec FR-036).
func kindsProblem(v any) string {
	ek, _ := v.([]any)
	seen := map[string]bool{}
	for _, k := range ek {
		s, ok := k.(string)
		if !ok {
			return `"edgeKinds" must be an array of strings`
		}
		if seen[s] {
			return `"edgeKinds" names ` + strconv.Quote(s) + ` twice`
		}
		seen[s] = true
	}
	return ""
}

func nodeProblem(n any, i int, keyed bool) string {
	at := "node " + strconv.Itoa(i)
	node, ok := n.(*jsonv.Object)
	if !ok {
		return at + " is not an object"
	}
	_, name := node.Get("n").(string)
	_, kind := node.Get("k").(string)
	if !name || !kind {
		return at + ` needs "n" and "k"`
	}
	if p := node.Get("p"); p != nil && !index(p, float64(i)) {
		return at + " has no earlier parent " + jsonv.Show(p)
	}
	if p := fieldProblem(node); p != "" {
		return at + p
	}
	if p := keyProblem(node); keyed && p != "" {
		return at + p
	}
	return ""
}

// fieldProblem tells what is wrong with a node's optional string fields, "" if nothing.
func fieldProblem(node *jsonv.Object) string {
	if _, ok := node.Get("q").(string); node.Has("q") && !ok {
		return ` has a "q" that is not a string`
	}
	if path, ok := node.Get("path").(string); node.Get("k") == "file" && node.Has("path") && (!ok || path == "") {
		return ` is a file with a "path" that is not a non-empty string`
	}
	return ""
}

// index tells whether v is a whole number from 0 to below limit.
func index(v any, limit float64) bool {
	d, ok := v.(float64)
	return ok && d >= 0 && d < limit && d == math.Floor(d)
}

func edgeProblem(e any, i, nodes int) string {
	at := "edge " + strconv.Itoa(i)
	a, ok := e.([]any)
	if !ok || len(a) < 3 {
		return at + " is not [from, to, kind, ...]"
	}
	for _, x := range a[:min(len(a), 4)] {
		if !index(x, math.Inf(1)) {
			return at + " has a bad number"
		}
	}
	if a[0].(float64) >= float64(nodes) || a[1].(float64) >= float64(nodes) {
		return at + " names a node that does not exist"
	}
	if len(a) > 4 && !numbers(a[4]) {
		return at + " has a bad line"
	}
	return ""
}

// numbers tells whether v is not a list or a list of numbers only.
func numbers(v any) bool {
	ls, _ := v.([]any)
	return all(ls, jsonv.IsNumber)
}

func all(l []any, ok func(any) bool) bool {
	for _, x := range l {
		if !ok(x) {
			return false
		}
	}
	return true
}
