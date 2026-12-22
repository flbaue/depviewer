package arch

import (
	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
	"regexp"
	"strings"
)

// Graph is the parts of a model JSON that rules need, indexed by node.
type Graph struct {
	Nodes     []any
	N         int
	Parent    []int
	File      []int // nearest file ancestor-or-self, -1 for externals and containers
	Kind      []string
	Q         []string
	Key       []string // the node's key, members take their type's
	ID        []string // unambiguous, for fingerprints (own key, or the type's key + "#" + member)
	Test, Ext []bool
	Edges     [][4]int // {from, to, kind, count}
	Lines     [][]int
	EdgeKinds []string
	Module    []string
	receiver  map[int]int     // Go method declared in another file than its type -> that type
	exactOf   map[string]bool // "language module" -> exact, from the provenance
}

// NewGraph indexes a model JSON object.
func NewGraph(m *jsonv.Object) *Graph {
	nodes, _ := m.Get("nodes").([]any)
	g := &Graph{Nodes: nodes, N: len(nodes), Parent: make([]int, len(nodes)), File: make([]int, len(nodes)),
		Kind: make([]string, len(nodes)), Q: make([]string, len(nodes)), Key: make([]string, len(nodes)),
		ID: make([]string, len(nodes)), Test: make([]bool, len(nodes)), Ext: make([]bool, len(nodes)),
		Module: make([]string, len(nodes)), exactOf: map[string]bool{}}
	g.indexNodes()
	g.indexReceivers()
	g.indexProvenance(m)
	g.indexEdgeKinds(m)
	g.indexEdges(m)
	return g
}

func (g *Graph) indexNodes() {
	for i, n := range g.Nodes {
		node, _ := n.(*jsonv.Object)
		p := -1
		if jsonv.IsNumber(node.Get("p")) {
			p = jsonv.Int(node.Get("p"))
		}
		g.Parent[i] = p
		g.Kind[i], _ = node.Get("k").(string)
		g.Q[i] = name(node)
		if p >= 0 {
			g.Module[i] = g.Module[p]
		} else {
			g.Module[i] = nameOf(node)
		}
		g.indexKeys(node, i, p)
		g.indexFile(i, p)
		t := node.Get("t")
		g.Test[i] = t == true || jsonv.IsNumber(t) && jsonv.Int(t) != 0 || p >= 0 && g.Test[p] && g.File[p] >= 0
		g.Ext[i] = strings.HasPrefix(g.Kind[i], "ext")
	}
}

// indexReceivers finds the types of Go methods that are children of a file, as Go declares them in
// another file than the type (spec FR-111). A method is named after its type: x/cart.Cart.Reset.
func (g *Graph) indexReceivers() {
	g.receiver = map[int]int{}
	types := map[[2]string]int{}
	for i, k := range g.Kind {
		if TypeKinds[k] {
			types[[2]string{g.Module[i], g.Q[i]}] = i
		}
	}
	for i, k := range g.Kind {
		dot := strings.LastIndex(g.Q[i], ".")
		if k != "method" || dot < 0 || !g.isGoFile(g.Parent[i]) {
			continue
		}
		if t, ok := types[[2]string{g.Module[i], g.Q[i][:dot]}]; ok {
			g.receiver[i] = t
		}
	}
}

func (g *Graph) isGoFile(i int) bool {
	return i >= 0 && g.Kind[i] == "file" && strings.HasSuffix(g.Path(i), ".go")
}

func (g *Graph) indexKeys(node *jsonv.Object, i, p int) {
	k := Key(node, g.Module[i])
	if k != "" {
		g.Key[i] = k
		g.ID[i] = k
		return
	}
	if p >= 0 {
		g.Key[i] = g.Key[p]
		g.ID[i] = g.ID[p] + "#" + nameOf(node)
		return
	}
	g.ID[i] = "#" + nameOf(node)
}

func (g *Graph) indexFile(i, p int) {
	switch {
	case g.Kind[i] == "file":
		g.File[i] = i
	case p >= 0:
		g.File[i] = g.File[p]
	default:
		g.File[i] = -1
	}
}

func (g *Graph) indexProvenance(m *jsonv.Object) {
	al, ok := m.Get("analysis").([]any)
	if !ok {
		return
	}
	for _, o := range al {
		a, ok := o.(*jsonv.Object)
		if !ok {
			continue
		}
		mods, ok := a.Get("modules").([]any)
		if !ok {
			continue
		}
		for _, mod := range mods {
			g.exactOf[Show(a.Get("language"))+" "+Show(mod)] = a.Get("exact") != false
		}
	}
}

// indexEdgeKinds takes the model's dependency kinds, also from a model without provenance.
func (g *Graph) indexEdgeKinds(m *jsonv.Object) {
	if ek, ok := m.Get("edgeKinds").([]any); ok {
		for _, k := range ek {
			s, _ := k.(string)
			g.EdgeKinds = append(g.EdgeKinds, s)
		}
	} else {
		g.EdgeKinds = model.EdgeKinds
	}
}

func (g *Graph) indexEdges(m *jsonv.Object) {
	es, ok := m.Get("edges").([]any)
	if !ok {
		return
	}
	for _, e := range es {
		a, _ := e.([]any)
		count := 1
		if len(a) > 3 {
			count = jsonv.Int(a[3])
		}
		g.Edges = append(g.Edges, [4]int{jsonv.Int(a[0]), jsonv.Int(a[1]), jsonv.Int(a[2]), count})
		g.Lines = append(g.Lines, lineNumbers(a))
	}
}

func lineNumbers(a []any) []int {
	if len(a) <= 4 {
		return nil
	}
	ll, ok := a[4].([]any)
	if !ok {
		return nil
	}
	var ls []int
	for _, l := range ll {
		ls = append(ls, jsonv.Int(l))
	}
	return ls
}

// Name is how reports name an element: a file by its path, everything else by its qualified name.
func (g *Graph) Name(i int) string {
	if g.Kind[i] == "file" && g.Path(i) != "" {
		return g.Path(i)
	}
	return g.Q[i]
}

// Path is the path of the element's file, "" for externals and containers.
func (g *Graph) Path(i int) string {
	f := g.File[i]
	if f < 0 || !g.Nodes[f].(*jsonv.Object).Has("path") { // a file without a path is named by its name, as in the former Java core
		return ""
	}
	return pathOf(g.Nodes[f].(*jsonv.Object))
}

// Line is the element's line, 0 if it has none.
func (g *Graph) Line(i int) int {
	l := g.Nodes[i].(*jsonv.Object).Get("l")
	if jsonv.IsNumber(l) {
		return jsonv.Int(l)
	}
	return 0
}

// EdgeKind is the kind text of an edge.
func (g *Graph) EdgeKind(e int) string {
	k := g.Edges[e][2]
	if k >= 0 && k < len(g.EdgeKinds) {
		return g.EdgeKinds[k]
	}
	return "uses"
}

var tsFileExt = regexp.MustCompile(`\A[^\n\r\x{85}\x{2028}\x{2029}]*\.[cm]?[jt]sx?\z`)

// Exact tells whether the source's references are resolved exactly: from the provenance of its
// language and module (spec FR-011). Models without one: Kotlin is resolved by name until FR-052.
func (g *Graph) Exact(from int) bool {
	p := g.Path(from)
	if p == "" {
		return true
	}
	if known, ok := g.exactOf[language(p)+" "+g.Module[from]]; ok {
		return known
	}
	return !strings.HasSuffix(p, ".kt")
}

// language is the language of a source file, as the provenance names it.
func language(path string) string {
	switch {
	case strings.HasSuffix(path, ".java"):
		return "java"
	case strings.HasSuffix(path, ".kt"):
		return "kotlin"
	case strings.HasSuffix(path, ".dart"):
		return "dart"
	case strings.HasSuffix(path, ".go"):
		return "go"
	case tsFileExt.MatchString(path):
		return "typescript"
	}
	return ""
}

// IsAncestor tells whether a is an ancestor of i.
func (g *Graph) IsAncestor(a, i int) bool {
	for x := g.Parent[i]; x >= 0; x = g.Parent[x] {
		if x == a {
			return true
		}
	}
	return false
}
