// depviewer extractor for Go (spec/wiki/functional-requirements/FR-053-analyse-go.md and its children):
// the errors a scan counts (FR-110, FR-112).

package main

import (
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// countErrors counts the load's and the type checker's errors of a module, each once; the errors
// of a file that does not parse are only a note, never an error (FR-110, FR-112).
func (e *extractor) countErrors(m *module, unparsed map[string]bool) {
	for _, p := range m.pkgs {
		file := fileOfError(p)
		dots := e.dotImports(p)
		// file + path of each import that failed, true for a dot import: its "undefined: name" is no new error
		failed := map[string]bool{}
		for _, err := range p.Errors {
			if path, ok := strings.CutPrefix(err.Msg, "could not import "); ok {
				k := file(err.Pos) + "\x00" + strings.Fields(path)[0]
				failed[k] = dots[k]
			}
		}
		for _, err := range p.Errors {
			key := err.Pos + " " + err.Msg
			if e.seenErr[key] || !e.counts(err, file(err.Pos), unparsed, failed) {
				continue
			}
			e.seenErr[key] = true
			m.errors++
			m.causeOf(err.Msg, file(err.Pos))
		}
	}
}

// dotImports are the file + path of each dot import of a package, such as import . "example.com/dot".
func (e *extractor) dotImports(p *packages.Package) map[string]bool {
	dots := map[string]bool{}
	for _, f := range p.Syntax {
		for _, imp := range f.Imports {
			if imp.Name != nil && imp.Name.Name == "." {
				path, _ := strconv.Unquote(imp.Path.Value)
				dots[e.pos(f.Package).Filename+"\x00"+path] = true
			}
		}
	}
	return dots
}

// fileOfError gives the file of an error position as it is on disk: the position of a type error
// in a file with //line directives names the generated-from file, such as parser.y.
func fileOfError(p *packages.Package) func(pos string) string {
	onDisk := map[string]string{}
	for _, te := range p.TypeErrors {
		if te.Fset != nil && te.Pos.IsValid() {
			onDisk[te.Fset.Position(te.Pos).String()] = te.Fset.PositionFor(te.Pos, false).Filename
		}
	}
	return func(pos string) string {
		if f, ok := onDisk[pos]; ok {
			return f
		}
		return errFile(pos)
	}
}

// counts tells whether an error is one of its own: not the indented second line of another
// ("\tother declaration of F"), not the type checker's copy of an import cycle the load reports, not
// the "undefined: other" of an import that failed, and not in a file the scan left out or that does
// not parse ("-" is the package clause of such a file).
func (e *extractor) counts(err packages.Error, file string, unparsed, failed map[string]bool) bool {
	switch {
	case strings.HasPrefix(err.Msg, "\t"), strings.Contains(err.Msg, "(import cycle"):
		return false
	case err.Pos == "-":
		return len(unparsed) == 0
	case unparsed[file] || file != "" && !e.ourFiles[file]:
		return false // a file the scan left out, such as a test file with --no-tests
	}
	if name, ok := strings.CutPrefix(err.Msg, "undefined: "); ok {
		for k, dot := range failed {
			if f, path, _ := strings.Cut(k, "\x00"); f == file && (dot || guessName(path, name)) {
				return false
			}
		}
	}
	return true
}

// errFile is the file of an error position "file:line:col", "" without one.
func errFile(pos string) string {
	if m := errPos.FindStringSubmatch(pos); m != nil {
		return m[1]
	}
	return ""
}

func hasParseError(p *packages.Package) bool {
	for _, err := range p.Errors {
		if err.Kind == packages.ParseError {
			return true
		}
	}
	return false
}
