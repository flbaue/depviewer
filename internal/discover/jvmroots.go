package discover

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Root is a Java or Kotlin source folder and the project (module) it belongs to: a
// src/<set>/{java,kotlin} folder, or a plain root for files outside every such folder.
type Root struct {
	Dir, ProjectDir, Module string
	Test                    bool
	Index                   int      // its place among all roots of the scan
	Flutter                 bool     // in the android/ folder of a Flutter app (FR-069)
	Plain                   bool     // its files are listed in files, because another root may lie below it
	Outside                 bool     // a plain root of a tree that also has src/<set>/{java,kotlin} folders (FR-117)
	Builds                  []string // plain: where to look for jars and compiled classes besides ProjectDir
	input                   string   // plain: the scanned folder
	files                   []string // plain: absolute paths, in walk order
}

// Files are the files of a plain root.
func (r Root) Files() []string { return r.files }

var (
	mains = []string{"src/main/java", "src/main/kotlin"}
	tests = []string{"src/test/java", "src/test/kotlin"}
)

func endsWith(dir string, suffixes []string) bool {
	d := filepath.ToSlash(dir)
	for _, s := range suffixes {
		if d == s || strings.HasSuffix(d, "/"+s) {
			return true
		}
	}
	return false
}

// sourceSet is the name of the source set whose src/<set>/{java,kotlin} folder path is, "" if it is
// none. main and test count also when src lies above the scanned folder in, any other set only when
// src is in or below it: in a clone at ~/src/shop, its folder java is no source set "shop".
func sourceSet(in, path string) string {
	set := filepath.Dir(path)
	if endsWith(path, mains) || endsWith(path, tests) {
		return filepath.Base(set)
	}
	src := filepath.Dir(set)
	if lang := filepath.Base(path); (lang != "java" && lang != "kotlin") || filepath.Base(src) != "src" || !within(in, src) {
		return ""
	}
	return filepath.Base(set)
}

// within tells whether path is dir or lies below it.
func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func testSet(set string) bool { return strings.Contains(set, "test") || strings.Contains(set, "Test") }

// resourceFolder tells whether path is the src/<name>/resources folder of a project that has a
// src/<set>/{java,kotlin} folder, excluded or not. Its Java and Kotlin files are data (FR-117).
func resourceFolder(path string) bool {
	src := filepath.Dir(filepath.Dir(path))
	if filepath.Base(path) != "resources" || filepath.Base(src) != "src" {
		return false
	}
	sets, _ := os.ReadDir(src) // a folder that cannot be read has no source set to see
	for _, set := range sets {
		if isDir(filepath.Join(src, set.Name(), "java")) || isDir(filepath.Join(src, set.Name(), "kotlin")) {
			return true
		}
	}
	return false
}

func isDir(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

// FindRoots returns the src/<set>/{java,kotlin} folders below in, then the plain roots of the Java and
// Kotlin files outside all of them (FR-117). With withTests false, the folders of test sets are left out.
func FindRoots(in string, withTests bool, excludes *Excludes) ([]Root, error) {
	var found []Root
	var plain []string
	sets := false
	err := walk(in, excludes, func(path string, dir bool) error {
		if !dir {
			if jvmFile(filepath.Base(path)) {
				plain = append(plain, path)
			}
			return nil
		}
		set := sourceSet(in, path)
		switch {
		case path != in && notScanned(path):
			return fs.SkipDir
		case set == "":
			return nil
		}
		sets = true
		if withTests || !testSet(set) {
			found = append(found, newRoot(path, testSet(set)))
		}
		return fs.SkipDir
	})
	if err != nil {
		return nil, err
	}
	for _, r := range plainRoots(in, plain) {
		r.Outside = sets
		found = append(found, r)
	}
	return found, nil
}

// notScanned tells whether the search for source folders skips a folder.
func notScanned(path string) bool { return SkipDirs[filepath.Base(path)] || resourceFolder(path) }

// newRoot is the root of a src/<set>/{java,kotlin} folder, in the module of its project.
func newRoot(path string, test bool) Root {
	project := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	r := Root{Dir: path, ProjectDir: project, Module: ModuleName(project), Test: test}
	if app := FlutterApp(project); app != "" {
		r.Module, r.Flutter = flutterModule(app, project), true
	}
	return r
}

// JVMFiles returns the .java and the .kt files of the roots (absolute paths, in walk order), each with
// the first root it was found in. module-info.java and package-info.java are left out.
func JVMFiles(roots []Root, excludes *Excludes) (java, kotlin []string, rootOf map[string]int, err error) {
	rootOf = map[string]int{}
	for i, r := range roots {
		files, err := r.find(excludes)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, path := range files {
			if _, seen := rootOf[path]; seen {
				continue
			}
			rootOf[path] = i
			if strings.HasSuffix(path, ".java") {
				java = append(java, path)
			} else {
				kotlin = append(kotlin, path)
			}
		}
	}
	return java, kotlin, rootOf, nil
}

// find returns the files of the root, in walk order.
func (r Root) find(excludes *Excludes) ([]string, error) {
	if r.Plain {
		return r.files, nil
	}
	var files []string
	err := walk(r.Dir, excludes, func(path string, dir bool) error {
		if dir && path != r.Dir && SkipDirs[filepath.Base(path)] {
			return fs.SkipDir // nothing below a skipped folder is kept
		}
		if r.source(path) {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

// source tells whether a path below the root is a file to analyse: in the android/ folder of a Flutter
// app not the GeneratedPluginRegistrant.java that Flutter's tool writes (FR-069).
func (r Root) source(path string) bool {
	rel, _ := filepath.Rel(r.Dir, path)
	name := filepath.Base(path)
	return jvmFile(name) && !skipped(rel) && (!r.Flutter || name != "GeneratedPluginRegistrant.java")
}

// jvmFile tells whether name is that of a .java or .kt file to analyse.
func jvmFile(name string) bool {
	if name == "module-info.java" || name == "package-info.java" {
		return false
	}
	return strings.HasSuffix(name, ".java") || strings.HasSuffix(name, ".kt")
}
