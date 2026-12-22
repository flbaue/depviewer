package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
	"github.com/flbaue/depviewer/internal/toolchain"
)

// found is what discovery found below all inputs.
type found struct {
	roots            []discover.Root
	java, kotlin     []string       // absolute paths, in walk order
	rootOf           map[string]int // file -> index in roots
	ts, dart, goMods []discover.Module
	leftOut          []discover.Clash // files of plain roots left out for another one with their path
}

// trustNote is what a scan with --trust-project says first (FR-105, CON-003).
const trustNote = "--trust-project: code of the project may run and use the network: its own toolchains, javac's annotation processors on the classpath, Go's cgo and the Go toolchains and modules the project names\n"

func scan(o *options, log io.Writer) error {
	res := resources()
	if !isJSON(o.out) {
		if _, err := o.templatePath(res); err != nil {
			return err // before the scan, which would be for nothing
		}
	}
	f, err := discoverAll(o, log)
	if err != nil {
		return err
	}
	o.dirs, o.plainFiles = f.moduleDirs(), f.plainFiles()
	if err := f.announce(log); err != nil {
		return err
	}
	m := model.New()
	if o.trust {
		_, _ = io.WriteString(log, trustNote)
		m.Trusted = true
	}
	errs, tcs, err := extract(o, f, res, m, log)
	if err != nil {
		return err
	}
	title := o.title
	if !o.hasTitle {
		title = filepath.Base(absolute(o.inputs[0]))
	}
	if err := write(o, res, m.JSON(title, now(), errs)); err != nil {
		return err
	}
	out := absolute(o.out)
	if o.internal {
		out = ""
	}
	summary(log, m, out, tcs, dartHinted(tcs))
	return nil
}

// summary prints the size of the model, the file it went to unless that is temporary (spec FR-078),
// and the errors the toolchains other than the jvm one reported. dartHinted: the Dart extractor
// already told the user to run pub get, so the note does not repeat it (FR-006: one hint).
func summary(log io.Writer, m *model.Model, out string, tcs []*toolchain.Toolchain, dartHinted bool) {
	types, members, deps := m.Counts()
	to := ""
	if out != "" {
		to = " -> " + out
	}
	_, _ = fmt.Fprintf(log, "%d types, %d members, %d dependencies (%d distinct)%s\n", types, members, deps, len(m.Edges), to)
	for _, tc := range tcs[1:] {
		if tc.Errors == 0 {
			continue
		}
		hint := ""
		if tc.Language == "dart" && !dartHinted {
			hint = " (unresolved imports? run 'dart pub get' / 'flutter pub get' in the project)"
		}
		if tc.Language == "go" {
			hint = " (unresolved imports? run 'go mod download' in the module)"
		}
		_, _ = fmt.Fprintf(log, "note: %d %s errors reported by the %s toolchain%s\n", tc.Errors, tc.Label, tc.Label, hint)
	}
}

// dartHinted tells whether a Dart package the extractor received files of has no
// .dart_tool/package_config.json in its folder or a parent, for which the extractor prints the pub
// get hint itself.
func dartHinted(tcs []*toolchain.Toolchain) bool {
	for _, tc := range tcs {
		if tc.Language != "dart" {
			continue
		}
		for _, dir := range tc.Sent {
			if !hasPackageConfig(dir) {
				return true
			}
		}
	}
	return false
}

// hasPackageConfig is the Dart extractor's test: a package_config.json in dir or a parent folder,
// anything but a folder, as Dart's File.existsSync sees it.
func hasPackageConfig(dir string) bool {
	for d := dir; ; d = filepath.Dir(d) {
		if info, err := os.Stat(filepath.Join(d, ".dart_tool", "package_config.json")); err == nil && !info.IsDir() {
			return true
		}
		if filepath.Dir(d) == d {
			return false
		}
	}
}

func discoverAll(o *options, log io.Writer) (*found, error) {
	f := &found{}
	excludes, err := o.buildExcludes(log)
	if err != nil {
		return nil, err
	}
	for _, in := range o.inputs {
		abs := absolute(in)
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			return nil, fail("not a directory: " + in)
		}
		roots, err := discover.FindRoots(abs, !o.noTests, excludes)
		if err != nil {
			return nil, err
		}
		f.roots = append(f.roots, roots...)
	}
	f.settleRoots(log)
	for _, in := range o.inputs {
		ts, dart, err := discover.ToolchainModules(absolute(in), excludes)
		if err != nil {
			return nil, err
		}
		f.ts, f.dart = append(f.ts, ts...), append(f.dart, dart...)
		gom, err := discover.GoModules(absolute(in), excludes)
		if err != nil {
			return nil, err
		}
		f.goMods = append(f.goMods, gom...)
	}
	f.java, f.kotlin, f.rootOf, err = discover.JVMFiles(f.roots, excludes)
	return f, err
}

// settleRoots settles the roots of all inputs, numbers them and prints the notes on plain roots: one
// per root next to src/<set>/{java,kotlin} folders (FR-117) and one per file left out because its
// module has another one with its path (FR-118).
func (f *found) settleRoots(log io.Writer) {
	var clashes []discover.Clash
	f.roots, clashes = discover.SettlePlain(f.roots)
	for i := range f.roots {
		r := &f.roots[i]
		r.Index = i
		if !r.Outside {
			continue
		}
		files := "1 file"
		if n := len(r.Files()); n != 1 {
			files = strconv.Itoa(n) + " files"
		}
		_, _ = fmt.Fprintf(log, "note: %s is outside every src/<set>/{java,kotlin} folder: %s scanned as module %s\n", shortPath(r.Dir), files, r.Module)
	}
	f.leftOut = clashes
	for _, c := range clashes {
		_, _ = fmt.Fprintf(log, "note: %s is left out: module %s already has %s with the same path\n", shortPath(c.Dropped), c.Module, shortPath(c.Kept))
	}
}

// shortPath is path relative to the current folder when it lies in it, else path.
func shortPath(path string) string {
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, path); err == nil && filepath.IsLocal(rel) {
			return rel
		}
	}
	return path
}

// archExcludes are the "exclude" globs of an architecture file and the folder they are relative
// to (spec FR-116); empty when there is no file or it could not be used.
type archExcludes struct {
	globs []string
	dir   string
}

// buildExcludes builds the exclude globs of a scan (spec FR-116): the command-line --exclude
// globs, plus the "exclude" list of the architecture file that check or query read, else of the
// file given with --views, else of architecture.json in the first scanned folder.
func (o *options) buildExcludes(log io.Writer) (*discover.Excludes, error) {
	ax := o.arch
	if ax == nil && o.hasViews {
		a, err := arch.Load(o.views) // read as today: an unusable file fails the scan
		if err != nil {
			var inv *arch.Invalid
			if errors.As(err, &inv) {
				return nil, fail("--views " + inv.Msg)
			}
			return nil, err
		}
		ax = &archExcludes{a.Excludes(), filepath.Dir(absolute(o.views))}
	}
	if ax == nil {
		ax = foundArchExcludes(o.inputs, log)
	}
	excludes, err := discover.NewExcludes(o.inputs, o.exclude, ax.globs, ax.dir)
	if err != nil { // the architecture file's globs are checked when it is read
		return nil, bad("--exclude: " + err.Error())
	}
	return excludes, nil
}

// foundArchExcludes reads only the "exclude" list of architecture.json in the first folder. The
// file is optional: without it nothing is printed, and when it cannot be used a warning is.
func foundArchExcludes(inputs []string, log io.Writer) *archExcludes {
	dir := "."
	if len(inputs) > 0 {
		dir = inputs[0]
	}
	f := filepath.Join(dir, "architecture.json")
	if _, err := os.Stat(f); err != nil {
		return &archExcludes{}
	}
	globs, err := arch.ReadExcludes(f)
	if err != nil {
		_, _ = fmt.Fprintf(log, "warning: %v; scanning without its exclude list\n", err)
		return &archExcludes{}
	}
	return &archExcludes{globs, filepath.Dir(absolute(f))}
}

func fileCount(ms []discover.Module) (files, modules int) {
	for _, m := range ms {
		files += len(m.Files)
		if len(m.Files) > 0 {
			modules++
		}
	}
	return files, modules
}

// announce prints what the scan will analyse, or fails if there is nothing.
func (f *found) announce(log io.Writer) error {
	tsFiles, tsModules := fileCount(f.ts)
	dartFiles, _ := fileCount(f.dart)
	goFiles, goModules := fileCount(f.goMods)
	if len(f.java)+len(f.kotlin)+tsFiles+dartFiles+goFiles == 0 {
		return fail("no source files found (.java, .kt, .ts/.js, .dart, .go)")
	}
	var what []string
	if len(f.java)+len(f.kotlin) > 0 {
		what = append(what, fmt.Sprintf("%d Java and %d Kotlin files in %d module(s)", len(f.java), len(f.kotlin), f.jvmModuleCount()))
	}
	if tsFiles > 0 {
		what = append(what, fmt.Sprintf("%d TypeScript/JavaScript files in %d module(s)", tsFiles, tsModules))
	}
	if dartFiles > 0 {
		what = append(what, fmt.Sprintf("%d Dart files in %d module(s)", dartFiles, len(f.dart)))
	}
	if goFiles > 0 {
		what = append(what, fmt.Sprintf("%d Go files in %d module(s)", goFiles, goModules))
	}
	_, err := fmt.Fprintf(log, "Scanning %s...\n", strings.Join(what, ", "))
	return err
}

// jvmModuleCount is the number of module names among the roots that hold a file.
func (f *found) jvmModuleCount() int {
	used := map[int]bool{}
	for _, r := range f.rootOf {
		used[r] = true
	}
	names := map[string]bool{}
	for i, r := range f.roots {
		if used[i] {
			names[r.Module] = true
		}
	}
	return len(names)
}

// jvmModules groups the Java and Kotlin files by project, Kotlin first as the jvm extractor declares
// it first. The request groups files by module; `order` is each file's place among all, which the
// extractor restores and the model follows.
func (f *found) jvmModules() []discover.Module {
	type project struct{ dir, module string } // a plain root may lie in a project's folder
	var ms []discover.Module
	at := map[project]int{}
	order := 0
	for _, files := range [][]string{f.kotlin, f.java} {
		for _, path := range files {
			r := f.roots[f.rootOf[path]]
			i, ok := at[project{r.ProjectDir, r.Module}]
			if !ok {
				i = len(ms)
				at[project{r.ProjectDir, r.Module}] = i
				ms = append(ms, discover.Module{Dir: r.ProjectDir, Name: r.Module})
			}
			rel, _ := filepath.Rel(r.ProjectDir, path)
			ms[i].Files = append(ms[i].Files, discover.File{Path: filepath.ToSlash(rel), Test: r.Test,
				Extra: []string{"sourceRoot", strconv.Itoa(r.Index), "order", strconv.Itoa(order)}})
			order++
		}
	}
	return ms
}

// sourceRoots are every root the scan found, for the jvm extractor's request.
func (f *found) sourceRoots() []any {
	l := []any{}
	for _, r := range f.roots {
		o := jsonv.NewObject().Set("dir", r.Dir).Set("project", r.ProjectDir).Set("module", r.Module).Set("test", r.Test)
		if len(r.Builds) > 0 {
			o.Set("builds", anys(r.Builds))
		}
		l = append(l, o)
	}
	return l
}

// leftOutFiles are the files left out for another one with their path, for the jvm extractor: a compiled
// class may come from one of them.
func (f *found) leftOutFiles() []any {
	l := []any{}
	for _, c := range f.leftOut {
		l = append(l, jsonv.NewObject().Set("name", filepath.Base(c.Dropped)).Set("package", c.Package).
			Set("dir", c.Root.Dir).Set("module", c.Module).Set("builds", anys(c.Root.Builds)))
	}
	return l
}

func anys(l []string) []any {
	out := make([]any, len(l))
	for i, s := range l {
		out[i] = s
	}
	return out
}

// toolchains are the extractors of a scan, in their order. --trust-project reaches the jvm and Go
// extractors, which then let the project's annotation processors, cgo, toolchains and downloads run
// (FR-105, FR-109).
func toolchains(o *options, f *found, res toolchain.Resources, m *model.Model, log io.Writer) []*toolchain.Toolchain {
	jvm := toolchain.New("jvm", "Java/Kotlin", res, m, log)
	jvm.Required = true
	jvm.Options.Set("sourceRoots", f.sourceRoots())
	if o.hasCP {
		jvm.Options.Set("classpath", o.cp)
	}
	if o.classes {
		jvm.Options.Set("classes", true)
		jvm.Options.Set("leftOut", f.leftOutFiles())
	}
	golang := toolchain.New("go", "Go", res, m, log)
	if o.trust {
		jvm.Options.Set("trust", true)
		golang.Options.Set("trust", true)
	}
	tcs := []*toolchain.Toolchain{jvm, toolchain.New("typescript", "TypeScript/JavaScript", res, m, log),
		toolchain.New("dart", "Dart", res, m, log), golang}
	for _, tc := range tcs {
		tc.Trusted = o.trust
	}
	return tcs
}

// extract runs the jvm, TypeScript, Dart and Go extractors and returns the errors they reported.
func extract(o *options, f *found, res toolchain.Resources, m *model.Model, log io.Writer) (int, []*toolchain.Toolchain, error) {
	var withFiles []discover.Module
	for _, t := range f.ts {
		if len(t.Files) > 0 {
			withFiles = append(withFiles, t)
		}
	}
	tcs := toolchains(o, f, res, m, log)
	modules := [][]discover.Module{f.jvmModules(), withFiles, f.dart, f.goMods}
	errs := 0
	for i, tc := range tcs {
		if err := tc.Scan(modules[i], !o.noTests); err != nil {
			return 0, nil, err
		}
		errs += tc.Errors
	}
	return errs, tcs, nil
}

// write writes the model as JSON or embedded in the viewer, with the views of --views resolved
// against it when they carry patterns or rules (spec FR-073).
func write(o *options, res toolchain.Resources, json string) error {
	if isJSON(o.out) {
		return writeOut(o.out, []byte(json))
	}
	template, err := o.templatePath(res)
	if err != nil {
		return err
	}
	views, embed, err := o.viewsJSON(json)
	if err != nil {
		return err
	}
	html, err := viewerHTML(template, json, views, embed)
	if err != nil {
		return err
	}
	return writeOut(o.out, []byte(html))
}

// viewsJSON is the views text to embed with --views: the file as it is, or resolved against the model.
func (o *options) viewsJSON(modelJSON string) (string, bool, error) {
	if !o.hasViews {
		return "", false, nil
	}
	a, err := arch.Load(o.views)
	if err != nil {
		var inv *arch.Invalid
		if errors.As(err, &inv) {
			return "", false, fail("--views " + inv.Msg)
		}
		return "", false, err
	}
	v := strings.TrimSpace(a.Text)
	if len(a.ViewsWithPatterns()) > 0 || a.HasRules() {
		if v, err = arch.ResolvedViews(a, modelJSON); err != nil {
			return "", false, err
		}
	}
	return v, true, nil
}
