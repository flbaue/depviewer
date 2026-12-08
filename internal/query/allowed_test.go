package query

import (
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// allowedView groups the test model's packages in layers a > b > c. The model has a -> b -> c -> a.
const allowedView = `{"id": "v", "groups": [{"id": "ga", "match": ["package:a.**"]}, {"id": "gb", "match": ["package:b"]},
  {"id": "gc", "match": ["package:c"]}],
  "rules": [{"id": "layering", "kind": "layers", "order": ["ga", "gb", "gc"]},
    {"id": "no-lists", "kind": "forbid", "from": "gb", "to": "ext:java.util.**", "severity": "warning", "edgeKinds": ["call"]},
    {"id": "cycles", "kind": "no-cycles", "level": "package"}]}`

func allowed(t *testing.T, a, b string, noTests bool) (*Query, *Answer) {
	t.Helper()
	q := load(t, testModel, noTests)
	v, err := jsonv.Parse(allowedView)
	if err != nil {
		t.Fatal(err)
	}
	sa, sb := sel(t, q, a), sel(t, q, b)
	ans := &Answer{Command: "allowed", Selectors: []string{a, b}, Level: PathLevel(sa, sb),
		Breaches: q.Allowed([]*jsonv.Object{v.(*jsonv.Object)}, sa, sb)}
	return q, ans
}

func TestAllowedText(t *testing.T) {
	for _, c := range []struct{ a, b, want string }{
		{"package:c", "package:a", "not allowed: package:c -> package:a\n" +
			"  layering (layers, view v): gc -> ga\n" +
			"  cycles (no-cycles, view v): closes a cycle of a, a.sub, b, c\n"}, // a and a.sub depend on each other
		{"package:b", "ext:java.util", "not allowed: package:b -> ext:java.util\n" +
			"  no-lists (forbid, warning, only call, view v): gb -> (external)\n"},
		{"package:a", "ext:java.util", "allowed: package:a -> ext:java.util breaks no rule\n"},
		{"type:a.A", "path:src/a/A.java", "allowed: type:a.A -> path:src/a/A.java breaks no rule\n"}, // one group, one package
		{"type:a.sub.S", "type:a.A", "not allowed: type:a.sub.S -> type:a.A\n" + // one group, but a cycle
			"  cycles (no-cycles, view v): closes a cycle of a, a.sub, b, c\n"},
	} {
		q, ans := allowed(t, c.a, c.b, false)
		if got := q.Text(ans); got != c.want {
			t.Errorf("%s -> %s:\n got %q\nwant %q", c.a, c.b, got, c.want)
		}
		if ans.Empty() {
			t.Errorf("%s -> %s: either answer of allowed is an answer", c.a, c.b)
		}
	}
}

func TestAllowedJSON(t *testing.T) {
	q, ans := allowed(t, "package:c", "package:a", false)
	got := jsonv.Write(q.JSON(nil, ans))
	for _, s := range []string{
		`"command":"allowed","selectors":["package:c","package:a"],"level":"package","allowed":false,"rules":[`,
		`{"view":"v","rule":"layering","kind":"layers","severity":"error","groups":[{"from":"gc","to":"ga"}]}`,
		`{"view":"v","rule":"cycles","kind":"no-cycles","severity":"error","members":[{"key":"P:m:a","q":"a","kind":"package","test":false},`,
	} {
		if !strings.Contains(got, s) {
			t.Errorf("lacks %s:\n%s", s, got)
		}
	}
	q, ans = allowed(t, "package:b", "ext:java.util", false)
	if got := jsonv.Write(q.JSON(nil, ans)); !strings.Contains(got, `"severity":"warning","edgeKinds":["call"],"groups":[{"from":"gb","to":"(external)"}]`) {
		t.Errorf("a warning with dependency kinds: %s", got)
	}
	q, ans = allowed(t, "package:a", "ext:java.util", false)
	if got := jsonv.Write(q.JSON(nil, ans)); !strings.HasSuffix(got, `"allowed":true,"rules":[]}`) {
		t.Errorf("allowed: %s", got)
	}
}

// A rule without tests: true does not look at test code, and --no-tests drops it from the model.
func TestAllowedTestCode(t *testing.T) {
	q, ans := allowed(t, "path:test/b/BTest.java", "package:a", false)
	if len(ans.Breaches) != 0 {
		t.Errorf("BTest -> a is test code: %s", q.Text(ans))
	}
	if _, err := load(t, testModel, true).Select("path:test/b/BTest.java"); err == nil {
		t.Error("--no-tests drops BTest.java")
	}
}

// No views with rules: no rule to break, and an empty list, not null, in the JSON.
func TestAllowedNoViews(t *testing.T) {
	q := load(t, testModel, false)
	if got := q.Allowed(nil, sel(t, q, "package:a"), sel(t, q, "package:b")); got == nil || len(got) != 0 {
		t.Errorf("%v", got)
	}
}
