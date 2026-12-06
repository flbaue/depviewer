package query

import (
	"reflect"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// testModel has three packages a, b and c in a cycle, a subpackage a.sub, a test file in b, an
// external, a file in the default package and a top-level function in c.
const testModel = `{"title": "t", "generated": "2026-12-06 10:00", "analysis": [{"language": "java", "modules": ["m"], "exact": true}],
"edgeKinds": ["uses", "extends", "implements", "call", "new", "access"],
"nodes": [
 {"n": "m", "k": "module"},
 {"n": "a", "k": "package", "p": 0, "q": "a"},
 {"n": "A.java", "k": "file", "p": 1, "path": "src/a/A.java"},
 {"n": "A", "k": "class", "p": 2, "q": "a.A", "l": 3},
 {"n": "run()", "k": "method", "p": 3, "q": "a.A.run()"},
 {"n": "sub", "k": "package", "p": 1, "q": "a.sub"},
 {"n": "S.java", "k": "file", "p": 5, "path": "src/a/sub/S.java"},
 {"n": "S", "k": "class", "p": 6, "q": "a.sub.S"},
 {"n": "b", "k": "package", "p": 0, "q": "b"},
 {"n": "B.java", "k": "file", "p": 8, "path": "src/b/B.java"},
 {"n": "B", "k": "class", "p": 9, "q": "b.B"},
 {"n": "go()", "k": "method", "p": 10, "q": "b.B.go()"},
 {"n": "BTest.java", "k": "file", "p": 8, "t": 1, "path": "test/b/BTest.java"},
 {"n": "BTest", "k": "class", "p": 12, "q": "b.BTest"},
 {"n": "c", "k": "package", "p": 0, "q": "c"},
 {"n": "C.java", "k": "file", "p": 14, "path": "src/c/C.java"},
 {"n": "C", "k": "class", "p": 15, "q": "c.C"},
 {"n": "External", "k": "ext-root"},
 {"n": "java.util", "k": "ext-package", "p": 17},
 {"n": "List", "k": "ext-type", "p": 18, "q": "java.util.List"},
 {"n": "D.java", "k": "file", "p": 0, "path": "src/D.java"},
 {"n": "D", "k": "class", "p": 20, "q": "D"},
 {"n": "K.kt", "k": "file", "p": 14, "path": "src/c/K.kt"},
 {"n": "top()", "k": "method", "p": 22, "q": "c.KKt.top()"}
],
"edges": [
 [4, 11, 3, 1, [5]],
 [11, 16, 3, 1, [7]],
 [16, 3, 0, 1, [3]],
 [7, 3, 0, 1, [2]],
 [4, 19, 0, 2, [8, 6]],
 [13, 10, 0, 1, [4]],
 [13, 3, 3, 1, [5]],
 [3, 7, 0, 1, [9]],
 [21, 3, 0, 1, [1]],
 [23, 3, 3, 1, [2]]
]}`

func load(t *testing.T, text string, noTests bool) *Query {
	t.Helper()
	v, err := jsonv.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return New(arch.NewGraph(v.(*jsonv.Object)), noTests)
}

func sel(t *testing.T, q *Query, text string) *Selection {
	t.Helper()
	s, err := q.Select(text)
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return s
}

// names lists each element as its name and dependencies, and marks test elements.
func names(q *Query, es []Element) []string {
	var out []string
	for _, e := range es {
		s := q.G.Name(e.Node)
		if e.Test {
			s += " test"
		}
		for _, d := range e.Deps {
			s += " " + itoa(d)
		}
		out = append(out, s)
	}
	return out
}

func itoa(i int) string { return string(rune('0' + i)) }

func TestDependents(t *testing.T) {
	q := load(t, testModel, false)
	cases := []struct {
		sel, level string
		want       []string
	}{
		{"package:a", "", []string{"a.sub 3", "b test 6", "c 2 9", "m 8"}},
		{"package:a", "type", []string{"D 8", "a.sub.S 3", "b.BTest test 6", "c.C 2", "src/c/K.kt 9"}},
		{"package:a", "module", []string{"m 2 3 6 8 9"}},
		{"ext:java.util", "", []string{"a 4"}},
		{"ext:java.util.List", "", []string{"a 4"}},
		{"type:b.B", "", []string{"a.A 0", "b.BTest test 5"}},
		{"module:m", "", nil},
	}
	for _, c := range cases {
		s := sel(t, q, c.sel)
		if got := names(q, q.Dependents(s, c.level)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("dependents %s --level %q: got %q, want %q", c.sel, c.level, got, c.want)
		}
	}
}

func TestDependentsWithoutTests(t *testing.T) {
	q := load(t, testModel, true)
	if got, want := names(q, q.Dependents(sel(t, q, "package:a"), "")), []string{"a.sub 3", "c 2 9", "m 8"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDependencies(t *testing.T) {
	q := load(t, testModel, false)
	cases := []struct {
		sel, level string
		want       []string
	}{
		{"package:a", "", []string{"a.sub 7", "b 0", "java.util 4"}},
		{"package:a.**", "", []string{"b 0", "java.util 4"}},
		{"package:a", "module", []string{"java.util 4", "m 0 7"}},
		{"package:a", "file", []string{"java.util 4", "src/a/sub/S.java 7", "src/b/B.java 0"}},
		{"type:a.A", "", []string{"a.sub.S 7", "b.B 0", "java.util.List 4"}},
		{"type:a.A", "file", []string{"java.util 4", "src/a/sub/S.java 7", "src/b/B.java 0"}},
		{"path:src/b/*.java", "", []string{"src/c/C.java 1"}},
		{"path:test/**", "package", []string{"a test 6", "b test 5"}},
		{"ext:java.util", "", nil},
		{"module:m", "", []string{"java.util 4"}},
	}
	for _, c := range cases {
		s := sel(t, q, c.sel)
		if got := names(q, q.Dependencies(s, c.level)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("dependencies %s --level %q: got %q, want %q", c.sel, c.level, got, c.want)
		}
	}
}

func TestSelectLevels(t *testing.T) {
	q := load(t, testModel, false)
	for text, want := range map[string]string{"module:m": "module", "package:a": "package", "path:src/**": "file",
		"type:a.A": "type", "type:**@class": "type", "ext:java.util": "package"} {
		if got := sel(t, q, text).Level; got != want {
			t.Errorf("%s: level %q, want %q", text, got, want)
		}
	}
}

func TestSelectErrors(t *testing.T) {
	q := load(t, testModel, false)
	for text, want := range map[string]string{
		"package:nothing":  `"package:nothing" selects nothing`,
		"!package:a":       `"!package:a": a query selector cannot exclude`,
		"a.A":              `must be <kind>:<pattern>`,
		"ext:(unresolved)": `selects nothing`,
	} {
		_, err := q.Select(text)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want %q", text, err, want)
		}
	}
}

// hops lists each hop as from>to and its dependencies.
func hops(q *Query, hs []Hop) []string {
	var out []string
	for _, h := range hs {
		s := q.G.Name(h.From) + ">" + q.G.Name(h.To)
		for _, d := range h.Deps {
			s += " " + itoa(d)
		}
		out = append(out, s)
	}
	return out
}

func TestPath(t *testing.T) {
	q := load(t, testModel, false)
	cases := []struct {
		a, b, level string
		want        []string
	}{
		{"package:a", "package:c", "", []string{"a>b 0", "b>c 1"}},
		{"package:c", "package:b", "", []string{"c>a 2 9", "a>b 0"}},
		{"package:a.sub", "package:b", "", []string{"a.sub>a 3", "a>b 0"}},
		{"package:b", "package:a", "", []string{"b>a 6"}},
		{"package:a", "ext:java.util", "", []string{"a>java.util 4"}},
		{"type:a.A", "package:b", "", []string{"a.A>b.B 0"}},
		{"type:a.A", "type:c.C", "package", []string{"a>b 0", "b>c 1"}},
		{"type:a.A", "type:c.C", "module", nil},          // a and b fall in the same module
		{"package:a", "module:m", "", []string{"a>b 0"}}, // m also has b and c outside a
		{"package:a", "type:b.BTest", "", nil},           // nothing depends on BTest
		{"ext:java.util", "package:a", "", nil},
		{"package:b", "package:b", "", nil}, // not b -> a -> b
		{"package:a", "package:c", "file", []string{"src/a/A.java>src/b/B.java 0", "src/b/B.java>src/c/C.java 1"}},
		{"package:a", "package:c", "type", []string{"a.A>b.B 0", "b.B>c.C 1"}},
		{"type:c.C", "package:a", "package", []string{"c>a 2"}}, // the first hop starts in type:c.C, not in top()
		{"package:b", "type:a.sub.S", "package", []string{"b>a 6", "a>a.sub 7"}},
		{"type:b.B", "type:b.BTest", "file", nil},
		{"type:b.B", "type:b.BTest", "package", nil},
	}
	for _, c := range cases {
		got := hops(q, q.Path(sel(t, q, c.a), sel(t, q, c.b), c.level))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("path %s %s --level %q: got %q, want %q", c.a, c.b, c.level, got, c.want)
		}
	}
}

func TestPathWithoutTests(t *testing.T) {
	q := load(t, testModel, true)
	got := hops(q, q.Path(sel(t, q, "package:b"), sel(t, q, "package:a"), ""))
	if want := []string{"b>c 1", "c>a 2 9"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPathLevel(t *testing.T) {
	q := load(t, testModel, false)
	for _, c := range [][3]string{{"package:a", "type:b.B", "type"}, {"module:m", "path:src/D.java", "file"}, {"ext:java.util", "module:m", "package"}} {
		if got := PathLevel(sel(t, q, c[0]), sel(t, q, c[1])); got != c[2] {
			t.Errorf("%s %s: level %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

// cycles lists each cycle as its members and dependencies.
func cycles(q *Query, cs []Cycle) []string {
	var out []string
	for _, c := range cs {
		var ms []string
		for _, m := range c.Members {
			ms = append(ms, q.G.Name(m))
		}
		s := strings.Join(ms, ",")
		for _, d := range c.Deps {
			s += " " + itoa(d)
		}
		out = append(out, s)
	}
	return out
}

func TestCycles(t *testing.T) {
	q := load(t, testModel, false)
	cases := map[string][]string{
		"package": {"a,a.sub,b,c 7 0 3 6 1 2 9"},
		"file":    {"src/a/A.java,src/a/sub/S.java,src/b/B.java,src/c/C.java 7 0 3 1 2"},
		"type":    {"a.A,a.sub.S,b.B,c.C 7 0 3 1 2"},
	}
	for level, want := range cases {
		if got := cycles(q, q.Cycles(level)); !reflect.DeepEqual(got, want) {
			t.Errorf("cycles --level %s: got %q, want %q", level, got, want)
		}
	}
	nt := load(t, testModel, true)
	if got, want := cycles(nt, nt.Cycles("package")), []string{"a,a.sub,b,c 7 0 3 1 2 9"}; !reflect.DeepEqual(got, want) {
		t.Errorf("cycles without tests: got %q, want %q", got, want)
	}
	noCA := strings.Replace(strings.Replace(testModel, "[16, 3, 0, 1, [3]],", "", 1), ",\n [23, 3, 3, 1, [2]]", "", 1)
	none := load(t, noCA, true)
	if got := cycles(none, none.Cycles("package")); !reflect.DeepEqual(got, []string{"a,a.sub 6 2"}) {
		t.Errorf("cycles without c -> a: got %q", got)
	}
}

func TestDependencyTest(t *testing.T) {
	q := load(t, testModel, false)
	for e, want := range map[int]bool{0: false, 5: true, 6: true} {
		if got := q.DepTest(e); got != want {
			t.Errorf("edge %d: test %v, want %v", e, got, want)
		}
	}
}

func TestText(t *testing.T) {
	q := load(t, testModel, false)
	a := &Answer{Command: "dependents", Selectors: []string{"package:a"}, Level: "package",
		Elements: q.Dependents(sel(t, q, "package:a"), "")}
	want := `a.sub  package
  a.sub.S -> a.A  uses  src/a/sub/S.java:2
b  package  test
  b.BTest -> a.A  call  test/b/BTest.java:5  test
c  package
  c.C -> a.A  uses  src/c/C.java:3
  c.KKt.top() -> a.A  call  src/c/K.kt:2  by name
m  module
  D -> a.A  uses  src/D.java:1
`
	if got := q.Text(a); got != want {
		t.Errorf("text:\n%s\nwant:\n%s", got, want)
	}
	deps := &Answer{Command: "dependencies", Selectors: []string{"type:a.A"}, Level: "type", Elements: q.Dependencies(sel(t, q, "type:a.A"), "")}
	if got := q.Text(deps); !strings.Contains(got, "java.util.List  ext-type\n  a.A.run() -> java.util.List  uses  src/a/A.java:6,8  (2)\n") {
		t.Errorf("text of an external:\n%s", got)
	}
}

func TestTextPathAndCycles(t *testing.T) {
	q := load(t, testModel, true)
	p := &Answer{Command: "path", Selectors: []string{"package:b", "package:a"}, Level: "package",
		Path: q.Path(sel(t, q, "package:b"), sel(t, q, "package:a"), "")}
	want := `b -> c
  b.B.go() -> c.C  call  src/b/B.java:7
c -> a
  c.C -> a.A  uses  src/c/C.java:3
  c.KKt.top() -> a.A  call  src/c/K.kt:2  by name
`
	if got := q.Text(p); got != want {
		t.Errorf("path:\n%s\nwant:\n%s", got, want)
	}
	c := &Answer{Command: "cycles", Level: "package", Cycles: q.Cycles("package")}
	if got := q.Text(c); !strings.HasPrefix(got, "cycle: a, a.sub, b, c\n  a.A -> a.sub.S  uses  src/a/A.java:9\n") {
		t.Errorf("cycles:\n%s", got)
	}
}

func TestTextEmpty(t *testing.T) {
	q := load(t, testModel, false)
	for _, c := range []struct {
		a    *Answer
		want string
	}{
		{&Answer{Command: "dependents", Selectors: []string{"module:m"}, Level: "module"}, "no dependents of module:m\n"},
		{&Answer{Command: "dependencies", Selectors: []string{"ext:java.util"}, Level: "package"}, "no dependencies of ext:java.util\n"},
		{&Answer{Command: "path", Selectors: []string{"package:a", "module:m"}, Level: "package"}, "no path from package:a to module:m\n"},
		{&Answer{Command: "cycles", Level: "type"}, "no cycles at type level\n"},
	} {
		if !c.a.Empty() {
			t.Errorf("%s: not empty", c.want)
		}
		if got := q.Text(c.a); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
	if (&Answer{Command: "cycles", Cycles: []Cycle{{}}}).Empty() || (&Answer{Command: "path", Path: []Hop{{}}}).Empty() ||
		(&Answer{Command: "dependents", Elements: []Element{{}}}).Empty() {
		t.Error("an answer with content is empty")
	}
}

func TestJSON(t *testing.T) {
	q := load(t, testModel, false)
	v, _ := jsonv.Parse(testModel)
	model := v.(*jsonv.Object)
	a := &Answer{Command: "dependencies", Selectors: []string{"type:a.A"}, Level: "type", Elements: q.Dependencies(sel(t, q, "type:a.A"), "")}
	got := jsonv.Write(q.JSON(model, a))
	for _, want := range []string{
		`{"format":1,"title":"t","generated":"2026-12-06 10:00","analysis":[{"language":"java","modules":["m"],"exact":true}],"command":"dependencies","selectors":["type:a.A"],"level":"type","elements":[`,
		`{"key":"T:m:a.sub.S","q":"a.sub.S","path":"src/a/sub/S.java","kind":"class","test":false,"dependencies":[{"from":{"q":"a.A","path":"src/a/A.java"},"to":{"q":"a.sub.S","path":"src/a/sub/S.java"},"kind":"uses","lines":[9],"count":1,"exact":true,"test":false}]}`,
		`{"key":"XT:java.util.List","q":"java.util.List","kind":"ext-type","test":false,"dependencies":[{"from":{"q":"a.A.run()","path":"src/a/A.java"},"to":{"q":"java.util.List"},"kind":"uses","lines":[6,8],"count":2,"exact":true,"test":false}]}`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("JSON lacks\n%s\nin\n%s", want, got)
		}
	}
	p := &Answer{Command: "path", Selectors: []string{"package:b", "package:a"}, Level: "package", Path: q.Path(sel(t, q, "package:b"), sel(t, q, "package:a"), "")}
	if got := jsonv.Write(q.JSON(model, p)); !strings.Contains(got, `"path":[{"from":{"key":"P:m:b","q":"b","kind":"package","test":true},"to":{"key":"P:m:a","q":"a","kind":"package","test":true},"dependencies":[{"from":{"q":"b.BTest","path":"test/b/BTest.java"},"to":{"q":"a.A","path":"src/a/A.java"},"kind":"call","lines":[5],"count":1,"exact":true,"test":true}]}]`) {
		t.Errorf("path JSON: %s", got)
	}
	c := &Answer{Command: "cycles", Level: "package", Cycles: q.Cycles("package")}
	if got := jsonv.Write(q.JSON(model, c)); !strings.Contains(got, `"selectors":[],"level":"package","cycles":[{"members":[{"key":"P:m:a","q":"a","kind":"package","test":false},`) ||
		!strings.Contains(got, `"exact":false,"test":false}]}]}`) {
		t.Errorf("cycles JSON: %s", got)
	}
	empty := &Answer{Command: "dependents", Selectors: []string{"module:m"}, Level: "module"}
	if got := jsonv.Write(q.JSON(nil, empty)); got != `{"format":1,"title":null,"generated":null,"analysis":null,"command":"dependents","selectors":["module:m"],"level":"module","elements":[]}` {
		t.Errorf("empty JSON: %s", got)
	}
}

// A chain may pass back through the element a is in, at a coarser level than a's.
func TestPathBackThroughStart(t *testing.T) {
	const m = `{"edgeKinds": ["uses"], "nodes": [{"n": "m", "k": "module"},
 {"n": "p", "k": "package", "p": 0, "q": "p"}, {"n": "P.java", "k": "file", "p": 1, "path": "src/p/P.java"},
 {"n": "X", "k": "class", "p": 2, "q": "p.X"}, {"n": "Z", "k": "class", "p": 2, "q": "p.Z"},
 {"n": "q", "k": "package", "p": 0, "q": "q"}, {"n": "Q.java", "k": "file", "p": 5, "path": "src/q/Q.java"},
 {"n": "Q", "k": "class", "p": 6, "q": "q.Q"},
 {"n": "r", "k": "package", "p": 0, "q": "r"}, {"n": "R.java", "k": "file", "p": 8, "path": "src/r/R.java"},
 {"n": "Y", "k": "class", "p": 9, "q": "r.Y"}],
"edges": [[3, 7, 0, 1, [1]], [7, 4, 0, 1, [2]], [4, 10, 0, 1, [3]]]}`
	q := load(t, m, false)
	for level, want := range map[string][]string{
		"":        {"p.X>q.Q 0", "q.Q>p.Z 1", "p.Z>r.Y 2"},
		"file":    {"src/p/P.java>src/q/Q.java 0", "src/q/Q.java>src/p/P.java 1", "src/p/P.java>src/r/R.java 2"},
		"package": {"p>q 0", "q>p 1", "p>r 2"},
	} {
		if got := hops(q, q.Path(sel(t, q, "type:p.X"), sel(t, q, "type:r.Y"), level)); !reflect.DeepEqual(got, want) {
			t.Errorf("--level %q: got %q, want %q", level, got, want)
		}
	}
}

// Of two shortest chains, always the same: each step tries the elements in order of name.
func TestPathTie(t *testing.T) {
	const m = `{"edgeKinds": ["uses"], "nodes": [{"n": "m", "k": "module"},
 {"n": "a", "k": "package", "p": 0, "q": "a"}, {"n": "b", "k": "package", "p": 0, "q": "b"},
 {"n": "c", "k": "package", "p": 0, "q": "c"}, {"n": "d", "k": "package", "p": 0, "q": "d"},
 {"n": "A", "k": "class", "p": 1, "q": "a.A"}, {"n": "B", "k": "class", "p": 2, "q": "b.B"},
 {"n": "C", "k": "class", "p": 3, "q": "c.C"}, {"n": "D", "k": "class", "p": 4, "q": "d.D"}],
"edges": [[5, 7, 0], [7, 8, 0], [5, 6, 0], [6, 8, 0]]}`
	q := load(t, m, false)
	if got, want := hops(q, q.Path(sel(t, q, "package:a"), sel(t, q, "package:d"), "")), []string{"a>b 2", "b>d 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// An element that is in a path or a cycle only through test code is marked test.
func TestTestElementsInPathAndCycles(t *testing.T) {
	const m = `{"edgeKinds": ["uses"], "nodes": [{"n": "m", "k": "module"},
 {"n": "a", "k": "package", "p": 0, "q": "a"}, {"n": "b", "k": "package", "p": 0, "q": "b"},
 {"n": "c", "k": "package", "p": 0, "q": "c"},
 {"n": "ATest.java", "k": "file", "p": 1, "t": 1, "path": "test/a/ATest.java"},
 {"n": "ATest", "k": "class", "p": 4, "q": "a.ATest"},
 {"n": "BTest.java", "k": "file", "p": 2, "t": 1, "path": "test/b/BTest.java"},
 {"n": "BTest", "k": "class", "p": 6, "q": "b.BTest"},
 {"n": "C.java", "k": "file", "p": 3, "path": "src/c/C.java"},
 {"n": "C", "k": "class", "p": 8, "q": "c.C"}],
"edges": [[5, 7, 0], [7, 5, 0], [7, 9, 0]]}`
	q := load(t, m, false)
	cs := &Answer{Command: "cycles", Level: "package", Cycles: q.Cycles("package")}
	if got := q.Text(cs); !strings.HasPrefix(got, "cycle: a (test), b (test)\n") {
		t.Errorf("cycle text: %s", got)
	}
	ps := &Answer{Command: "path", Selectors: []string{"package:a", "package:c"}, Level: "package", Path: q.Path(sel(t, q, "package:a"), sel(t, q, "package:c"), "")}
	if got := q.Text(ps); !strings.HasPrefix(got, "a (test) -> b (test)\n") || !strings.Contains(got, "\nb (test) -> c (test)\n") {
		t.Errorf("path text: %s", got)
	}
	got := jsonv.Write(q.JSON(nil, cs))
	if strings.Count(got, `"kind":"package","test":true`) != 2 {
		t.Errorf("cycle of test packages: %s", got)
	}
	got = jsonv.Write(q.JSON(nil, &Answer{Command: "path", Selectors: []string{"package:a", "package:c"}, Level: "package",
		Path: q.Path(sel(t, q, "package:a"), sel(t, q, "package:c"), "")}))
	for _, want := range []string{`{"from":{"key":"P:m:a","q":"a","kind":"package","test":true},"to":{"key":"P:m:b","q":"b","kind":"package","test":true}`,
		`{"from":{"key":"P:m:b","q":"b","kind":"package","test":true},"to":{"key":"P:m:c","q":"c","kind":"package","test":true}`} {
		if !strings.Contains(got, want) {
			t.Errorf("path lacks %s in %s", want, got)
		}
	}
}

// With --no-tests, a model loses what only test code makes: a package of test files, an external
// only tests use. A scan with --no-tests has neither.
func TestNoTestsDropsTestOnlyElements(t *testing.T) {
	const m = `{"edgeKinds": ["uses"], "nodes": [{"n": "m", "k": "module"},
 {"n": "a", "k": "package", "p": 0, "q": "a"}, {"n": "A.java", "k": "file", "p": 1, "path": "src/a/A.java"},
 {"n": "A", "k": "class", "p": 2, "q": "a.A"},
 {"n": "t", "k": "package", "p": 0, "q": "t"}, {"n": "T.java", "k": "file", "p": 4, "t": 1, "path": "test/t/T.java"},
 {"n": "T", "k": "class", "p": 5, "q": "t.T"},
 {"n": "External", "k": "ext-root"}, {"n": "junit", "k": "ext-package", "p": 7},
 {"n": "util", "k": "ext-package", "p": 7}],
"edges": [[6, 3, 0], [6, 8, 0], [3, 9, 0]]}`
	all := load(t, m, false)
	for _, s := range []string{"package:t", "ext:junit", "module:m", "ext:util"} {
		sel(t, all, s)
	}
	nt := load(t, m, true)
	for _, s := range []string{"package:t", "ext:junit", "type:t.T"} {
		if _, err := nt.Select(s); err == nil || !strings.Contains(err.Error(), "selects nothing") {
			t.Errorf("%s with --no-tests: %v", s, err)
		}
	}
	for _, s := range []string{"package:a", "ext:util", "module:m"} {
		sel(t, nt, s)
	}
}

// An element in a path is test only when every dependency of its hops is.
func TestPathTestElementOverTwoHops(t *testing.T) {
	const m = `{"edgeKinds": ["uses"], "nodes": [{"n": "m", "k": "module"},
 {"n": "a", "k": "package", "p": 0, "q": "a"}, {"n": "b", "k": "package", "p": 0, "q": "b"},
 {"n": "c", "k": "package", "p": 0, "q": "c"},
 {"n": "ATest.java", "k": "file", "p": 1, "t": 1, "path": "test/a/ATest.java"}, {"n": "ATest", "k": "class", "p": 4, "q": "a.ATest"},
 {"n": "B.java", "k": "file", "p": 2, "path": "src/b/B.java"}, {"n": "B", "k": "class", "p": 6, "q": "b.B"},
 {"n": "C.java", "k": "file", "p": 3, "path": "src/c/C.java"}, {"n": "C", "k": "class", "p": 8, "q": "c.C"}],
"edges": [[5, 7, 0], [7, 9, 0]]}`
	q := load(t, m, false)
	a := &Answer{Command: "path", Selectors: []string{"package:a", "package:c"}, Level: "package",
		Path: q.Path(sel(t, q, "package:a"), sel(t, q, "package:c"), "")}
	if got := q.Text(a); !strings.HasPrefix(got, "a (test) -> b\n") || !strings.Contains(got, "\nb -> c\n") {
		t.Errorf("text: %s", got)
	}
	got := jsonv.Write(q.JSON(nil, a))
	if strings.Count(got, `"kind":"package","test":true}`) != 1 || strings.Count(got, `"key":"P:m:b","q":"b","kind":"package","test":false`) != 2 {
		t.Errorf("json: %s", got)
	}
}

// Elements of b inside a's element do not hide a path to the others.
func TestPathPartlyInsideA(t *testing.T) {
	q := load(t, testModel, false)
	if got, want := hops(q, q.Path(sel(t, q, "package:a"), sel(t, q, "type:**"), "package")), []string{"a>b 0"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := hops(q, q.Path(sel(t, q, "package:a"), sel(t, q, "type:a.A"), "package")); got != nil {
		t.Errorf("b all inside a: got %q", got)
	}
}

// An element that is twice in a path is test only when all its dependencies there are.
func TestPathTestElementTwice(t *testing.T) {
	const m = `{"edgeKinds": ["uses"], "nodes": [{"n": "m", "k": "module"},
 {"n": "p", "k": "package", "p": 0, "q": "p"}, {"n": "PTest.java", "k": "file", "p": 1, "t": 1, "path": "test/p/PTest.java"},
 {"n": "XTest", "k": "class", "p": 2, "q": "p.XTest"}, {"n": "P.java", "k": "file", "p": 1, "path": "src/p/P.java"},
 {"n": "Z", "k": "class", "p": 4, "q": "p.Z"},
 {"n": "q", "k": "package", "p": 0, "q": "q"}, {"n": "Q.java", "k": "file", "p": 6, "path": "src/q/Q.java"},
 {"n": "Q", "k": "class", "p": 7, "q": "q.Q"},
 {"n": "r", "k": "package", "p": 0, "q": "r"}, {"n": "R.java", "k": "file", "p": 9, "path": "src/r/R.java"},
 {"n": "Y", "k": "class", "p": 10, "q": "r.Y"}],
"edges": [[3, 8, 0], [8, 5, 0], [5, 11, 0]]}`
	q := load(t, m, false)
	a := &Answer{Command: "path", Selectors: []string{"type:p.XTest", "type:r.Y"}, Level: "package",
		Path: q.Path(sel(t, q, "type:p.XTest"), sel(t, q, "type:r.Y"), "package")}
	got := q.Text(a)
	for _, want := range []string{"p -> q\n", "\nq -> p\n", "\np -> r\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("text lacks %q:\n%s", want, got)
		}
	}
}

// A file is named by its path, as in the report of check.
func TestJSONFileName(t *testing.T) {
	q := load(t, testModel, false)
	a := &Answer{Command: "dependencies", Selectors: []string{"type:a.A"}, Level: "file", Elements: q.Dependencies(sel(t, q, "type:a.A"), "file")}
	if got := jsonv.Write(q.JSON(nil, a)); !strings.Contains(got, `{"key":"F:m:src/b/B.java","q":"src/b/B.java","path":"src/b/B.java","kind":"file"`) {
		t.Errorf("file element: %s", got)
	}
}
