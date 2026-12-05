package arch

import (
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

const pathModel = `{"nodes":[
{"n":"m","k":"module"},
{"n":"index.ts","k":"file","p":0,"path":"index.ts"},
{"n":"index.ts","k":"file","p":0,"path":"a/index.ts"},
{"n":"Foo.java","k":"file","p":0,"path":"Foo.java"},
{"n":"Foo.java","k":"file","p":0,"path":"src/a/Foo.java"},
{"n":"Foo.java","k":"file","p":0,"path":"src/a/b/Foo.java"}
]}`

// TestPathSelectorsUseSlash: a path: selector separates segments with '/', also for '*' and '**/'.
func TestPathSelectorsUseSlash(t *testing.T) {
	nodes := parseModel(t, pathModel)
	expectSelect(t, nodes, []string{"path:src/*/Foo.java"}, "src/a/Foo.java")
	expectSelect(t, nodes, []string{"path:*.java"}, "Foo.java")
	expectSelect(t, nodes, []string{"path:**/index.ts"}, "index.ts", "a/index.ts")
	expectSelect(t, nodes, []string{"path:src/**"}, "src/a/Foo.java", "src/a/b/Foo.java")
}

// TestCompile: what a glob matches, also for the odd ones the spec does not name (FR-071: the Go
// core gives Go's result there, not the former Java core's).
func TestCompile(t *testing.T) {
	cases := []struct {
		glob    string
		sep     rune
		matches map[string]bool
	}{
		{"**.**", '.', map[string]bool{"": true, "a": true, "a.b": true}},
		{"a.**.**", '.', map[string]bool{"a.b": true, "a.b.c": true, "b.c": false}},
		{"**/**", '/', map[string]bool{"": true, "a/b": true}},
		{"a.***", '.', map[string]bool{"a.b": true, "a.b.c": true, "a": false}},
		{`com\E.x`, '.', map[string]bool{`com\E.x`: true, `com\Eyx`: false}},
		{"**.**.a", '.', map[string]bool{"a": true, "b.a": true, "b.c": false}},
		{".**", '.', map[string]bool{"": true, ".": true, ".a": true, "a": false}},
		{"a.**", '.', map[string]bool{"a": true, "a.b.c": true, "ab": false}},
		{"src/*/Foo.java", '/', map[string]bool{"src/a/Foo.java": true, "src/a/b/Foo.java": false, "src/a/FooXjava": false}},
		{"*\U0001F642*", '.', map[string]bool{"a\U0001F642b": true, "ab": false}},
		{"a**b", '.', map[string]bool{"a\nb": true, "a b": true}},
		{"a*b", '/', map[string]bool{"a\rb": true, "a/b": false}},
	}
	for _, c := range cases {
		re := compile(c.glob, c.sep)
		for s, want := range c.matches {
			if got := re.MatchString(s); got != want {
				t.Errorf("compile(%q, %q) on %q = %v, want %v", c.glob, c.sep, s, got, want)
			}
		}
	}
}

// TestResolveDoubleStarAfterDoubleStar: "**.**" selects every package and every type.
func TestResolveDoubleStarAfterDoubleStar(t *testing.T) {
	nodes := nodesOf(t)
	r := resolveView(t, viewJSON(`{"id": "all", "match": ["package:**.**", "type:com.**.**"]}`, ``), nodes)
	isGroup(t, r, nodes, "com.example.domain", "all")
}

func loadMsg(t *testing.T, path string) string {
	t.Helper()
	_, err := Load(path)
	if err == nil {
		return ""
	}
	inv, ok := err.(*Invalid)
	if !ok {
		t.Fatalf("Load(%s): %v is not Invalid", path, err)
	}
	return strings.TrimPrefix(inv.Msg, path+": ")
}

// TestLoadViewIDs: two view ids are the same when they are the same JSON value: numbers by value,
// objects whatever their key order, a number never the same as a string.
func TestLoadViewIDs(t *testing.T) {
	cases := map[string]bool{
		`{"views": [{"id": 1, "groups": []}, {"id": 2, "groups": []}]}`:   false,
		`{"views": [{"id": "1"}, {"id": 1}]}`:                             false,
		`{"views": [{"id": 10}, {"id": 12}]}`:                             false,
		`{"views": [{"id": true}, {"id": false}]}`:                        false,
		`{"views": [{"id": [1, "a"]}, {"id": ["1", "a"]}]}`:               false,
		`{"views": [{"id": "a"}, {"id": "a"}]}`:                           true,
		`{"views": [{"id": 1}, {"id": 1.0}]}`:                             true,
		`{"views": [{"id": 0}, {"id": -0}]}`:                              true,
		`{"views": [{"id": [1, "a"]}, {"id": [1, "a"]}]}`:                 true,
		`{"views": [{"id": {"a": 1, "b": 2}}, {"id": {"b": 2, "a": 1}}]}`: true,
	}
	for file, twice := range cases {
		if got := strings.HasSuffix(loadMsg(t, writeTemp(t, "ids.json", file)), "is used twice"); got != twice {
			t.Errorf("%s: used twice %v, want %v", file, got, twice)
		}
	}
}

// TestViolationsStayWithTheirView: a view whose id prints like the id of a checked view gets none of
// its violations.
func TestViolationsStayWithTheirView(t *testing.T) {
	a, err := Load(writeTemp(t, "ids.json", `{"views": [{"id": "1", "groups": [
{"id": "svc", "match": ["package:com.example.service.**"]}, {"id": "dom", "match": ["package:com.example.domain.**"]}],
"rules": [{"id": "r", "kind": "forbid", "from": "dom", "to": "svc"}]}, {"id": 1, "groups": []}]}`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := ResolvedViews(a, miniModel)
	if err != nil {
		t.Fatal(err)
	}
	views := parseModelObject(t, out).Get("views").([]any)
	if !views[0].(*jsonv.Object).Has("violations") || views[1].(*jsonv.Object).Has("violations") {
		t.Errorf("violations went to the wrong view: %s", out)
	}
}

// TestLoadChecksRuleKindFirst: an unknown kind is reported before the other fields.
func TestLoadChecksRuleKindFirst(t *testing.T) {
	file := `{"views": [{"id": "v", "rules": [{"id": "r", "kind": "layer", "severity": "high", "tests": 1, "edgeKinds": []}]}]}`
	want := `view "v": rule "r": unknown kind "layer" (layers, forbid, allow-only, independent, no-cycles or no-ungrouped)`
	if got := loadMsg(t, writeTemp(t, "rule.json", file)); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestLoadRejectsMalformedUTF8: a file that is not UTF-8 is not read, also where the bad bytes are in
// a name.
func TestLoadRejectsMalformedUTF8(t *testing.T) {
	for _, file := range []string{`{"views":[{"id":"L` + "\xf6" + `sung","groups":[]}]}`, `{"views":[]}` + "\xe2\x82"} {
		if got := loadMsg(t, writeTemp(t, "bad.json", file)); got != "cannot read (not UTF-8)" {
			t.Errorf("%q: got %q", file, got)
		}
	}
	if got := loadMsg(t, writeTemp(t, "good.json", `{"views":[{"id":"L`+"ö"+`sung","groups":[]}]}`)); got != "" {
		t.Errorf("UTF-8: got %q", got)
	}
}

// TestLoadReadErrors: a file that cannot be read gives the reason without repeating the file.
func TestLoadReadErrors(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"":                              "cannot read (no such file or directory)",
		dir:                             "cannot read (is a directory)",
		filepath.Join(dir, "none.json"): "cannot read (no such file or directory)",
	}
	for path, want := range cases {
		if got := loadMsg(t, path); got != want {
			t.Errorf("%q: got %q, want %q", path, got, want)
		}
	}
}

// TestFingerprints: the fingerprints of the former Java core on the mini model, since a baseline written by
// one core must work with the other (FR-074). A violation without a target or without both ends has
// them at -1.
func TestFingerprints(t *testing.T) {
	_, _, _, vs := rulesFixture(t)
	var got []string
	for _, v := range vs {
		got = append(got, v.Kind+" "+v.Fingerprint+" "+strconv.Itoa(v.From)+","+strconv.Itoa(v.To))
	}
	want := []string{
		"layers layers|layering|T:fixture:com.example.domain.Order#total()|T:fixture:com.example.service.PriceCalculator#gross(double) 24,31",
		"no-cycles layers|no-pkg-cycles|cycle:P:fixture:com.example.domain,P:fixture:com.example.service -1,-1",
		"no-ungrouped layers|all-grouped|P:fixture:com.example.app 3,-1",
		"no-ungrouped layers|all-grouped|P:fixture:com.example.infra 6,-1",
		"no-ungrouped layers|all-grouped|P:fixture:com.example.notify 7,-1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("violations:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestEdgeKindsWithoutAnalysis: a model without provenance still names its dependency kinds, so a
// rule with edgeKinds finds its edges.
func TestEdgeKindsWithoutAnalysis(t *testing.T) {
	m := parseModelObject(t, miniModel)
	m.Remove("analysis")
	g := NewGraph(m)
	a, err := Load(writeTemp(t, "forbid.json", `{"views": [{"id": "v", "groups": [
{"id": "svc", "match": ["package:com.example.service.**"]}, {"id": "dom", "match": ["package:com.example.domain.**"]}],
"rules": [{"id": "no-calls", "kind": "forbid", "from": "dom", "to": "svc", "edgeKinds": ["call"]}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	vs := Check(a.Views[0], g, Resolve(a.Views[0], nodesOf(t)))
	want := "v|no-calls|T:fixture:com.example.domain.Order#total()|T:fixture:com.example.service.PriceCalculator#gross(double)"
	if len(vs) != 1 || vs[0].Fingerprint != want {
		t.Errorf("violations without analysis: %+v, want one %s", vs, want)
	}
}
