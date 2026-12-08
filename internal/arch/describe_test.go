package arch

import (
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

func viewsOf(t *testing.T, text string) []*jsonv.Object {
	t.Helper()
	a, err := Load(writeTemp(t, "a.json", text))
	if err != nil {
		t.Fatal(err)
	}
	return a.Views
}

// TestDescribeFixture: the fixture's architecture file, as FR-082 asks for it.
func TestDescribeFixture(t *testing.T) {
	got := Describe("a.json", viewsOf(t, `{"views": [{"id": "layers", "name": "Layers", "groups": [
	  {"id": "app", "name": "Application", "match": ["package:com.example.app.**"]},
	  {"id": "core", "name": "Core"},
	  {"id": "svc", "name": "Service", "parent": "core", "match": ["package:com.example.service.**"]},
	  {"id": "dom", "name": "Domain", "parent": "core", "match": ["package:com.example.domain.**", "type:**Repository@interface"]},
	  {"id": "infra", "name": "Infrastructure", "match": ["path:**/infra/**"]}],
	  "assign": {"F:fixture:src/main/java/com/example/app/Main.java": "app"},
	  "rules": [{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"]},
	    {"id": "domain-pure", "kind": "allow-only", "from": "dom", "to": ["dom", "ext:java.**"], "severity": "error",
	     "description": "The domain only uses itself and the JDK."},
	    {"id": "no-pkg-cycles", "kind": "no-cycles", "level": "package"}]}]}`))
	want := `a.json, view layers (Layers)
Groups, with what puts code in them:
  app (Application): package:com.example.app.**, 1 element by hand
  core (Core)
    svc (Service): package:com.example.service.**
    dom (Domain): package:com.example.domain.**, type:**Repository@interface
  infra (Infrastructure): path:**/infra/**
Rules:
  layering (layers): app > infra > svc > dom, no layer may depend on a layer above it
  domain-pure (allow-only): dom may depend only on dom, ext:java.**. The domain only uses itself and the JDK.
  no-pkg-cycles (no-cycles): no cycle between packages
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// TestDescribeRules: every rule kind in words, with the options that differ from the defaults.
func TestDescribeRules(t *testing.T) {
	got := Describe("a.json", viewsOf(t, `{"views": [{"id": "v", "groups": [{"id": "a"}, {"id": "b"}, {"id": "c"}],
	  "rules": [{"id": "l", "kind": "layers", "order": ["a", "b"], "strict": true, "severity": "warning"},
	    {"id": "f", "kind": "forbid", "from": ["a", "b"], "to": "c", "tests": true},
	    {"id": "i", "kind": "independent", "groups": ["a", "b", "c"], "edgeKinds": ["call", "new"]},
	    {"id": "c1", "kind": "no-cycles", "level": "file", "within": "a", "description": "  Files of a.  "},
	    {"id": "c2", "kind": "no-cycles", "level": "type", "tests": false, "strict": false},
	    {"id": "u", "kind": "no-ungrouped"},
	    {"id": "u2", "kind": "no-ungrouped", "scope": "package:com.**", "description": " "}]}]}`))
	for _, line := range []string{
		"  l (layers, warning): a > b, no layer may depend on a layer above it or skip one\n",
		"  f (forbid, test code too): a, b must not depend on c\n",
		"  i (independent, only call, new): a, b, c must not depend on each other\n",
		"  c1 (no-cycles): no cycle between files inside a. Files of a.\n",
		"  c2 (no-cycles): no cycle between types\n",
		"  u (no-ungrouped): every element is in a group\n",
		"  u2 (no-ungrouped): every element in package:com.** is in a group\n",
		"  a\n  b\n  c\n",
	} {
		if !strings.Contains(got, line) {
			t.Errorf("lacks %q:\n%s", line, got)
		}
	}
}

// TestDescribeGroups: a missing parent and a parent loop make top-level groups, as in the viewer;
// a repeated id counts once; "" in assign is no group.
func TestDescribeGroups(t *testing.T) {
	got := Describe("a.json", viewsOf(t, `{"views": [{"id": "v", "name": "v", "groups": [
	  {"id": "x", "parent": "y"}, {"id": "y", "parent": "x"}, {"id": "lost", "parent": "nobody", "name": "Lost"},
	  {"id": "child", "parent": "x", "match": []}, {"id": "x", "name": "again"}, {"name": "no id"}, "not a group",
	  {"id": "same", "name": "same"}],
	  "assign": {"R:a": "lost", "R:b": "lost", "R:c": "", "R:d": "nope", "R:e": 1}}]}`))
	want := `a.json, view v
Groups, with what puts code in them:
  x
    child
  y
  lost (Lost): 2 elements by hand
  same
Rules: none
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// TestDescribeViews: several views, views without an id, groups or rules, and a file without views.
func TestDescribeViews(t *testing.T) {
	got := Describe("a.json", viewsOf(t, `{"views": [{"name": "First"}, {}, {"id": "v", "name": ""}]}`))
	want := `a.json, view 1 (First)
Groups: none
Rules: none

a.json, view 2
Groups: none
Rules: none

a.json, view v
Groups: none
Rules: none
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := Describe("a.json", nil); got != "a.json: no views\n" {
		t.Errorf("no views: %q", got)
	}
}
