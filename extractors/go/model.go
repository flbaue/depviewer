// depviewer extractor for Go (spec/wiki/functional-requirements/FR-053-analyse-go.md and its children,
// spec/wiki/building-blocks/BB-017-go-extractor.md).
//
// Usage: extractor <request.json>
//   request: { "contract": 1, "language": "go", "toolchain": {"tool": "go", "version": "1.27.4", "path": "..."},
//              "options": {"tests": true, "trust": false},
//              "modules": [{"name": "example.com/shop", "root": "/abs/shop"}],
//              "files": [{"path": "main.go", "test": false, "module": "example.com/shop", "root": "/abs/shop"}] }
// (model.go part: the nodes of a fragment) (spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md) to stdout;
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
	"path"
	"path/filepath"
	"strconv"

	"golang.org/x/tools/go/packages"
)

func (e *extractor) fileID(m *module, abs string) string {
	rel, _ := filepath.Rel(m.root, abs)
	return m.key + ":" + filepath.ToSlash(rel)
}

func (e *extractor) fileNode(m *module, abs string, af *ast.File) {
	rel, _ := filepath.Rel(m.root, abs)
	rel = filepath.ToSlash(rel)
	dir := path.Dir(rel)
	if dir == "." {
		dir = ""
	}
	test := false
	for _, f := range m.files {
		if f.Path == rel {
			test = f.Test
		}
	}
	e.nodes = append(e.nodes, &fnode{ID: e.fileID(m, abs), Kind: "file", Path: rel, Package: dir,
		Module: m.name, Loc: e.pos(af.End()).Line, Test: test})
}

// addNode appends a node and remembers the object it declares. The key is the package-qualified
// name, not the object pointer: each module's load creates its own instances of a shared package.
func (e *extractor) addNode(id, kind, name, parent, q, vis string, pos, end token.Pos, obj types.Object) {
	line := e.pos(pos).Line
	e.nodes = append(e.nodes, &fnode{ID: id, Kind: kind, Name: name, Parent: parent, Q: q, Vis: vis,
		Line: line, Loc: e.pos(end).Line - line + 1})
	if !isNil(obj) && e.objKey(obj) != "" {
		e.declObj[e.objKey(obj)] = id
		e.objFile[e.objKey(obj)] = e.curFile
	}
}

// isNil tells whether an object is missing, also as a typed nil: info.Defs[x].(*types.Func) of an
// ident the type checker skipped, such as one in a file whose package clause differs from the
// others in its folder (FR-110: such a file never fails the module).
func isNil(o types.Object) bool {
	switch v := o.(type) {
	case nil:
		return true
	case *types.Func:
		return v == nil
	case *types.TypeName:
		return v == nil
	case *types.Var:
		return v == nil
	}
	return false
}

// objKey identifies an object by its package and the place it is declared, so that two fields
// of the same name in two structs, or a type parameter and a package-level type of the same name,
// never share a key. The place is file and offset, the same in every type-checker instance;
// instantiated fields and methods keep the place of their generic origin.
func (e *extractor) objKey(o types.Object) string {
	if o.Pkg() == nil || !o.Pos().IsValid() {
		return ""
	}
	p := e.pos(o.Pos())
	return o.Pkg().Path() + "@" + p.Filename + ":" + strconv.Itoa(p.Offset)
}

func recvStr(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if n, ok := t.(*types.Named); ok {
		return n.Obj().Name()
	}
	return t.String()
}

func visOf(name string) string {
	if ast.IsExported(name) {
		return "+"
	}
	return "~"
}

// typeNodes creates the type nodes of a file, with struct fields and interface methods (FR-111).
func (e *extractor) typeNodes(m *module, abs string, p *packages.Package, af *ast.File) {
	e.curFile = abs
	e.curAst = af
	info := p.TypesInfo
	fileID := e.fileID(m, abs)
	for _, decl := range af.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			obj, _ := info.Defs[ts.Name].(*types.TypeName)
			kind := "class"
			if _, ok := ts.Type.(*ast.InterfaceType); ok {
				kind = "interface"
			}
			if ts.Assign.IsValid() {
				kind = "typealias"
			}
			if ts.Name.Name == "_" {
				continue // type _ gives no node, like var _ (FR-112)
			}
			id := fileID + "#" + ts.Name.Name
			e.addNode(id, kind, ts.Name.Name, fileID, p.PkgPath+"."+ts.Name.Name, visOf(ts.Name.Name), ts.Pos(), ts.End(), obj)
			switch t := ts.Type.(type) {
			case *ast.StructType:
				for _, f := range t.Fields.List {
					if len(f.Names) == 0 { // embedded: a field named by its type (FR-111); its only edge
						// is the extends edge of the struct, so its object gets no key here
						name := baseTypeName(f.Type)
						e.addNode(id+"."+name, "field", name, id, p.PkgPath+"."+ts.Name.Name+"."+name,
							visOf(name), f.Pos(), f.End(), nil)
					} else {
						for _, n := range f.Names {
							if n.Name == "_" {
								continue // a blank field gives no node
							}
							fobj, _ := info.Defs[n].(*types.Var)
							e.addNode(id+"."+n.Name, "field", n.Name, id, p.PkgPath+"."+ts.Name.Name+"."+n.Name,
								visOf(n.Name), n.Pos(), f.End(), fobj)
						}
					}
				}
			case *ast.InterfaceType:
				for _, f := range t.Methods.List {
					for _, n := range f.Names { // interface methods (FR-111)
						mobj, _ := info.Defs[n].(*types.Func)
						e.addNode(id+"."+n.Name+"()", "method", n.Name+"()", id,
							p.PkgPath+"."+ts.Name.Name+"."+n.Name, visOf(n.Name), n.Pos(), f.End(), mobj)
					}
				}
			}
		}
	}
}

// memberNodes creates function, method and package-level variable/constant nodes (FR-111).
func (e *extractor) memberNodes(m *module, abs string, p *packages.Package, af *ast.File) {
	e.curFile = abs
	e.curAst = af
	info := p.TypesInfo
	fileID := e.fileID(m, abs)
	for _, decl := range af.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.Name == "_" {
				continue // func _, as stringer writes it to check constants, gives no node, like var _
			}
			obj, _ := info.Defs[d.Name].(*types.Func)
			recv := recvTypeName(d.Recv)
			var id, name, parent, q string
			if recv != "" {
				name = recv + "." + d.Name.Name + "()"
				q = p.PkgPath + "." + recv + "." + d.Name.Name
				if tobj := recvTypeObj(info, d.Recv); tobj != nil && e.objFile[e.objKey(tobj)] == abs {
					name = d.Name.Name + "()"
					parent = e.declObj[e.objKey(tobj)] // in its type's file: a child of the type, named M()
					id = parent + "." + d.Name.Name + "()"
				} else { // in another file: a top-level method T.M of its own file, so its line stays there
					parent = fileID
					id = fileID + "#" + recv + "." + d.Name.Name
				}
			} else {
				name = d.Name.Name + "()"
				parent = fileID
				if d.Name.Name == "init" { // every init is kept; they share one q, which is no key
					q = p.PkgPath + ".init"
					id = fileID + "#init" + strconv.Itoa(e.pos(d.Pos()).Line)
				} else {
					q = p.PkgPath + "." + d.Name.Name
					id = fileID + "#" + d.Name.Name
				}
			}
			e.addNode(id, "method", name, parent, q, visOf(d.Name.Name), d.Pos(), d.End(), obj)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, n := range vs.Names {
					if n.Name == "_" { // a var _ = ... gives no node (FR-112)
						continue
					}
					e.addNode(fileID+"#"+n.Name, "field", n.Name, fileID, p.PkgPath+"."+n.Name,
						visOf(n.Name), n.Pos(), vs.End(), info.Defs[n])
				}
			}
		}
	}
}

// recvTypeName is the name of a method's receiver type, without pointer and type parameters.
func recvTypeName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}
	return baseTypeName(recv.List[0].Type)
}

func recvTypeObj(info *types.Info, recv *ast.FieldList) *types.TypeName {
	if recv == nil || len(recv.List) == 0 {
		return nil
	}
	t := info.TypeOf(recv.List[0].Type)
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if named, ok := t.(*types.Named); ok {
		return named.Obj()
	}
	return nil
}

func baseTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return baseTypeName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.IndexExpr: // a generic type: List[E]
		return baseTypeName(t.X)
	case *ast.IndexListExpr: // Map[K, V]
		return baseTypeName(t.X)
	case *ast.ParenExpr:
		return baseTypeName(t.X)
	}
	return ""
}
