package discover

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// plainRoots forms the roots of the Java and Kotlin files outside every src/<set>/{java,kotlin}
// folder below in (FR-118), in the order of their first files:
//
//  1. a file whose folder ends in its package path gives the folder above that path,
//  2. any other file joins the nearest root above it,
//  3. a file with no root above it makes its folder a root, shallowest folders first.
//
// The default package names no folder, so its files take steps 2 and 3. No root lies above in.
func plainRoots(in string, files []string) []Root {
	dirOf, isRoot := map[string]string{}, map[string]bool{}
	var rest []string
	for _, f := range files {
		if dir := packageRoot(in, f); dir != "" {
			dirOf[f], isRoot[dir] = dir, true
		} else {
			rest = append(rest, f)
		}
	}
	sort.SliceStable(rest, func(i, j int) bool { return depth(rest[i]) < depth(rest[j]) })
	for _, f := range rest {
		dir := rootAbove(in, filepath.Dir(f), isRoot)
		dirOf[f], isRoot[dir] = dir, true
	}
	var roots []Root
	at := map[string]int{}
	for _, f := range files {
		dir := dirOf[f]
		i, ok := at[dir]
		if !ok {
			i = len(roots)
			at[dir] = i
			roots = append(roots, newPlainRoot(in, dir))
		}
		roots[i].files = append(roots[i].files, f)
	}
	return roots
}

func depth(path string) int { return strings.Count(filepath.ToSlash(path), "/") }

// packageRoot is the folder the package path of a file starts in, in itself if that lies above in,
// "" if the file's folder does not end in its package path or the file is in the default package.
func packageRoot(in, file string) string {
	pkg := packageOf(file)
	if pkg == "" {
		return ""
	}
	dir := filepath.Dir(file)
	names := strings.Split(pkg, ".")
	for i := len(names) - 1; i >= 0; i-- {
		if filepath.Base(dir) != names[i] {
			return ""
		}
		dir = filepath.Dir(dir)
	}
	if !within(in, dir) {
		return in
	}
	return dir
}

// packageOf is the package a file declares, "" also when it cannot be read: the extractor reports it.
func packageOf(file string) string {
	data, _ := os.ReadFile(file)
	return packageClause(string(data), strings.HasSuffix(file, ".kt"))
}

// rootAbove is the nearest root that is dir or lies above it, up to in, else dir.
func rootAbove(in, dir string, isRoot map[string]bool) string {
	for d := dir; within(in, d); d = filepath.Dir(d) {
		if isRoot[d] {
			return d
		}
		if d == in {
			break
		}
	}
	return dir
}

// newPlainRoot is a plain root, named after its folder or, when that is called src, after the one
// above. Jars and compiled classes may lie in the folder above src and in the scanned folder.
func newPlainRoot(in, dir string) Root {
	r := Root{Dir: dir, ProjectDir: dir, Plain: true}
	project := dir
	if filepath.Base(dir) == "src" {
		project = filepath.Dir(dir)
		r.Builds = append(r.Builds, project)
	}
	if in != dir && in != project {
		r.Builds = append(r.Builds, in)
	}
	r.Module = folderName(project)
	return r
}

// Clash is two files with one path in plain roots of one module name: only the first by path is scanned.
type Clash struct {
	Kept, Dropped, Module string
	Package               string // of Dropped
	Root                  Root   // of Dropped
}

// SettlePlain settles the plain roots of all inputs of a scan (FR-118): a file two inputs found stays
// in its first root, also when that is a src/<set>/{java,kotlin} folder, and of the files with one path
// in modules of one name the first by path stays. A plain root that keeps a file from another one gets
// its build folders too, so that the order and overlap of the inputs do not change what they are worth.
// Plain roots without a file are left out.
func SettlePlain(roots []Root) ([]Root, []Clash) {
	type key struct{ module, path string }
	type entry struct {
		key
		file string
		root int
	}
	var all []entry
	seen := map[string]int{}
	for i := range roots {
		roots[i].files = keep(roots[i].files, func(f string) bool {
			first, ok := seen[f]
			if ok {
				roots[first].lend(roots[i])
			}
			return !ok && !ownedBySet(roots[:i], f)
		})
		for _, f := range roots[i].files {
			seen[f] = i
			all = append(all, entry{key{roots[i].Module, relSlash(roots[i].Dir, f)}, f, i})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].file < all[j].file })
	kept, dropped := map[key]string{}, map[string]bool{}
	var clashes []Clash
	for _, e := range all {
		if first, ok := kept[e.key]; ok {
			clashes = append(clashes, Clash{first, e.file, e.module, packageOf(e.file), roots[e.root]})
			dropped[e.file] = true
			continue
		}
		kept[e.key] = e.file
	}
	var out []Root
	for _, r := range roots {
		r.files = keep(r.files, func(f string) bool { return !dropped[f] })
		if !r.Plain || len(r.files) > 0 {
			out = append(out, r)
		}
	}
	return out, clashes
}

// lend adds the folders where another root looks for jars and compiled classes.
func (r *Root) lend(o Root) {
	for _, b := range append([]string{o.ProjectDir}, o.Builds...) {
		if b != r.ProjectDir && !slices.Contains(r.Builds, b) {
			r.Builds = append(r.Builds, b)
		}
	}
}

// ownedBySet tells whether one of the src/<set>/{java,kotlin} roots holds the file.
func ownedBySet(roots []Root, file string) bool {
	for _, r := range roots {
		if !r.Plain && within(r.Dir, file) && r.source(file) {
			return true
		}
	}
	return false
}

func keep(files []string, want func(string) bool) []string {
	var out []string
	for _, f := range files {
		if want(f) {
			out = append(out, f)
		}
	}
	return out
}
