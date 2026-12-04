// Package toolchain runs the extractors: it chooses each module's toolchain in a fixed order
// (spec/wiki/functional-requirements/FR-010-choose-the-toolchain-in-a-fixed-order.md), runs the
// extractor once per toolchain over the contract (spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md)
// and merges its fragment into the model (spec/wiki/crosscutting-concepts/CC-009-fragment-format.md).
package toolchain

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
)

// Contract is the version of the extractor contract this core speaks.
const Contract = 1

// Failed is a scan that cannot go on; its message is meant for the user.
type Failed struct{ Msg string }

func (f *Failed) Error() string { return f.Msg }

// Resources is where the extractors are: the depviewer home (DEPVIEWER_HOME, "" when unset) and
// the jvm extractor's jar or classes folder (DEPVIEWER_JVM_EXTRACTOR, else in the home). Bundle,
// nil in a plain build, is the last fallback: it unpacks the embedded files and returns their folder,
// laid out as the home with the jar in build/depviewer.jar (FR-076).
type Resources struct {
	Home, JVMExtractor string
	Bundle             func() (string, error)
}

// NoHome is the error for a resource that has no source: there is no default home, and a plain
// build embeds nothing.
func NoHome(what string) error {
	return &Failed{"DEPVIEWER_HOME is not set and this build embeds no " + what +
		"; set DEPVIEWER_HOME to a depviewer folder"}
}

// Toolchain is one language's extractor and the toolchains it runs with.
type Toolchain struct {
	Language, Label string
	// Required: a failure stops the scan instead of skipping the language (the jvm extractor).
	Required bool
	// Options are the language's own request options, e.g. the jvm extractor's sourceRoots.
	Options *jsonv.Object
	Errors  int

	res         Resources
	dir         string // the extractors' home: DEPVIEWER_HOME or the unpacked embedded files
	bundled     bool   // dir holds the embedded files, so one-time setup leaves a done marker
	jvm         string // the jvm extractor's jar or classes folder
	model       *model.Model
	log         io.Writer
	node        string             // TypeScript: the Node.js that runs the extractor
	described   map[string]*choice // by candidate
	reported    map[string]bool    // unsupported candidates, already reported
	pinnedReady *bool
	pubGet      map[string]bool // Dart: SDK -> extractor dependencies installed
	kept        int
	incompat    bool   // the extractor speaks another contract
	why         string // why the last --describe could not run
}

// New returns the toolchain of a language ("jvm", "typescript" or "dart") that merges into m and
// prints its notes to log.
func New(language, label string, res Resources, m *model.Model, log io.Writer) *Toolchain {
	return &Toolchain{Language: language, Label: label, Options: jsonv.NewObject(), res: res, model: m, log: log,
		dir: res.Home, jvm: res.JVMExtractor,
		described: map[string]*choice{}, reported: map[string]bool{}, pubGet: map[string]bool{}}
}

// choice is the toolchain chosen for a module, as the extractor's --describe reported it. The texts are nil or strings.
type choice struct {
	tool, version, source, path, extractor, extractorVersion any
	exact                                                    bool
	command                                                  []string // the extractor command, without the request file
}

func newChoice(d *jsonv.Object, command []string) *choice {
	t := d.Get("toolchain").(*jsonv.Object)
	return &choice{tool: jsonv.Str(t.Get("tool")), version: jsonv.Str(t.Get("version")), source: jsonv.Str(t.Get("source")),
		path: jsonv.Str(t.Get("path")), extractor: jsonv.Str(d.Get("name")), extractorVersion: jsonv.Str(d.Get("version")),
		exact: d.Get("exact") != false, command: command}
}

// key groups modules into one run: the same toolchain folder, also through symbolic links (pnpm
// links it into every package).
func (c *choice) key() string {
	p, ok := c.path.(string)
	if !ok {
		return jsonv.Key(nil)
	}
	if real, err := realPath(p); err == nil {
		return jsonv.Key(real)
	}
	return jsonv.Key(p)
}

func (c *choice) String() string {
	return jsonv.Show(c.tool) + " " + jsonv.Show(c.version) + " (" + jsonv.Show(c.source) + ": " + jsonv.Show(c.path) + ")"
}

// realPath is the absolute path with every symbolic link resolved; "" is the current folder.
func realPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

// Env is an environment variable, or def when it is unset or empty.
func Env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func (t *Toolchain) printf(format string, a ...any) { _, _ = fmt.Fprintf(t.log, format, a...) }

// Scan analyses the modules. A language whose toolchain is missing is skipped with a note, unless it is required.
func (t *Toolchain) Scan(modules []discover.Module, tests bool) error {
	if len(modules) == 0 {
		return nil
	}
	if t.Language == "typescript" {
		t.node = Env("DEPVIEWER_NODE", "node")
		if !works(t.node, "--version") {
			t.printf("%s: skipped - Node.js not found (install Node 18+ or set DEPVIEWER_NODE).\n", t.Label)
			return nil
		}
	}
	if err := t.checkResources(); err != nil {
		return err
	}
	runs, err := t.runs(modules)
	if err != nil {
		return err
	}
	for _, r := range runs {
		if err := t.run(r, tests); err != nil {
			return err
		}
	}
	return nil
}

// runs chooses each module's toolchain and groups the modules into one run per toolchain, so
// references between them (workspaces, path dependencies) resolve to the real declarations (spec FR-012).
func (t *Toolchain) runs(modules []discover.Module) ([]*run, error) {
	var runs []*run
	byKey := map[string]*run{}
	for i := range modules {
		c, err := t.choose(&modules[i])
		if err != nil {
			return nil, err
		}
		if c == nil {
			continue
		}
		r := byKey[c.key()]
		if r == nil {
			r = &run{}
			byKey[c.key()] = r
			runs = append(runs, r)
		}
		r.add(&modules[i], c)
	}
	return runs, nil
}

// checkResources finds the extractor, resource by resource: DEPVIEWER_JVM_EXTRACTOR or the home
// first, the embedded files last. It stops a scan that needs an extractor this core cannot find.
func (t *Toolchain) checkResources() error {
	switch {
	case t.Language == "jvm" && t.res.JVMExtractor != "":
		t.jvm = t.res.JVMExtractor
		return missingExtractor(t.jvm)
	case t.Language != "jvm" && t.res.Home != "":
		t.dir = t.res.Home
		return nil
	case t.res.Bundle == nil && t.Language == "jvm":
		return NoHome("jvm extractor (or set DEPVIEWER_JVM_EXTRACTOR)")
	case t.res.Bundle == nil:
		return NoHome(t.Label + " extractor")
	}
	dir, err := t.res.Bundle()
	if err != nil {
		return &Failed{"could not unpack the embedded extractors: " + err.Error()}
	}
	t.dir, t.bundled, t.jvm = dir, true, filepath.Join(dir, "build", "depviewer.jar")
	return nil
}

// missingExtractor reports a jvm extractor (one jar or classes folder) that does not exist: in a
// clone, the wrapper builds build/depviewer-classes on first use. A class path of several entries
// is left to java, which skips the missing ones.
func missingExtractor(cp string) error {
	if len(filepath.SplitList(cp)) != 1 || exists(cp) {
		return nil
	}
	return &Failed{"Java/Kotlin: the jvm extractor is missing: " + cp +
		" does not exist; set DEPVIEWER_JVM_EXTRACTOR, or run ./depviewer once to build it in DEPVIEWER_HOME"}
}

func (t *Toolchain) home(parts ...string) string {
	return filepath.Join(append([]string{t.dir}, parts...)...)
}

// skip reports a run or module that cannot be analysed; for a required language it stops the scan
// (spec FR-007): Java and Kotlin are the core's own, a scan or check without them would look clean.
func (t *Toolchain) skip(what string) error {
	if t.Required {
		return &Failed{t.Label + ": " + what + "; no model written"}
	}
	t.printf("%s: %s, skipped\n", t.Label, what)
	return nil
}

func (t *Toolchain) toolName() string {
	switch t.Language {
	case "dart":
		return "Dart SDK"
	case "jvm":
		return "JDK"
	}
	return "TypeScript"
}

func (t *Toolchain) hint() string {
	switch t.Language {
	case "dart":
		return "install Dart 3.11 or later or set DEPVIEWER_DART"
	case "jvm":
		return "install a JDK 17 or later or set DEPVIEWER_JAVA"
	}
	return "add typescript to the project or set DEPVIEWER_TYPESCRIPT"
}

// candidate is a place to look for a toolchain: where it came from and the folder or executable.
type candidate struct{ source, location string }

func (c candidate) key() string { return c.source + " " + c.location }

// choose returns the first candidate whose version the extractor supports, or nil: the module is skipped.
func (t *Toolchain) choose(m *discover.Module) (*choice, error) {
	if t.incompat {
		return nil, nil
	}
	cands, err := t.candidates(m)
	if err != nil {
		return nil, err
	}
	for _, c := range cands {
		ch, done, err := t.try(c)
		if done || err != nil {
			return ch, err
		}
	}
	if t.Required {
		return nil, &Failed{fmt.Sprintf("%s: no supported %s found for %s (%s); no model written", t.Label, t.toolName(), m.Name, t.hint())}
	}
	t.printf("%s: skipped %s - no supported %s found (%s).\n", t.Label, m.Name, t.toolName(), t.hint())
	return nil, nil
}

// try describes one candidate. done means the search is over: with a choice, or without one when
// the extractor speaks another contract.
func (t *Toolchain) try(c candidate) (ch *choice, done bool, err error) {
	if known := t.described[c.key()]; known != nil {
		return known, true, nil
	}
	if t.passOver(c) {
		return nil, false, nil
	}
	d, tc := t.describeToolchain(c)
	if tc != nil && !isContract(d.Get("contract")) {
		return nil, true, t.incompatible(d)
	}
	if tc != nil && tc.Get("supported") == true {
		command := t.extractorCommand(c)
		if command == nil {
			return nil, false, nil // reported by extractorCommand
		}
		ch = newChoice(d, command)
		t.described[c.key()] = ch
		return ch, true, nil
	}
	t.reportUnsupported(c, tc)
	return nil, false, nil
}

// passOver tells whether a candidate is not tried: it was reported as unsupported, or it is the
// pinned TypeScript and cannot be installed.
func (t *Toolchain) passOver(c candidate) bool {
	return t.reported[c.key()] || (c.source == "pinned" && t.Language == "typescript" && !t.pinnedTypeScript())
}

// describeToolchain is the candidate's --describe output and its toolchain object, nil if absent.
func (t *Toolchain) describeToolchain(c candidate) (d, tc *jsonv.Object) {
	d, _ = t.describe(c).(*jsonv.Object)
	if d != nil {
		tc, _ = d.Get("toolchain").(*jsonv.Object)
	}
	return d, tc
}

func isContract(v any) bool { return jsonv.IsNumber(v) && jsonv.Int(v) == Contract }

func contractText(v any) string {
	if v == nil {
		return "(none)"
	}
	return jsonv.Write(v)
}

// incompatible: the extractor itself does not fit, whatever the toolchain, so the language is skipped.
func (t *Toolchain) incompatible(d *jsonv.Object) error {
	t.printf("%s: extractor %s %s speaks contract %s, this depviewer speaks contract %d; skipped\n",
		t.Label, jsonv.Show(d.Get("name")), jsonv.Show(d.Get("version")), contractText(d.Get("contract")), Contract)
	t.incompat = true
	if t.Required {
		return &Failed{t.Label + ": the extractor speaks another contract; no model written"}
	}
	return nil
}

func (t *Toolchain) reportUnsupported(c candidate, tc *jsonv.Object) {
	if t.reported[c.key()] {
		return
	}
	t.reported[c.key()] = true
	where := c.source + ": " + c.location
	switch {
	case tc == nil:
		why := ""
		if t.why != "" {
			why = ": " + truncate(t.why, 160)
		}
		t.printf("%s: %s (%s) could not be run%s, trying the next one\n", t.Label, t.toolName(), where, why)
	case tc.Get("version") == nil:
		t.printf("%s: %s (%s): %s, trying the next one\n", t.Label, t.toolName(), where, jsonv.Show(tc.Get("problem")))
	default:
		t.printf("%s: %s %s (%s) is not supported (needs %s), trying the next one\n",
			t.Label, t.toolName(), jsonv.Show(tc.Get("version")), where, jsonv.Show(tc.Get("range")))
	}
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "..."
	}
	return s
}

// candidates are where to look, in this order: override, the project's own, the PATH, the pinned copy.
func (t *Toolchain) candidates(m *discover.Module) ([]candidate, error) {
	switch t.Language {
	case "jvm":
		return jvmCandidates(), nil
	case "typescript":
		return t.tsCandidates(m)
	}
	return dartCandidates(m), nil
}

// jvmCandidates: DEPVIEWER_JAVA, the java on the PATH, then $JAVA_HOME/bin/java. A JDK reached both
// ways is tried once. A Go binary has no JDK of its own to fall back to.
func jvmCandidates() []candidate {
	var list []candidate
	if o := os.Getenv("DEPVIEWER_JAVA"); o != "" {
		list = append(list, candidate{"override", o})
	}
	java := onPath("java")
	if java != "" {
		list = append(list, candidate{"path", java})
	}
	if h := os.Getenv("JAVA_HOME"); h != "" {
		home := filepath.Join(h, "bin", "java")
		if p := program(home); p != "" {
			home = p // java.exe on Windows
		}
		if java == "" || !sameFile(java, home) {
			list = append(list, candidate{"path", home})
		}
	}
	return list
}

func sameFile(a, b string) bool {
	ra, err1 := realPath(a)
	rb, err2 := realPath(b)
	return err1 == nil && err2 == nil && ra == rb
}

func (t *Toolchain) tsCandidates(m *discover.Module) ([]candidate, error) {
	var list []candidate
	if o := os.Getenv("DEPVIEWER_TYPESCRIPT"); o != "" {
		abs, _ := filepath.Abs(o)
		list = append(list, candidate{"override", abs})
	}
	if ts := projectTypeScript(m.Dir); ts != "" { // as Node resolves `typescript` from the module
		list = append(list, candidate{"project", ts})
	}
	if tsc := onPath("tsc"); tsc != "" {
		real, err := realPath(tsc)
		if err != nil {
			return nil, err
		}
		if pkg := tscPackage(real); pkg != "" {
			list = append(list, candidate{"path", pkg})
		}
	}
	return append(list, candidate{"pinned", t.home("extractors", "typescript", "node_modules", "typescript")}), nil // npm ci when reached
}

// tscPackage is the TypeScript package of a tsc: <package>/bin/tsc, or on Windows npm's tsc.cmd
// next to node_modules/typescript. "" if there is none.
func tscPackage(tsc string) string {
	pkg := filepath.Dir(filepath.Dir(tsc))
	if !isRegular(filepath.Join(pkg, "package.json")) && windows {
		pkg = filepath.Join(filepath.Dir(tsc), "node_modules", "typescript")
	}
	if isRegular(filepath.Join(pkg, "package.json")) {
		return pkg
	}
	return ""
}

func projectTypeScript(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		ts := filepath.Join(d, "node_modules", "typescript")
		if isRegular(filepath.Join(ts, "package.json")) {
			return ts
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

// dartCandidates: DEPVIEWER_DART, the project's Flutter SDK, the dart on the PATH. There is no
// pinned Dart SDK: it is too large to download on demand.
func dartCandidates(m *discover.Module) []candidate {
	var list []candidate
	if o := os.Getenv("DEPVIEWER_DART"); o != "" {
		list = append(list, candidate{"override", o})
	}
	if p := projectDart(m.Dir); p != "" {
		list = append(list, candidate{"project", p})
	}
	if d := onPath("dart"); d != "" {
		list = append(list, candidate{"path", d})
	}
	return list
}

func isRegular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// windows is a variable so that the tests cover Windows on any system.
var windows = runtime.GOOS == "windows"

// isExecutable tells whether path is a file that runs: on Windows any file, as its extension decides.
func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && (windows || info.Mode().Perm()&0o111 != 0)
}

// program is the executable at path, "" if there is none. On Windows it is path with one of the
// extensions of PATHEXT, such as java.exe or npm.cmd.
func program(path string) string {
	if !windows {
		if isExecutable(path) {
			return path
		}
		return ""
	}
	for _, ext := range strings.Split(Env("PATHEXT", ".com;.exe;.bat;.cmd"), ";") {
		if ext == "" {
			continue
		}
		if p := path + strings.ToLower(ext); isExecutable(p) {
			return p
		}
	}
	return ""
}

// onPath returns the first executable of that name on the PATH, or "". A relative entry counts
// from the working folder, and the result is absolute, also for a command with its own folder (FR-072).
func onPath(name string) string {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		if p := program(filepath.Join(dir, name)); p != "" {
			return absolute(p)
		}
	}
	return ""
}

// describe returns the extractor's --describe output for a candidate, or nil if it could not run;
// then t.why says why.
func (t *Toolchain) describe(c candidate) any {
	t.why = ""
	var cmd []string
	switch t.Language {
	case "jvm":
		cmd = []string{c.location, "-cp", t.jvm, "depviewer.JvmExtractor", "--describe"}
	case "typescript":
		cmd = []string{t.node, t.home("extractors", "typescript", "extract.mjs"), "--describe", c.location}
	default:
		// describe.dart imports nothing, so an SDK too old for the analyzer can still say which version it is.
		if !works(c.location, "--version") {
			return nil
		}
		cmd = []string{c.location, "--packages=" + t.home("extractors", "dart", "describe_packages.json"), t.home("extractors", "dart", "bin", "describe.dart")}
	}
	out, errOut, code, err := capture(append(cmd, c.source))
	if err != nil {
		t.why = err.Error()
		return nil
	}
	if code != 0 {
		t.why = firstReason(errOut)
		return nil
	}
	v, err := jsonv.Parse(string(out))
	if err != nil {
		t.why = err.Error()
		return nil
	}
	return v
}

// firstReason is why a describe failed, e.g. a JDK too old for the classes: the line that names
// UnsupportedClassVersionError, else the first line that is not JVM chatter.
func firstReason(stderr []byte) string {
	var lines []string
	for _, l := range strings.FieldsFunc(string(stderr), func(r rune) bool { return r == '\n' || r == '\r' }) {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "Picked up ") {
			lines = append(lines, l)
		}
	}
	for _, l := range lines {
		if strings.Contains(l, "UnsupportedClassVersionError") {
			return l
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}
