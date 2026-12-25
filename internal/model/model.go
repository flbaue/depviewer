// Package model holds the dependency model that the extractors' fragments are merged into and writes
// it as the viewer reads it (spec/wiki/crosscutting-concepts/CC-001-the-model-as-the-contract-between-scanner-and-viewer.md).
// Parents come before their children; the viewer relies on it.
package model

import (
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// EdgeKinds are the kinds of dependency, in the order the model numbers them.
var EdgeKinds = []string{"uses", "extends", "implements", "call", "new", "access"}

// maxLines is how many distinct lines an edge keeps.
const maxLines = 30

// Node is one element of the tree: module, package, file, type, member or external.
// The optional texts are nil when absent.
type Node struct {
	Idx            int
	ID, Name, Kind string
	Parent         int
	Q, Path, Vis   any // nil or string
	Sep            string
	Line, Loc      int
	Test, Static   bool
	Lang           string   // of a file
	Eco            []string // of an external: jvm, npm, go or dart
}

// Edge is all dependencies of one kind from one node to another.
type Edge struct {
	From, To, Kind, Count int
	Lines                 []int
}

type edgeKey struct{ from, to, kind int }

// Model is the nodes, the edges and the provenance of one scan.
type Model struct {
	Nodes    []*Node
	byID     map[string]*Node
	Edges    []*Edge
	edgeAt   map[edgeKey]*Edge
	Analysis []any // provenance entries, *jsonv.Object
	Skipped  []any // modules that were not scanned, *jsonv.Object
}

// New returns an empty model.
func New() *Model {
	return &Model{byID: map[string]*Node{}, edgeAt: map[edgeKey]*Edge{}}
}

// Node returns the node with this id, created at the end if it does not exist yet.
func (m *Model) Node(id, name, kind string, parent int) *Node {
	if n, ok := m.byID[id]; ok {
		return n
	}
	n := &Node{Idx: len(m.Nodes), ID: id, Name: name, Kind: kind, Parent: parent}
	m.Nodes = append(m.Nodes, n)
	m.byID[id] = n
	return n
}

func (m *Model) module(name string) int { return m.Node("R:"+name, name, "module", -1).Idx }

// PackageNode returns the innermost package of a dotted package (Java, Kotlin), creating one node per
// segment; "" is the default package.
func (m *Model) PackageNode(module, pkg string) int {
	parent := m.module(module)
	if pkg == "" {
		return m.Node("P:"+module+":", "(default package)", "package", parent).Idx
	}
	var sb strings.Builder
	for _, part := range strings.Split(pkg, ".") {
		if part == "" { // as in FolderPackage, an empty part makes no package (FR-072)
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte('.')
		}
		sb.WriteString(part)
		n := m.Node("P:"+module+":"+sb.String(), part, "package", parent)
		n.Q = sb.String()
		parent = n.Idx
	}
	return parent
}

// FolderPackage returns the innermost package of a folder path (TypeScript, Dart), one node per
// segment joined with '/'; "" is the module itself.
func (m *Model) FolderPackage(module, dir string) int {
	parent := m.module(module)
	var sb strings.Builder
	for _, part := range strings.Split(dir, "/") {
		if part == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte('/')
		}
		sb.WriteString(part)
		n := m.Node("P:"+module+":"+sb.String(), part, "package", parent)
		n.Q = sb.String()
		n.Sep = "/"
		parent = n.Idx
	}
	return parent
}

// External returns the node of an external type, below External and its package. kind is nil or a string.
// eco is the ecosystem it is from; ecosystems that share a name share the node until FR-146.
func (m *Model) External(pkg, qname, simple string, kind any, eco string) int {
	root := m.Node("X:", "External", "ext-root", -1)
	p := m.Node("XP:"+pkg, pkg, "ext-package", root.Idx)
	p.Q = pkg
	p.addEco(eco)
	t := m.Node("XT:"+qname, simple, "ext-type", p.Idx)
	t.Q = qname
	t.addEco(eco)
	if kind != nil {
		t.Vis = kind
	}
	return t.Idx
}

// AddEdges records count references at once, with some of their lines, as an aggregating
// extractor reports them (spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md).
func (m *Model) AddEdges(from, to, kind, count int, lines []int) {
	if from < 0 || to < 0 || from == to {
		return
	}
	k := edgeKey{from, to, kind}
	e, ok := m.edgeAt[k]
	if !ok {
		e = &Edge{From: from, To: to, Kind: kind, Lines: []int{}}
		m.edgeAt[k] = e
		m.Edges = append(m.Edges, e)
	}
	e.Count += count
	for _, l := range lines {
		e.addLine(l)
	}
}

// AddEdge records one reference at a line (0: unknown).
func (m *Model) AddEdge(from, to, kind, line int) { m.AddEdges(from, to, kind, 1, []int{line}) }

func (e *Edge) addLine(l int) {
	if l <= 0 || len(e.Lines) >= maxLines {
		return
	}
	for _, x := range e.Lines {
		if x == l {
			return
		}
	}
	e.Lines = append(e.Lines, l)
}

// Provenance says which tool analysed a language in some modules
// (spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md)
// and how many errors it reported (FR-119). The fields of type any are nil or strings.
type Provenance struct {
	Language                    any
	Modules                     []string
	Tool, Version, Source       any
	Exact                       bool
	Errors                      int
	Causes                      []any // why there are errors (FR-148), *jsonv.Object
	Declared                    []any // the versions its modules declare (FR-164), *jsonv.Object; nil when that is not read
	Extractor, ExtractorVersion any
}

// AddProvenance adds an entry to the model's analysis.
func (m *Model) AddProvenance(p Provenance) {
	a := jsonv.NewObject().
		Set("language", p.Language).Set("modules", p.Modules).
		Set("tool", p.Tool).Set("version", p.Version).Set("source", p.Source).Set("exact", p.Exact)
	if p.Errors > 0 { // left out at 0, as every default is
		a.Set("errors", p.Errors).Set("causes", p.Causes)
	}
	if p.Declared != nil {
		a.Set("declared", p.Declared)
	}
	a.Set("extractor", jsonv.NewObject().Set("name", p.Extractor).Set("version", p.ExtractorVersion))
	m.Analysis = append(m.Analysis, a)
}

// JSON writes the model in the layout of the former Java core: one node and one edge per line.
func (m *Model) JSON(title, generated string, errors int) string {
	var sb strings.Builder
	sb.WriteString(`{"format":` + strconv.Itoa(Format) + `,"title":` + jsonv.JS(title) + `,"generated":` + jsonv.JS(generated) +
		`,"errors":` + strconv.Itoa(errors) + `,"skipped":` + jsonv.Write(m.Skipped) + `,"analysis":` + jsonv.Write(m.Analysis) +
		`,"edgeKinds":` + jsonv.Write(EdgeKinds) + `,"nodes":[`)
	modules := m.modules()
	for i, n := range m.Nodes {
		if i > 0 {
			sb.WriteString(",\n")
		}
		writeNode(&sb, n, n.key(modules[i]))
	}
	sb.WriteString("],\n\"edges\":[")
	for i, e := range m.Edges {
		if i > 0 {
			sb.WriteString(",\n")
		}
		sb.WriteString("[" + strconv.Itoa(e.From) + "," + strconv.Itoa(e.To) + "," + strconv.Itoa(e.Kind) + "," + strconv.Itoa(e.Count) + ",[")
		for j, l := range e.Lines {
			if j > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(strconv.Itoa(l))
		}
		sb.WriteString("]]")
	}
	sb.WriteString("]}")
	return sb.String()
}

func writeNode(sb *strings.Builder, n *Node, key string) {
	sb.WriteString(`{"n":` + jsonv.JS(n.Name) + `,"k":` + jsonv.JS(n.Kind))
	num := func(key string, v int) {
		if v > 0 || (key == "p" && v >= 0) {
			sb.WriteString(`,"` + key + `":` + strconv.Itoa(v))
		}
	}
	num("p", n.Parent)
	num("l", n.Line)
	num("loc", n.Loc)
	if n.Test {
		sb.WriteString(`,"t":1`)
	}
	if n.Static {
		sb.WriteString(`,"s":1`)
	}
	text := func(key string, v any) {
		if s, ok := v.(string); ok {
			sb.WriteString(`,"` + key + `":` + jsonv.JS(s))
		}
	}
	text("v", n.Vis)
	if n.Q != n.Name {
		text("q", n.Q)
	}
	text("path", n.Path)
	filled := func(key, v string) {
		if v != "" {
			text(key, v)
		}
	}
	filled("sep", n.Sep)
	filled("key", key)
	filled("lang", n.Lang)
	if len(n.Eco) > 0 {
		sb.WriteString(`,"eco":` + jsonv.Write(n.Eco))
	}
	sb.WriteByte('}')
}

// Counts returns the number of types, of members and of dependencies.
func (m *Model) Counts() (types, members, deps int) {
	for _, n := range m.Nodes {
		switch {
		case TypeKinds[n.Kind]:
			types++
		case n.Kind == "ctor" || n.Kind == "method" || n.Kind == "field" || n.Kind == "enumconst":
			members++
		}
	}
	for _, e := range m.Edges {
		deps += e.Count
	}
	return types, members, deps
}
