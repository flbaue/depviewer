package arch

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// miniModel mirrors the structure of test/fixture's model (module > package segments > files >
// types > members, externals), trimmed to the nodes the selector and assignment checks name.
const miniModel = `{
"title":"fixture","generated":"2026-01-01 00:00","errors":0,
"analysis":[{"language":"java","modules":["fixture"],"tool":"javac","version":"21","source":"path","exact":true,"extractor":{"name":"e","version":"1"}},
{"language":"kotlin","modules":["fixture"],"tool":"depviewer-kotlin","version":"1","source":"path","exact":false,"extractor":{"name":"e","version":"1"}}],
"edgeKinds":["uses","extends","implements","call","new","access"],
"nodes":[
{"n":"fixture","k":"module"},
{"n":"com","k":"package","p":0,"q":"com"},
{"n":"example","k":"package","p":1,"q":"com.example"},
{"n":"app","k":"package","p":2,"q":"com.example.app"},
{"n":"domain","k":"package","p":2,"q":"com.example.domain"},
{"n":"event","k":"package","p":4,"q":"com.example.domain.event"},
{"n":"infra","k":"package","p":2,"q":"com.example.infra"},
{"n":"notify","k":"package","p":2,"q":"com.example.notify"},
{"n":"service","k":"package","p":2,"q":"com.example.service"},
{"n":"Main.java","k":"file","p":3,"l":1,"path":"src/main/java/com/example/app/Main.java"},
{"n":"Order.java","k":"file","p":4,"l":1,"path":"src/main/java/com/example/domain/Order.java"},
{"n":"Status.java","k":"file","p":4,"l":1,"path":"src/main/java/com/example/domain/Status.java"},
{"n":"InMemoryOrderRepository.java","k":"file","p":6,"l":1,"path":"src/main/java/com/example/infra/InMemoryOrderRepository.java"},
{"n":"OrderService.java","k":"file","p":8,"l":1,"path":"src/main/java/com/example/service/OrderService.java"},
{"n":"OrderTest.java","k":"file","p":4,"l":1,"path":"src/test/java/com/example/domain/OrderTest.java","t":1},
{"n":"Notifications.kt","k":"file","p":7,"l":1,"path":"src/main/kotlin/com/example/notify/Notifications.kt"},
{"n":"FormatTest.kt","k":"file","p":7,"l":1,"path":"src/test/kotlin/com/example/notify/FormatTest.kt","t":1},
{"n":"Order","k":"class","p":10,"q":"com.example.domain.Order","l":5},
{"n":"Line","k":"class","p":17,"q":"com.example.domain.Order.Line","l":40},
{"n":"amount","k":"field","p":18,"q":"com.example.domain.Order.Line.amount","l":41},
{"n":"OrderRepository","k":"interface","p":10,"q":"com.example.domain.OrderRepository","l":8},
{"n":"Status","k":"enum","p":11,"q":"com.example.domain.Status","l":3},
{"n":"NEW","k":"enumconst","p":21,"q":"com.example.domain.Status.NEW","l":4},
{"n":"Order(String)","k":"ctor","p":17,"q":"com.example.domain.Order.Order(String)","l":10},
{"n":"total()","k":"method","p":17,"q":"com.example.domain.Order.total()","l":25},
{"n":"customer","k":"field","p":17,"q":"com.example.domain.Order.customer","l":11},
{"n":"OrderTest","k":"class","p":14,"q":"com.example.domain.OrderTest","l":5},
{"n":"InMemoryOrderRepository","k":"class","p":12,"q":"com.example.infra.InMemoryOrderRepository","l":5},
{"n":"save(Order)","k":"method","p":27,"q":"com.example.infra.InMemoryOrderRepository.save(Order)","l":9},
{"n":"OrderService","k":"class","p":13,"q":"com.example.service.OrderService","l":5},
{"n":"PriceCalculator","k":"class","p":13,"q":"com.example.service.PriceCalculator","l":20},
{"n":"gross(double)","k":"method","p":30,"q":"com.example.service.PriceCalculator.gross(double)","l":22},
{"n":"Channel","k":"enum","p":15,"q":"com.example.notify.Channel","l":5},
{"n":"format(OrderEvent, Double)","k":"method","p":15,"q":"com.example.notify.NotificationsKt.format(OrderEvent, Double)","l":10},
{"n":"External","k":"ext-root"},
{"n":"java.util","k":"ext-package","p":33,"q":"java.util"},
{"n":"List","k":"ext-type","p":34,"q":"java.util.List"},
{"n":"ArrayList","k":"ext-type","p":34,"q":"java.util.ArrayList"},
{"n":"Collection","k":"ext-type","p":34,"q":"java.util.Collection"},
{"n":"function","k":"ext-package","p":34,"q":"java.util.function"},
{"n":"stream","k":"ext-package","p":34,"q":"java.util.stream"},
{"n":"kotlin","k":"ext-package","p":33,"q":"kotlin"},
{"n":"(unresolved)","k":"ext-package","p":33,"q":"(unresolved)"},
{"n":"?Test","k":"ext-type","p":41,"q":"?Test"}
],
"edges":[
[24,31,3,1,[25]],
[31,24,3,1,[12]],
[24,19,5,1,[26]],
[27,20,2,1,[6]],
[32,36,0,2,[3,4]]
]}`

func parseModel(t *testing.T, text string) []any {
	t.Helper()
	v, err := jsonv.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	nodes, ok := v.(*jsonv.Object).Get("nodes").([]any)
	if !ok {
		t.Fatal("no nodes")
	}
	return nodes
}

func nodesOf(t *testing.T) []any { return parseModel(t, miniModel) }

func loadView(t *testing.T, archJSON string) *jsonv.Object {
	t.Helper()
	v, err := jsonv.Parse(archJSON)
	if err != nil {
		t.Fatal(err)
	}
	views, _ := v.(*jsonv.Object).Get("views").([]any)
	return views[0].(*jsonv.Object)
}

// label names a node in a test's messages: files by path, everything else by full name.
func label(node any) string {
	o := node.(*jsonv.Object)
	if p, ok := o.Get("path").(string); ok {
		return p
	}
	return name(o)
}

func expectSelect(t *testing.T, nodes []any, match []string, want ...string) {
	t.Helper()
	var sels []Selector
	for _, s := range match {
		sel, err := Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		sels = append(sels, sel)
	}
	got := map[string]bool{}
	for i, sel := range selectNodes(sels, nodes, nil) {
		if sel {
			got[label(nodes[i])] = true
		}
	}
	exp := map[string]bool{}
	for _, w := range want {
		exp[w] = true
	}
	if !reflect.DeepEqual(got, exp) {
		t.Errorf("%v: expected %v, got %v", match, sortedKeysOf(exp), sortedKeysOf(got))
	}
}

func sortedKeysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestSelectors checks the selectors on a model with the shape of the fixture's (FR-027).
func TestSelectors(t *testing.T) {
	nodes := nodesOf(t)
	expectSelect(t, nodes, []string{"type:**Repository@interface"}, "com.example.domain.OrderRepository")
	expectSelect(t, nodes, []string{"type:**Repository"}, "com.example.domain.OrderRepository", "com.example.infra.InMemoryOrderRepository")
	expectSelect(t, nodes, []string{"package:com.example.domain.**"}, "com.example.domain", "com.example.domain.event")
	expectSelect(t, nodes, []string{"package:com.example.*"}, "com.example.app", "com.example.domain", "com.example.infra",
		"com.example.notify", "com.example.service")
	expectSelect(t, nodes, []string{"package:com.*"}, "com.example")
	expectSelect(t, nodes, []string{"type:com.example.domain.*"}, "com.example.domain.Order", "com.example.domain.OrderRepository",
		"com.example.domain.OrderTest", "com.example.domain.Status")
	expectSelect(t, nodes, []string{"type:**.Line"}, "com.example.domain.Order.Line")
	expectSelect(t, nodes, []string{"type:**@enum"}, "com.example.domain.Status", "com.example.notify.Channel")
	expectSelect(t, nodes, []string{"package:com.example.domain.**", "!package:com.example.domain.event"}, "com.example.domain")
	expectSelect(t, nodes, []string{"!package:com.example.domain", "package:com.example.domain"}, "com.example.domain")
	expectSelect(t, nodes, []string{"type:com.example.domain.Order*", "!type:**Test"}, "com.example.domain.Order", "com.example.domain.OrderRepository")
	expectSelect(t, nodes, []string{"module:fix*"}, "fixture")
	expectSelect(t, nodes, []string{"path:**/infra/**"}, "src/main/java/com/example/infra/InMemoryOrderRepository.java")
	expectSelect(t, nodes, []string{"path:src/test/**"}, "src/test/java/com/example/domain/OrderTest.java", "src/test/kotlin/com/example/notify/FormatTest.kt")
	expectSelect(t, nodes, []string{"ext:java.util.*"}, "java.util.ArrayList", "java.util.Collection", "java.util.List", "java.util.function", "java.util.stream")
	expectSelect(t, nodes, []string{"ext:kotlin"}, "kotlin")

	for _, bad := range []string{"thing:x", "type:", "type:X@banana", "nokind", "!"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("accepted invalid selector %q", bad)
		}
	}
}

// TestSelectorsAt: @ starts a type kind only in a type: selector, elsewhere it is part of the name (FR-027).
func TestSelectorsAt(t *testing.T) {
	nodes := parseModel(t, `{"nodes":[
{"n":"@acme/core","k":"module"},
{"n":"src/@app","k":"package","p":0,"q":"src/@app","sep":"/"},
{"n":"a.ts","k":"file","p":1,"path":"src/@app/a.ts"},
{"n":"b.ts","k":"file","p":1,"path":"src/@app/b.ts"},
{"n":"@acme/events","k":"ext-package","q":"@acme/events"}
],"edges":[]}`)
	expectSelect(t, nodes, []string{"module:@acme/core"}, "@acme/core")
	expectSelect(t, nodes, []string{"package:src/@app"}, "src/@app")
	expectSelect(t, nodes, []string{"path:src/@app/a.*"}, "src/@app/a.ts")
	expectSelect(t, nodes, []string{"ext:@acme/events"}, "@acme/events")
}

// TestSelectorsFolderPackages: folder-based packages use / as the separator.
func TestSelectorsFolderPackages(t *testing.T) {
	model := `{"nodes":[
{"n":"shop-web","k":"module"},
{"n":"src","k":"package","p":0,"q":"src","sep":"/"},
{"n":"__tests__","k":"package","p":1,"q":"src/__tests__","sep":"/"},
{"n":"features","k":"package","p":1,"q":"src/features","sep":"/"},
{"n":"payments","k":"package","p":3,"q":"src/features/payments","sep":"/"},
{"n":"model","k":"package","p":1,"q":"src/model","sep":"/"}
],"edges":[]}`
	nodes := parseModel(t, model)
	expectSelect(t, nodes, []string{"package:src/**", "!package:src/__tests__"}, "src", "src/features", "src/features/payments", "src/model")
	expectSelect(t, nodes, []string{"package:src/*"}, "src/__tests__", "src/features", "src/model")
	expectSelect(t, nodes, []string{"package:src.**"})
}

func resolveView(t *testing.T, archJSON string, nodes []any) *Resolution {
	t.Helper()
	return Resolve(loadView(t, archJSON), nodes)
}

func isGroup(t *testing.T, r *Resolution, nodes []any, lbl, want string) {
	t.Helper()
	for i, n := range nodes {
		if label(n) == lbl {
			if got := r.Group[i]; got != want {
				t.Errorf("%s: expected group %q, got %q", lbl, want, got)
			}
			return
		}
	}
	t.Errorf("no node %s", lbl)
}

func wantOverlaps(t *testing.T, r *Resolution, keys ...string) {
	t.Helper()
	var got []string
	for _, o := range r.Overlaps {
		got = append(got, o.Key)
	}
	if !reflect.DeepEqual(got, keys) {
		t.Errorf("overlaps: expected %v, got %v", keys, got)
	}
}

func viewJSON(groups, assign string) string {
	return `{"views": [{"id": "v", "name": "V", "groups": [` + groups + `], "assign": {` + assign + `}}]}`
}

// TestResolve checks the precedence of groups on a model with the shape of the fixture's (FR-028).
func TestResolve(t *testing.T) {
	nodes := nodesOf(t)
	arch := `{"views": [{"id": "layers", "name": "Layers", "groups": [
{"id": "app", "match": ["package:com.example.app.**"]},
{"id": "core"},
{"id": "svc", "parent": "core", "match": ["package:com.example.service.**"]},
{"id": "dom", "parent": "core", "match": ["package:com.example.domain.**", "type:**Repository@interface"]},
{"id": "infra", "match": ["path:**/infra/**"]}],
"assign": {"F:fixture:src/main/java/com/example/app/Main.java": "app"},
"rules": [{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"]}]}]}`

	// The architecture file as committed: patterns, one manual assignment, no overlap.
	r := resolveView(t, arch, nodes)
	wantOverlaps(t, r)
	isGroup(t, r, nodes, "com.example.domain.OrderRepository", "dom")
	isGroup(t, r, nodes, "com.example.domain.event", "dom")
	isGroup(t, r, nodes, "com.example.service.OrderService", "svc")
	isGroup(t, r, nodes, "src/main/java/com/example/infra/InMemoryOrderRepository.java", "infra")
	isGroup(t, r, nodes, "com.example.infra.InMemoryOrderRepository", "infra")
	isGroup(t, r, nodes, "com.example.infra", "")
	isGroup(t, r, nodes, "src/main/java/com/example/app/Main.java", "app")
	isGroup(t, r, nodes, "com.example.notify.NotificationsKt.format(OrderEvent, Double)", "")

	// FR-028 criterion: without @interface, dom and infra both select InMemoryOrderRepository.
	r = resolveView(t, strings.ReplaceAll(arch, "@interface", ""), nodes)
	wantOverlaps(t, r, "T:fixture:com.example.infra.InMemoryOrderRepository")
	isGroup(t, r, nodes, "com.example.infra.InMemoryOrderRepository", "dom")
	isGroup(t, r, nodes, "com.example.infra.InMemoryOrderRepository.save(Order)", "dom")
	isGroup(t, r, nodes, "src/main/java/com/example/infra/InMemoryOrderRepository.java", "infra")
	if len(r.Overlaps) != 1 || !reflect.DeepEqual(r.Overlaps[0].Groups, []string{"dom", "infra"}) {
		t.Errorf("overlap groups: %+v", r.Overlaps)
	}

	// 1. an assignment beats a pattern, 2. a pattern beats inheritance
	r = resolveView(t, viewJSON(`{"id": "dom", "match": ["package:com.example.domain.**"]}, {"id": "svc"}`,
		`"P:fixture:com.example.domain": "svc"`), nodes)
	isGroup(t, r, nodes, "com.example.domain", "svc")
	isGroup(t, r, nodes, "com.example.domain.Order", "svc")
	isGroup(t, r, nodes, "com.example.domain.event", "dom")
	wantOverlaps(t, r)

	// "" on an ancestor: explicitly ungrouped, overrides a pattern further up
	r = resolveView(t, viewJSON(`{"id": "all", "match": ["package:com.example"]}`, `"P:fixture:com.example.service": ""`), nodes)
	isGroup(t, r, nodes, "com.example.app", "all")
	isGroup(t, r, nodes, "com.example.service", "")
	isGroup(t, r, nodes, "com.example.service.OrderService", "")

	// T: assigns a type on its own; nested types and members move with it, the file keeps its group
	r = resolveView(t, viewJSON(`{"id": "dom", "match": ["package:com.example.domain.**"]}, {"id": "infra"}`,
		`"T:fixture:com.example.domain.Order": "infra"`), nodes)
	isGroup(t, r, nodes, "com.example.domain.Order", "infra")
	isGroup(t, r, nodes, "com.example.domain.Order.total()", "infra")
	isGroup(t, r, nodes, "com.example.domain.Order.Line", "infra")
	isGroup(t, r, nodes, "com.example.domain.Order.Line.amount", "infra")
	isGroup(t, r, nodes, "src/main/java/com/example/domain/Order.java", "dom")
	wantOverlaps(t, r)

	// Two groups select the same element: the first listed wins, one warning. An element a group
	// excludes with ! never gets that group by inheritance; it falls through to the next ancestor.
	r = resolveView(t, viewJSON(`{"id": "dom", "match": ["package:com.example.domain.**", "!path:**/Status.java"]}, {"id": "all", "match": ["package:com.example.**"]}`, ""), nodes)
	wantOverlaps(t, r, "P:fixture:com.example.domain", "P:fixture:com.example.domain.event")
	isGroup(t, r, nodes, "com.example.domain", "dom")
	isGroup(t, r, nodes, "src/main/java/com/example/domain/Order.java", "dom")
	isGroup(t, r, nodes, "src/main/java/com/example/domain/Status.java", "all")
	isGroup(t, r, nodes, "com.example.domain.Status", "all")
	r = resolveView(t, viewJSON(`{"id": "dom", "match": ["package:com.example.domain.**", "!path:**/Status.java"]}`, ""), nodes)
	isGroup(t, r, nodes, "src/main/java/com/example/domain/Status.java", "")
	isGroup(t, r, nodes, "com.example.domain.Status", "")

	// A pattern that overrides the inherited group of a group it is nested in is a refinement, not an overlap.
	nested := `{"id": "core", "match": ["package:com.example.domain"]}, {"id": "dom", "parent": "core", "match": ["type:**Repository@interface"]}`
	r = resolveView(t, viewJSON(nested, ""), nodes)
	isGroup(t, r, nodes, "com.example.domain.OrderRepository", "dom")
	wantOverlaps(t, r)
	r = resolveView(t, viewJSON(strings.Replace(nested, `, "parent": "core"`, "", 1), ""), nodes)
	wantOverlaps(t, r, "T:fixture:com.example.domain.OrderRepository")

	// externals have keys too
	r = resolveView(t, viewJSON(`{"id": "jdk", "match": ["ext:java.**"]}`, `"XT:java.util.List": ""`), nodes)
	isGroup(t, r, nodes, "java.util.ArrayList", "jdk")
	isGroup(t, r, nodes, "java.util.List", "")
}

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestLoadValidation ports the architecture-file cases of scripts/check.sh (FR-026).
func TestLoadValidation(t *testing.T) {
	cases := []struct{ file, want string }{
		{`{"version": 2, "views": []}`, "version 2 is not supported (this depviewer reads version 1)"},
		{`{"version": 1.5, "views": []}`, "\"version\" must be a whole number"},
		{`{"version": "1", "views": []}`, "\"version\" must be a whole number"},
		{`{"views": {"a": 1}}`, "\"views\" must be an array"},
		{`{"views": [1]}`, "every view must be an object"},
		{`{"views": [{"id": "v", "groups": [{"id": "g"}, {"id": ""}]}]}`, "a group id must not be empty"},
		{`{"views": [{"id": "v", "groups": [{"id": "", "match": ["package:a"]}]}]}`, "a group id must not be empty"},
		{`{"views": [{"id": "a"}, {"id": "a"}]}`, "view id \"a\" is used twice"},
		{`{"views": [{"id": "a", "groups": [{"id": "g", "match": ["package:com.**", "klass:Foo"]}]}]}`, "group \"g\": unknown selector kind \"klass\" in \"klass:Foo\" (module, package, path, type or ext)"},
		{`{"views": [{"id": "a", "groups": [{"id": "g", "match": "package:com.**"}]}]}`, "group \"g\": \"match\" must be an array of strings"},
		{`{"views": [{"id": "a", "groups": [{"id": "g", "match": ["package:com.**", 5]}]}]}`, "group \"g\": \"match\" must be an array of strings"},
		{`{"views": [{"id": "a", "rules": [{"kind": "layers"}]}]}`, "view \"a\": rule 1: \"id\" is required"},
		{`{"views": [{"rules": [{"id": "x", "kind": "layers", "order": ["app"]}]}]}`, "view \"null\": a view with rules needs an id, which must not contain \"|\""},
		{`{"views": [{"id": "a|b", "rules": [{"id": "x", "kind": "no-cycles", "level": "package"}]}]}`, "view \"a|b\": a view with rules needs an id, which must not contain \"|\""},
		{`{"views": [{"id": "a", "rules": [{"id": "x|y", "kind": "no-cycles", "level": "package"}]}]}`, "rule \"x|y\": the id must not contain \"|\""},
		{`{"views": [{"id": "a", "rules": [{"id": "x", "kind": "sideways"}]}]}`, "rule \"x\": unknown kind \"sideways\" (layers, forbid, allow-only, independent, no-cycles or no-ungrouped)"},
		{`{"views": [{"id": "a", "groups": [{"id": "g"}], "rules": [{"id": "x", "kind": "layers", "order": ["nope"]}]}]}`, "rule \"x\": unknown group \"nope\""},
		{`{"views": [{"id": "a", "rules": [{"id": "x", "kind": "forbid", "from": "app", "to": "dom", "edgeKinds": []}]}]}`, "rule \"x\": \"edgeKinds\" needs at least 1 entry"},
		{`{"views": [{"id": "a", "rules": [{"id": "x", "kind": "forbid", "from": "app", "to": "dom", "edgeKinds": ["magic"]}]}]}`, "rule \"x\": unknown dependency kind \"magic\" in \"edgeKinds\" (uses, extends, implements, call, new, access)"},
		{`{"views": [{"id": "a", "rules": [{"id": "x", "kind": "no-cycles", "level": "module"}]}]}`, "rule \"x\": \"level\" must be package, file or type"},
		{`{"views": [{"id": "a", "rules": [{"id": "x", "kind": "no-ungrouped", "scope": 5}]}]}`, "rule \"x\": \"scope\" must be a selector"},
		{`{"views": [{"id": "a", "rules": [{"id": "x", "kind": "no-ungrouped", "scope": "klass:x"}]}]}`, "rule \"x\": unknown selector kind \"klass\" in \"klass:x\" (module, package, path, type or ext)"},
		{`{"views": [{"id": "a", "groups": [{"id": "app"}, {"id": "b"}], "rules": [{"id": "x", "kind": "layers", "order": ["app"]}, {"id": "x", "kind": "forbid", "from": "app", "to": "b"}]}]}`, "rule \"x\": the id is used twice in this view"},
		{`{"views": [{"id": "a", "rules": [{"id": "x", "kind": "layers", "order": ["app"], "severity": "fatal"}]}]}`, "rule \"x\": \"severity\" must be error or warning"},
		{`{"views": [{"id": "a", "rules": [{"id": "x", "kind": "no-cycles", "level": "package", "tests": "yes"}]}]}`, "rule \"x\": \"tests\" must be true or false"},
		{`{"views": [{"id": "a", "rules": [{"id": "x", "kind": "forbid", "from": 5, "to": "dom"}]}]}`, "rule \"x\": \"from\" must be a string or an array of strings"},
		{`{"views": [{"id": "a", "groups": [{"id": "g"}], "rules": [{"id": "x", "kind": "independent", "groups": ["g"]}]}]}`, "rule \"x\": \"groups\" needs at least 2 entries"},
	}
	for _, c := range cases {
		_, err := Load(writeTemp(t, "a.json", c.file))
		inv, ok := err.(*Invalid)
		if !ok || !strings.Contains(inv.Msg, c.want) {
			t.Errorf("%s: got %v, want ...%s", c.file, err, c.want)
		}
	}
	if _, err := Load(filepath.Join(t.TempDir(), "none.json")); err == nil || !strings.Contains(err.Error(), "cannot read (") {
		t.Errorf("missing file: %v", err)
	}
	// A valid file with unknown fields loads and keeps them on export.
	a, err := Load(writeTemp(t, "ok.json", `{"version": 1, "future": {"x": 1}, "views": [{"id": "a", "name": "A", "groups": [], "assign": {}, "match": [], "rules": [], "later": true}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Views) != 1 || a.HasRules() || len(a.ViewsWithPatterns()) != 0 {
		t.Errorf("loaded: %+v", a)
	}
}

const rulesArchJSON = `{"version": 1, "current": "layers", "views": [{"id": "layers", "name": "Layers", "groups": [
{"id": "svc", "match": ["package:com.example.service.**"]},
{"id": "dom", "match": ["package:com.example.domain.**"]}],
"rules": [
{"id": "layering", "kind": "layers", "order": ["svc", "dom"]},
{"id": "no-pkg-cycles", "kind": "no-cycles", "level": "package"},
{"id": "all-grouped", "kind": "no-ungrouped"}
]}]}`

func rulesFixture(t *testing.T) (*Architecture, *Graph, *Resolution, []*Violation) {
	t.Helper()
	a, err := Load(writeTemp(t, "arch.json", rulesArchJSON))
	if err != nil {
		t.Fatal(err)
	}
	nodes := nodesOf(t)
	g := NewGraph(parseModelObject(t, miniModel))
	res := Resolve(a.Views[0], nodes)
	return a, g, res, Check(a.Views[0], g, res)
}

// TestRules checks the rule evaluation on the mini model (FR-029 to FR-034).
func TestRules(t *testing.T) {
	_, _, _, vs := rulesFixture(t)
	var kinds []string
	for _, v := range vs {
		kinds = append(kinds, v.Kind+":"+v.Rule)
		if v.Fingerprint == "" {
			t.Errorf("no fingerprint: %+v", v)
		}
	}
	sort.Strings(kinds)
	want := []string{"layers:layering", "no-cycles:no-pkg-cycles",
		"no-ungrouped:all-grouped", "no-ungrouped:all-grouped", "no-ungrouped:all-grouped"} // app, infra, notify
	if !reflect.DeepEqual(kinds, want) {
		t.Errorf("violations: got %v, want %v", kinds, want)
	}
	// dom -> svc is upward in [svc, dom]: one layering violation.
	checkLayering(t, vs)
}

func checkLayering(t *testing.T, vs []*Violation) {
	t.Helper()
	for _, v := range vs {
		if v.Rule == "layering" && (v.From != 24 || v.To != 31 || len(v.Refs) != 1 || v.Refs[0].Kind != "call" || !v.Exact) {
			t.Errorf("layering violation: %+v refs %+v", v, v.Refs)
		}
	}
}

// TestEmbed checks the embedded views on the mini model (FR-041, FR-042).
func TestEmbed(t *testing.T) {
	a, g, _, vs := rulesFixture(t)
	embedded := Embed(a.Root, nodesOf(t), map[string][]*Violation{"layers": vs}, g)
	wantEmbed := `{"version":1,"current":"layers","views":[{"id":"layers","name":"Layers","groups":[{"id":"svc","match":["package:com.example.service.**"]},{"id":"dom","match":["package:com.example.domain.**"]}],"rules":[{"id":"layering","kind":"layers","order":["svc","dom"]},{"id":"no-pkg-cycles","kind":"no-cycles","level":"package"},{"id":"all-grouped","kind":"no-ungrouped"}],"matched":{"P:fixture:com.example.domain":"dom","P:fixture:com.example.domain.event":"dom","P:fixture:com.example.service":"svc"},"violations":[{"rule":"layering","severity":"error","exact":true,"kind":"layers","edges":[[24,31]]},{"rule":"no-pkg-cycles","severity":"error","exact":true,"kind":"no-cycles","edges":[[24,31],[31,24]]},{"rule":"all-grouped","severity":"error","exact":true,"kind":"no-ungrouped","keys":["P:fixture:com.example.app"]},{"rule":"all-grouped","severity":"error","exact":true,"kind":"no-ungrouped","keys":["P:fixture:com.example.infra"]},{"rule":"all-grouped","severity":"error","exact":true,"kind":"no-ungrouped","keys":["P:fixture:com.example.notify"]}]}]}`
	if embedded != wantEmbed {
		t.Errorf("embed =\n%s\nwant\n%s", embedded, wantEmbed)
	}
	// What an input view already holds in matched, violations and excluded goes, as in Java's
	// Report.embed, and the other keys keep their order.
	stale := strings.Replace(rulesArchJSON, `"name": "Layers",`, `"matched": {"R:x": "dom"}, "name": "Layers", "violations": [1], "excluded": {"R:x": ["svc"]},`, 1)
	a, err := Load(writeTemp(t, "stale.json", stale))
	if err != nil {
		t.Fatal(err)
	}
	if embedded = Embed(a.Root, nodesOf(t), map[string][]*Violation{"layers": vs}, g); embedded != wantEmbed {
		t.Errorf("embed with stale keys =\n%s\nwant\n%s", embedded, wantEmbed)
	}
}

func parseModelObject(t *testing.T, text string) *jsonv.Object {
	t.Helper()
	v, err := jsonv.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return v.(*jsonv.Object)
}

// TestResolvedViews checks the full --views path: parse, resolve, check, embed.
func TestResolvedViews(t *testing.T) {
	archJSON := `{"views": [{"id": "v", "groups": [{"id": "g", "match": ["package:com.example.**"]}], "assign": {}}]}`
	a, err := Load(writeTemp(t, "a.json", archJSON))
	if err != nil {
		t.Fatal(err)
	}
	out, err := ResolvedViews(a, miniModel)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"matched":{"P:fixture:com.example":"g"`) {
		t.Errorf("resolved views = %s", out)
	}
}

// TestLanguage: the language of a source file, as the provenance names it, so a rule takes exact
// from the right entry.
func TestLanguage(t *testing.T) {
	for path, want := range map[string]string{"A.java": "java", "a.kt": "kotlin", "a.dart": "dart", "a.ts": "typescript", "cart/cart.go": "go"} {
		if got := language(path); got != want {
			t.Errorf("language(%s) = %q", path, got)
		}
	}
}
