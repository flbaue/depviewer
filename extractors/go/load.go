// depviewer extractor for Go (spec/wiki/functional-requirements/FR-053-analyse-go.md and its children,
// spec/wiki/building-blocks/BB-017-go-extractor.md): finding the modules' workspaces and loading them.

package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

// collectModules finds each module's go.work above its root and skips a module whose go line, or
// whose go.work's go line, needs a newer Go than the chosen one, with a note naming that version
// (FR-109). Only a go.work that lists the module counts: go build ignores the others with GOWORK=off.
func (e *extractor) collectModules() {
	for _, rm := range e.req.Modules {
		m := &module{name: rm.Name, root: rm.Root}
		data, err := os.ReadFile(filepath.Join(rm.Root, "go.mod"))
		if err != nil {
			note("%s: no go.mod, skipped", rm.Name)
			continue
		}
		if g := goModGo.FindStringSubmatch(string(data)); g != nil && cmpVersion(g[1], e.toolVer) > 0 {
			note("%s: needs go >= %s, skipped", m.name, g[1])
			continue
		}
		work, workData := findGoWork(rm.Root)
		if work != "" {
			rel, err := filepath.Rel(filepath.Dir(work), rm.Root)
			if err == nil && goWorkUses(workData, "./"+filepath.ToSlash(rel)) { // workspace mode (FR-053)
				if g := goModGo.FindStringSubmatch(string(workData)); g != nil && cmpVersion(g[1], e.toolVer) > 0 {
					note("%s: go.work needs go >= %s, skipped", m.name, g[1])
					continue
				}
				m.goWork = work
			}
		}
		for i := range e.req.Files {
			f := &e.req.Files[i]
			if f.Module == rm.Name || (f.Module == "" && f.Root == rm.Root) {
				m.files = append(m.files, *f)
			}
		}
		e.modules = append(e.modules, m)
		e.byRoot[m.root] = m
	}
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
// every other module alone, with its own vendor/ (FR-053), under the limits of FR-109. A package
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
		cfg := &packages.Config{Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedImports | packages.NeedDeps | packages.NeedTypes | packages.NeedSyntax |
			packages.NeedTypesInfo | packages.NeedModule, Fset: e.fset, Tests: true, Dir: ms[0].root,
			Env: e.env(ms[0])}
		var patterns []string
		for _, m := range ms {
			patterns = append(patterns, m.name+"/...")
		}
		if ms[0].goWork == "" {
			patterns = []string{"./..."} // a module alone: its folder, whatever its go.mod says
		}
		pkgs, err := packages.Load(cfg, patterns...)
		if err != nil {
			for _, m := range ms {
				note("%s: load failed: %v, skipped", m.name, err)
			}
			continue
		}
		e.assign(pkgs, g)
	}
}

// assign hands the loaded packages to the modules of the group that hold them.
func (e *extractor) assign(pkgs []*packages.Package, group string) {
	for _, p := range pkgs {
		if strings.HasSuffix(p.PkgPath, ".test") || p.Types == nil {
			continue // the test binary
		}
		m := e.moduleOf(p.Dir)
		if m == nil || m.group() != group {
			continue
		}
		m.pkgs = append(m.pkgs, p)
		e.ourPkgs[p.Types.Path()] = m
	}
}

// env is the environment of one load: the platform is linux/amd64 unless the user set GOOS/GOARCH
// (FR-110); without --trust-project no code of the project runs and nothing is downloaded (FR-109).
// In workspace mode -mod=vendor needs the workspace's own vendor/, so a member's vendor/ does not count.
func (e *extractor) env(m *module) []string {
	env := os.Environ()
	set := func(k, v string) { env = append(env, k+"="+v) }
	if os.Getenv("GOOS") == "" {
		set("GOOS", "linux")
	}
	if os.Getenv("GOARCH") == "" {
		set("GOARCH", "amd64")
	}
	vendorDir := m.root
	if m.goWork != "" {
		set("GOWORK", m.goWork)
		vendorDir = filepath.Dir(m.goWork)
	} else {
		set("GOWORK", "off")
	}
	if !e.trust {
		set("GOTOOLCHAIN", "local")
		set("CGO_ENABLED", "0")
		set("GOPROXY", "off")
		mod := "-mod=readonly"
		if isRegular(filepath.Join(vendorDir, "vendor", "modules.txt")) {
			mod = "-mod=vendor"
		}
		set("GOFLAGS", strings.TrimSpace(os.Getenv("GOFLAGS")+" "+mod))
	}
	return env
}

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
