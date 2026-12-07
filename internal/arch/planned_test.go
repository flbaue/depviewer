package arch

import (
	"reflect"
	"strings"
	"testing"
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
