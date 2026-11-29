// Package discover finds the modules and source files of a scan by their build markers
// (spec/wiki/functional-requirements/FR-002-find-modules-by-their-build-markers.md).
//
// Folders are walked in the order the file system lists them, depth first, as the Java core walks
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
	Index                   int // its place among all roots of the scan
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
}

// visit is called for every entry below the start of a walk; for a folder it may return fs.SkipDir.
type visit func(path string, dir bool) error

// walk visits start and everything below it, depth first in the file system's order.
func walk(start string, fn visit) error {
	info, err := os.Lstat(start)
	if err != nil {
		return err
	}
	return walkEntry(start, info.IsDir(), fn)
}

func walkEntry(path string, dir bool, fn visit) error {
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
		if err := walkEntry(filepath.Join(path, e.Name()), e.IsDir(), fn); err != nil {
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
// source root if there is none. With withTests false, test folders are left out.
func FindRoots(in string, withTests bool) ([]Root, error) {
	var found []Root
	err := walk(in, func(path string, dir bool) error {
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
			project := filepath.Dir(filepath.Dir(filepath.Dir(path)))
			found = append(found, Root{Dir: path, ProjectDir: project, Module: ModuleName(project), Test: isTest})
		}
		return fs.SkipDir
	})
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		found = append(found, Root{Dir: in, ProjectDir: in, Module: filepath.Base(in)})
	}
	return found, nil
}

var (
	xmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	xmlParent  = regexp.MustCompile(`(?s)<parent>.*?</parent>`)
	artifactID = regexp.MustCompile(`<artifactId>[\t\n\x0B\f\r ]*([^<\t\n\x0B\f\r ]+)[\t\n\x0B\f\r ]*</artifactId>`)
	// Java's (?m)^: the start, or after any of Java's line terminators.
	pubspecName = regexp.MustCompile(`(?:^|[\n\r\x{85}\x{2028}\x{2029}])name:[\t\n\x0B\f\r ]*['"]?([\w.-]+)`)
)

// ModuleName is the artifactId of the project's pom.xml (not its parent's), else the folder's name.
func ModuleName(project string) string {
	// A pom.xml that is not UTF-8 is not read, as in the Java core.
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
func JVMFiles(roots []Root) (java, kotlin []string, rootOf map[string]int, err error) {
	rootOf = map[string]int{}
	for i, r := range roots {
		err = walk(r.Dir, func(path string, dir bool) error {
			if dir && path != r.Dir && SkipDirs[filepath.Base(path)] {
				return fs.SkipDir // nothing below a skipped folder is kept
			}
			if _, seen := rootOf[path]; seen || !jvmSource(r.Dir, path) {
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
func ToolchainModules(in string) (ts, dart []Module, err error) {
	err = walk(in, func(path string, dir bool) error {
		if !dir {
			return nil
		}
		if path != in && SkipDirs[filepath.Base(path)] {
			return fs.SkipDir
		}
		if isRegular(filepath.Join(path, "package.json")) {
			m, err := tsModule(path)
			if err != nil {
				return err
			}
			ts = append(ts, m)
		}
		if isRegular(filepath.Join(path, "pubspec.yaml")) {
			m, err := dartModule(path)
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
	tsFile = javaRegexp(`^.*\.(ts|tsx|mts|cts|js|jsx|mjs|cjs)$`)
	tsDecl = javaRegexp(`^.*\.d\.[cm]?ts$`)
	tsTest = javaRegexp(`^(?:(?:^|.*/)(?:__tests__|tests?)/.*|.*\.(?:test|spec)\.[^/]+)$`)
)

// javaRegexp compiles a pattern whose "." is Java's: no line terminator (\n, \r, U+0085, U+2028,
// U+2029), where Go's "." excludes only \n. A "." in a character class or escaped stays literal.
// It handles plain classes only: \Q...\E, a class that starts with "]" and POSIX classes panic.
func javaRegexp(pattern string) *regexp.Regexp {
	for _, unsupported := range []string{`\Q`, "[]", "[^]", "[:"} {
		if strings.Contains(pattern, unsupported) {
			panic("javaRegexp: unsupported " + unsupported + " in " + pattern)
		}
	}
	dot := `[^\n\r\x{85}\x{2028}\x{2029}]`
	var b strings.Builder
	inClass := false
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch {
		case c == '\\' && i+1 < len(pattern):
			b.WriteString(pattern[i : i+2])
			i++
			continue
		case c == '.' && !inClass:
			b.WriteString(dot)
			continue
		case c == '[':
			inClass = true
		case c == ']':
			inClass = false
		}
		b.WriteByte(c)
	}
	return regexp.MustCompile(b.String())
}

func tsModule(dir string) (Module, error) {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return Module{}, err
	}
	m := Module{Dir: dir, Name: packageName(data, filepath.Base(dir))}
	err = walk(dir, func(path string, isDir bool) error {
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

func dartModule(dir string) (Module, error) {
	data, err := os.ReadFile(filepath.Join(dir, "pubspec.yaml"))
	if err != nil {
		return Module{}, err
	}
	m := Module{Dir: dir, Name: filepath.Base(dir)}
	if n := pubspecName.FindStringSubmatch(string(data)); n != nil {
		m.Name = n[1]
	}
	for i, sub := range append(append([]string{}, dartMain...), dartTest...) {
		root := filepath.Join(dir, sub)
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		test := i >= len(dartMain)
		err := walk(root, func(path string, _ bool) error {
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

func relSlash(base, path string) string {
	rel, _ := filepath.Rel(base, path)
	return filepath.ToSlash(rel)
}

func sortFiles(fs []File) {
	sort.SliceStable(fs, func(i, j int) bool { return jsonv.Less(fs[i].Path, fs[j].Path) })
}
