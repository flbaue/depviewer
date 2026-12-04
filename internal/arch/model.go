package arch

import (
	"math"
	"strconv"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// ModelProblem tells what makes a parsed model unusable for check, "" if nothing: nodes with a name
// and a kind, parents before children, file paths that are non-empty strings, edges between nodes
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
	for i, n := range nodes {
		if p := nodeProblem(n, i); p != "" {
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

func nodeProblem(n any, i int) string {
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
	if path, ok := node.Get("path").(string); node.Get("k") == "file" && node.Has("path") && (!ok || path == "") {
		return at + ` is a file with a "path" that is not a non-empty string`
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
	for _, l := range ls {
		if !jsonv.IsNumber(l) {
			return false
		}
	}
	return true
}
