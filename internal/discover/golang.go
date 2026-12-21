package discover

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// GoModules returns the folders below in with a go.mod, named by their module path, with their
// .go files (FR-110): inside a Go module, vendor/, testdata/ and folders and files whose names
// start with _ or . hold no Go files of the model, and a folder with its own go.mod belongs to
// that module, not the enclosing one.
func GoModules(in string, excludes *Excludes) ([]Module, error) {
	var mods []Module
	err := walk(in, excludes, func(path string, dir bool) error {
		if !dir {
			return nil
		}
		// inside a Go module only what go build ignores is skipped, so build/tools/go.mod is found
		if path != in && skipGoDir(mods, path) {
			return fs.SkipDir
		}
		if isRegular(filepath.Join(path, "go.mod")) {
			m, err := goModule(path, excludes)
			if err != nil {
				return err
			}
			mods = append(mods, m)
		}
		return nil
	})
	return mods, err
}

// skipGoDir tells whether the search for modules skips a folder: inside a Go module only what go
// build ignores, so build/tools/go.mod is found; outside one the folders all languages skip.
func skipGoDir(mods []Module, path string) bool {
	base := filepath.Base(path)
	if !inside(mods, path) {
		return SkipDirs[base]
	}
	return goSkipped(base) || ignoredIn(mods, path)
}

// ignoredIn tells whether a folder is one that the go.mod of a module above it ignores.
func ignoredIn(mods []Module, path string) bool {
	for _, m := range mods {
		if rel, err := filepath.Rel(m.Dir, path); err == nil && !strings.HasPrefix(rel, "..") && goIgnored(m.ignore, filepath.ToSlash(rel)) {
			return true
		}
	}
	return false
}

// goIgnored tells whether the folder rel, relative to the module root, is one of the ignore
// directives of its go.mod (Go 1.25): ./web is that folder of the root, web any folder named web.
func goIgnored(ignore []string, rel string) bool {
	for _, ig := range ignore {
		if strings.HasPrefix(ig, "./") {
			if p := path.Clean(ig); rel == p {
				return true
			}
		} else if rel == ig || strings.HasSuffix(rel, "/"+ig) {
			return true
		}
	}
	return false
}

// goModIgnores are the paths of the ignore directives of a go.mod, single or in a block.
func goModIgnores(data string) []string {
	var out []string
	in := false
	for _, line := range strings.Split(data, "\n") {
		f := directiveFields(line)
		switch {
		case in && len(f) == 1:
			in = f[0] != ")"
			if in {
				out = append(out, strings.Trim(f[0], "\"`"))
			}
		case !in && len(f) == 2 && f[0] == "ignore":
			in = f[1] == "("
			if !in {
				out = append(out, strings.Trim(f[1], "\"`"))
			}
		}
	}
	return out
}

// directiveFields are the words of a go.mod line without its comment, with ( and ) words of their own.
func directiveFields(line string) []string {
	if i := strings.Index(line, "//"); i >= 0 {
		line = line[:i]
	}
	return strings.Fields(strings.NewReplacer("(", " ( ", ")", " ) ").Replace(line))
}

// inside tells whether path is below the folder of one of the modules.
func inside(mods []Module, path string) bool {
	for _, m := range mods {
		if strings.HasPrefix(path, m.Dir+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// goSkipped tells whether a folder or file name holds no Go files of a module, as go build ignores them.
func goSkipped(name string) bool {
	return name == "vendor" || name == "testdata" || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".")
}

var goModModule = regexp.MustCompile(`(?m)^module\s+"?([^"\s]+)`) // the path may be quoted

func goModule(dir string, excludes *Excludes) (Module, error) {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return Module{}, err
	}
	name := filepath.Base(dir)
	if m := goModModule.FindStringSubmatch(string(data)); m != nil {
		name = m[1]
	}
	mod := Module{Dir: dir, Name: name, ignore: goModIgnores(string(data))}
	err = walk(dir, excludes, func(path string, isDir bool) error {
		if path == dir {
			return nil
		}
		if isDir {
			base := filepath.Base(path)
			if goSkipped(base) || isRegular(filepath.Join(path, "go.mod")) || goIgnored(mod.ignore, relSlash(dir, path)) { // go build reads build/, out/, ... too
				return fs.SkipDir // a nested go.mod is a module of its own
			}
			return nil
		}
		rel := relSlash(dir, path)
		if strings.HasSuffix(rel, ".go") && !goSkipped(filepath.Base(path)) { // _x.go and .x.go too
			mod.Files = append(mod.Files, File{Path: rel, Test: strings.HasSuffix(rel, "_test.go")})
		}
		return nil
	})
	sortFiles(mod.Files)
	return mod, err
}
