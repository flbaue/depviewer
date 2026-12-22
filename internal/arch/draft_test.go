package arch

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// draftNodes are a model's nodes, each once.
type draftNodes struct {
	nodes []any
	at    map[string]int
}

func (n *draftNodes) add(id, parent string, node *jsonv.Object) {
	if _, ok := n.at[id]; ok {
		return
	}
	if parent != "" {
		node.Set("p", float64(n.at[parent]))
	}
	n.at[id] = len(n.nodes)
	n.nodes = append(n.nodes, node)
}

// file adds "<module>:<package> <file>" with what it lies in, "!" first for test code. A package that
// starts with "/" is one of folders.
func (n *draftNodes) file(text string) {
	name, test := strings.CutPrefix(text, "!")
	module, path, _ := strings.Cut(name, ":")
	n.add(module, "", jsonv.NewObject().Set("n", module).Set("k", "module"))
	pkg, file, ok := strings.Cut(path, " ")
	if !ok {
		pkg, file = "", path
	}
	sep := "."
	if strings.HasPrefix(pkg, "/") {
		sep, pkg = "/", pkg[1:]
	}
	parent := module
	for i, s := range strings.Split(pkg, sep) {
		if s == "" {
			break
		}
		q := strings.Join(strings.Split(pkg, sep)[:i+1], sep)
		node := jsonv.NewObject().Set("n", s).Set("k", "package").Set("q", q)
		if sep == "/" {
			node.Set("sep", sep)
		}
		n.add(module+":"+sep+q, parent, node)
		parent = module + ":" + sep + q
	}
	node := jsonv.NewObject().Set("n", file).Set("k", "file").Set("path", file)
	if test {
		node.Set("t", float64(1))
	}
	n.add(name, parent, node)
}

// draftModel is a model of files and of dependencies "a > b" between them.
func draftModel(t *testing.T, files, deps []string) *Graph {
	t.Helper()
	n := &draftNodes{at: map[string]int{}}
	for _, f := range files {
		n.file(f)
	}
	var edges []any
	for _, d := range deps {
		a, b, _ := strings.Cut(d, " > ")
		from, ok1 := n.at[a]
		to, ok2 := n.at[b]
		if !ok1 || !ok2 {
			t.Fatalf("no file of %q", d)
		}
		edges = append(edges, []any{float64(from), float64(to), float64(0), float64(1)})
	}
	return NewGraph(jsonv.NewObject().Set("nodes", n.nodes).Set("edges", edges))
}

// draftView is the draft's only view, read back from its text as check reads it.
func draftView(t *testing.T, d *Draft) *jsonv.Object {
	t.Helper()
	a, err := Load(writeTemp(t, "architecture.json", d.Text()))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Views) != 1 {
		t.Fatalf("%d views", len(a.Views))
	}
	return a.Views[0]
}

// groupLines are the groups as "id: match", nested ones as "parent/id: match".
func groupLines(view *jsonv.Object) []string {
	var out []string
	for _, g := range view.Get("groups").([]any) {
		o := g.(*jsonv.Object)
		id := Show(o.Get("id"))
		if o.Has("parent") {
			id = Show(o.Get("parent")) + "/" + id
		}
		var match []string
		l, _ := o.Get("match").([]any)
		for _, m := range l {
			match = append(match, m.(string))
		}
		out = append(out, strings.TrimSpace(id+": "+strings.Join(match, ", ")))
	}
	return out
}

func draftOrder(view *jsonv.Object) string {
	l := view.Get("rules").([]any)[0].(*jsonv.Object).Get("order").([]any)
	var ids []string
	for _, id := range l {
		ids = append(ids, id.(string))
	}
	return "[" + strings.Join(ids, ", ") + "]"
}

// noLayerViolation: the fresh draft has no overlap and no violation of its layers rule.
func noLayerViolation(t *testing.T, view *jsonv.Object, g *Graph) *Resolution {
	t.Helper()
	res := Resolve(view, g.Nodes)
	if len(res.Overlaps) > 0 {
		t.Errorf("overlaps: %v", res.Overlaps)
	}
	for _, v := range Check(view, g, res) {
		if v.Kind == "layers" {
			t.Errorf("the draft breaks its own layers: %s", v.Fingerprint)
		}
	}
	return res
}

func wantDraft(t *testing.T, g *Graph, groups []string, order string) (*Draft, *jsonv.Object) {
	t.Helper()
	d := NewDraft(g, nil)
	if d == nil {
		t.Fatal("no draft")
	}
	view := draftView(t, d)
	if got := groupLines(view); !reflect.DeepEqual(got, groups) {
		t.Errorf("groups %q, want %q", got, groups)
	}
	if got := draftOrder(view); got != order {
		t.Errorf("order %s, want %s", got, order)
	}
	noLayerViolation(t, view, g)
	return d, view
}

// TestDraftPackages: one module gets a group per package below the prefix all code shares, users
// first, ties by name, without tests and test-only packages (FR-085).
func TestDraftPackages(t *testing.T) {
	g := draftModel(t, []string{"m:com.ex.zeta Z", "m:com.ex.base.deep B", "m:com.ex.app A", "m:com.ex.mid M", "m:com.ex.alone L", "!m:com.ex.testkit T", "!m:com.ex.base.deep BT"},
		[]string{"m:com.ex.app A > m:com.ex.mid M", "m:com.ex.app A > m:com.ex.base.deep B", "m:com.ex.mid M > m:com.ex.base.deep B",
			"m:com.ex.zeta Z > m:com.ex.base.deep B", "m:com.ex.base.deep BT > m:com.ex.app A"})
	d, view := wantDraft(t, g, []string{"app: package:com.ex.app.**", "mid: package:com.ex.mid.**", "zeta: package:com.ex.zeta.**",
		"alone: package:com.ex.alone.**", "base: package:com.ex.base.**"}, `[app, mid, zeta, alone, base]`)
	if d.Groups != 5 || d.Per != "package" || d.Below != "com.ex" || d.Ungrouped != "" || len(d.Cycles) != 0 {
		t.Errorf("%+v", d)
	}
	wantRules := `[{"id":"layers","kind":"layers","order":["app","mid","zeta","alone","base"]},{"id":"no-cycles","kind":"no-cycles","level":"package"}]`
	if got := jsonv.Write(view.Get("rules")); got != wantRules {
		t.Errorf("rules: %s", got)
	}
	var colors []string
	for _, o := range view.Get("groups").([]any) {
		colors = append(colors, Show(o.(*jsonv.Object).Get("color")))
	}
	if !reflect.DeepEqual(colors, draftColors[:5]) {
		t.Errorf("colours: %v", colors)
	}
}

// TestDraftCycle: packages that depend on each other share a layer: a parent group in the order,
// with a subgroup each (FR-085).
func TestDraftCycle(t *testing.T) {
	g := draftModel(t, []string{"m:p.top T", "m:p.b B", "m:p.a A", "m:p.low L", "m:p.cycle C", "m:p.d D"},
		[]string{"m:p.top T > m:p.b B", "m:p.a A > m:p.b B", "m:p.b B > m:p.a A", "m:p.a A > m:p.low L", "m:p.cycle C > m:p.d D", "m:p.d D > m:p.cycle C"})
	d, view := wantDraft(t, g, []string{"top: package:p.top.**", "cycle-2:", "cycle-2/a: package:p.a.**", "cycle-2/b: package:p.b.**",
		"cycle-3:", "cycle-3/cycle: package:p.cycle.**", "cycle-3/d: package:p.d.**", "low: package:p.low.**"}, `[top, cycle-2, cycle-3, low]`)
	if !reflect.DeepEqual(d.Cycles, [][]string{{"a", "b"}, {"cycle", "d"}}) || d.Groups != 6 {
		t.Errorf("%+v", d)
	}
	if n := view.Get("groups").([]any)[1].(*jsonv.Object).Get("name"); n != "a, b" {
		t.Errorf("name %q", n)
	}
}

// TestDraftPrefix: where the shared prefix ends (FR-085).
func TestDraftPrefix(t *testing.T) {
	for _, c := range []struct {
		name             string
		files            []string
		groups           []string
		order            string
		below, ungrouped string
	}{
		{"code in the prefix", []string{"m:p Main", "m:p.a A", "m:p.b B"}, []string{"a: package:p.a.**", "b: package:p.b.**"}, `[a, b]`, "p", "p"},
		{"test code in the prefix", []string{"!m:p Main", "m:p.a A", "m:p.b B"}, []string{"a: package:p.a.**", "b: package:p.b.**"}, `[a, b]`, "p", ""},
		{"one package below code", []string{"m:p Main", "m:p.a A"}, []string{"a: package:p.a.**"}, `[a]`, "p", "p"},
		{"one package", []string{"m:p.q A"}, []string{"q: package:p.q.**"}, `[q]`, "p", ""},
		{"no shared prefix", []string{"m:org.x A", "m:com.y B"}, []string{"com: package:com.**", "org: package:org.**"}, `[com, org]`, "", ""},
		{"no package", []string{"m:Main"}, []string{"m: module:m"}, `[m]`, "", ""},
		{"no package beside one", []string{"m:Main", "m:p.a A"}, []string{"p: package:p.**"}, `[p]`, "", "m"},
		{"folders", []string{"m:/src/app a.ts", "m:/src/core b.ts"}, []string{"app: package:src/app/**", "core: package:src/core/**"}, `[app, core]`, "src", ""},
		{"a folder with @", []string{"m:/src/@app a.ts", "m:/src/core b.ts"}, []string{"@app: package:src/*app/**", "core: package:src/core/**"}, `[@app, core]`, "src", ""},
		{"a folder and a package", []string{"m:/app a.ts", "m:app.x B", "m:core C"}, []string{"app: package:app/**, package:app.**", "core: package:core.**"}, `[app, core]`, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, _ := wantDraft(t, draftModel(t, c.files, nil), c.groups, c.order)
			if d.Below != c.below || d.Ungrouped != c.ungrouped {
				t.Errorf("below %q, ungrouped %q", d.Below, d.Ungrouped)
			}
		})
	}
}

// TestDraftThroughPrefix: files directly in the prefix are in no group, but the dependencies through
// them count for the order, as in the viewer (FR-085).
func TestDraftThroughPrefix(t *testing.T) {
	files := []string{"m:p Hub", "m:p.base B", "m:p.web W"}
	d, _ := wantDraft(t, draftModel(t, files, []string{"m:p.web W > m:p Hub", "m:p Hub > m:p.base B"}),
		[]string{"web: package:p.web.**", "base: package:p.base.**"}, `[web, base]`)
	if d.Groups != 2 || d.Ungrouped != "p" || len(d.Cycles) != 0 {
		t.Errorf("%+v", d)
	}
	// Test code in the prefix does not count.
	wantDraft(t, draftModel(t, append(files[1:], "!m:p Hub"), []string{"m:p.web W > m:p Hub", "m:p Hub > m:p.base B"}),
		[]string{"base: package:p.base.**", "web: package:p.web.**"}, `[base, web]`)
	// A cycle through the file: its packages share a layer. One package in a cycle with the file does not need one.
	d, _ = wantDraft(t, draftModel(t, files, []string{"m:p Hub > m:p.base B", "m:p Hub > m:p.web W", "m:p.base B > m:p Hub", "m:p.web W > m:p.base B"}),
		[]string{"cycle:", "cycle/base: package:p.base.**", "cycle/web: package:p.web.**"}, `[cycle]`)
	if !reflect.DeepEqual(d.Cycles, [][]string{{"base", "web"}}) {
		t.Errorf("%+v", d)
	}
	d, _ = wantDraft(t, draftModel(t, files, []string{"m:p Hub > m:p.web W", "m:p.web W > m:p Hub", "m:p Hub > m:p.base B"}),
		[]string{"web: package:p.web.**", "base: package:p.base.**"}, `[web, base]`)
	if len(d.Cycles) != 0 {
		t.Errorf("%+v", d)
	}
}

// TestDraftModules: several modules get a group each. A name with "@" gets a pattern that selects
// it alone, else its key in assign (FR-085, FR-027).
func TestDraftModules(t *testing.T) {
	g := draftModel(t, []string{"@acme/core:/src c.ts", "@acme/app:/src a.ts", "!e2e:/src t.ts"}, []string{"@acme/app:/src a.ts > @acme/core:/src c.ts"})
	d, view := wantDraft(t, g, []string{"@acme/app: module:*acme/app", "@acme/core: module:*acme/core"}, `[@acme/app, @acme/core]`)
	if d.Per != "module" || view.Get("assign").(*jsonv.Object).Len() != 0 {
		t.Errorf("%+v %s", d, Show(view.Get("assign")))
	}
	g = draftModel(t, []string{"@acme/app:/src a.ts", "acme/app:/src b.ts"}, nil)
	_, view = wantDraft(t, g, []string{"@acme/app:", "acme/app: module:acme/app"}, `[@acme/app, acme/app]`)
	if got := Show(view.Get("assign").(*jsonv.Object).Get("R:@acme/app")); got != "@acme/app" {
		t.Errorf("assign: %q", got)
	}
	res := noLayerViolation(t, view, g)
	for i, name := range g.Module {
		if res.Group[i] != name {
			t.Errorf("%s is in %q", g.Q[i], res.Group[i])
		}
	}
}

// TestDraftLongCycle: a cycle of many packages is named by its size.
func TestDraftLongCycle(t *testing.T) {
	var files, deps []string
	for i := 0; i < 5; i++ {
		files = append(files, fmt.Sprintf("m:p.a%d A", i))
		deps = append(deps, fmt.Sprintf("m:p.a%d A > m:p.a%d A", i, (i+1)%5))
	}
	view := draftView(t, NewDraft(draftModel(t, files, deps), nil))
	if n := view.Get("groups").([]any)[0].(*jsonv.Object).Get("name"); n != "Cycle of 5" {
		t.Errorf("name %q", n)
	}
}

// TestDraftNothing: test code alone gives no draft.
func TestDraftNothing(t *testing.T) {
	if d := NewDraft(draftModel(t, []string{"!m:p T"}, nil), nil); d != nil {
		t.Errorf("%+v", d)
	}
}

// TestDraftExclude: the globs become the file's exclude list, which is left out without any (FR-116).
func TestDraftExclude(t *testing.T) {
	g := draftModel(t, []string{"m:p.q A"}, nil)
	a, err := Load(writeTemp(t, "a.json", NewDraft(g, []string{"**/gen", "x"}).Text()))
	if err != nil || !reflect.DeepEqual(a.Excludes(), []string{"**/gen", "x"}) {
		t.Errorf("%v %v", a, err)
	}
	if text := NewDraft(g, nil).Text(); strings.Contains(text, "exclude") || !strings.HasPrefix(text, "{\n  \"version\": 1,") || !strings.HasSuffix(text, "\n}\n") {
		t.Error(text)
	}
}

// TestDraftFixture: the model of the fixture gets the groups below com.example.
func TestDraftFixture(t *testing.T) {
	g := NewGraph(jsonv.NewObject().Set("nodes", nodesOf(t)).Set("edges", []any{}))
	d := NewDraft(g, nil)
	if d.Below != "com.example" || d.Groups != 5 {
		t.Errorf("%+v", d)
	}
}
