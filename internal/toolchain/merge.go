package toolchain

import (
	"cmp"
	"slices"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
)

// Invalid says why a fragment cannot be merged, or "": its lists must hold objects, an edge's lines numbers.
func Invalid(frag *jsonv.Object) string {
	for _, name := range []string{"packages", "nodes", "externals", "edges", "skipped", "causes"} {
		if !frag.Has(name) {
			continue
		}
		list, ok := frag.Get(name).([]any)
		if !ok {
			return `"` + name + `" is not a list`
		}
		if bad := invalidList(name, list); bad != "" {
			return bad
		}
	}
	return ""
}

func invalidList(name string, list []any) string {
	for _, o := range list {
		m, ok := o.(*jsonv.Object)
		if !ok {
			return `"` + name + `" holds ` + jsonv.Write(o)
		}
		if name == "edges" && m.Get("lines") != nil && !numbers(m.Get("lines")) {
			return `an edge's "lines" are not numbers`
		}
	}
	return ""
}

func numbers(v any) bool {
	l, ok := v.([]any)
	return ok && !slices.ContainsFunc(l, func(x any) bool { return !jsonv.IsNumber(x) })
}

// list returns a fragment's list of objects; Invalid has checked them.
func list(frag *jsonv.Object, name string) []*jsonv.Object {
	l, _ := frag.Get(name).([]any)
	out := make([]*jsonv.Object, len(l))
	for i, o := range l {
		out[i] = o.(*jsonv.Object)
	}
	return out
}

// merger merges one fragment: ids maps the fragment's ids (Key of Str) to model nodes.
type merger struct {
	t       *Toolchain
	module  string
	dotted  bool
	prefix  string
	ids     map[string]int
	dropped map[string]bool
}

// merge adds a fragment's packages, nodes, externals and edges to the model.
func (t *Toolchain) merge(module string, frag *jsonv.Object) {
	t.Errors += errorsOf(frag)
	// Packages are '/' paths (folders) unless the fragment says '.', as for Java and Kotlin.
	g := &merger{t: t, module: module, dotted: frag.Get("packageSep") == ".", prefix: "L:" + t.Language + ":" + module + ":",
		ids: map[string]int{}, dropped: map[string]bool{}}
	for _, p := range list(frag, "packages") { // optional: their order in the model
		g.pkg(p)
	}
	for _, n := range list(frag, "nodes") {
		g.node(n)
	}
	for _, x := range list(frag, "externals") {
		g.external(x)
	}
	missing := 0
	for _, e := range list(frag, "edges") {
		if !g.edge(e) {
			missing++
		}
	}
	if len(g.dropped) > 0 || missing > 0 {
		t.printf("%s: warning: %d node(s) and %d dependencies of %s had unknown references and were dropped\n",
			t.Label, len(g.dropped), missing, module)
	}
}

// mergeSkipped adds the modules the extractor left out itself, an optional list (CC-002),
// with the causes the extractor names for them. It names the language when the module has another one that it scanned.
func (t *Toolchain) mergeSkipped(frag *jsonv.Object, found []reported) {
	for _, s := range list(frag, "skipped") {
		m, ok1 := jsonv.Str(s.Get("module")).(string)
		why, ok2 := jsonv.Str(s.Get("reason")).(string)
		if ok1 && ok2 {
			var causes []any
			lang := str(s, "language")
			for _, c := range found {
				if c.module == m && (lang == "" || c.language == lang) {
					causes = append(causes, reportedCause(c, m))
				}
			}
			if causes == nil {
				causes = []any{newCause("other-errors", m, nil, "")}
			}
			t.skippedIn(m, cmp.Or(lang, t.Language), why, causes...)
		}
	}
}

// pkg creates a package of a "packages" entry or a node of kind package.
func (g *merger) pkg(p *jsonv.Object) {
	m, ok1 := jsonv.Str(p.Get("module")).(string)
	pkg, ok2 := jsonv.Str(p.Get("package")).(string)
	if ok1 && ok2 {
		g.packageOf(m, pkg)
	}
}

func (g *merger) packageOf(module, pkg string) int {
	if g.dotted {
		return g.t.model.PackageNode(module, pkg)
	}
	return g.t.model.FolderPackage(module, pkg)
}

func (g *merger) node(n *jsonv.Object) {
	id, kind := jsonv.Str(n.Get("id")), jsonv.Str(n.Get("kind"))
	switch {
	case kind == "package": // optional: creates a package at this place in the model's order
		g.pkg(n)
	case id == nil || kind == nil:
	case kind == "file":
		g.file(id.(string), n)
	default:
		g.member(id.(string), kind.(string), n)
	}
}

func (g *merger) file(id string, n *jsonv.Object) {
	path, _ := jsonv.Str(n.Get("path")).(string)
	if path == "" {
		g.dropped[id] = true
		return
	}
	pkg, _ := jsonv.Str(n.Get("package")).(string) // absent or null: the module's root
	module := g.module                             // multi-module runs name each file's module
	if n.Get("module") != nil {
		module = jsonv.Show(n.Get("module"))
	}
	f := g.t.model.Node("F:"+module+":"+path, path[strings.LastIndex(path, "/")+1:], "file", g.packageOf(module, pkg))
	f.Path = path
	f.Lang = g.language(n, path)
	f.Test = n.Get("test") == true
	f.Line = 1
	f.Loc = jsonv.Int(n.Get("loc"))
	g.ids[jsonv.Key(id)] = f.Idx
}

// language is the language of a file: the one the fragment names, else the one its name says.
func (g *merger) language(n *jsonv.Object, path string) string {
	if l, _ := n.Get("lang").(string); l != "" {
		return l
	}
	if l := model.LanguageOf(path); l != "" {
		return l
	}
	return g.t.Language
}

func (g *merger) member(id, kind string, n *jsonv.Object) {
	parent, ok := g.ids[jsonv.Key(jsonv.Str(n.Get("parent")))]
	if !ok || n.Get("name") == nil {
		g.dropped[id] = true
		return
	}
	x := g.t.model.Node(g.prefix+id, jsonv.Show(n.Get("name")), kind, parent)
	x.Q = id
	if n.Has("q") {
		x.Q = jsonv.Str(n.Get("q"))
	}
	x.Line = jsonv.Int(n.Get("line"))
	x.Loc = jsonv.Int(n.Get("loc"))
	x.Vis = jsonv.Str(n.Get("vis"))
	x.Static = n.Get("static") == true
	x.Test = g.t.model.Nodes[parent].Test
	g.ids[jsonv.Key(id)] = x.Idx
}

func (g *merger) external(x *jsonv.Object) {
	pkg, ok1 := jsonv.Str(x.Get("package")).(string)
	name, ok2 := jsonv.Str(x.Get("name")).(string)
	if !ok1 || !ok2 {
		return
	}
	q := pkg + "." + name
	if x.Get("q") != nil {
		q = jsonv.Show(x.Get("q"))
	}
	g.ids[jsonv.Key(jsonv.Str(x.Get("id")))] = g.t.model.External(pkg, q, name, jsonv.Str(x.Get("kind")), g.t.ecosystem())
}

// edge adds an edge; false if an end or its kind is unknown.
func (g *merger) edge(e *jsonv.Object) bool {
	from, ok1 := g.ids[jsonv.Key(jsonv.Str(e.Get("from")))]
	to, ok2 := g.ids[jsonv.Key(jsonv.Str(e.Get("to")))]
	kind := kindIndex(jsonv.Str(e.Get("kind")))
	if !ok1 || !ok2 || kind < 0 {
		return false
	}
	lines, ok := e.Get("lines").([]any)
	if !ok {
		g.t.model.AddEdge(from, to, kind, jsonv.Int(e.Get("line")))
		return true
	}
	// aggregated: the count and lines of several references
	ls := make([]int, len(lines))
	for i, l := range lines {
		ls[i] = jsonv.Int(l)
	}
	count := len(ls)
	if e.Has("count") {
		count = jsonv.Int(e.Get("count"))
	}
	g.t.model.AddEdges(from, to, kind, max(1, count), ls)
	return true
}

func kindIndex(kind any) int {
	for i, k := range model.EdgeKinds {
		if k == kind {
			return i
		}
	}
	return -1
}
