package arch

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// plannedModel has three packages with b -> c -> a, a test file in a, a nested type in a and two libraries.
const plannedModel = `{"edgeKinds":["uses","extends","implements","call","new","access"],"nodes":[
{"n":"m","k":"module"},
{"n":"a","k":"package","p":0,"q":"a"},
{"n":"A.java","k":"file","p":1,"path":"src/a/A.java"},
{"n":"A","k":"class","p":2,"q":"a.A"},
{"n":"b","k":"package","p":0,"q":"b"},
{"n":"B.java","k":"file","p":4,"path":"src/b/B.java"},
{"n":"B","k":"class","p":5,"q":"b.B"},
{"n":"c","k":"package","p":0,"q":"c"},
{"n":"C.java","k":"file","p":7,"path":"src/c/C.java"},
{"n":"C","k":"class","p":8,"q":"c.C"},
{"n":"ATest.java","k":"file","p":1,"path":"test/a/ATest.java","t":1},
{"n":"ATest","k":"class","p":10,"q":"a.ATest"},
{"n":"External","k":"ext-root"},
{"n":"java.util","k":"ext-package","p":12},
{"n":"List","k":"ext-type","p":13,"q":"java.util.List"},
{"n":"org.x","k":"ext-package","p":12},
{"n":"Y","k":"ext-type","p":15,"q":"org.x.Y"},
{"n":"Inner","k":"class","p":3,"q":"a.A.Inner"}],
"edges":[[6,9,0,1,[3]],[9,3,0,1,[4]],[3,17,0,1,[5]]]}`

const plannedView = `{"views": [{"id": "v", "groups": [
  {"id": "ga", "match": ["package:a"]}, {"id": "gb", "match": ["package:b"]}, {"id": "gc", "match": ["package:c"]}],
  "rules": [
    {"id": "layering", "kind": "layers", "order": ["ga", "gb", "gc"]},
    {"id": "no-org", "kind": "forbid", "from": "gc", "to": "ext:org.**"},
    {"id": "a-pure", "kind": "allow-only", "from": "ga", "to": ["ga", "gb", "ext:java.**"], "severity": "warning"},
    {"id": "apart", "kind": "independent", "groups": ["gb", "gc"]},
    {"id": "no-pkg-cycles", "kind": "no-cycles", "level": "package"},
    {"id": "no-call-cycles", "kind": "no-cycles", "level": "type", "edgeKinds": ["call"]},
    {"id": "grouped", "kind": "no-ungrouped"}]}]}`

// planned runs Planned for a dependency from the nodes named in from to those named in to, by q.
func planned(t *testing.T, view string, from, to []string) []*Breach {
	t.Helper()
	m := parseModelObject(t, plannedModel)
	g := NewGraph(m)
	v := loadView(t, view)
	mark := func(qs []string) []bool {
		sel := make([]bool, g.N)
		for i := 0; i < g.N; i++ {
			for _, q := range qs {
				sel[i] = sel[i] || g.Q[i] == q || g.Parent[i] >= 0 && sel[g.Parent[i]]
			}
		}
		return sel
	}
	return Planned(v, g, Resolve(v, g.Nodes), mark(from), mark(to), nil)
}

// breaches shows each breach as rule:pairs or rule:members.
func breaches(t *testing.T, bs []*Breach) []string {
	g := NewGraph(parseModelObject(t, plannedModel))
	var out []string
	for _, b := range bs {
		var parts []string
		for _, p := range b.Groups {
			parts = append(parts, p[0]+">"+p[1])
		}
		for _, u := range b.Members {
			parts = append(parts, g.Name(u))
		}
		out = append(out, b.Rule+":"+strings.Join(parts, ","))
	}
	return out
}

func TestPlanned(t *testing.T) {
	for _, c := range []struct {
		from, to []string
		want     []string
	}{
		{[]string{"a"}, []string{"b"}, []string{"no-pkg-cycles:a,b,c"}},                                       // b -> c -> a: closes a cycle
		{[]string{"b"}, []string{"a"}, []string{"layering:gb>ga"}},                                            // up the layers
		{[]string{"b"}, []string{"c"}, []string{"apart:gb>gc"}},                                               // between independent groups
		{[]string{"a"}, []string{"org.x"}, []string{"a-pure:ga>(external)"}},                                  // not a library allow-only lets through
		{[]string{"c"}, []string{"org.x.Y"}, []string{"no-org:gc>(external)"}},                                // a forbidden library
		{[]string{"a"}, []string{"java.util"}, nil},                                                           // allowed
		{[]string{"a.A"}, []string{"a.A.Inner"}, nil},                                                         // inside one group
		{[]string{"a.ATest"}, []string{"b"}, nil},                                                             // test code: no rule looks at it
		{[]string{"a", "c"}, []string{"b"}, []string{"layering:gc>gb", "apart:gc>gb", "no-pkg-cycles:a,b,c"}}, // each group of from
	} {
		got := breaches(t, planned(t, plannedView, c.from, c.to))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v -> %v: %q, want %q", c.from, c.to, got, c.want)
		}
	}
}

// TestPlannedFields: view, kind, severity and the dependency kinds a rule looks at.
func TestPlannedFields(t *testing.T) {
	bs := planned(t, plannedView, []string{"a"}, []string{"org.x"})
	if len(bs) != 1 || bs[0].View != "v" || bs[0].Kind != "allow-only" || bs[0].Severity != "warning" || bs[0].EdgeKinds != nil {
		t.Errorf("%+v", bs[0])
	}
	view := `{"views": [{"id": "w", "groups": [{"id": "ga", "match": ["package:a"]}, {"id": "gb", "match": ["package:b"]}],
	  "rules": [{"id": "f", "kind": "forbid", "from": "ga", "to": "gb", "edgeKinds": ["call", "new"]}]}]}`
	bs = planned(t, view, []string{"a"}, []string{"b"})
	if len(bs) != 1 || !reflect.DeepEqual(bs[0].EdgeKinds, []string{"call", "new"}) || bs[0].Severity != "error" {
		t.Errorf("%+v", bs)
	}
}

// TestPlannedCycles: test code with tests: true, within, ungrouped code, nested types and a cycle
// the dependency only joins.
func TestPlannedCycles(t *testing.T) {
	view := `{"views": [{"id": "w", "groups": [{"id": "ga", "match": ["package:a"]}, {"id": "gb", "match": ["package:b", "package:c"]}],
	  "rules": [{"id": "t", "kind": "no-cycles", "level": "package", "tests": true},
	    {"id": "in-b", "kind": "no-cycles", "level": "package", "within": "gb"},
	    {"id": "types", "kind": "no-cycles", "level": "type"}]}]}`
	for _, c := range []struct {
		from, to []string
		want     []string
	}{
		{[]string{"a.ATest"}, []string{"b"}, []string{"t:a,b,c"}},                      // test code counts with tests: true
		{[]string{"c"}, []string{"b"}, []string{"t:b,c", "in-b:b,c", "types:b.B,c.C"}}, // b -> c exists
		{[]string{"a.A.Inner"}, []string{"a.A"}, nil},                                  // nested types are no cycle
		{[]string{"a.A"}, []string{"b.B"}, []string{"t:a,b,c", "types:a.A,b.B,c.C"}},   // in-b: a is not in gb
	} {
		got := breaches(t, planned(t, view, c.from, c.to))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v -> %v: %q, want %q", c.from, c.to, got, c.want)
		}
	}
}

// TestPlannedNestedPackages: at package level a package and its subpackage are two elements, so a
// dependency between them can close a cycle; at type level a nested type and its outer type cannot.
func TestPlannedNestedPackages(t *testing.T) {
	m := parseModelObject(t, `{"nodes":[{"n":"m","k":"module"},
	  {"n":"a","k":"package","p":0,"q":"a"}, {"n":"A.java","k":"file","p":1,"path":"a/A.java"}, {"n":"A","k":"class","p":2,"q":"a.A"},
	  {"n":"sub","k":"package","p":1,"q":"a.sub"}, {"n":"S.java","k":"file","p":4,"path":"a/sub/S.java"}, {"n":"S","k":"class","p":5,"q":"a.sub.S"}],
	  "edges":[[6,3,0,1,[1]]]}`)
	g := NewGraph(m)
	v := loadView(t, `{"views": [{"id": "v", "rules": [{"id": "p", "kind": "no-cycles", "level": "package"}]}]}`)
	sel := func(i int) []bool { s := make([]bool, g.N); s[i] = true; return s }
	bs := Planned(v, g, Resolve(v, g.Nodes), sel(3), sel(6), nil) // a.A -> a.sub.S, while a.sub.S -> a.A
	if len(bs) != 1 || len(bs[0].Members) != 2 || g.Name(bs[0].Members[0]) != "a" || g.Name(bs[0].Members[1]) != "a.sub" {
		t.Errorf("a package and its subpackage: %+v", bs)
	}
}

// TestPlannedIsFastOnALargeModel: the cycle search of a planned dependency follows each edge a few
// times, not once per pair of elements. Packages p and q hold n types each; the types of q form a
// ring and each leads to its type in p, so every type of q leads to every type of p.
func TestPlannedIsFastOnALargeModel(t *testing.T) {
	const n = 600
	g := NewGraph(parseModelObject(t, ringModel(n)))
	v := loadView(t, `{"views": [{"id": "v", "rules": [{"id": "c", "kind": "no-cycles", "level": "type"}]}]}`)
	start := time.Now()
	bs := Planned(v, g, Resolve(v, g.Nodes), below(g, "p"), below(g, "q"), nil)
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("took %s", took)
	}
	if len(bs) != 1 || len(bs[0].Members) != 2*n {
		t.Errorf("a cycle of all %d types: %d breaches", 2*n, len(bs))
	}
}

// ringModel has packages p and q with n types each: the types of q form a ring, and each leads to its type in p.
func ringModel(n int) string {
	nodes := []string{`{"n":"m","k":"module"}`}
	for _, pkg := range []string{"p", "q"} {
		pi := strconv.Itoa(len(nodes))
		nodes = append(nodes, `{"n":"`+pkg+`","k":"package","p":0,"q":"`+pkg+`"}`)
		for i := 0; i < n; i++ {
			f, name := strconv.Itoa(len(nodes)), pkg+"/T"+strconv.Itoa(i)
			nodes = append(nodes, `{"n":"T.java","k":"file","p":`+pi+`,"path":"`+name+`.java"}`,
				`{"n":"T","k":"class","p":`+f+`,"q":"`+strings.ReplaceAll(name, "/", ".")+`"}`)
		}
	}
	typeOf := func(pkg, i int) string { return strconv.Itoa(2 + pkg*(2*n+1) + 2*i + 1) }
	var edges []string
	for i := 0; i < n; i++ {
		edges = append(edges, "["+typeOf(1, i)+","+typeOf(1, (i+1)%n)+",0,1]", "["+typeOf(1, i)+","+typeOf(0, i)+",0,1]")
	}
	return `{"nodes":[` + strings.Join(nodes, ",") + `],"edges":[` + strings.Join(edges, ",") + `]}`
}

// below marks the package with this qualified name and everything below it.
func below(g *Graph, pkg string) []bool {
	sel := make([]bool, g.N)
	for i := 0; i < g.N; i++ {
		sel[i] = g.Q[i] == pkg || g.Parent[i] >= 0 && sel[g.Parent[i]]
	}
	return sel
}

// TestPlannedOverlapIsFast: when both selections hold the same elements, the search still follows each
// edge a few times instead of searching once per element.
func TestPlannedOverlapIsFast(t *testing.T) {
	const n = 4000
	g := NewGraph(parseModelObject(t, ringModel(n)))
	v := loadView(t, `{"views": [{"id": "v", "rules": [{"id": "c", "kind": "no-cycles", "level": "type"}]}]}`)
	all := below(g, "m")
	start := time.Now()
	bs := Planned(v, g, Resolve(v, g.Nodes), all, all, nil)
	if took := time.Since(start); took > time.Second {
		t.Errorf("took %s", took)
	}
	if len(bs) != 1 || len(bs[0].Members) != 2*n {
		t.Errorf("a cycle of all %d types: %d breaches", 2*n, len(bs))
	}
}

// TestPlannedOverlap: an element that only leads to itself closes no cycle; two elements of both
// selections that lead to each other do.
func TestPlannedOverlap(t *testing.T) {
	g := NewGraph(parseModelObject(t, plannedModel))
	v := loadView(t, plannedView)
	sel := func(qs ...string) []bool {
		s := make([]bool, g.N)
		for i := 0; i < g.N; i++ {
			for _, q := range qs {
				s[i] = s[i] || g.Q[i] == q || g.Parent[i] >= 0 && s[g.Parent[i]]
			}
		}
		return s
	}
	res := Resolve(v, g.Nodes)
	if got := breaches(t, Planned(v, g, res, sel("a"), sel("a"), nil)); got != nil {
		t.Errorf("a -> a: %q", got)
	}
	want := []string{"layering:gc>gb", "apart:gb>gc,gc>gb", "no-pkg-cycles:b,c"} // b -> c exists, so c -> b closes a cycle
	if got := breaches(t, Planned(v, g, res, sel("b", "c"), sel("b", "c"), nil)); !reflect.DeepEqual(got, want) {
		t.Errorf("b, c -> b, c: %q", got)
	}
}

// TestPlannedNestedEnd: at type level an end nested in the type the dependency starts in is no partner
// of it, so it is no member of the cycle either: Inner -> X -> A, and A -> {Inner, X} closes only A, X.
func TestPlannedNestedEnd(t *testing.T) {
	g := NewGraph(parseModelObject(t, `{"nodes":[{"n":"m","k":"module"},
	  {"n":"p","k":"package","p":0,"q":"p"}, {"n":"A.java","k":"file","p":1,"path":"p/A.java"},
	  {"n":"A","k":"class","p":2,"q":"p.A"}, {"n":"Inner","k":"class","p":3,"q":"p.A.Inner"},
	  {"n":"X.java","k":"file","p":1,"path":"p/X.java"}, {"n":"X","k":"class","p":5,"q":"p.X"}],
	  "edges":[[4,6,0,1,[1]],[6,3,0,1,[2]]]}`))
	v := loadView(t, `{"views": [{"id": "v", "rules": [{"id": "t", "kind": "no-cycles", "level": "type"}]}]}`)
	from, to := make([]bool, g.N), make([]bool, g.N)
	from[3] = true
	to[4], to[6] = true, true
	bs := Planned(v, g, Resolve(v, g.Nodes), from, to, nil)
	var got []string
	for _, b := range bs {
		for _, u := range b.Members {
			got = append(got, g.Name(u))
		}
	}
	if len(bs) != 1 || !reflect.DeepEqual(got, []string{"p.A", "p.X"}) {
		t.Errorf("%d breaches, members %q", len(bs), got)
	}
}

// TestPlannedThirdEnd: A's first two ends are A itself and its nested Inner (Inner -> Z -> A), neither a
// partner; only the longer way X -> W1 -> W2 -> A closes the cycle, which the search must still find.
func TestPlannedThirdEnd(t *testing.T) {
	file := func(name, parent string) string {
		return `{"n":"` + name + `.java","k":"file","p":1,"path":"p/` + name + `.java"}, {"n":"` + name + `","k":"class","p":` + parent + `,"q":"p.` + name + `"}`
	}
	// 0 m, 1 p, 2 A.java, 3 A, 4 Inner, then file and type of X (5, 6), Z (7, 8), W1 (9, 10), W2 (11, 12).
	g := NewGraph(parseModelObject(t, `{"nodes":[{"n":"m","k":"module"}, {"n":"p","k":"package","p":0,"q":"p"}, `+file("A", "2")+`,
	  {"n":"Inner","k":"class","p":3,"q":"p.A.Inner"}, `+file("X", "5")+`, `+file("Z", "7")+`, `+file("W1", "9")+`, `+file("W2", "11")+`],
	  "edges":[[4,8,0,1],[8,3,0,1],[6,10,0,1],[10,12,0,1],[12,3,0,1]]}`))
	v := loadView(t, `{"views": [{"id": "v", "rules": [{"id": "t", "kind": "no-cycles", "level": "type"}]}]}`)
	from, to := make([]bool, g.N), make([]bool, g.N)
	from[3] = true
	to[3], to[4], to[6] = true, true, true
	var got []string
	for _, b := range Planned(v, g, Resolve(v, g.Nodes), from, to, nil) {
		for _, u := range b.Members {
			got = append(got, g.Name(u))
		}
	}
	if !reflect.DeepEqual(got, []string{"p.A", "p.W1", "p.W2", "p.X"}) {
		t.Errorf("members %q", got)
	}
}

// TestPlannedNestedIsFast: each type T_i is first reached from itself and its nested B (B -> H_i -> T_i),
// and only through a long chain from another type (Z -> C_1 ... C_k -> T_i.B). The search must still
// follow each edge a few times, not search again from every T_i.
func TestPlannedNestedIsFast(t *testing.T) {
	const n = 6000
	nodes := []string{`{"n":"m","k":"module"}`, `{"n":"p","k":"package","p":0,"q":"p"}`, `{"n":"q","k":"package","p":0,"q":"q"}`}
	add := func(pkg, parent, name, q string) int {
		nodes = append(nodes, `{"n":"`+name+`","k":"class","p":`+parent+`,"q":"`+q+`"}`)
		return len(nodes) - 1
	}
	file := func(pkg, name string) string {
		nodes = append(nodes, `{"n":"`+name+`.java","k":"file","p":`+map[string]string{"p": "1", "q": "2"}[pkg]+`,"path":"`+pkg+`/`+name+`.java"}`)
		return strconv.Itoa(len(nodes) - 1)
	}
	var edges []string
	edge := func(a, b int) { edges = append(edges, "["+strconv.Itoa(a)+","+strconv.Itoa(b)+",0,1]") }
	z := add("p", file("p", "Z"), "Z", "p.Z")
	chain := make([]int, n)
	for j := range chain {
		chain[j] = add("q", file("q", "C"+strconv.Itoa(j)), "C"+strconv.Itoa(j), "q.C"+strconv.Itoa(j))
		if j > 0 {
			edge(chain[j-1], chain[j])
		}
	}
	edge(z, chain[0])
	for i := 0; i < n; i++ {
		s := strconv.Itoa(i)
		ti := add("p", file("p", "T"+s), "T"+s, "p.T"+s)
		b := add("p", strconv.Itoa(ti), "B", "p.T"+s+".B")
		h := add("q", file("q", "H"+s), "H"+s, "q.H"+s)
		edge(b, h)
		edge(h, ti)
		edge(chain[n-1], b)
	}
	g := NewGraph(parseModelObject(t, `{"nodes":[`+strings.Join(nodes, ",")+`],"edges":[`+strings.Join(edges, ",")+`]}`))
	v := loadView(t, `{"views": [{"id": "v", "rules": [{"id": "c", "kind": "no-cycles", "level": "type"}]}]}`)
	p := below(g, "p")
	start := time.Now()
	bs := Planned(v, g, Resolve(v, g.Nodes), p, p, nil)
	if took := time.Since(start); took > time.Second {
		t.Errorf("took %s", took)
	}
	if len(bs) != 1 {
		t.Errorf("%d breaches", len(bs))
	}
}

// TestPlannedAroundEnd: the dependency starts in the nested Inner. Its first two leading ends are
// itself and A around it (A -> Z -> Inner), neither a partner; only X -> W1 -> W2 -> Inner closes the
// cycle, so the search must note a type around the start as one it has no partner in.
func TestPlannedAroundEnd(t *testing.T) {
	file := func(name, parent string) string {
		return `{"n":"` + name + `.java","k":"file","p":1,"path":"p/` + name + `.java"}, {"n":"` + name + `","k":"class","p":` + parent + `,"q":"p.` + name + `"}`
	}
	g := NewGraph(parseModelObject(t, `{"nodes":[{"n":"m","k":"module"}, {"n":"p","k":"package","p":0,"q":"p"}, `+file("A", "2")+`,
	  {"n":"Inner","k":"class","p":3,"q":"p.A.Inner"}, `+file("X", "5")+`, `+file("Z", "7")+`, `+file("W1", "9")+`, `+file("W2", "11")+`],
	  "edges":[[3,8,0,1],[8,4,0,1],[6,10,0,1],[10,12,0,1],[12,4,0,1]]}`))
	v := loadView(t, `{"views": [{"id": "v", "rules": [{"id": "t", "kind": "no-cycles", "level": "type"}]}]}`)
	from, to := make([]bool, g.N), make([]bool, g.N)
	from[4] = true
	to[3], to[4], to[6] = true, true, true
	var got []string
	for _, b := range Planned(v, g, Resolve(v, g.Nodes), from, to, nil) {
		for _, u := range b.Members {
			got = append(got, g.Name(u))
		}
	}
	if !reflect.DeepEqual(got, []string{"p.A.Inner", "p.W1", "p.W2", "p.X"}) {
		t.Errorf("members %q", got)
	}
}
