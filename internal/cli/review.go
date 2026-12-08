package cli

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// The check in code review (spec FR-048): the SARIF report (FR-049) and the check of the files a
// change touches (FR-050).

// stdin is where --changed - reads the list; nil is os.Stdin.
var stdin io.Reader

// changedFiles is the list of --changed: the paths, relative to the current folder and with "/", and
// every end of them after a "/".
type changedFiles struct{ paths, ends map[string]bool }

// names tells whether a listed path names the file at p, the path locate gives it: when check
// scanned, the same path; on a model, whose paths are relative to module folders the core does not
// know, also a listed path that ends with "/" and p.
func (c *changedFiles) names(p string, scanned bool) bool {
	return c.paths[p] || !scanned && c.ends[p]
}

// readChanged reads the list of --changed: one path per line, relative to the current folder or
// absolute, "-" for stdin; a line in double quotes is unquoted.
func readChanged(file string) (*changedFiles, error) {
	text, err := readList(file)
	if err != nil {
		return nil, err
	}
	cwd, _ := os.Getwd()
	out := &changedFiles{paths: map[string]bool{}, ends: map[string]bool{}}
	for _, line := range strings.Split(text, "\n") {
		p := changedPath(strings.TrimRight(line, "\r"), cwd)
		if p == "" {
			continue
		}
		out.paths[p] = true
		for i := strings.Index(p, "/"); i >= 0; i = strings.Index(p, "/") {
			p = p[i+1:]
			out.ends[p] = true
		}
	}
	return out, nil
}

// readList is the text of the list file, or of stdin for "-".
func readList(file string) (string, error) {
	if file != "-" {
		return readText(file)
	}
	in := stdin
	if in == nil {
		in = os.Stdin
	}
	data, err := io.ReadAll(in)
	if err != nil {
		return "", bad("--changed -: cannot read stdin (" + err.Error() + ")")
	}
	return string(data), nil
}

// changedPath is a line of the list as a clean path with "/", relative to the current folder when it
// is absolute; "" for an empty line.
func changedPath(line, cwd string) string {
	if line == "" {
		return ""
	}
	p := line
	if q, err := strconv.Unquote(p); err == nil && strings.HasPrefix(p, `"`) {
		p = q // git diff quotes a path with unusual characters, in the escapes Go reads
	}
	if filepath.IsAbs(p) {
		if rel, err := filepath.Rel(cwd, p); err == nil {
			p = rel
		}
	}
	return filepath.ToSlash(filepath.Clean(p))
}

// moduleDirs are the folders of the modules the scan analyses, by module name: where the SARIF report
// and check --changed find the files of the model.
func (f *found) moduleDirs() map[string][]string {
	dirs := map[string][]string{}
	add := func(name, dir string) {
		for _, d := range dirs[name] {
			if d == dir {
				return
			}
		}
		dirs[name] = append(dirs[name], dir)
	}
	for _, r := range f.roots {
		add(r.Module, r.ProjectDir)
	}
	for _, ms := range [][]discover.Module{f.ts, f.dart} {
		for _, m := range ms {
			add(m.Name, m.Dir)
		}
	}
	return dirs
}

// locate is the path of node i's file as the SARIF report and --changed name it: relative to the
// current folder, in the module's folder, when check scanned; the model's path, relative to the
// module's folder, for --model or when no folder fits.
func (m *checkModel) locate(i int) string {
	if p, ok := m.paths[i]; ok {
		return p
	}
	p := m.graph.Path(i)
	dirs := m.dirs[m.graph.Module[i]]
	if p != "" && len(dirs) > 0 {
		file := inDirs(dirs, filepath.FromSlash(p))
		if m.cwd == "" {
			m.cwd, _ = os.Getwd()
		}
		if rel, err := filepath.Rel(m.cwd, file); err == nil {
			p = filepath.ToSlash(rel)
		}
	}
	if m.paths == nil {
		m.paths = map[int]string{}
	}
	m.paths[i] = p
	return p
}

// inDirs is the file p in the first of the folders that has it, else in the first folder. Modules
// of one name have several folders.
func inDirs(dirs []string, p string) string {
	if len(dirs) > 1 {
		for _, d := range dirs {
			if _, err := os.Stat(filepath.Join(d, p)); err == nil {
				return filepath.Join(d, p)
			}
		}
	}
	return filepath.Join(dirs[0], p)
}

// touched is the violations whose source is in a file of --changed (FR-050).
func (r *checkRun) touched(m *checkModel, all []*arch.Violation) []*arch.Violation {
	g := m.graph
	listed := make([]bool, g.N)
	for i := 0; i < g.N; i++ {
		listed[i] = g.Kind[i] == "file" && g.Path(i) != "" && r.changed.names(m.locate(i), len(m.dirs) > 0)
	}
	out := []*arch.Violation{}
	for _, v := range all {
		if arch.Touches(v, g, listed) {
			out = append(out, v)
		}
	}
	return out
}

// sarif writes the SARIF report of the views checked.
func (r *checkRun) sarif(m *checkModel, f *checkFound, vs []*arch.Violation, stdout io.Writer) error {
	var views []*jsonv.Object
	for _, v := range r.views {
		if r.checked[v] {
			views = append(views, v)
		}
	}
	s := &arch.SARIF{Views: views, Graph: m.graph, Groups: f.groups, Locate: m.locate, Version: version(),
		Baseline: r.given["baseline"], Fallback: relative(r.rules)}
	_, err := io.WriteString(stdout, jsonv.Write(s.Report(vs))+"\n")
	return err
}

// relative is a file's path relative to the current folder, with "/", or as given if there is none.
func relative(file string) string {
	if cwd, err := os.Getwd(); err == nil {
		if abs, err := filepath.Abs(file); err == nil {
			if rel, err := filepath.Rel(cwd, abs); err == nil {
				return filepath.ToSlash(rel)
			}
		}
	}
	return filepath.ToSlash(file)
}
