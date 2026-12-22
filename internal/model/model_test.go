package model

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// show is a node's place in the tree: id, name, kind, parent, qualified name and separator.
func show(n *Node) string {
	return fmt.Sprintf("%s %s %s %d %v %q", n.ID, n.Name, n.Kind, n.Parent, n.Q, n.Sep)
}

func TestPackageNodeMakesOneNodePerSegment(t *testing.T) {
	m := New()
	leaf := m.PackageNode("app", "com.example")
	var got []string
	for _, n := range m.Nodes {
		got = append(got, show(n))
	}
	want := []string{`R:app app module -1 <nil> ""`, `P:app:com com package 0 com ""`, `P:app:com.example example package 1 com.example ""`}
	if !reflect.DeepEqual(got, want) || leaf != 2 {
		t.Errorf("nodes = %q, leaf %d", got, leaf)
	}
	if again := m.PackageNode("app", "com.example"); again != leaf || len(m.Nodes) != 3 {
		t.Error("an existing package is reused")
	}
}

func TestPackageNodeDefaultPackage(t *testing.T) {
	m := New()
	d := m.PackageNode("app", "")
	if m.Nodes[d].Name != "(default package)" || m.Nodes[d].ID != "P:app:" {
		t.Errorf("default package = %+v", m.Nodes[d])
	}
}

// TestPackageNodeSkipsEmptyParts: an empty part makes no package, as in FolderPackage, where the former
// Java core made one with an empty name inside or at the start (FR-072).
func TestPackageNodeSkipsEmptyParts(t *testing.T) {
	m := New()
	if got := m.PackageNode("app", "."); got != 0 {
		t.Errorf(`"." is the module itself, got node %d`, got)
	}
	if n := m.Nodes[m.PackageNode("app", ".c")]; n.ID != "P:app:c" || n.Parent != 0 {
		t.Errorf(".c = %+v", n)
	}
	a := m.PackageNode("app", "a..b.")
	if n := m.Nodes[a]; n.ID != "P:app:a.b" || n.Name != "b" || n.Q != "a.b" || m.Nodes[n.Parent].ID != "P:app:a" {
		t.Errorf("a..b. = %+v", n)
	}
	if d := m.Nodes[m.PackageNode("app", "")]; d.Name != "(default package)" {
		t.Errorf("a default package after them keeps its name: %+v", d)
	}
}

func TestFolderPackage(t *testing.T) {
	m := New()
	if m.FolderPackage("web", "") != 0 {
		t.Error(`"" is the module itself`)
	}
	leaf := m.FolderPackage("web", "/src//model/")
	n := m.Nodes[leaf]
	if n.ID != "P:web:src/model" || n.Name != "model" || n.Q != "src/model" || n.Sep != "/" || n.Parent != 1 {
		t.Errorf("folder package = %+v", n)
	}
}

func TestExternal(t *testing.T) {
	m := New()
	x := m.External("java.util", "java.util.List", "List", "interface")
	y := m.External("java.util", "java.util.Map", "Map", nil)
	if len(m.Nodes) != 4 || x != 2 || y != 3 {
		t.Fatalf("nodes %d, x %d, y %d", len(m.Nodes), x, y)
	}
	if m.Nodes[0].Kind != "ext-root" || m.Nodes[0].Parent != -1 || m.Nodes[1].Q != "java.util" || m.Nodes[x].Q != "java.util.List" || m.Nodes[x].Vis != "interface" || m.Nodes[y].Vis != nil {
		t.Errorf("externals = %+v %+v %+v", m.Nodes[0], m.Nodes[x], m.Nodes[y])
	}
}

func TestEdges(t *testing.T) {
	m := New()
	m.AddEdge(1, 2, 3, 10)
	m.AddEdge(1, 2, 3, 10)
	m.AddEdge(1, 2, 3, 0)
	m.AddEdge(1, 2, 4, 5)
	m.AddEdge(2, 2, 0, 1)
	m.AddEdge(-1, 2, 0, 1)
	m.AddEdge(1, -1, 0, 1)
	m.AddEdges(1, 2, 3, 4, []int{11, -1, 10})
	m.AddEdge(0, 1, 0, 1) // node 0 is a node like any other
	m.AddEdge(3, 0, 5, 2)
	m.AddEdges(7, 8, 0, 2, nil)
	var got []string
	for _, e := range m.Edges {
		got = append(got, fmt.Sprint(*e))
	}
	want := []string{"{1 2 3 7 [10 11]}", "{1 2 4 1 [5]}", "{0 1 0 1 [1]}", "{3 0 5 1 [2]}", "{7 8 0 2 []}"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("edges = %q", got)
	}
}

func TestAnEdgeKeepsThirtyLines(t *testing.T) {
	m := New()
	for l := 1; l <= 40; l++ {
		m.AddEdge(5, 6, 0, l)
	}
	if got := len(m.Edges[0].Lines); got != 30 || m.Edges[0].Count != 40 {
		t.Errorf("an edge keeps %d lines, want 30", got)
	}
}

func TestJSON(t *testing.T) {
	m := New()
	pkg := m.PackageNode("app", "com")
	f := m.Node("F:app:A.java", "A.java", "file", pkg)
	f.Path, f.Line, f.Loc, f.Test = "src/A.java", 1, 9, true
	c := m.Node("L:jvm:app:com.A", "A", "class", f.Idx)
	c.Q, c.Vis, c.Static, c.Line = "com.A", "+", true, 3
	same := m.Node("L:jvm:app:x", "x", "field", c.Idx)
	same.Q = "x"
	dir := m.FolderPackage("web", "src")
	m.AddEdge(c.Idx, same.Idx, 2, 4)
	m.AddEdges(same.Idx, c.Idx, 0, 2, nil)
	m.AddProvenance(Provenance{Language: "java", Modules: []string{"app"}, Tool: "javac", Version: "17", Source: "path", Exact: true, Extractor: "x", ExtractorVersion: "1"})
	got := m.JSON("T<", "2026-01-01 10:00", 3)
	want := `{"title":"T<","generated":"2026-01-01 10:00","errors":3,` +
		`"analysis":[{"language":"java","modules":["app"],"tool":"javac","version":"17","source":"path","exact":true,"extractor":{"name":"x","version":"1"}}],` +
		`"edgeKinds":["uses","extends","implements","call","new","access"],"nodes":[{"n":"app","k":"module"},
{"n":"com","k":"package","p":0},
{"n":"A.java","k":"file","p":1,"l":1,"loc":9,"t":1,"path":"src/A.java"},
{"n":"A","k":"class","p":2,"l":3,"s":1,"v":"+","q":"com.A"},
{"n":"x","k":"field","p":3},
{"n":"web","k":"module"},
{"n":"src","k":"package","p":5,"sep":"/"}],
"edges":[[3,4,2,1,[4]],
[4,3,0,2,[]]]}`
	want = strings.Replace(want, `"T<"`, `"T\`+`u003c"`, 1) // "<" escaped as the viewer needs it
	if got != want {
		t.Errorf("JSON =\n%s\nwant\n%s", got, want)
	}
	if dir != 6 {
		t.Errorf("folder package at %d", dir)
	}
}

func TestJSONOfAnEmptyModel(t *testing.T) {
	got := New().JSON("t", "g", 0)
	if !strings.HasSuffix(got, `"analysis":[],"edgeKinds":["uses","extends","implements","call","new","access"],"nodes":[],`+"\n"+`"edges":[]}`) {
		t.Errorf("empty model = %s", got)
	}
}

func TestCounts(t *testing.T) {
	m := New()
	for _, k := range []string{"class", "interface", "enum", "record", "annotation", "object", "typealias", "namespace", "mixin", "extension", "ctor", "method", "field", "enumconst", "file", "package"} {
		m.Node(k, k, k, -1)
	}
	m.AddEdges(0, 1, 0, 3, nil)
	m.AddEdge(1, 2, 0, 1)
	types, members, deps := m.Counts()
	if types != 10 || members != 4 || deps != 4 {
		t.Errorf("counts = %d, %d, %d", types, members, deps)
	}
}

// TestTrustedProvenance: with --trust-project, every analysis entry says so; without, nothing is
// added (FR-105).
func TestTrustedProvenance(t *testing.T) {
	m := New()
	m.AddProvenance(Provenance{Language: "java", Modules: []string{"app"}, Tool: "javac", Version: "17", Source: "path", Exact: true, Extractor: "x", ExtractorVersion: "1"})
	if got := m.JSON("", "", 0); strings.Contains(got, "trusted") {
		t.Errorf("untrusted: %s", got)
	}
	m = New()
	m.Trusted = true
	m.AddProvenance(Provenance{Language: "java", Modules: []string{"app"}, Tool: "javac", Version: "17", Source: "path", Exact: true, Extractor: "x", ExtractorVersion: "1"})
	if got := m.JSON("", "", 0); !strings.Contains(got, `"extractor":{"name":"x","version":"1"},"trusted":true}]`) {
		t.Errorf("trusted: %s", got)
	}
}
