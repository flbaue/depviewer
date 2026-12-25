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
	// NoJar: the embedded files hold no jvm extractor, the build had no JDK (FR-108).
	NoJar bool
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
	hollow      map[string]bool    // the names of modules without a file to scan: excluded, tests of a scan without them, or none
	node        string             // TypeScript: the Node.js that runs the extractor
	described   map[string]*choice // by candidate
	reported    map[string]bool    // unsupported candidates, already reported
	unprepared  bool               // a supported toolchain whose extractor could not be compiled
	pinnedReady *bool
	pubGet      map[string]bool // Dart: SDK -> extractor dependencies installed
	nextEnv     []string        // the extra environment extractorCommand set up, which try moves into the choice
	kotlin      []kotlinModule  // the modules with Kotlin code and the versions they declare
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
	env                                                      []string // extra environment of the extractor run, e.g. the chosen go first on the PATH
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

// printf writes one line to the log. The format ends with the line break, and a name in it can have others.
func (t *Toolchain) printf(format string, a ...any) {
	_, _ = fmt.Fprintln(t.log, jsonv.OneLine(strings.TrimSuffix(fmt.Sprintf(format, a...), "\n")))
}

// Scan analyses the modules. A language whose toolchain is missing is skipped with a note, unless it is required.
func (t *Toolchain) Scan(modules []discover.Module, tests bool) error {
	if len(modules) == 0 {
		return nil
	}
	t.hollow = hollow(modules, tests)
	if t.Language == "typescript" {
		t.node = Env("DEPVIEWER_NODE", "node")
		if !works(t.node, "--version") {
			const hint = "install Node 18+ or set DEPVIEWER_NODE"
			const why = "Node.js not found (" + hint + ")"
			t.printf("%s: skipped - %s.\n", t.Label, why)
			for i := range modules {
				t.leftOut(&modules[i], why, "toolchain-missing", sentence(hint))
			}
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
			code, fix := t.noChoiceCause()
			t.leftOut(&modules[i], t.noChoice(), code, fix)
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
	return t.useBundle()
}

// useBundle takes the extractor from the embedded files, unpacked on first use. A build without a
// JDK embeds no jar (FR-108), and a cache folder can lose it: Java and Kotlin then stop the scan.
func (t *Toolchain) useBundle() error {
	dir, err := t.res.Bundle()
	if err != nil {
		return &Failed{"could not unpack the embedded extractors: " + err.Error()}
	}
	t.dir, t.bundled, t.jvm = dir, true, filepath.Join(dir, "build", "depviewer.jar")
	switch {
	case t.Language != "jvm":
		return nil
	case t.res.NoJar:
		return &Failed{"Java/Kotlin: this build has no jvm extractor, it was built without a JDK; " +
			"use a release binary, or build with a JDK 17+ (scripts/build.sh)"}
	case !exists(t.jvm):
		return &Failed{"Java/Kotlin: the jvm extractor is missing in the cache folder " + dir +
			"; delete that folder, and the next scan unpacks it again"}
	}
	return nil
}

// missingExtractor reports a jvm extractor (one jar or classes folder) that does not exist: in a
// clone, scripts/build.sh builds build/depviewer.jar. A class path of several entries
// is left to java, which skips the missing ones.
func missingExtractor(cp string) error {
	if len(filepath.SplitList(cp)) != 1 || exists(cp) {
		return nil
	}
	return &Failed{"Java/Kotlin: the jvm extractor is missing: " + cp +
		" does not exist; set DEPVIEWER_JVM_EXTRACTOR, or run scripts/build.sh with a JDK 17+ to build it in DEPVIEWER_HOME"}
}

func (t *Toolchain) home(parts ...string) string {
	return filepath.Join(append([]string{t.dir}, parts...)...)
}

// leftOut lists a module that is not scanned, with a reason that names no local path (spec FR-160) and
// the cause; fix replaces what the cause suggests, unless it is "".
func (t *Toolchain) leftOut(m *discover.Module, why, code, fix string) {
	t.skipped(m.Name, why, newCause(code, m.Name, nil, fix))
}

// skipped lists a module by its name, unless it has nothing to scan: no code is missing then (spec FR-145).
func (t *Toolchain) skipped(module, why string, causes ...any) {
	t.skippedIn(module, t.Language, why, causes...)
}

// skippedIn is skipped for one language of an extractor that reads several.
func (t *Toolchain) skippedIn(module, language, why string, causes ...any) {
	if !t.hollow[module] {
		t.model.AddSkipped(module, language, why, causes...)
	}
}

// hollow names the modules without a file to scan. Extractors still get them: other modules can refer to them.
func hollow(modules []discover.Module, tests bool) map[string]bool {
	out := map[string]bool{}
	for i := range modules {
		m := &modules[i]
		before, seen := out[m.Name]
		out[m.Name] = len(requestFiles(m, tests)) == 0 && (before || !seen) // two modules can share a name
	}
	return out
}

// noChoice is why choose found no toolchain for a module.
func (t *Toolchain) noChoice() string {
	switch {
	case t.incompat:
		return otherContract
	case t.notPrepared():
		return "the extractor could not be prepared"
	}
	return "no supported " + t.toolName() + " found (" + t.hint() + ")"
}

// notPrepared: a supported toolchain was there, but not the extractor or its pinned TypeScript.
func (t *Toolchain) notPrepared() bool {
	return t.unprepared || t.pinnedReady != nil && !*t.pinnedReady
}

const otherContract = "the extractor speaks another contract"

// skip reports a run that cannot be analysed and lists its modules with the reason why; for a required
// language it stops the scan (spec FR-007): Java and Kotlin are the core's own, a scan or check
// without them would look clean. what can name local paths, why must not.
func (t *Toolchain) skip(r *run, what, why, code string) error {
	if t.Required {
		return &Failed{t.Label + ": " + what + "; no model written"}
	}
	t.printf("%s: %s, skipped\n", t.Label, what)
	for _, m := range r.modules {
		t.leftOut(m, why, code, "")
	}
	return nil
}

// ecosystem is where the externals of the language come from (spec FR-160).
func (t *Toolchain) ecosystem() string {
	if t.Language == "typescript" {
		return "npm"
	}
	return t.Language // jvm, go and dart
}

func (t *Toolchain) toolName() string {
	switch t.Language {
	case "dart":
		return "Dart SDK"
	case "jvm":
		return "JDK"
	case "go":
		return "Go"
	}
	return "TypeScript"
}

func (t *Toolchain) hint() string {
	switch t.Language {
	case "dart":
		return "install Dart 3.11 or later or set DEPVIEWER_DART"
	case "jvm":
		return "install a JDK 17 or later or set DEPVIEWER_JAVA"
	case "go":
		return "install Go 1.26 or later or set DEPVIEWER_GO"
	}
	return "add typescript to the project or set DEPVIEWER_TYPESCRIPT"
}
