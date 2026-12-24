// depviewer extractor for Go (spec/wiki/functional-requirements/FR-053-analyse-go.md and its children,
// spec/wiki/building-blocks/BB-017-go-extractor.md): finding the modules' workspaces and loading them.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// collectModules finds each module's go.work and the Go that loads it, and skips a module whose Go
// cannot be started or is older than its go line needs (FR-109). Only a go.work that lists the module
// counts: go build ignores the others with GOWORK=off.
func (e *extractor) collectModules() {
	seen := map[string]bool{}
	for _, rm := range e.req.Modules {
		m := &module{name: rm.Name, root: rm.Root, key: rm.Name, missingIn: map[string]bool{}, otherIn: map[string]bool{}}
		if seen[rm.Name] { // two go.mod files with one module path: keep their ids apart
			m.key = rm.Name + "@" + rm.Root
		}
		seen[rm.Name] = true
		data, err := os.ReadFile(filepath.Join(rm.Root, "go.mod"))
		if err != nil {
			note("%s: no go.mod, skipped", rm.Name)
			e.skip(rm.Name, "no go.mod")
			continue
		}
		m.requires = goModRequires(data)
		m.goWork, _ = e.workOf(rm.Root)
		if !e.version(m) || e.tooNew(m, data) {
			continue
		}
		for i := range e.req.Files {
			f := &e.req.Files[i]
			if f.Root == rm.Root || (f.Root == "" && f.Module == rm.Name) {
				m.files = append(m.files, *f)
				e.ourFiles[filepath.Join(m.root, filepath.FromSlash(f.Path))] = true
			}
		}
		e.modules = append(e.modules, m)
		e.byRoot[m.root] = m
	}
}

// goModRequires lists the module paths of the require directives of a go.mod, one line or a block.
func goModRequires(data []byte) []string {
	var out []string
	in := false
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		switch {
		case len(f) == 0:
		case in && f[0] == ")":
			in = false
		case in:
			out = append(out, strings.Trim(f[0], "\"`"))
		case f[0] == "require" && len(f) > 1 && f[1] == "(":
			in = true
		case f[0] == "require" && len(f) > 1:
			out = append(out, strings.Trim(f[1], "\"`"))
		}
	}
	return out
}

// tooNew tells whether a module does not load because its go.mod needs a newer Go than the one that
// loads it, as GOTOOLCHAIN=local or an older version there wants it. A note names the version, and the
// module counts as one error, as every module that does not load (FR-109, FR-119).
func (e *extractor) tooNew(m *module, data []byte) bool {
	have := m.ver
	if have == "" {
		have = e.toolVer
	}
	g := goModGo.FindStringSubmatch(string(data))
	if g == nil || cmpVersion(g[1], have) <= 0 {
		return false
	}
	note("%s: needs go >= %s, skipped", m.name, g[1])
	e.notLoaded(m, "needs go >= "+g[1], "go-too-old")
	return true
}

// goVersionIn finds a Go version such as go1.27.4, go1.28 or go1.28rc1 in go's output.
var goVersionIn = regexp.MustCompile(`go\d+\.\d+(?:\.\d+|(?:rc|beta)\d+)?`)

// version asks the go which Go loads the module, as it switches toolchains as the module's go and
// toolchain lines and the user's GOTOOLCHAIN say, and records it when it is not the chosen one (FR-109).
// A module whose Go cannot be started is skipped with a note and counts as one error (FR-119).
func (e *extractor) version(m *module) bool {
	cmd := exec.Command("go", "env", "GOVERSION")
	cmd.Dir, cmd.Env = m.root, e.env(m)
	out, err := cmd.Output()                 // stdout only: a switch says "go: downloading go1.26.1" on stderr
	v := goVersionIn.FindString(string(out)) // "go1.27.4", or "devel go1.28-abc123 ..." of a devel Go
	if err != nil || v == "" {
		why := strings.TrimSpace(string(out))
		if ee, ok := err.(*exec.ExitError); ok {
			why = string(ee.Stderr)
		}
		note("%s: the Go it needs could not be started, skipped: %s", m.name, lastLine(why))
		e.notLoaded(m, "the Go it needs could not be started", "go-too-old")
		return false
	}
	if v = strings.TrimPrefix(v, "go"); v != e.toolVer {
		m.ver = v
	}
	return true
}

// lastLine is the last line of go's message that says why: the indented lines below it, such as
// "\tgo work use", are hints.
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i > 0; i-- {
		if l := lines[i]; l != "" && l[0] != '\t' && l[0] != ' ' {
			return l
		}
	}
	return lines[0]
}

// workOf is the go.work that lists the module at root, and its content: the nearest one above root,
// else one above another requested module that uses it with a path such as ../lib (FR-053), as a
// build in that workspace sees it. "" when none lists it: go build then loads the module alone.
func (e *extractor) workOf(root string) (string, []byte) {
	if e.works == nil {
		e.works = map[string][]byte{}
		for _, rm := range e.req.Modules {
			if w, data := findGoWork(rm.Root); w != "" {
				e.works[w] = data
			}
		}
	}
	near, _ := findGoWork(root)
	names := []string{near}
	for w := range e.works {
		if w != near {
			names = append(names, w)
		}
	}
	sort.Strings(names[1:])
	for _, w := range names {
		if data, ok := e.works[w]; ok {
			if goWorkUses(data, filepath.Dir(w), root) {
				return w, data
			}
		}
	}
	return "", nil
}

// findGoWork is the nearest go.work in root or above it, and its content; "" when there is none.
func findGoWork(root string) (string, []byte) {
	for d := root; ; d = filepath.Dir(d) {
		work := filepath.Join(d, "go.work")
		if isRegular(work) {
			data, _ := os.ReadFile(work)
			return work, data
		}
		if filepath.Dir(d) == d {
			return "", nil
		}
	}
}

// load runs go/packages once for the modules a go.work joins, in workspace mode, and once for
// every other module alone, with its own vendor/ (FR-053), as the user's environment says (FR-109). A package
// belongs to the requested module whose root holds it, and only within the load of its group.
func (e *extractor) load() {
	var groups []string
	members := map[string][]*module{}
	for _, m := range e.modules {
		g := m.group()
		if members[g] == nil {
			groups = append(groups, g)
		}
		members[g] = append(members[g], m)
	}
	for _, g := range groups {
		ms := members[g]
		err := e.loadGroup(ms)
		if err != nil && ms[0].goWork != "" {
			// one module the go.work lists fails the whole workspace, such as one that needs a newer
			// Go (FR-109): its other modules load alone, so they still scan
			for _, m := range ms {
				note("%s: its go.work does not load, so it loads alone: %s", m.name, lastLine(err.Error()))
				m.goWork = ""
				e.loadAlone(m)
			}
			continue
		}
		if err != nil {
			e.failAll(ms, err)
		}
	}
	kept := e.modules[:0]
	for _, m := range e.modules {
		if !m.failed {
			kept = append(kept, m)
		}
	}
	e.modules = kept
}

// loadGroup loads the modules of one group, those of one go.work or one module alone, and assigns
// their packages.
func (e *extractor) loadGroup(ms []*module) error {
	env, err := e.loadEnv(ms[0])
	if err != nil {
		return err
	}
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
		packages.NeedImports | packages.NeedDeps | packages.NeedTypes | packages.NeedSyntax |
		packages.NeedTypesInfo | packages.NeedModule, Fset: e.fset, Tests: true, Dir: ms[0].root,
		Env: env}
	var patterns []string
	for _, m := range ms {
		patterns = append(patterns, m.name+"/...")
	}
	if ms[0].goWork == "" {
		patterns = []string{"./..."} // a module alone: its folder, whatever its go.mod says
	}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return e.inWork(ms[0].goWork, err)
	}
	e.assign(pkgs, ms[0].group())
	return nil
}

// loadAlone loads one module without its go.work.
func (e *extractor) loadAlone(m *module) {
	if err := e.loadGroup([]*module{m}); err != nil {
		e.failAll([]*module{m}, err)
	}
}

// failAll reports, counts and drops modules whose load failed.
func (e *extractor) failAll(ms []*module, err error) {
	for _, m := range ms {
		note("%s: go/packages failed, skipped: %s", m.name, lastLine(err.Error()))
		e.notLoaded(m, "go/packages failed", "other-errors")
	}
}

// skip lists a module that is not scanned with the reason, which names no local path (FR-160).
func (e *extractor) skip(module, why string) {
	e.skipped = append(e.skipped, map[string]string{"module": module, "reason": why})
}

// notLoaded counts a module that does not load as one error in an entry without modules (FR-119).
func (e *extractor) notLoaded(m *module, why, cause string) {
	e.skip(m.name, why)
	m.failed, m.unloaded = true, cause
	m.errors = 1
	e.unloaded = append(e.unloaded, m)
}

// isTestMain tells whether a package is the generated main of a test binary, pkg.test, whose files
// are in the build cache; example.test or a folder e2e.test is a package of the module.
func (e *extractor) isTestMain(p *packages.Package) bool {
	if p.Name != "main" || !strings.HasSuffix(p.PkgPath, ".test") {
		return false
	}
	for _, f := range p.CompiledGoFiles {
		if e.ourFiles[f] {
			return false
		}
	}
	return true
}

// assign hands the loaded packages to the modules of the group that hold them.
func (e *extractor) assign(pkgs []*packages.Package, group string) {
	for _, p := range pkgs {
		if p.Types == nil || e.isTestMain(p) {
			continue
		}
		m := e.moduleOf(p.Dir)
		if m == nil || m.group() != group || p.Module != nil && (!p.Module.Main || !sameDir("", p.Module.Dir, m.root)) {
			continue // a dependency, also a vendored one (no Dir), or a module below m's root that discovery skipped
		}
		m.pkgs = append(m.pkgs, p)
		e.ourPkgs[pkgKey(group, p.Types.Path())] = m
	}
}

// env is the user's environment for one module, with the platform linux/amd64 unless they set
// GOOS/GOARCH (FR-110). The -mod flag comes last in GOFLAGS, so that a -mod=mod of the user's never lets
// go write go.mod or go.sum (FR-147).
func (e *extractor) env(m *module) []string {
	env := os.Environ()
	set := func(k, v string) { env = append(env, k+"="+v) }
	set("GO111MODULE", "on") // GO111MODULE=off, also from go env -w, would load GOPATH packages instead
	if os.Getenv("GOOS") == "" && e.fileEnv["GOOS"] == "" {
		set("GOOS", "linux")
	}
	if os.Getenv("GOARCH") == "" && e.fileEnv["GOARCH"] == "" {
		set("GOARCH", "amd64")
	}
	if m.goWork != "" {
		set("GOWORK", m.goWork)
	} else {
		set("GOWORK", "off")
	}
	mod := "-mod=readonly"
	if m.vendored() {
		mod = "-mod=vendor"
	}
	set("GOFLAGS", strings.TrimSpace(e.goflags+" "+mod))
	return env
}

// vendored tells whether the module loads from a vendor/. In workspace mode -mod=vendor needs the
// workspace's own, so a member's does not count.
func (m *module) vendored() bool {
	dir := m.root
	if m.goWork != "" {
		dir = filepath.Dir(m.goWork)
	}
	return isRegular(filepath.Join(dir, "vendor", "modules.txt"))
}

// userGoEnv reads what the user set with go env -w (FR-110): GOFLAGS as the chosen go sees it, from
// the environment or the go env file, which setting GOFLAGS for the load would hide, and the file's
// GOOS and GOARCH, which keep the load from falling back to linux/amd64.
func (e *extractor) userGoEnv() {
	if g := os.Getenv("GOENV"); g != "" && g != "off" && !filepath.IsAbs(g) {
		abs, _ := filepath.Abs(g) // relative to where the scan runs: every go here runs in another folder
		_ = os.Setenv("GOENV", abs)
	}
	e.goflags = os.Getenv("GOFLAGS")
	cmd := exec.Command("go", "env", "GOFLAGS", "GOENV")
	cmd.Dir = os.TempDir() // no go.mod here that the chosen go could refuse
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off")
	out, err := cmd.Output()
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") // an unset GOFLAGS is an empty first line
	if err != nil || len(lines) != 2 {
		return
	}
	e.goflags = strings.TrimSpace(lines[0])
	data, _ := os.ReadFile(strings.TrimSpace(lines[1]))
	for _, l := range strings.Split(string(data), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok && (k == "GOOS" || k == "GOARCH") {
			e.fileEnv[k] = v
		}
	}
}

// pkgKey keys a package of our modules by its load group and path: two modules with one module path
// are two groups.
func pkgKey(group, pkgPath string) string { return group + "\x00" + pkgPath }

// moduleOf is the requested module whose root contains dir, the longest match.
func (e *extractor) moduleOf(dir string) *module {
	best := ""
	var out *module
	for root, m := range e.byRoot {
		if (dir == root || strings.HasPrefix(dir, root+string(filepath.Separator))) && len(root) > len(best) {
			best, out = root, m
		}
	}
	return out
}
