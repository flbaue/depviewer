// depviewer extractor for Go (spec/wiki/functional-requirements/FR-053-analyse-go.md and its children):
// the externals and download hints of imports that did not resolve (FR-109, FR-112).

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strconv"
	"strings"
)

// unresolved emits the external of a pkg.Name whose import did not resolve (FR-109, FR-112).
func (e *extractor) unresolved(m *module, sel *ast.SelectorExpr, info *types.Info, parents map[ast.Node]ast.Node, from func(token.Pos) owners) {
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
func (e *extractor) dotImported(m *module, x *ast.Ident, info *types.Info, parents map[ast.Node]ast.Node, from func(token.Pos) owners) {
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
func (e *extractor) missingImport(m *module, at ast.Expr, name, p string, parents map[ast.Node]ast.Node, from func(token.Pos) owners) {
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
	e.emitExt(from(at.Pos()).ids, p, name, kind, e.pos(at.Pos()).Line)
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
