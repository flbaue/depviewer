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
	return folderName(project)
}

// folderName is the name of a folder, "project" for the root of the file system.
func folderName(dir string) string {
	if filepath.Dir(dir) == dir {
		return "project"
	}
	return filepath.Base(dir)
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
	// (?s): the name of a folder can have a line break.
	tsFile = regexp.MustCompile(`(?s)^.*\.(ts|tsx|mts|cts|js|jsx|mjs|cjs)$`)
	tsDecl = regexp.MustCompile(`(?s)^.*\.d\.[cm]?ts$`)
	tsTest = regexp.MustCompile(`(?s)^(?:(?:^|.*/)(?:__tests__|tests?)/.*|.*\.(?:test|spec)\.[^/]+)$`)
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
