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
	text = strings.TrimPrefix(text, "\ufeff") // the byte order mark Windows PowerShell 5.1 writes in UTF-8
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
	for _, ms := range [][]discover.Module{f.ts, f.dart, f.goMods} {
		for _, m := range ms {
			add(m.Name, m.Dir)
		}
	}
	return dirs
}

// moduleFile is a file as the model names it: by its module and its path in it.
type moduleFile struct{ module, path string }

// plainFiles are the files of the plain source roots. Several roots can form one module, and a file
// left out because another root has its path (FR-118) still lies in its folder, so the folders alone
// do not tell which one is in the model.
func (f *found) plainFiles() map[moduleFile]string {
	files := map[moduleFile]string{}
	for _, r := range f.roots {
		for _, file := range r.Files() {
			if rel, err := filepath.Rel(r.ProjectDir, file); err == nil {
				files[moduleFile{r.Module, filepath.ToSlash(rel)}] = file
			}
		}
	}
	return files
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
		file := m.plainFiles[moduleFile{m.graph.Module[i], p}]
		if file == "" {
			file = inDirs(dirs, filepath.FromSlash(p))
		}
		if rel, err := filepath.Rel(m.wd(), file); err == nil {
			p = filepath.ToSlash(rel)
		}
	}
	if m.paths == nil {
		m.paths = map[int]string{}
	}
	m.paths[i] = p
	return p
}

// locations are the paths of node i's file in every folder of its module's name, relative to the
// current folder: the model has one module per name, so a file of modules of one name may be in
// any of their folders. The place of a plain root's file is known. On a model without folders, the model's path.
func (m *checkModel) locations(i int) []string {
	dirs := m.dirs[m.graph.Module[i]]
	if len(dirs) < 2 || m.plainFiles[moduleFile{m.graph.Module[i], m.graph.Path(i)}] != "" {
		return []string{m.locate(i)}
	}
	var out []string
	for _, d := range dirs {
		if rel, err := filepath.Rel(m.wd(), filepath.Join(d, filepath.FromSlash(m.graph.Path(i)))); err == nil {
			out = append(out, filepath.ToSlash(rel))
		}
	}
	return out
}

// wd is the current folder, read once per model.
func (m *checkModel) wd() string {
	if m.cwd == "" {
		m.cwd, _ = os.Getwd()
	}
	return m.cwd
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

// touched is the violations whose source is in a file of --changed (FR-050). A file of modules of
// one name is listed when it is listed in any of their folders.
func (r *checkRun) touched(m *checkModel, all []*arch.Violation) []*arch.Violation {
	g := m.graph
	listed := make([]bool, g.N)
	for i := 0; i < g.N; i++ {
		if g.Kind[i] != "file" || g.Path(i) == "" {
			continue
		}
		for _, p := range m.locations(i) {
			listed[i] = listed[i] || r.changed.names(p, len(m.dirs) > 0)
		}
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
func (r *checkRun) sarif(m *checkModel, f *checkFound, vs []*arch.Violation, gaps *arch.Gaps, stdout io.Writer) error {
	var views []*jsonv.Object
	for _, v := range r.views {
		if r.checked[v] {
			views = append(views, v)
		}
	}
	s := &arch.SARIF{Views: views, Graph: m.graph, Groups: f.groups, Locate: m.locate, Version: version(),
		Baseline: r.given["baseline"], Fallback: relative(r.rules), Gaps: gaps, Failed: r.incomplete(gaps) != nil}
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
