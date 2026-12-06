package query

import (
	"github.com/flbaue/depviewer/internal/jsonv"
	"reflect"
	"strings"
	"testing"
)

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
