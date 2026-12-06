// Package cli is the command line of the scanner core: the scan options and messages
// (spec/wiki/functional-requirements/FR-072-scan-with-the-go-core.md).
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/flbaue/depviewer/internal/bundle"
	"github.com/flbaue/depviewer/internal/toolchain"
)

const usage = `Usage: depviewer [options] <project-or-source-dir>...
       depviewer check [--rules <file>] (<project-dir>... | --model <deps.json>)
       depviewer query <command> [options] (<project-dir>... | --model <deps.json>)

  Finds the modules below each directory: src/{main,test}/{java,kotlin} folders (Java,
  Kotlin), package.json (TypeScript/JavaScript, needs Node.js) and pubspec.yaml (Dart,
  needs the Dart SDK). A directory without any of them is scanned as a plain Java/Kotlin
  source root. Languages whose toolchain is missing are skipped with a note; if Java and
  Kotlin cannot be analysed, the scan stops with an error.

Options:
  -o, --out <file>     output file: .html (viewer, default deps.html) or .json (data only)
  --cp <classpath>     extra classpath for resolving Java/Kotlin libraries (jars in
                       target/dependency, lib/ and libs/ are picked up automatically)
  --no-tests           skip test source folders
  --title <text>       title shown in the viewer
  --views <file>       embed group views exported from the viewer (⋯ > Export views)
  --template <file>    viewer template (default: viewer.html in DEPVIEWER_HOME, else the built-in one)

check: checks the code against the rules of an architecture file (default:
  architecture.json in the first project directory). Exit 0: no failing violations,
  1: failing violations, 2: invalid arguments, architecture file or model.

query: answers from a scan or a saved model, as text or with --format json:
  dependents <selector>     the elements that depend on the selected ones
  dependencies <selector>   the elements the selected ones depend on
  path <a> <b>              one shortest chain of dependencies from a to b
  cycles                    the cycles, at --level package (default), file or type
  Selectors as in an architecture file: module:, package:, path:, type:, ext:. --level module,
  package, file or type sets the level of the answer. --no-tests also leaves test code out of a
  saved model. Exit 0: an answer, 1: an empty answer,
  2: invalid arguments or model, a failed scan or a selector that selects nothing.

Docs: docs/quick-start.md, docs/usage.md, docs/languages.md
`

// Embedded are the files a release build embeds (FR-076), nil in a plain build; main sets it.
var Embedded fs.FS

// Version is set by a release build (-ldflags "-X .../cli.Version=vX.Y.Z"); a plain build is "dev".
var Version = ""

// Main runs the command line and returns the exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "query" {
		return runQuery(args[1:], stdout, stderr)
	}
	if rest, template, ok := checkCommand(args); ok {
		return check(rest, template, stdout, stderr)
	}
	err := run(args, stdout, stderr)
	var f *toolchain.Failed
	switch {
	case err == nil:
		return 0
	case errors.As(err, &f):
		_, _ = fmt.Fprintln(stderr, "depviewer: "+f.Msg)
	default:
		_, _ = fmt.Fprintln(stderr, "depviewer: "+err.Error())
	}
	return 1
}

// options are the scan's command line.
type options struct {
	inputs                             []string
	out, cp, title, template           string
	views                              string
	hasCP, hasTitle, hasViews, noTests bool
	help, version                      bool
}

func run(args []string, stdout, stderr io.Writer) error {
	o, err := parse(args)
	switch {
	case err != nil:
		return err
	case o.help:
		_, err = io.WriteString(stdout, usage)
		return err
	case o.version:
		_, err = fmt.Fprintln(stdout, version())
		return err
	}
	return scan(o, stderr)
}

func fail(msg string) error { return &toolchain.Failed{Msg: msg} }

func parse(args []string) (*options, error) {
	o := &options{}
	for i := 0; i < len(args); i++ {
		n, err := o.option(args, i)
		if err != nil {
			return nil, err
		}
		i += n
		if o.help { // as in the former Java core, --help ends the command line
			return o, nil
		}
	}
	if len(o.inputs) == 0 {
		o.inputs = []string{"."}
	}
	if o.out == "" {
		o.out = "deps.html"
	}
	return o, nil
}

// option reads the argument at i and returns how many values it took.
func (o *options) option(args []string, i int) (int, error) {
	a := args[i]
	if v := o.valueOf(a); v != nil {
		if i+1 >= len(args) {
			return 0, fail(a + " needs a value")
		}
		*v = args[i+1]
		o.hasCP = o.hasCP || v == &o.cp
		o.hasTitle = o.hasTitle || v == &o.title
		o.hasViews = o.hasViews || v == &o.views
		return 1, nil
	}
	switch a {
	case "--no-tests":
		o.noTests = true
	case "-h", "--help":
		o.help = true
	case "--version":
		o.version = true
	default:
		if strings.HasPrefix(a, "-") {
			return 0, fail("unknown option " + a)
		}
		o.inputs = append(o.inputs, a)
	}
	return 0, nil
}

// valueOf returns where an option with a value keeps it, or nil.
func (o *options) valueOf(a string) *string {
	switch a {
	case "-o", "--out":
		return &o.out
	case "-cp", "--cp", "--classpath":
		return &o.cp
	case "--title":
		return &o.title
	case "--template":
		return &o.template
	case "--views":
		return &o.views
	}
	return nil
}

// version is the release tag, else dev with the commit if the build knows it.
func version() string {
	if Version != "" {
		return Version
	}
	info, _ := debug.ReadBuildInfo()
	return devVersion(info)
}

// devVersion is dev, with the commit when the build recorded one.
func devVersion(info *debug.BuildInfo) string {
	if info == nil {
		return "dev"
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && len(s.Value) >= 7 {
			return "dev (" + s.Value[:7] + ")"
		}
	}
	return "dev"
}

func absolute(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	return a
}

// resources finds the extractors (spec FR-072): DEPVIEWER_HOME, and the jvm extractor from
// DEPVIEWER_JVM_EXTRACTOR, else in the home. There is no default home and no look in the current
// folder. The embedded files of a release build are the last fallback (spec FR-076).
func resources() toolchain.Resources {
	r := toolchain.Resources{}
	if h := os.Getenv("DEPVIEWER_HOME"); h != "" {
		r.Home = absolute(h)
		r.JVMExtractor = filepath.Join(r.Home, "build", "depviewer-classes")
	}
	if j := os.Getenv("DEPVIEWER_JVM_EXTRACTOR"); j != "" {
		r.JVMExtractor = j
	}
	if Embedded != nil {
		r.Bundle = unpacked(Embedded)
	}
	return r
}

// unpacked returns the folder of the embedded files in <user cache>/depviewer, unpacked on the first call.
func unpacked(files fs.FS) func() (string, error) {
	var dir string
	var err error
	done := false
	return func() (string, error) {
		if !done {
			done = true
			var cache string
			if cache, err = os.UserCacheDir(); err == nil {
				dir, err = bundle.Dir(files, filepath.Join(cache, "depviewer"))
			}
		}
		return dir, err
	}
}

// template is the viewer template: --template, else viewer.html in the home, else the embedded one.
func (o *options) templatePath(res toolchain.Resources) (string, error) {
	switch {
	case o.template != "":
		return o.template, nil
	case res.Home != "":
		return filepath.Join(res.Home, "viewer.html"), nil
	case res.Bundle != nil:
		dir, err := res.Bundle()
		if err != nil {
			return "", &toolchain.Failed{Msg: "could not unpack the embedded viewer: " + err.Error()}
		}
		return filepath.Join(dir, "viewer.html"), nil
	}
	return "", toolchain.NoHome("viewer template (or pass --template)")
}

// viewerHTML is the template with the model and, when embed is set, the views embedded.
func viewerHTML(template, json, views string, embed bool) (string, error) {
	data, err := os.ReadFile(template)
	if err != nil {
		return "", fail("viewer template not found: " + template + " (use --template, or -o file.json)")
	}
	html := string(data)
	const marker = "/*DEPS_DATA*/null"
	if !strings.Contains(html, marker) {
		return "", fail("template has no data marker: " + template)
	}
	html = strings.ReplaceAll(html, marker, json)
	if embed {
		// "</" cannot close the script element the views are embedded in
		html = strings.ReplaceAll(html, "/*DEPS_VIEWS*/null", strings.ReplaceAll(views, "</", `<\/`))
	}
	return html, nil
}

func now() string { return time.Now().Format("2006-01-02 15:04") }
