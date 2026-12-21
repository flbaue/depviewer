// Package discover finds the modules and source files of a scan by their build markers
// (spec/wiki/functional-requirements/FR-002-find-modules-by-their-build-markers.md).
//
// Folders are walked in the order the file system lists them, depth first, as the former Java core walked
// them, because that order is the order of modules and files in the model. A symbolic link is never
// followed, also not as the start of a walk.
package discover

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// SkipDirs are folders that hold no sources of their own: build output, dependencies, tool state.
var SkipDirs = map[string]bool{
	"target": true, "build": true, "out": true, "bin": true, "node_modules": true, ".git": true, ".mvn": true,
	".idea": true, ".gradle": true, ".svn": true, ".settings": true, ".dart_tool": true, "dist": true, "coverage": true, ".next": true,
}

// Root is a Java or Kotlin source folder and the project (module) it belongs to.
type Root struct {
	Dir, ProjectDir, Module string
	Test                    bool
	Index                   int  // its place among all roots of the scan
	Flutter                 bool // in the android/ folder of a Flutter app (FR-069)
}

// File is one source file of a module, by its path relative to the module, with
// language-specific request fields in Extra (name, value, name, value...).
type File struct {
	Path  string
	Test  bool
	Extra []string
}

// Module is a folder the toolchain of a language analyses: a JVM project, a package.json or a pubspec.yaml folder.
type Module struct {
	Dir, Name string
	Files     []File
	ignore    []string // Go: the ignore directives of its go.mod
}

// visit is called for every entry below the start of a walk; for a folder it may return fs.SkipDir.
type visit func(path string, dir bool) error

// walk visits start and everything below it, depth first in the file system's order.
// Paths matched by excludes are left out; a matched folder is skipped whole (spec FR-116).
func walk(start string, excludes *Excludes, fn visit) error {
	info, err := os.Lstat(start)
	if err != nil {
		return err
	}
	if excludes.match(start) {
		return nil // the start lies in an excluded folder
	}
	return walkEntry(start, info.IsDir(), excludes, fn)
}

func walkEntry(path string, dir bool, excludes *Excludes, fn visit) error {
	if excludes.matchOne(path) {
		return nil // excluded: a folder is not descended into, a file left out
	}
	if err := fn(path, dir); err != nil || !dir {
		if errors.Is(err, fs.SkipDir) {
			return nil
		}
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	entries, err := f.ReadDir(-1) // unsorted: the file system's order
	_ = f.Close()
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := walkEntry(filepath.Join(path, e.Name()), e.IsDir(), excludes, fn); err != nil {
			return err
		}
	}
	return nil
}

// skipped tells whether a path relative to a walk's start lies in a folder that is skipped.
func skipped(rel string) bool {
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		if SkipDirs[seg] {
			return true
		}
	}
	return false
}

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

// FindRoots returns the src/{main,test}/{java,kotlin} folders below in, or in itself as a plain
// source root if there is none. With withTests false, test folders are left out. When excludes
// left out every source folder there is, in is no plain source root either (spec FR-116).
func FindRoots(in string, withTests bool, excludes *Excludes) ([]Root, error) {
	found, err := sourceRoots(in, withTests, excludes)
	if err != nil || len(found) > 0 {
		return found, err
	}
	if !excludes.empty() && hasSourceRoot(in, withTests) {
		return nil, nil // the excludes left out every source folder: no plain root either
	}
	return []Root{{Dir: in, ProjectDir: in, Module: filepath.Base(in)}}, nil
}

// hasSourceRoot tells whether there is a source folder below in, excluded or not. It is only a
// probe: a folder it cannot open is skipped, so that one cannot fail the scan or change its answer.
func hasSourceRoot(in string, withTests bool) bool {
	found := false
	_ = filepath.WalkDir(in, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil || !d.IsDir():
			return nil // WalkDir skips a folder it cannot read
		case path != in && SkipDirs[d.Name()]:
			return fs.SkipDir
		case endsWith(path, mains) || withTests && endsWith(path, tests):
			found = true
			return fs.SkipAll
		case endsWith(path, tests):
			return fs.SkipDir
		}
		return nil
	})
	return found
}

// sourceRoots are the src/{main,test}/{java,kotlin} folders below in that excludes leave in.
func sourceRoots(in string, withTests bool, excludes *Excludes) ([]Root, error) {
	var found []Root
	err := walk(in, excludes, func(path string, dir bool) error {
		if !dir {
			return nil
		}
		if path != in && SkipDirs[filepath.Base(path)] {
			return fs.SkipDir
		}
		isMain, isTest := endsWith(path, mains), endsWith(path, tests)
		if !isMain && !isTest {
			return nil
		}
		if isMain || withTests {
			found = append(found, newRoot(path, isTest))
		}
		return fs.SkipDir
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// newRoot is the root of a src/{main,test}/{java,kotlin} folder, in the module of its project.
func newRoot(path string, test bool) Root {
	project := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	r := Root{Dir: path, ProjectDir: project, Module: ModuleName(project), Test: test}
	if app := FlutterApp(project); app != "" {
		r.Module, r.Flutter = flutterModule(app, project), true
	}
	return r
}

// flutterModule names a JVM module below the android/ folder of a Flutter app (FR-069): the one in
// android/app or android/ itself is "android (<app>)", any other is named after its folder's path
// below the app, such as "android/lib (<app>)".
func flutterModule(app, project string) string {
	name := pubspecModuleName(app)
	rel := relSlash(app, project)
	if rel == "android" || rel == "android/app" {
		return "android (" + name + ")"
	}
	return rel + " (" + name + ")"
}

var (
	xmlComment  = regexp.MustCompile(`(?s)<!--.*?-->`)
	xmlParent   = regexp.MustCompile(`(?s)<parent>.*?</parent>`)
	artifactID  = regexp.MustCompile(`<artifactId>\s*([^<\s]+)\s*</artifactId>`)
	pubspecName = regexp.MustCompile(`(?m)^name:\s*['"]?([\w.-]+)`)
)

// FlutterApp is the folder of the Flutter app whose android/ folder holds project (or is project): the
// parent of an android/ folder with a pubspec.yaml. "" if there is none (FR-069).
func FlutterApp(project string) string {
	for d := project; ; d = filepath.Dir(d) {
		if filepath.Base(d) == "android" && isRegular(filepath.Join(filepath.Dir(d), "pubspec.yaml")) {
			return filepath.Dir(d)
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

// ModuleName is the artifactId of the project's pom.xml (not its parent's), else the folder's name.
func ModuleName(project string) string {
	// A pom.xml that is not UTF-8 is not read, as in the former Java core: the module name is part of the
	// keys of saved views (FR-072).
	if data, err := os.ReadFile(filepath.Join(project, "pom.xml")); err == nil && utf8.Valid(data) {
		xml := xmlParent.ReplaceAllString(xmlComment.ReplaceAllString(string(data), ""), "")
		if m := artifactID.FindStringSubmatch(xml); m != nil {
			return m[1]
		}
	}
	if filepath.Dir(project) == project {
		return "project"
	}
	return filepath.Base(project)
}

// JVMFiles returns the .java and the .kt files of the roots (absolute paths, in walk order), each with
// the first root it was found in. module-info.java and package-info.java are left out.
func JVMFiles(roots []Root, excludes *Excludes) (java, kotlin []string, rootOf map[string]int, err error) {
	rootOf = map[string]int{}
	for i, r := range roots {
		err = walk(r.Dir, excludes, func(path string, dir bool) error {
			if dir && path != r.Dir && SkipDirs[filepath.Base(path)] {
				return fs.SkipDir // nothing below a skipped folder is kept
			}
			if _, seen := rootOf[path]; seen || !r.source(path) {
				return nil
			}
			if strings.HasSuffix(path, ".java") {
				java = append(java, path)
			} else {
				kotlin = append(kotlin, path)
			}
			rootOf[path] = i
			return nil
		})
		if err != nil {
			return nil, nil, nil, err
		}
	}
	return java, kotlin, rootOf, nil
}

// source tells whether a path below the root is a file to analyse: in the android/ folder of a Flutter
// app not the GeneratedPluginRegistrant.java that Flutter's tool writes (FR-069).
func (r Root) source(path string) bool {
	return jvmSource(r.Dir, path) && (!r.Flutter || filepath.Base(path) != "GeneratedPluginRegistrant.java")
}

// jvmSource tells whether a path below a root is a .java or .kt file to analyse.
func jvmSource(root, path string) bool {
	name := filepath.Base(path)
	if name == "module-info.java" || name == "package-info.java" {
		return false
	}
	rel, _ := filepath.Rel(root, path)
	return (strings.HasSuffix(name, ".java") || strings.HasSuffix(name, ".kt")) && !skipped(rel)
}

// ToolchainModules returns the folders below in with a package.json (TypeScript/JavaScript) and with
// a pubspec.yaml (Dart), with their files.
func ToolchainModules(in string, excludes *Excludes) (ts, dart []Module, err error) {
	err = walk(in, excludes, func(path string, dir bool) error {
		if !dir {
			return nil
		}
		if path != in && SkipDirs[filepath.Base(path)] {
			return fs.SkipDir
		}
		if isRegular(filepath.Join(path, "package.json")) {
			m, err := tsModule(path, excludes)
			if err != nil {
				return err
			}
			ts = append(ts, m)
		}
		if isRegular(filepath.Join(path, "pubspec.yaml")) {
			m, err := dartModule(path, excludes)
			if err != nil {
				return err
			}
			dart = append(dart, m)
		}
		return nil
	})
	return ts, dart, err
}

func isRegular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

var (
	tsFile = regexp.MustCompile(`^.*\.(ts|tsx|mts|cts|js|jsx|mjs|cjs)$`)
	tsDecl = regexp.MustCompile(`^.*\.d\.[cm]?ts$`)
	tsTest = regexp.MustCompile(`^(?:(?:^|.*/)(?:__tests__|tests?)/.*|.*\.(?:test|spec)\.[^/]+)$`)
)

func tsModule(dir string, excludes *Excludes) (Module, error) {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return Module{}, err
	}
	m := Module{Dir: dir, Name: packageName(data, filepath.Base(dir))}
	err = walk(dir, excludes, func(path string, isDir bool) error {
		if path == dir {
			return nil
		}
		if isDir {
			if SkipDirs[filepath.Base(path)] || exists(filepath.Join(path, "package.json")) {
				return fs.SkipDir // a nested package.json is a module of its own
			}
			return nil
		}
		rel := relSlash(dir, path)
		if tsFile.MatchString(rel) && !tsDecl.MatchString(rel) {
			m.Files = append(m.Files, File{Path: rel, Test: tsTest.MatchString(rel)})
		}
		return nil
	})
	sortFiles(m.Files)
	return m, err
}

// packageName is the name in a package.json, else def.
func packageName(data []byte, def string) string {
	pj, _ := jsonv.Parse(string(data))
	if o, ok := pj.(*jsonv.Object); ok && o.Get("name") != nil {
		return jsonv.Show(o.Get("name"))
	}
	return def
}

var (
	dartMain = []string{"lib", "bin", "web", "tool"}
	dartTest = []string{"test", "integration_test"}
)

func dartModule(dir string, excludes *Excludes) (Module, error) {
	data, err := os.ReadFile(filepath.Join(dir, "pubspec.yaml"))
	if err != nil {
		return Module{}, err
	}
	m := Module{Dir: dir, Name: pubspecNameOr(data, filepath.Base(dir))}
	for i, sub := range append(append([]string{}, dartMain...), dartTest...) {
		root := filepath.Join(dir, sub)
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		test := i >= len(dartMain)
		err := walk(root, excludes, func(path string, _ bool) error {
			rel, _ := filepath.Rel(root, path)
			if strings.HasSuffix(path, ".dart") && !skipped(rel) { // `bin/` is a Dart source folder
				m.Files = append(m.Files, File{Path: relSlash(dir, path), Test: test})
			}
			return nil
		})
		if err != nil {
			return m, err
		}
	}
	sortFiles(m.Files)
	return m, nil
}

// pubspecModuleName is the name in dir/pubspec.yaml, else the folder's name.
func pubspecModuleName(dir string) string {
	data, _ := os.ReadFile(filepath.Join(dir, "pubspec.yaml"))
	return pubspecNameOr(data, filepath.Base(dir))
}

func pubspecNameOr(data []byte, def string) string {
	if n := pubspecName.FindStringSubmatch(string(data)); n != nil {
		return n[1]
	}
	return def
}

func relSlash(base, path string) string {
	rel, _ := filepath.Rel(base, path)
	return filepath.ToSlash(rel)
}

func sortFiles(fs []File) {
	sort.SliceStable(fs, func(i, j int) bool { return fs[i].Path < fs[j].Path })
}
