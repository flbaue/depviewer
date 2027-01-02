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
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/bundle"
	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/toolchain"
)

// Embedded are the files a release build embeds (FR-076), nil in a plain build; main sets it.
var Embedded fs.FS

// Version is set by a release build (-ldflags "-X .../cli.Version=vX.Y.Z"); a plain build is "dev".
var Version = ""

// Main runs the command line and returns the exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	if code, ok := runCommand(args, stdout, stderr); ok {
		return code
	}
	if rest, template, ok := checkCommand(args); ok {
		return check(rest, template, stdout, stderr)
	}
	err := run(args, stdout, stderr)
	var f *toolchain.Failed
	var inv *invalid
	switch {
	case err == nil:
		return 0
	case errors.As(err, &inv): // invalid arguments: exit 2 (spec FR-078)
		_, _ = fmt.Fprintln(stderr, "depviewer: "+jsonv.OneLine(inv.msg))
		return 2
	case errors.As(err, &f):
		_, _ = fmt.Fprintln(stderr, "depviewer: "+jsonv.OneLine(f.Msg))
	default:
		_, _ = fmt.Fprintln(stderr, "depviewer: "+jsonv.OneLine(err.Error()))
	}
	return 1
}

// runCommand runs query, describe, init, changes, edit or mcp when the command line starts with it; ok is false otherwise.
func runCommand(args []string, stdout, stderr io.Writer) (code int, ok bool) {
	if len(args) == 0 {
		return 0, false
	}
	switch args[0] {
	case "query":
		return runQuery(args[1:], stdout, stderr), true
	case "describe":
		return runDescribe(args[1:], stdout, stderr), true
	case "init":
		return runInit(args[1:], stdout, stderr), true
	case "changes":
		return runChanges(args[1:], stdout, stderr), true
	case "edit":
		return runEdit(args[1:], stdout, stderr), true
	case "mcp":
		return runMCP(args[1:], os.Stdin, stdout, stderr), true
	}
	return 0, false
}

// options are the scan's command line.
type options struct {
	inputs                             []string
	out, cp, title, template           string
	rules                              string             // --rules, the architecture file to show (FR-157)
	shown                              *arch.Architecture // the architecture file the viewer shows, nil without one
	exclude                            []string           // --exclude globs from the command line (FR-116)
	arch                               *archExcludes      // the architecture file's excludes, once the scan, check or query read it
	hasCP, hasTitle, hasRules, noTests bool
	classes                            bool // read the compiled classes (FR-070)
	help, version                      bool
	internal                           bool                  // a scan for check or query into a temporary model
	dirs                               map[string][]string   // what the scan found: the folders of the modules by name
	plainFiles                         map[moduleFile]string // and the files of the plain source roots
}

func run(args []string, stdout, stderr io.Writer) error {
	o, err := parse(args)
	switch {
	case err != nil:
		return err
	case o.help:
		_, err = io.WriteString(stdout, help(scanHelp))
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
	return o, o.validate()
}

// validate rejects what the scan cannot use before it scans (spec FR-078).
func (o *options) validate() error {
	if o.version {
		return nil
	}
	if !isJSON(o.out) && !isViewer(o.out) {
		return bad("-o " + o.out + ": the output file must end in .html, .htm or .json")
	}
	for _, f := range []struct {
		given      bool
		name, file string
	}{{o.hasRules, "--rules", o.rules}, {o.template != "", "--template", o.template}} {
		if f.given && !exists(f.file) {
			return bad(f.name + " " + f.file + ": no such file")
		}
	}
	return checkInputs(o.inputs)
}

// commands are the words that start a command line other than a scan's.
var commands = []string{"check", "query", "describe", "init", "changes", "edit", "mcp"}

// checkInputs: the first input is a folder, else a command in the wrong place or an unknown one;
// every later input is a folder.
func checkInputs(inputs []string) error {
	first := inputs[0]
	switch {
	case isDir(first):
	case slices.Contains(commands, first):
		return bad(first + " comes first, before the options (" + first + " --help)")
	default:
		return bad(fmt.Sprintf("unknown command %q (%s, or a folder to scan)", first, strings.Join(commands, ", ")))
	}
	for _, in := range inputs[1:] {
		if !isDir(in) {
			return bad("not a directory: " + in)
		}
	}
	return nil
}

func isDir(p string) bool {
	info, err := os.Stat(absolute(p))
	return err == nil && info.IsDir()
}

// exists is false only when the file is known not to exist; other errors show when it is read.
func exists(p string) bool {
	_, err := os.Stat(p)
	return !errors.Is(err, fs.ErrNotExist)
}

// isJSON tells whether an output file is the model: .json in any case (spec FR-078).
func isJSON(name string) bool { return strings.EqualFold(filepath.Ext(name), ".json") }

// isViewer tells whether an output file is the viewer: .html or .htm in any case (spec FR-078).
func isViewer(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".html" || ext == ".htm"
}

// writeOut writes an output file, with a message that names it (spec FR-078).
func writeOut(name string, data []byte) error {
	if err := os.WriteFile(name, data, 0o644); err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return fail("cannot write " + name + ": " + err.Error())
	}
	return nil
}

// option reads the argument at i and returns how many values it took.
func (o *options) option(args []string, i int) (int, error) {
	a := args[i]
	if a == "--exclude" { // repeatable (FR-116)
		if i+1 >= len(args) {
			return 0, bad(a + " needs a value")
		}
		o.exclude = append(o.exclude, args[i+1])
		return 1, nil
	}
	if v := o.valueOf(a); v != nil {
		if i+1 >= len(args) {
			return 0, bad(a + " needs a value")
		}
		*v = args[i+1]
		o.hasCP = o.hasCP || v == &o.cp
		o.hasTitle = o.hasTitle || v == &o.title
		o.hasRules = o.hasRules || v == &o.rules
		return 1, nil
	}
	return 0, o.word(a)
}

// word reads an argument without a value: an option or a folder.
func (o *options) word(a string) error {
	if o.flag(a) {
		return nil
	}
	switch a {
	case "--no-tests":
		o.noTests = true
	case "-h", "--help":
		o.help = true
	case "--version":
		o.version = true
	default:
		if a == "--views" { // scripts written for a version before FR-157
			return bad(a + " is gone: use --rules <file>")
		}
		if strings.HasPrefix(a, "-") {
			return unknownOption(a)
		}
		o.inputs = append(o.inputs, a)
	}
	return nil
}

// flag sets a scan option without a value that only a scan of project directories uses, and tells
// whether a was one.
func (o *options) flag(a string) bool {
	switch a {
	case "--classes":
		o.classes = true
	default:
		return false
	}
	return true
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
	case "--rules":
		return &o.rules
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
		r.JVMExtractor = filepath.Join(r.Home, "build", "depviewer.jar")
	}
	if j := os.Getenv("DEPVIEWER_JVM_EXTRACTOR"); j != "" {
		r.JVMExtractor = j
	}
	if Embedded != nil {
		r.Bundle = unpacked(Embedded)
		_, err := fs.Stat(Embedded, "build/depviewer.jar")
		r.NoJar = err != nil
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

// templatePath is the viewer template: --template (one file), else the parts in viewer/ of the home,
// else the embedded parts (spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md).
func (o *options) templatePath(res toolchain.Resources) (string, error) {
	switch {
	case o.template != "":
		return o.template, nil
	case res.Home != "":
		return filepath.Join(res.Home, "viewer"), nil
	case res.Bundle != nil:
		dir, err := res.Bundle()
		if err != nil {
			return "", &toolchain.Failed{Msg: "could not unpack the embedded viewer: " + err.Error()}
		}
		return filepath.Join(dir, "viewer"), nil
	}
	return "", toolchain.NoHome("viewer template (or pass --template)")
}

// viewerHTML is the template with the model and, when embed is set, the views embedded.
func viewerHTML(template, json, views string, embed bool) (string, error) {
	html, err := readTemplate(template)
	if err != nil {
		return "", fail("viewer template not found: " + template + " (use --template, or -o file.json)")
	}
	return fillTemplate(template, html, json, views, embed, "")
}

// fillTemplate embeds the model, the views when embed is set, and what the page knows of edit mode, "" for a viewer file.
// It does so in one go, because a name in one of them can look like the marker of another.
func fillTemplate(template, html, json, views string, embed bool, mode string) (string, error) {
	const marker = "/*DEPS_DATA*/null"
	if !strings.Contains(html, marker) {
		return "", fail("template has no data marker: " + template)
	}
	fill := []string{marker, json}
	if embed {
		// "</" cannot close the script element the views are embedded in
		fill = append(fill, "/*DEPS_VIEWS*/null", strings.ReplaceAll(views, "</", `<\/`))
	}
	if mode != "" {
		fill = append(fill, editMarker, mode)
	}
	return strings.NewReplacer(fill...).Replace(html), nil
}

// viewerPart is the name of a part of the viewer: two digits, a name, .html or .js. Other files,
// such as .DS_Store or an editor's backup, are not parts.
var viewerPart = regexp.MustCompile(`\A[0-9]{2}-[a-z0-9-]+\.(html|js)\z`)

// readTemplate reads a template file, or joins the parts in a folder in name order.
func readTemplate(path string) (string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		data, err := os.ReadFile(path)
		return string(data), err
	}
	var b strings.Builder
	parts := 0
	for _, e := range entries { // ReadDir sorts by name
		if !e.Type().IsRegular() || !viewerPart.MatchString(e.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(path, e.Name()))
		if err != nil {
			return "", err
		}
		b.Write(data)
		parts++
	}
	if parts == 0 {
		return "", fs.ErrNotExist
	}
	return b.String(), nil
}

func now() string { return time.Now().Format("2006-01-02 15:04") }
