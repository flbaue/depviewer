package arch

import (
	"math/rand/v2"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// The fixture ports of test/checks/SelectorCheck.java, AssignCheck.java and DecideCheck.java
// (spec FR-073). scripts/check.sh runs them with the scanned fixture models in the environment;
// without it they skip, so a plain `go test ./...` stays hermetic.

func nodesFromFile(t *testing.T, path string) []any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return parseModel(t, jsonv.Decode(data))
}

func modelObjectFromFile(t *testing.T, path string) *jsonv.Object {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return parseModelObject(t, jsonv.Decode(data))
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestSelectorCheckFixture is the Go port of SelectorCheck: Usage DEPVIEWER_MODEL=<fixture.json>
// [DEPVIEWER_MODEL_TS=<fixture-ts.json>] go test -run TestSelectorCheckFixture.
func TestSelectorCheckFixture(t *testing.T) {
	model, tsModel := os.Getenv("DEPVIEWER_MODEL"), os.Getenv("DEPVIEWER_MODEL_TS")
	if model == "" && tsModel == "" {
		t.Skip("DEPVIEWER_MODEL/DEPVIEWER_MODEL_TS not set")
	}
	if model != "" {
		jvm := nodesFromFile(t, model)
		expectSelect(t, jvm, []string{"type:**Repository@interface"}, "com.example.domain.OrderRepository")
		expectSelect(t, jvm, []string{"type:**Repository"}, "com.example.domain.OrderRepository", "com.example.infra.InMemoryOrderRepository")
		expectSelect(t, jvm, []string{"package:com.example.domain.**"}, "com.example.domain", "com.example.domain.event")
		expectSelect(t, jvm, []string{"package:com.example.*"}, "com.example.app", "com.example.domain", "com.example.infra",
			"com.example.notify", "com.example.service")
		expectSelect(t, jvm, []string{"package:com.*"}, "com.example")
		expectSelect(t, jvm, []string{"type:com.example.domain.*"}, "com.example.domain.Order", "com.example.domain.OrderRepository",
			"com.example.domain.OrderTest", "com.example.domain.Status")
		expectSelect(t, jvm, []string{"type:**.Line"}, "com.example.domain.Order.Line")
		expectSelect(t, jvm, []string{"type:**@enum"}, "com.example.domain.Status", "com.example.notify.Channel")
		expectSelect(t, jvm, []string{"package:com.example.domain.**", "!package:com.example.domain.event"}, "com.example.domain")
		expectSelect(t, jvm, []string{"!package:com.example.domain", "package:com.example.domain"}, "com.example.domain")
		expectSelect(t, jvm, []string{"type:com.example.domain.Order*", "!type:**Test"}, "com.example.domain.Order", "com.example.domain.OrderRepository")
		expectSelect(t, jvm, []string{"module:fix*"}, "fixture")
		expectSelect(t, jvm, []string{"path:**/infra/**"}, "src/main/java/com/example/infra/InMemoryOrderRepository.java")
		expectSelect(t, jvm, []string{"path:src/test/**"}, "src/test/java/com/example/domain/OrderTest.java", "src/test/kotlin/com/example/notify/FormatTest.kt")
		expectSelect(t, jvm, []string{"ext:java.util.*"}, "java.util.ArrayList", "java.util.Collection", "java.util.List", "java.util.function", "java.util.stream")
		expectSelect(t, jvm, []string{"ext:kotlin"}, "kotlin")
	}
	if tsModel != "" {
		nodes := nodesFromFile(t, tsModel)
		expectSelect(t, nodes, []string{"package:src/**", "!package:src/__tests__"}, "src", "src/features", "src/features/payments", "src/model", "src/services", "src/util")
		expectSelect(t, nodes, []string{"package:src/*"}, "src/__tests__", "src/features", "src/model", "src/services", "src/util")
		expectSelect(t, nodes, []string{"package:src.**"})
	}
}

// TestAssignCheckFixture is the Go port of AssignCheck: Usage DEPVIEWER_MODEL=<fixture.json>
// DEPVIEWER_ARCH=<fixture-architecture.json> go test -run TestAssignCheckFixture.
func TestAssignCheckFixture(t *testing.T) {
	model, archPath := os.Getenv("DEPVIEWER_MODEL"), os.Getenv("DEPVIEWER_ARCH")
	if model == "" || archPath == "" {
		t.Skip("DEPVIEWER_MODEL/DEPVIEWER_ARCH not set")
	}
	nodes := nodesFromFile(t, model)
	arch := readFile(t, archPath)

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

	r = resolveView(t, strings.ReplaceAll(arch, "@interface", ""), nodes)
	wantOverlaps(t, r, "T:fixture:com.example.infra.InMemoryOrderRepository")
	isGroup(t, r, nodes, "com.example.infra.InMemoryOrderRepository", "dom")
	isGroup(t, r, nodes, "com.example.infra.InMemoryOrderRepository.save(Order)", "dom")
	isGroup(t, r, nodes, "src/main/java/com/example/infra/InMemoryOrderRepository.java", "infra")
	if len(r.Overlaps) != 1 || strings.Join(r.Overlaps[0].Groups, ",") != "dom,infra" {
		t.Errorf("overlap groups: %+v", r.Overlaps)
	}
}

// TestAssignCheckFixturePrecedence ports the rest of AssignCheck, lines 43 to 92: the precedence of
// assignments, patterns and inheritance, "" on an ancestor, T: assignments, ! exclusions, nested
// groups and externals, on the scanned fixture. Usage as TestAssignCheckFixture.
func TestAssignCheckFixturePrecedence(t *testing.T) {
	model := os.Getenv("DEPVIEWER_MODEL")
	if model == "" || os.Getenv("DEPVIEWER_ARCH") == "" {
		t.Skip("DEPVIEWER_MODEL/DEPVIEWER_ARCH not set")
	}
	nodes := nodesFromFile(t, model)
	// 1. an assignment beats a pattern, 2. a pattern beats inheritance
	r := resolveView(t, viewJSON(`{"id": "dom", "match": ["package:com.example.domain.**"]}, {"id": "svc"}`, `"P:fixture:com.example.domain": "svc"`), nodes)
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
	r = resolveView(t, viewJSON(`{"id": "dom", "match": ["package:com.example.domain.**"]}, {"id": "infra"}`, `"T:fixture:com.example.domain.Order": "infra"`), nodes)
	for _, l := range []string{"com.example.domain.Order", "com.example.domain.Order.total()", "com.example.domain.Order.Line", "com.example.domain.Order.Line.amount"} {
		isGroup(t, r, nodes, l, "infra")
	}
	isGroup(t, r, nodes, "src/main/java/com/example/domain/Order.java", "dom")
	wantOverlaps(t, r)
	assignExclusions(t, nodes)
}

// assignExclusions is the rest of AssignCheck: ! exclusions, nested groups and externals.
func assignExclusions(t *testing.T, nodes []any) {
	t.Helper()
	// Two groups select the same element: the first listed wins, one warning. An element a group
	// excludes with ! never gets that group by inheritance; it falls through to the next ancestor.
	dom := `{"id": "dom", "match": ["package:com.example.domain.**", "!path:**/Status.java"]}`
	r := resolveView(t, viewJSON(dom+`, {"id": "all", "match": ["package:com.example.**"]}`, ``), nodes)
	wantOverlaps(t, r, "P:fixture:com.example.domain", "P:fixture:com.example.domain.event")
	isGroup(t, r, nodes, "com.example.domain", "dom")
	isGroup(t, r, nodes, "src/main/java/com/example/domain/Order.java", "dom")
	isGroup(t, r, nodes, "src/main/java/com/example/domain/Status.java", "all")
	isGroup(t, r, nodes, "com.example.domain.Status", "all")
	r = resolveView(t, viewJSON(dom, ``), nodes)
	isGroup(t, r, nodes, "src/main/java/com/example/domain/Status.java", "")
	isGroup(t, r, nodes, "com.example.domain.Status", "")
	// A pattern that overrides the inherited group of a group it is nested in is a refinement, not an overlap.
	nested := `{"id": "core", "match": ["package:com.example.domain"]}, {"id": "dom", "parent": "core", "match": ["type:**Repository@interface"]}`
	r = resolveView(t, viewJSON(nested, ``), nodes)
	isGroup(t, r, nodes, "com.example.domain.OrderRepository", "dom")
	wantOverlaps(t, r)
	r = resolveView(t, viewJSON(strings.Replace(nested, `, "parent": "core"`, ``, 1), ``), nodes)
	wantOverlaps(t, r, "T:fixture:com.example.domain.OrderRepository")
	// externals have keys too
	r = resolveView(t, viewJSON(`{"id": "jdk", "match": ["ext:java.**"]}`, `"XT:java.util.List": ""`), nodes)
	isGroup(t, r, nodes, "java.util.ArrayList", "jdk")
	isGroup(t, r, nodes, "java.util.List", "")
}

var lastSlash = regexp.MustCompile(`.*/`)

// TestDecideCases is the Go port of DecideCheck: it writes the random views that
// test/checks/viewer_decide.mjs reads. Usage: DEPVIEWER_DECIDE_MODEL=<model.json>
// DEPVIEWER_DECIDE_OUT=<cases.json> [DEPVIEWER_DECIDE_CASES=300] [DEPVIEWER_DECIDE_SEED=1]
// go test -run TestDecideCases. Its views are its own: the Java DecideCheck draws others.
func TestDecideCases(t *testing.T) {
	modelPath, out := os.Getenv("DEPVIEWER_DECIDE_MODEL"), os.Getenv("DEPVIEWER_DECIDE_OUT")
	if modelPath == "" || out == "" {
		t.Skip("DEPVIEWER_DECIDE_MODEL/DEPVIEWER_DECIDE_OUT not set")
	}
	cases := 300
	if s := os.Getenv("DEPVIEWER_DECIDE_CASES"); s != "" {
		cases, _ = strconv.Atoi(s)
	}
	seed := uint64(1)
	if s := os.Getenv("DEPVIEWER_DECIDE_SEED"); s != "" {
		seed, _ = strconv.ParseUint(s, 10, 64)
	}
	model := modelObjectFromFile(t, modelPath)
	nodes, _ := model.Get("nodes").([]any)
	g := NewGraph(model)
	rnd := rand.New(rand.NewPCG(seed, 0))
	selectors, keys := decideSelectors(g)

	var all []any
	for c := 0; c < cases; c++ {
		all = append(all, decideCase(t, g, nodes, rnd, selectors, keys))
	}
	if err := os.WriteFile(out, []byte(jsonv.Write(all)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestJavaDecideCases resolves the random views the Java DecideCheck wrote and expects the view and the
// groups the Java core gave, as data (spec FR-073): their selectors hold no odd input. Usage:
// DEPVIEWER_DECIDE_MODEL=<model.json> DEPVIEWER_DECIDE_JAVA=<cases.json> go test -run TestJavaDecideCases.
func TestJavaDecideCases(t *testing.T) {
	modelPath, in := os.Getenv("DEPVIEWER_DECIDE_MODEL"), os.Getenv("DEPVIEWER_DECIDE_JAVA")
	if modelPath == "" || in == "" {
		t.Skip("DEPVIEWER_DECIDE_MODEL/DEPVIEWER_DECIDE_JAVA not set")
	}
	model := modelObjectFromFile(t, modelPath)
	nodes, _ := model.Get("nodes").([]any)
	g := NewGraph(model)
	parsed, err := jsonv.Parse(readFile(t, in))
	if err != nil {
		t.Fatal(err)
	}
	cases, _ := parsed.([]any)
	if len(cases) == 0 {
		t.Fatalf("%s holds no cases", in)
	}
	for i, c := range cases {
		java := c.(*jsonv.Object)
		view, expected := goDecide(t, g, nodes, java.Get("view"))
		if valueKey(view) != valueKey(java.Get("view")) || valueKey(expected) != valueKey(java.Get("expected")) {
			t.Fatalf("case %d: Go\n%s\n%s\nJava\n%s\n%s", i, jsonv.Write(view), jsonv.Write(expected),
				jsonv.Write(java.Get("view")), jsonv.Write(java.Get("expected")))
		}
	}
}

// goDecide is the embedded view and the groups the Go core gives for a view the Java core embedded.
func goDecide(t *testing.T, g *Graph, nodes []any, javaView any) (any, *jsonv.Object) {
	t.Helper()
	parsed, err := jsonv.Parse(jsonv.Write(javaView))
	if err != nil {
		t.Fatal(err)
	}
	view := parsed.(*jsonv.Object)
	view.Remove("matched")
	view.Remove("excluded")
	root := jsonv.NewObject()
	root.Set("views", []any{view})
	embedded, err := jsonv.Parse(Embed(root, nodes, map[string][]*Violation{}, g))
	if err != nil {
		t.Fatal(err)
	}
	return embedded.(*jsonv.Object).Get("views").([]any)[0], expectedGroups(g, Resolve(view, nodes).Group)
}

var viewerKinds = map[string]bool{"module": true, "package": true, "file": true, "ext-root": true, "ext-package": true, "ext-type": true}

// decideSelectors is what the random views can name: the model's own modules, packages, files and externals.
func decideSelectors(g *Graph) (selectors, keys []string) {
	for i := 0; i < g.N; i++ {
		k := g.Kind[i]
		if !viewerKinds[k] {
			continue
		}
		keys = append(keys, g.Key[i])
		nm := g.Q[i]
		switch k {
		case "module":
			selectors = append(selectors, "module:"+nm)
		case "package":
			selectors = append(selectors, "package:"+nm, "package:"+nm+".**")
		case "file":
			p := g.Path(i)
			selectors = append(selectors, "path:"+p, "path:**/"+lastSlash.ReplaceAllString(p, ""))
		case "ext-package":
			if !strings.HasPrefix(nm, "?") {
				selectors = append(selectors, "ext:"+nm+".**")
			}
		}
	}
	return selectors, keys
}

// decideCase builds one random view, with the view the viewer gets embedded and the group Resolve gives.
func decideCase(t *testing.T, g *Graph, nodes []any, rnd *rand.Rand, selectors, keys []string) any {
	t.Helper()
	groupCount := 2 + rnd.IntN(4)
	view := jsonv.NewObject()
	view.Set("id", "v")
	view.Set("name", "V")
	view.Set("groups", randomGroups(rnd, groupCount, selectors))
	view.Set("assign", randomAssign(rnd, groupCount, keys))
	root := jsonv.NewObject()
	root.Set("views", []any{view})
	embedded, err := jsonv.Parse(Embed(root, nodes, map[string][]*Violation{}, g))
	if err != nil {
		t.Fatal(err)
	}
	one := jsonv.NewObject()
	one.Set("view", embedded.(*jsonv.Object).Get("views").([]any)[0])
	one.Set("expected", expectedGroups(g, Resolve(view, nodes).Group))
	return one
}

func randomGroups(rnd *rand.Rand, groupCount int, selectors []string) []any {
	var groups []any
	for gi := 0; gi < groupCount; gi++ {
		gr := jsonv.NewObject()
		gr.Set("id", "g"+strconv.Itoa(gi))
		gr.Set("name", "G"+strconv.Itoa(gi))
		gr.Set("color", "#577590")
		if rnd.IntN(3) == 0 { // loops included
			gr.Set("parent", "g"+strconv.Itoa(rnd.IntN(groupCount)))
		}
		if match := randomMatch(rnd, selectors); len(match) > 0 {
			gr.Set("match", match)
		}
		groups = append(groups, gr)
	}
	return groups
}

func randomMatch(rnd *rand.Rand, selectors []string) []any {
	var match []any
	for s := rnd.IntN(4); s > 0; s-- {
		pre := ""
		if rnd.IntN(3) == 0 {
			pre = "!"
		}
		match = append(match, pre+selectors[rnd.IntN(len(selectors))])
	}
	return match
}

func randomAssign(rnd *rand.Rand, groupCount int, keys []string) *jsonv.Object {
	assign := jsonv.NewObject()
	for a := rnd.IntN(6); a > 0; a-- {
		r := rnd.IntN(6)
		assign.Set(keys[rnd.IntN(len(keys))], assignValue(r, rnd, groupCount))
	}
	return assign
}

func expectedGroups(g *Graph, group []string) *jsonv.Object {
	expected := jsonv.NewObject()
	for i := 0; i < g.N; i++ {
		if !viewerKinds[g.Kind[i]] {
			continue
		}
		var gv any
		if group[i] != "" {
			gv = group[i]
		}
		expected.Set(g.Key[i], gv)
	}
	return expected
}

func assignValue(r int, rnd *rand.Rand, groupCount int) string {
	switch r {
	case 0:
		return ""
	case 1:
		return "ghost"
	}
	return "g" + strconv.Itoa(rnd.IntN(groupCount))
}
