// depviewer extractor for Go (spec/wiki/functional-requirements/FR-053-analyse-go.md and its children,
// spec/wiki/building-blocks/BB-017-go-extractor.md).
//
// Usage: extractor <request.json>
//   request: { "contract": 1, "language": "go", "toolchain": {"tool": "go", "version": "1.27.4", "path": "..."},
//              "options": {"tests": true, "trust": false},
//              "modules": [{"name": "example.com/shop", "root": "/abs/shop"}],
//              "files": [{"path": "main.go", "test": false, "module": "example.com/shop", "root": "/abs/shop"}] }
// Prints a depviewer fragment (spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md) to stdout;
// diagnostics go to stderr as "go: <module>: ...".
//
// References are resolved exactly with go/types through golang.org/x/tools/go/packages. Without
// --trust-project the load runs no code of the project (CON-014): GOTOOLCHAIN=local, CGO_ENABLED=0,
// GOPROXY=off, -mod=vendor or -mod=readonly on top of GOFLAGS (FR-109). The platform is linux/amd64
// unless the user set GOOS or GOARCH (FR-110).

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// span is the source range of a declaration with a node: an edge comes from the innermost one.
type span struct {
	start, end token.Pos
	id         string
	top        bool // a function, type or value spec: these never overlap, the others lie inside one
}

func (e *extractor) edgesOf(m *module, abs string, p *packages.Package, af *ast.File) {
	e.curFile = abs
	e.curAst = af
	e.curPkg = p
	info := p.TypesInfo
	fileID := e.fileID(m, abs)
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(af, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	spans := e.spans(af, info)
	sort.SliceStable(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	from := func(pos token.Pos) string { return innermost(spans, pos, fileID) }
	e.curFileID = fileID
	ast.Inspect(af, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			e.unresolved(m, x, info, parents, from)
		case *ast.Ident:
			e.identEdge(m, x, info, parents, from)
			e.dotImported(m, x, info, parents, from)
		}
		return true
	})
}

// spans are the ranges of the declarations of a file that have a node: functions and methods,
// types, named struct fields and interface methods (not embedded ones, whose edge is the extends
// edge of their type), and package-level variables and constants (FR-112).
func (e *extractor) spans(af *ast.File, info *types.Info) []span {
	var out []span
	top := false
	add := func(name *ast.Ident, start, end token.Pos) {
		if obj := info.Defs[name]; obj != nil {
			if id := e.declObj[e.objKey(obj)]; id != "" {
				out = append(out, span{start, end, id, top})
			}
		}
	}
	for _, decl := range af.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			top = true
			add(d.Name, d.Pos(), d.End())
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch sp := spec.(type) {
				case *ast.TypeSpec:
					top = true
					add(sp.Name, sp.Pos(), sp.End())
					top = false
					e.memberSpans(sp, add)
				case *ast.ValueSpec:
					for k, n := range sp.Names {
						if k == 0 { // the type and values without a name of their own
							top = true
							add(n, sp.Pos(), sp.End())
						}
						top = false
						if len(sp.Values) == len(sp.Names) {
							add(n, sp.Values[k].Pos(), sp.Values[k].End())
						}
					}
				}
			}
		}
	}
	return out
}

// innermost is the id of the innermost span that holds pos, or def. The spans are sorted by start:
// the search finds the last one that starts at or before pos, and the walk back stops at the first
// top-level span, as no span before it can hold pos. Of spans with the same start, the first wins.
func innermost(spans []span, pos token.Pos, def string) string {
	i := sort.Search(len(spans), func(i int) bool { return spans[i].start > pos }) - 1
	for ; i >= 0; i-- {
		if spans[i].end >= pos {
			for i > 0 && spans[i-1].start == spans[i].start && spans[i-1].end >= pos {
				i--
			}
			return spans[i].id
		}
		if spans[i].top {
			break
		}
	}
	return def
}

func (e *extractor) memberSpans(ts *ast.TypeSpec, add func(*ast.Ident, token.Pos, token.Pos)) {
	var fields *ast.FieldList
	switch t := ts.Type.(type) {
	case *ast.StructType:
		fields = t.Fields
	case *ast.InterfaceType:
		fields = t.Methods
	default:
		return
	}
	for _, f := range fields.List {
		for _, n := range f.Names {
			add(n, f.Pos(), f.End())
		}
	}
}

// identEdge emits the edge of one resolved identifier.
func (e *extractor) identEdge(m *module, ident *ast.Ident, info *types.Info, parents map[ast.Node]ast.Node, from func(token.Pos) string) {
	obj := info.Uses[ident]
	if obj == nil || obj.Pkg() == nil || !packageLevelOrMember(obj) {
		return // predeclared (int, error, any, len, nil), package names, locals, type parameters, labels
	}
	if v, ok := obj.(*types.Var); ok && v.IsField() && v.Embedded() {
		return // an embedded field's only edge is the extends edge of its struct (FR-111)
	}
	kind, target := kindOf(ident, obj, parents, info)
	if from(ident.Pos()) == e.curFileID {
		kind = "uses" // var _ I = T{}: a compile-time check, no call or creation at run time (FR-112)
	}
	line := e.pos(ident.Pos()).Line
	if owner := e.ourPkgs[pkgKey(m.group(), target.Pkg().Path())]; owner != nil || e.joined(m, target) {
		if id, ok := e.declObj[e.objKey(target)]; ok {
			e.addEdge(from(ident.Pos()), id, kind, line)
		}
		return // without a node: declared in a file that was skipped
	}
	// another package, or a module no go.work joins with this one: an external, as go build sees it
	if name := topLevelName(target, ident, parents, info); name != "" {
		e.emitExt(from(ident.Pos()), target.Pkg().Path(), name, kind, line)
	}
}

// joined tells whether an object is declared in a module that m's go.work lists although another
// go.work loaded it: go build resolves it through m's go.work, so the edge links (FR-053).
func (e *extractor) joined(m *module, obj types.Object) bool {
	if m.goWork == "" {
		return false
	}
	t := e.moduleOf(filepath.Dir(e.pos(obj.Pos()).Filename))
	// t must own the package: a skipped member below t's root, or the workspace's vendor/, is not t's
	return t != nil && t != m && e.ourPkgs[pkgKey(t.group(), obj.Pkg().Path())] == t &&
		goWorkUses(e.works[m.goWork], filepath.Dir(m.goWork), t.root)
}

// packageLevelOrMember tells whether an object can have a node: declared at package level, or a
// field or method. Local variables, constants and types, type parameters and labels cannot.
func packageLevelOrMember(obj types.Object) bool {
	switch o := obj.(type) {
	case *types.PkgName, *types.Builtin, *types.Label, *types.Nil:
		return false
	case *types.Var:
		if o.IsField() {
			return true
		}
	case *types.Func:
		return true
	}
	return obj.Parent() == obj.Pkg().Scope()
}

// kindOf decides the edge kind of an identifier from its AST context (FR-112).
func kindOf(ident *ast.Ident, obj types.Object, parents map[ast.Node]ast.Node, info *types.Info) (string, types.Object) {
	var expr ast.Node = ident
	if sel, ok := parents[ident].(*ast.SelectorExpr); ok && sel.Sel == ident {
		expr = sel
		if s := info.Selections[sel]; s != nil {
			obj = s.Obj() // a field, or a method on the type that declares it (promoted)
			if s.Kind() == types.FieldVal {
				return "access", obj // reading or writing a field
			}
		}
	}
	expr = climb(expr, parents) // through type arguments and pointers: List[int], *T
	switch pa := parents[expr].(type) {
	case *ast.CallExpr:
		if pa.Fun == expr {
			if _, ok := obj.(*types.Func); ok {
				return "call", obj // a call through an interface goes to the interface method
			}
			if _, ok := obj.(*types.Var); ok {
				return "access", obj // calling a function held in a variable reads the variable
			}
			return "uses", obj // a conversion, such as util.Celsius(2)
		}
		if fun, ok := pa.Fun.(*ast.Ident); ok && fun.Name == "new" && info.Uses[fun] == types.Universe.Lookup("new") {
			if _, isType := obj.(*types.TypeName); isType {
				return "new", obj // new(T); new(V) of Go 1.26 reads V
			}
		}
	case *ast.CompositeLit:
		if pa.Type == expr {
			return "new", obj // T{} and &T{}
		}
	case *ast.KeyValueExpr:
		if v, ok := obj.(*types.Var); ok && v.IsField() && pa.Key == expr {
			return "access", obj // a field written in a composite literal
		}
	case *ast.Field:
		if len(pa.Names) == 0 { // embedded, when the field sits in a struct or an interface (not a result)
			typ := parents[parents[pa]]
			if _, declared := parents[typ].(*ast.TypeSpec); !declared {
				break // an anonymous struct or interface: a use, not an extends of a declared type
			}
			switch typ.(type) {
			case *ast.StructType:
				return "extends", obj
			case *ast.InterfaceType:
				if _, iface := obj.Type().Underlying().(*types.Interface); iface {
					return "extends", obj // an embedded interface; another type is a constraint element
				}
			}
		}
	}
	switch obj.(type) {
	case *types.Var, *types.Const:
		return "access", obj // a package-level variable or constant
	}
	return "uses", obj // types in signatures, conversions, type arguments
}

// climb goes up from a type expression through its type arguments and a pointer.
func climb(expr ast.Node, parents map[ast.Node]ast.Node) ast.Node {
	for {
		switch pa := parents[expr].(type) {
		case *ast.IndexExpr:
			if pa.X != expr {
				return expr
			}
		case *ast.IndexListExpr:
			if pa.X != expr {
				return expr
			}
		case *ast.StarExpr, *ast.ParenExpr:
		default:
			return expr
		}
		expr = parents[expr]
	}
}

// topLevelName is the name an external carries: the object's own for a package-level object, its
// type's for a method or a field (FR-112), and "" for a member of an anonymous struct or interface,
// which has no top-level name (cpu.X86.HasAVX2: the edge to cpu.X86 is the one that counts).
func topLevelName(obj types.Object, ident *ast.Ident, parents map[ast.Node]ast.Node, info *types.Info) string {
	switch o := obj.(type) {
	case *types.Func:
		if sig, ok := o.Type().(*types.Signature); ok && sig.Recv() != nil {
			return namedOf(sig.Recv().Type())
		}
	case *types.Var:
		if o.IsField() {
			return fieldOwner(ident, parents, info)
		}
	}
	return obj.Name()
}

// fieldOwner is the name of the named struct type that declares a selected field or a field of a
// composite literal, "" when there is none.
func fieldOwner(ident *ast.Ident, parents map[ast.Node]ast.Node, info *types.Info) string {
	if sel, ok := parents[ident].(*ast.SelectorExpr); ok && info.Selections[sel] != nil {
		return declaringStruct(info.Selections[sel])
	}
	if kv, ok := parents[ident].(*ast.KeyValueExpr); ok {
		if lit, ok := parents[kv].(*ast.CompositeLit); ok {
			return namedOf(info.TypeOf(lit))
		}
	}
	return ""
}

// declaringStruct is the name of the struct type that declares the selected field, following
// embedded fields from the receiver.
func declaringStruct(sel *types.Selection) string {
	t := sel.Recv()
	idx := sel.Index()
	for _, i := range idx[:len(idx)-1] {
		st, ok := deref(t).Underlying().(*types.Struct)
		if !ok || i >= st.NumFields() {
			return ""
		}
		t = st.Field(i).Type()
	}
	return namedOf(t)
}

// deref is the type a pointer points to, also through an alias such as type P = *http.Request.
func deref(t types.Type) types.Type {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

func namedOf(t types.Type) string {
	if t == nil {
		return ""
	}
	switch n := types.Unalias(deref(t)).(type) {
	case *types.Named:
		return n.Obj().Name()
	}
	return ""
}

// unresolved emits the external of a pkg.Name whose import did not resolve (FR-109, FR-112).
func (e *extractor) unresolved(m *module, sel *ast.SelectorExpr, info *types.Info, parents map[ast.Node]ast.Node, from func(token.Pos) string) {
	if info.Uses[sel.Sel] != nil {
		return
	}
	x, ok := sel.X.(*ast.Ident)
	if !ok {
		return
	}
	if obj := info.Uses[x]; obj != nil {
		if _, pkg := obj.(*types.PkgName); !pkg {
			return // a variable, whose type may be from a missing module: its method is no package member
		}
	}
	if pn, ok := info.Uses[x].(*types.PkgName); ok && pn.Imported() != nil {
		if p := pn.Imported().Path(); e.ourPkgs[pkgKey(m.group(), p)] == nil && pn.Imported().Scope().Len() == 0 {
			e.missingImport(m, sel, sel.Sel.Name, p, parents, from) // go/types knows the import, such as k8s.io/api/core/v1 as v1
		}
		return // else the import resolved: a name it lacks is a type error, not a missing module
	}
	for _, imp := range e.curAst.Imports { // x is undefined: guess its import, such as other for .../other/v2
		p, _ := strconv.Unquote(imp.Path.Value)
		if (imp.Name != nil && imp.Name.Name == x.Name) || (imp.Name == nil && guessName(p, x.Name)) {
			e.missingImport(m, sel, sel.Sel.Name, p, parents, from)
			return
		}
	}
}

// dotImported emits the external of an undefined name that a dot import of a missing package
// brings, such as Foo with import . "example.com/missing/dot" (FR-109, FR-112).
func (e *extractor) dotImported(m *module, x *ast.Ident, info *types.Info, parents map[ast.Node]ast.Node, from func(token.Pos) string) {
	if x.Name == "_" || info.Uses[x] != nil {
		return
	}
	if _, def := info.Defs[x]; def {
		return // also the package clause's name and t of switch t := v.(type), whose object is nil
	}
	switch pa := parents[x].(type) {
	case *ast.SelectorExpr: // x.Name or pkg.x: unresolved handles them
		return
	case *ast.KeyValueExpr:
		if pa.Key == x {
			return
		}
	}
	var path string
	for _, imp := range e.curAst.Imports {
		if imp.Name == nil || imp.Name.Name != "." {
			continue
		}
		p, _ := strconv.Unquote(imp.Path.Value)
		if ip := e.curPkg.Imports[p]; ip == nil || ip.Types == nil || ip.Types.Scope().Len() == 0 {
			if path != "" {
				return // two missing dot imports: the name could come from either
			}
			path = p
		}
	}
	if path != "" {
		e.missingImport(m, x, x.Name, path, parents, from)
	}
}

// within tells whether an import path is the module path mod or below it.
func within(p, mod string) bool { return p == mod || strings.HasPrefix(p, mod+"/") }

// missingImport emits the external pkg.Name of an import that did not resolve, and the module's hint.
func (e *extractor) missingImport(m *module, at ast.Expr, name, p string, parents map[ast.Node]ast.Node, from func(token.Pos) string) {
	own := within(p, m.name) // no download brings a package of the module, but one of a module it requires
	for _, r := range m.requires {
		own = own && !within(p, r)
	}
	std := !strings.Contains(strings.Split(p, "/")[0], ".") // nor one of the standard library, such as fmt
	if !own && !std && !contains(m.missing, p) {
		m.missing = append(m.missing, p)
	}
	kind := "uses"
	if gp, ok := parents[at].(*ast.CallExpr); ok && gp.Fun == at {
		kind = "call"
	}
	e.emitExt(from(at.Pos()), p, name, kind, e.pos(at.Pos()).Line)
}

var (
	majorVersion = regexp.MustCompile(`^v[0-9]+$`)
	dotVersion   = regexp.MustCompile(`\.v[0-9]+$`)
)

// guessName tells whether name can be the package name of an import path that did not resolve, as
// Go names packages by convention: the last element, without a major version (foo/v2, yaml.v3) and
// without a go- prefix or -go suffix.
func guessName(importPath, name string) bool {
	elems := strings.Split(importPath, "/")
	last := elems[len(elems)-1]
	if majorVersion.MatchString(last) && len(elems) > 1 {
		last = elems[len(elems)-2]
	}
	last = dotVersion.ReplaceAllString(last, "")
	for _, c := range []string{last, strings.TrimPrefix(last, "go-"), strings.TrimSuffix(last, "-go")} {
		if c == name || strings.ReplaceAll(c, "-", "") == name {
			return true
		}
	}
	return false
}

func (e *extractor) emitExt(from, pkgPath, name, kind string, line int) {
	id := "ext:" + pkgPath + "#" + name
	if !e.extIDs[id] {
		e.extIDs[id] = true
		e.externals = append(e.externals, &fexternal{ID: id, Package: pkgPath, Name: name, Q: pkgPath + "." + name})
	}
	e.addEdge(from, id, kind, line)
}

func (e *extractor) addEdge(from, to, kind string, line int) {
	k := [3]string{from, to, kind}
	if ed, ok := e.edges[k]; ok {
		ed.Count++
		if line > 0 && !containsInt(ed.Lines, line) {
			ed.Lines = append(ed.Lines, line)
		}
		return
	}
	e.edges[k] = &fedge{From: from, To: to, Kind: kind, Count: 1, Lines: []int{line}}
}

func isRegular(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular()
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func containsInt(list []int, n int) bool {
	for _, x := range list {
		if x == n {
			return true
		}
	}
	return false
}
