// depviewer extractor for Go (spec/wiki/functional-requirements/FR-053-analyse-go.md and its children,
// spec/wiki/building-blocks/BB-017-go-extractor.md).
//
// Usage: extractor <request.json>
//   request: { "contract": 1, "language": "go", "toolchain": {"tool": "go", "version": "1.27.4", "path": "..."},
//              "options": {"tests": true},
//              "modules": [{"name": "example.com/shop", "root": "/abs/shop"}],
//              "files": [{"path": "main.go", "test": false, "module": "example.com/shop", "root": "/abs/shop"}] }
// Prints a depviewer fragment (spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md) to stdout;
// diagnostics go to stderr as "go: <module>: ...".
//
// References are resolved exactly with go/types through golang.org/x/tools/go/packages. The load runs as
// the user's environment says, with its cgo, toolchain switches and downloads (FR-109), but never changes
// the project: -mod=vendor or -mod=readonly on top of GOFLAGS, and a go.work as a copy (FR-147). The
// platform is linux/amd64 unless the user set GOOS or GOARCH, also with go env -w (FR-110).

package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

type reqFile struct {
	Path         string
	Test         bool
	Module, Root string
}

type reqModule struct{ Name, Root string }

type request struct {
	Root, Module string
	Toolchain    struct{ Tool, Version, Path string }
	Options      struct{ Tests bool }
	Modules      []reqModule
	Files        []reqFile
}

type fnode struct {
	ID, Kind, Name, Parent, Path, Package, Module, Vis, Q string
	Line, Loc                                             int
	Test                                                  bool
}

func (n *fnode) MarshalJSON() ([]byte, error) {
	m := map[string]any{"id": n.ID, "kind": n.Kind}
	for k, v := range map[string]any{"name": n.Name, "parent": n.Parent, "path": n.Path,
		"package": n.Package, "module": n.Module, "vis": n.Vis, "q": n.Q} {
		if v != "" {
			m[k] = v
		}
	}
	if n.Line > 0 {
		m["line"] = n.Line
	}
	if n.Loc > 0 {
		m["loc"] = n.Loc
	}
	if n.Test {
		m["test"] = true
	}
	return json.Marshal(m)
}

type fexternal struct{ ID, Package, Name, Q, Kind string }

func (x *fexternal) MarshalJSON() ([]byte, error) {
	m := map[string]any{"id": x.ID, "package": x.Package, "name": x.Name}
	if x.Q != "" {
		m["q"] = x.Q
	}
	if x.Kind != "" {
		m["kind"] = x.Kind
	}
	return json.Marshal(m)
}

type fedge struct {
	From, To, Kind string
	Count          int
	Lines          []int
}

func (e *fedge) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"from": e.From, "to": e.To, "kind": e.Kind, "count": e.Count, "lines": e.Lines})
}

type module struct {
	name, root, goWork string // goWork: the go.work above root that lists it, "" when none
	ver                string // the Go that loads it, when not the chosen one
	key                string // its name, or name@root for a second module with that name
	failed             bool   // go/packages failed: no files, no provenance
	files              []reqFile
	pkgs               []*packages.Package
	built              []pass          // the files that are in the model, with their package
	errors             int             // of the load and the type checker
	excluded           int             // files the build left out by constraints
	cgo                int             // files with import "C"
	requires           []string        // the module paths go.mod requires
	badDir             int             // files in a folder whose name is no valid import path
	unparsed           int             // files that do not parse
	missing            []string        // the packages of modules that are not downloaded
	others             bool            // another import failed
	missingIn, otherIn map[string]bool // the files with a missing package, and those with errors other than imports
	unloaded           string          // the cause when it did not load
}

// group is the load a module belongs to: its go.work, or the module alone (FR-053).
func (m *module) group() string {
	if m.goWork != "" {
		return m.goWork
	}
	return m.root
}

type pass struct {
	abs string
	p   *packages.Package
	af  *ast.File // the package's own syntax tree: TypesInfo is keyed by its nodes, not by a re-parse
}

type extractor struct {
	req       *request
	toolVer   string
	tmp       string            // the folder with the copies of the go.work files, "" before the first
	workCopy  map[string]string // go.work -> its copy, which the load uses (FR-147)
	goflags   string            // the user's GOFLAGS, the go env file's included
	fileEnv   map[string]string // GOOS and GOARCH from the go env file
	works     map[string][]byte // the go.work files above the requested modules, by path
	modules   []*module
	byRoot    map[string]*module
	fset      *token.FileSet
	nodes     []*fnode
	externals []*fexternal
	extIDs    map[string]bool
	edges     map[[3]string]*fedge
	declObj   map[string]string  // objKey of a declared object -> fragment id
	objFile   map[string]string  // objKey -> absolute file of its declaration
	ourPkgs   map[string]*module // pkgKey of every loaded package of our modules -> its module
	ourFiles  map[string]bool    // the absolute paths of the requested files
	unloaded  []*module          // modules whose load failed, each one error
	skipped   []map[string]string
	seenErr   map[string]bool
	nodeIDs   map[string]bool
	curFile   string
	curPkg    *packages.Package
	curAst    *ast.File
}

var (
	importElem = regexp.MustCompile(`^[A-Za-z0-9_~+-][A-Za-z0-9._~+-]*$`)
	goModGo    = regexp.MustCompile(`(?m)^go\s+(\d+\.\d+(?:\.\d+|(?:rc|beta)\d+)?)`)
	cgoImport  = regexp.MustCompile(`(?s)import\s*(\([^)]*"C"|"C")`)
	errPos     = regexp.MustCompile(`^(.*?)(?::\d+){1,2}$`) // file:line[:col], with a drive letter on Windows
)

// sameDir tells whether use, relative to workDir unless absolute, is the folder root, also when one
// of them goes through a symbolic link.
func sameDir(workDir, use, root string) bool {
	if !filepath.IsAbs(use) {
		use = filepath.Join(workDir, use)
	}
	if filepath.Clean(use) == filepath.Clean(root) {
		return true
	}
	a, errA := filepath.EvalSymlinks(use)
	b, errB := filepath.EvalSymlinks(root)
	return errA == nil && errB == nil && a == b
}

// goWorkUses tells whether the go.work file in workDir lists the folder root in a use directive:
// use ./shop, use shop, use "./shop", use /abs/shop (what go work use /abs/shop writes) or a
// use ( ... ) block.
func goWorkUses(data []byte, workDir, root string) bool {
	in := false
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(strings.NewReplacer("(", " ( ", ")", " ) ").Replace(line))
		var use []string
		switch {
		case in:
			use = f
		case len(f) > 1 && f[0] == "use":
			use = f[1:]
		}
		for _, u := range use {
			switch u {
			case "(":
				in = true
			case ")":
				in = false
			default:
				if sameDir(workDir, filepath.FromSlash(strings.Trim(u, "\"`")), root) {
					return true
				}
			}
		}
	}
	return false
}

func note(format string, a ...any) {
	fmt.Fprintln(os.Stderr, "go: "+lineBreaks.Replace(fmt.Sprintf(format, a...)))
}

// lineBreaks keeps a note in its line, as jsonv.OneLine does in the core: a name can have a line break (CC-004).
var lineBreaks = strings.NewReplacer("\r", " ", "\n", " ")

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "go: usage: extractor <request.json>")
		os.Exit(2)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "go: cannot read the request:", err)
		os.Exit(2)
	}
	var req request
	if err := json.Unmarshal(data, &req); err != nil {
		fmt.Fprintln(os.Stderr, "go: cannot parse the request:", err)
		os.Exit(2)
	}
	e := &extractor{req: &req, toolVer: strings.TrimPrefix(req.Toolchain.Version, "go"), workCopy: map[string]string{},
		fset: token.NewFileSet(), declObj: map[string]string{}, objFile: map[string]string{},
		ourPkgs: map[string]*module{}, ourFiles: map[string]bool{}, fileEnv: map[string]string{}, seenErr: map[string]bool{}, nodeIDs: map[string]bool{}, extIDs: map[string]bool{},
		edges: map[[3]string]*fedge{}, byRoot: map[string]*module{},
		nodes: []*fnode{}, externals: []*fexternal{}, skipped: []map[string]string{}}
	if len(req.Modules) == 0 {
		req.Modules = []reqModule{{Name: req.Module, Root: req.Root}}
	}
	e.userGoEnv()
	e.collectModules()
	e.load()
	e.dropWorkCopies()
	e.build()
	e.write()
}

// build creates the nodes of every module first and then the edges, so that an edge into a module
// built later still finds its target (FR-053).
func (e *extractor) build() {
	for _, m := range e.modules {
		e.classify(m)
		for _, pf := range m.built { // file nodes, then type nodes with their fields and interface methods
			e.fileNode(m, pf.abs, pf.af)
		}
		for _, pf := range m.built {
			e.typeNodes(m, pf.abs, pf.p, pf.af)
		}
		for _, pf := range m.built { // functions, methods, package-level var and const
			e.memberNodes(m, pf.abs, pf.p, pf.af)
		}
	}
	for _, m := range e.modules {
		for _, pf := range m.built {
			e.edgesOf(m, pf.abs, pf.p, pf.af)
		}
	}
}

// importPathOK tells whether every element of a folder, relative to its module, may be part of an
// import path, as go list wants: letters, digits and -._~+, not starting with a dot.
func importPathOK(dir string) bool {
	if dir == "." {
		return true
	}
	for _, el := range strings.Split(dir, "/") {
		if !importElem.MatchString(el) {
			return false
		}
	}
	return true
}

// classify sorts a module's files into those in the model and those skipped, with one note per
// reason (FR-109, FR-110). A file that does not parse is skipped and never fails the module.
func (e *extractor) classify(m *module) {
	inPkg := map[string]pass{}
	unparsed := map[string]bool{}
	for _, p := range m.pkgs {
		for _, f := range p.Syntax {
			name := e.pos(f.Package).Filename
			inPkg[name] = pass{name, p, f}
		}
		if hasParseError(p) { // its error names the place a //line directive gives: parse each file again
			for _, f := range p.CompiledGoFiles {
				if !parses(f) {
					unparsed[f] = true
				}
			}
		}
	}
	for _, f := range m.files {
		abs := filepath.Join(m.root, filepath.FromSlash(f.Path))
		pf, ok := inPkg[abs]
		if unparsed[abs] || (!ok && !parses(abs)) {
			m.unparsed++
			unparsed[abs] = true
			continue
		}
		if !ok { // left out by build constraints, cgo without a C compiler, or ./... skipped its folder
			if data, err := os.ReadFile(abs); err == nil && cgoImport.Match(data) {
				m.cgo++
			} else if !importPathOK(path.Dir(f.Path)) {
				m.badDir++
			} else {
				m.excluded++
			}
			continue
		}
		m.built = append(m.built, pf)
	}
	e.countErrors(m, unparsed)
	if m.excluded > 0 {
		note("%s: %d file(s) skipped - excluded by build constraints", m.name, m.excluded)
	}
	if m.badDir > 0 {
		note("%s: %d file(s) skipped - folder name is no valid import path", m.name, m.badDir)
	}
	if m.cgo > 0 {
		note("%s: %d file(s) skipped - cgo (import \"C\")", m.name, m.cgo)
	}
	if m.unparsed > 0 {
		note("%s: %d file(s) skipped - does not parse", m.name, m.unparsed)
	}
}

// pos is the place of p in its file as it is on disk. A //line directive, as goyacc writes, names
// another file and line; it counts only for a file that is not ours, such as a cgo file,
// which go/packages loads from the build cache and maps back to its source.
func (e *extractor) pos(p token.Pos) token.Position {
	if raw := e.fset.PositionFor(p, false); e.ourFiles[raw.Filename] {
		return raw
	}
	return e.fset.PositionFor(p, true)
}

// parses tells whether a file no package holds parses, in a file set of its own.
func parses(abs string) bool {
	_, err := parser.ParseFile(token.NewFileSet(), abs, nil, parser.AllErrors)
	return err == nil
}

func (e *extractor) write() {
	edges := make([]*fedge, 0, len(e.edges))
	for _, ed := range e.edges {
		sort.Ints(ed.Lines)
		edges = append(edges, ed)
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		if edges[i].To != edges[j].To {
			return edges[i].To < edges[j].To
		}
		return edges[i].Kind < edges[j].Kind
	})
	langs, errors := e.provenance()
	out := map[string]any{"contract": 1, "language": "go", "errors": errors, "languages": langs, "causes": e.causes(),
		"skipped": e.skipped, "nodes": e.nodes, "externals": e.externals, "edges": edges}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, "go: cannot write the fragment:", err)
		os.Exit(1)
	}
}

// provenance is one entry per Go version that loaded modules, with their errors, then one without
// modules per version that failed to load some, with an error for each (FR-011, FR-109, FR-119).
// One whose Go could not be started counts under the chosen Go. Entries follow the order of the modules;
// errors is their sum.
func (e *extractor) provenance() (langs []any, errors int) {
	langs = []any{}
	entries := map[string]map[string]any{}
	for i, m := range append(e.modules[:len(e.modules):len(e.modules)], e.unloaded...) {
		loaded, v := i < len(e.modules), m.ver
		if v == "" {
			v = e.toolVer
		}
		key := fmt.Sprint(loaded, v)
		l := entries[key]
		if l == nil {
			l = map[string]any{"language": "go", "modules": []string{}, "tool": "go", "version": v, "exact": true}
			entries[key] = l
			langs = append(langs, l)
		}
		if loaded {
			l["modules"] = append(l["modules"].([]string), m.name)
		}
		if m.errors > 0 {
			n, _ := l["errors"].(int)
			l["errors"] = n + m.errors
			errors += m.errors
		}
	}
	return langs, errors
}

// --- small helpers --------------------------------------------------------------
// cmpVersion compares two Go versions in Go's order, as describe.go does.
func cmpVersion(a, b string) int {
	as, bs := versionParts(a), versionParts(b)
	for i := range as {
		if as[i] != bs[i] {
			return as[i] - bs[i]
		}
	}
	return 0
}

// versionParts are major, minor and patch in Go's order, where 1.27 < 1.27beta1 < 1.27rc1 < 1.27.0: a
// language version without a patch counts -300, a beta -200 and a release candidate -100 plus its number.
func versionParts(v string) [3]int {
	var p [3]int
	pre := -300 // 1.27, a language version
	for _, kind := range []struct {
		s    string
		base int
	}{{"beta", -200}, {"rc", -100}} {
		if i := strings.Index(v, kind.s); i >= 0 {
			n, _ := strconv.Atoi(v[i+len(kind.s):])
			v, pre = v[:i], kind.base+n
		}
	}
	parts := strings.SplitN(v, ".", 3)
	for i, s := range parts {
		p[i], _ = strconv.Atoi(s)
	}
	if len(parts) < 3 {
		p[2] = pre
	}
	return p
}
