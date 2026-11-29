package toolchain

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// run is the modules of one extractor run with the choice of each. They share one toolchain but may
// have found it in different places.
type run struct {
	modules []*discover.Module
	choices []*choice
}

func (r *run) add(m *discover.Module, c *choice) {
	r.modules = append(r.modules, m)
	r.choices = append(r.choices, c)
}

func (r *run) names() string { return names(r.modules) }

func names(ms []*discover.Module) string {
	n := make([]string, len(ms))
	for i, m := range ms {
		n[i] = m.Name
	}
	return strings.Join(n, ", ")
}

// group returns the run's modules grouped by a text of their choice, in order of first appearance.
func (r *run) group(by func(*choice) string) (keys []string, groups map[string][]int) {
	groups = map[string][]int{}
	for i, c := range r.choices {
		k := by(c)
		if groups[k] == nil {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], i)
	}
	return keys, groups
}

func (r *run) pick(idx []int) []*discover.Module {
	ms := make([]*discover.Module, len(idx))
	for i, x := range idx {
		ms[i] = r.modules[x]
	}
	return ms
}

// run runs the extractor once for a run's modules and merges its fragment.
func (t *Toolchain) run(r *run, tests bool) error {
	// The log names each place the toolchain was found.
	places, byPlace := r.group((*choice).String)
	for _, p := range places {
		t.printf("%s: %s for %s\n", t.Label, p, names(r.pick(byPlace[p])))
	}
	input, err := os.CreateTemp("", "depviewer-"+t.Language+"*.json")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(input.Name()) }()
	_, err = input.WriteString(jsonv.Write(t.request(r, tests)))
	if cerr := input.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	frag, err := t.fragment(r, input.Name())
	if frag == nil || err != nil {
		return err
	}
	t.merge(r.modules[0].Name, frag)
	// One provenance entry per source, so each module's source is recorded (spec FR-011).
	sources, bySource := r.group(func(c *choice) string { return jsonv.Key(c.source) })
	for _, s := range sources {
		idx := bySource[s]
		t.record(frag, r.pick(idx), r.choices[idx[0]])
	}
	return nil
}

// fragment runs the extractor and returns its fragment, or nil when the run is skipped.
func (t *Toolchain) fragment(r *run, request string) (*jsonv.Object, error) {
	cmd := append(append([]string{}, r.choices[0].command...), request)
	c := command(cmd[0], cmd[1:]...)
	c.Stderr = t.log
	raw, err := c.Output()
	out := jsonv.Decode(raw)
	code, err := exitCode(err)
	if err != nil {
		return nil, t.skip(fmt.Sprintf("extractor failed for %s (%v)", r.names(), err))
	}
	if err := t.keep(request, out); err != nil { // as in the Java core, a run that cannot be kept is skipped
		return nil, t.skip(fmt.Sprintf("extractor failed for %s (%v)", r.names(), err))
	}
	if code != 0 {
		return nil, t.skip(fmt.Sprintf("extractor failed for %s (exit code %d)", r.names(), code))
	}
	parsed, err := jsonv.Parse(out)
	if err != nil {
		return nil, t.skip(fmt.Sprintf("extractor failed for %s (%v)", r.names(), err))
	}
	frag, ok := parsed.(*jsonv.Object)
	if !ok {
		return nil, t.skip("the extractor printed no fragment for " + r.names())
	}
	if c := frag.Get("contract"); !isContract(c) {
		return nil, t.skip(fmt.Sprintf("the extractor printed contract %s, this depviewer reads contract %d; %s", contractText(c), Contract, r.names()))
	}
	// Checked first, so nothing of a broken fragment enters the model.
	if bad := Invalid(frag); bad != "" {
		return nil, t.skip("the extractor printed a broken fragment for " + r.names() + " (" + bad + ")")
	}
	return frag, nil
}

// exitCode turns the error of a finished command into its exit code; a process killed by a signal
// gets 128 plus the signal, as Java reports it. The error stays only if the command did not run.
func exitCode(err error) (int, error) {
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		return 0, err
	}
	if s, ok := ee.Sys().(interface {
		Signaled() bool
		Signal() syscall.Signal
	}); ok && s.Signaled() {
		return 128 + int(s.Signal()), nil
	}
	return ee.ExitCode(), nil
}

// request is the request of one run: modules, files with their module and test flag, options, the toolchain.
func (t *Toolchain) request(r *run, tests bool) *jsonv.Object {
	c := r.choices[0]
	opts := jsonv.NewObject().Set("tests", tests)
	for _, k := range t.Options.Keys() {
		opts.Set(k, t.Options.Get(k))
	}
	var modules, files []any
	for _, m := range r.modules {
		modules = append(modules, jsonv.NewObject().Set("name", m.Name).Set("root", m.Dir))
		files = append(files, requestFiles(m, tests)...)
	}
	return jsonv.NewObject().Set("contract", Contract).Set("language", t.Language).
		Set("root", r.modules[0].Dir). // the first module, for extractors that read one module
		Set("module", r.modules[0].Name).
		Set("toolchain", jsonv.NewObject().Set("tool", c.tool).Set("version", c.version).Set("path", c.path)).
		Set("options", opts).Set("modules", orEmpty(modules)).Set("files", orEmpty(files))
}

func requestFiles(m *discover.Module, tests bool) []any {
	var files []any
	for _, f := range m.Files {
		if !tests && f.Test {
			continue
		}
		o := jsonv.NewObject().Set("path", f.Path).Set("test", f.Test).Set("module", m.Name).Set("root", m.Dir)
		for i := 0; i+1 < len(f.Extra); i += 2 { // language-specific fields
			o.Set(f.Extra[i], f.Extra[i+1])
		}
		files = append(files, o)
	}
	return files
}

func orEmpty(l []any) []any {
	if l == nil {
		return []any{}
	}
	return l
}

// record adds the provenance of a run's modules from one source: the fragment's `languages`, else the run's language.
func (t *Toolchain) record(frag *jsonv.Object, ms []*discover.Module, c *choice) {
	mods := distinct(ms)
	langs, ok := frag.Get("languages").([]any)
	if !ok {
		t.model.Provenance(t.Language, mods, c.tool, c.version, c.source, c.exact, c.extractor, c.extractorVersion)
		return
	}
	for _, o := range langs {
		a, ok := o.(*jsonv.Object)
		if !ok {
			continue
		}
		in := mods
		if l, ok := a.Get("modules").([]any); ok {
			in = retain(mods, l)
		}
		if len(in) == 0 {
			continue
		}
		t.model.Provenance(jsonv.Str(a.Get("language")), in, or(a.Get("tool"), c.tool), or(a.Get("version"), c.version),
			or(a.Get("source"), c.source), a.Get("exact") != false, c.extractor, c.extractorVersion)
	}
}

func or(v, def any) any {
	if v == nil {
		return def
	}
	return jsonv.Str(v)
}

func distinct(ms []*discover.Module) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range ms {
		if !seen[m.Name] {
			seen[m.Name] = true
			out = append(out, m.Name)
		}
	}
	return out
}

func retain(names []string, keep []any) []string {
	out := []string{}
	for _, n := range names {
		for _, k := range keep {
			if k == n {
				out = append(out, n)
				break
			}
		}
	}
	return out
}

// keep saves a run's request and raw fragment in DEPVIEWER_FRAGMENTS, for test/checks/contract.py.
func (t *Toolchain) keep(request, fragment string) error {
	dir := os.Getenv("DEPVIEWER_FRAGMENTS")
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	t.kept++
	name := filepath.Join(dir, t.Language+"-"+strconv.Itoa(t.kept))
	data, err := os.ReadFile(request)
	if err == nil {
		err = os.WriteFile(name+".request.json", data, 0o644)
	}
	if err == nil {
		err = os.WriteFile(name+".fragment.json", []byte(fragment), 0o644)
	}
	return err
}

// extractorCommand is the command that runs the extractor with a candidate's toolchain, or nil if
// it cannot be set up.
func (t *Toolchain) extractorCommand(c candidate) []string {
	switch t.Language {
	case "jvm":
		// Heap and stack options for the analysis, which runs there (FR-072): every word, no quoting.
		cmd := []string{c.location}
		for _, w := range strings.Split(os.Getenv("DEPVIEWER_JAVA_OPTS"), " ") {
			if w != "" {
				cmd = append(cmd, w)
			}
		}
		return append(cmd, "-cp", t.res.JVMExtractor, "depviewer.JvmExtractor")
	case "typescript":
		return []string{t.node, t.home("extractors", "typescript", "extract.mjs")}
	}
	return t.dartCommand(c.location)
}

func (t *Toolchain) dartCommand(dart string) []string {
	dir := t.home("extractors", "dart")
	config := filepath.Join(dir, ".dart_tool", "package_config.json")
	if _, done := t.pubGet[dart]; !done && !exists(config) {
		t.printf("%s: installing the extractor's dependencies (dart pub get, one time)...\n", t.Label)
		ok := t.setup(dir, []string{dart, "pub", "get"}, "") == 0
		t.pubGet[dart] = ok
		if !ok {
			t.printf("%s: 'dart pub get' failed in %s, trying the next Dart SDK\n", t.Label, dir)
		}
	}
	if ok, done := t.pubGet[dart]; done && !ok {
		return nil
	}
	return []string{dart, "--packages=" + config, filepath.Join(dir, "bin", "extract.dart")}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// pinnedTypeScript installs the extractor's pinned TypeScript with npm ci on first use.
func (t *Toolchain) pinnedTypeScript() bool {
	if t.pinnedReady != nil {
		return *t.pinnedReady
	}
	dir := t.home("extractors", "typescript")
	ready := true
	if !exists(filepath.Join(dir, "node_modules", "typescript", "package.json")) {
		t.printf("%s: installing the extractor's pinned TypeScript (npm ci, one time)...\n", t.Label)
		if t.setup(dir, []string{npmBeside(t.node), "ci", "--no-audit", "--no-fund", "--loglevel=error"}, t.node) != 0 {
			t.printf("%s: 'npm ci' failed in %s\n", t.Label, dir)
			ready = false
		}
	}
	t.pinnedReady = &ready
	return ready
}

// npmBeside is the npm next to the node that runs the extractor, else the one on the PATH.
func npmBeside(node string) string {
	if strings.ContainsRune(node, filepath.Separator) {
		npm := filepath.Join(filepath.Dir(node), "npm")
		if isExecutable(npm) {
			return npm
		}
	}
	return "npm"
}

// setup runs a setup command in dir; with nodeBin, its folder comes first on the PATH (npm needs node).
func (t *Toolchain) setup(dir string, cmd []string, nodeBin string) int {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.printf("extractor folder missing: %s\n", dir)
		return -1
	}
	c := command(cmd[0], cmd[1:]...)
	c.Dir = dir
	c.Stderr = t.log
	if strings.ContainsRune(nodeBin, filepath.Separator) { // for the child only, as in Java
		c.Env = append(os.Environ(), "PATH="+filepath.Dir(nodeBin)+string(filepath.ListSeparator)+os.Getenv("PATH"))
	}
	if p := lookFrom(dir, cmd[0], os.Getenv("PATH")); p != "" {
		c.Path, c.Err = p, nil
	}
	code, err := exitCode(c.Run())
	if err != nil {
		t.printf("could not run %s: %v\n", cmd[0], err)
		return -1
	}
	return code
}

// command is exec.Command that also runs a program found through a relative PATH entry, as Java
// does; Go refuses it by default (exec.ErrDot).
func command(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	if errors.Is(c.Err, exec.ErrDot) {
		c.Err = nil
	}
	return c
}

// lookFrom finds a bare program name on this process's PATH as Java's ProcessBuilder does for a
// program run in dir: a relative or empty entry, and an empty PATH, are relative to dir, and ".."
// is left to the file system, which resolves it through symbolic links. "" if not found.
func lookFrom(dir, name, path string) string {
	if strings.ContainsRune(name, filepath.Separator) {
		return ""
	}
	entries := filepath.SplitList(path)
	if path == "" {
		entries = []string{""}
	}
	for _, e := range entries {
		if !filepath.IsAbs(e) {
			e = javaJoin(dir, e)
		}
		if p := javaJoin(e, name); isRegular(p) && isExecutable(p) {
			return p
		}
	}
	return ""
}

// works tells whether exe runs with arg and exits 0.
func works(exe, arg string) bool {
	return command(exe, arg).Run() == nil
}

// capture runs a command and returns its stdout, stderr and exit code; the error is set only if it did not run.
func capture(cmd []string) (stdout, stderr []byte, code int, err error) {
	var errBuf bytes.Buffer
	c := command(cmd[0], cmd[1:]...)
	c.Stderr = &errBuf
	out, err := c.Output()
	code, err = exitCode(err)
	return out, errBuf.Bytes(), code, err
}
