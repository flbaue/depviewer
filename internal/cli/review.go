package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// The check in code review (spec FR-048): the SARIF report (FR-049) and the check of the files a
// change touches (FR-050).

// stdin is where --changed - reads the list; nil is os.Stdin.
var stdin io.Reader

// readChanged reads the list of --changed: one path per line, relative to the current folder or
// absolute, "-" for stdin. It returns the paths with "/" and every end of them after a "/", so that a
// path also names a file of a model whose path is relative to its module's folder.
func readChanged(file string) (map[string]bool, error) {
	var text string
	if file == "-" {
		in := stdin
		if in == nil {
			in = os.Stdin
		}
		data, err := io.ReadAll(in)
		if err != nil {
			return nil, bad("--changed -: cannot read stdin (" + err.Error() + ")")
		}
		text = string(data)
	} else {
		var err error
		if text, err = readText(file); err != nil {
			return nil, err
		}
	}
	cwd, _ := os.Getwd()
	out := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		p := strings.TrimRight(line, "\r")
		if p == "" {
			continue
		}
		if filepath.IsAbs(p) {
			if rel, err := filepath.Rel(cwd, p); err == nil {
				p = rel
			}
		}
		p = filepath.ToSlash(filepath.Clean(p))
		out[p] = true
		for i := strings.Index(p, "/"); i >= 0; i = strings.Index(p, "/") {
			p = p[i+1:]
			out[p] = true
		}
	}
	return out, nil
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
		file := filepath.Join(dirs[0], filepath.FromSlash(p))
		for _, d := range dirs[1:] { // modules of one name: the first that has the file
			if _, err := os.Stat(file); err == nil {
				break
			}
			file = filepath.Join(d, filepath.FromSlash(p))
		}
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

// touched is the violations whose source is in a file of --changed (FR-050).
func (r *checkRun) touched(m *checkModel, all []*arch.Violation) []*arch.Violation {
	g := m.graph
	listed := make([]bool, g.N)
	for i := 0; i < g.N; i++ {
		listed[i] = g.Kind[i] == "file" && g.Path(i) != "" && r.changed[m.locate(i)]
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
	s := &arch.SARIF{Views: views, Graph: m.graph, Groups: f.groups, Locate: m.locate, Version: version(), Baseline: r.given["baseline"]}
	_, err := io.WriteString(stdout, jsonv.Write(s.Report(vs))+"\n")
	return err
}
