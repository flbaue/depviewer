package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// checkOptions are the command line of depviewer check
// (spec/wiki/functional-requirements/FR-074-run-check-in-the-go-core.md).
type checkOptions struct {
	rules, model, out, baseline, view, template string
	before                                      string // the model from before the change (spec FR-080)
	changed                                     string // the list of changed files, "-" for stdin (spec FR-050)
	format, failOn                              string
	hasView, update, help                       bool
	given                                       map[string]bool // --rules, --model, --out, --baseline, --before and --changed, also with an empty value
	inputs                                      []string
	scan                                        options // the scan options, which apply when check scans
	scanOption                                  string  // the first scan option given, for the message
}

// invalid is input check cannot use: exit 2 (spec FR-036).
type invalid struct{ msg string }

func (e *invalid) Error() string { return e.msg }

func bad(msg string) error { return &invalid{msg} }

// checkCommand tells whether the command line is a check: then it returns the arguments from "check"
// on and a --template given before it.
func checkCommand(args []string) ([]string, string, bool) {
	if len(args) > 2 && args[0] == "--template" && args[2] == "check" {
		return args[2:], args[1], true
	}
	if len(args) > 0 && args[0] == "check" {
		return args, "", true
	}
	return nil, "", false
}

// check runs depviewer check and returns its exit code: 0 no failing violations, 1 failing
// violations, 2 invalid input (spec FR-036).
func check(args []string, template string, stdout, stderr io.Writer) int {
	c, err := parseCheck(args)
	if err == nil && c.help {
		_, _ = io.WriteString(stdout, help(checkHelp))
		return 0
	}
	code := 2
	if err == nil {
		c.template = template
		code, err = c.run(stdout, stderr)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "depviewer check: "+err.Error())
		return 2
	}
	return code
}

func parseCheck(args []string) (*checkOptions, error) {
	c := &checkOptions{format: "text", failOn: "error", given: map[string]bool{}}
	for i := 1; i < len(args); i++ {
		n, err := c.option(args, i)
		if err != nil || c.help {
			return c, err
		}
		i += n
	}
	return c, c.validate()
}

// checkValues are the options of check that take a value, with what the value is.
var checkValues = map[string]string{
	"--rules": "a file", "--model": "a file", "--view": "a view id", "--format": "text, json or sarif",
	"--out": "a file", "-o": "a file", "--baseline": "a file", "--fail-on": "error, warning or never", "--before": "a file",
	"--changed": "a file",
	"--cp":      "a value", "-cp": "a value", "--classpath": "a value", "--title": "a value",
}

// option reads the argument at i and returns how many values it took.
func (c *checkOptions) option(args []string, i int) (int, error) {
	a := args[i]
	if a == "--exclude" { // repeatable scan option (FR-116)
		if i+1 >= len(args) {
			return 0, bad(a + " needs a value")
		}
		c.scan.exclude = append(c.scan.exclude, args[i+1])
		c.scanOptionSeen(a)
		return 1, nil
	}
	if what, ok := checkValues[a]; ok {
		if i+1 >= len(args) {
			return 0, bad(a + " needs " + what)
		}
		c.set(a, args[i+1])
		return 1, nil
	}
	if c.scan.flag(a) {
		c.scanOptionSeen(a)
		return 0, nil
	}
	switch a {
	case "--update-baseline":
		c.update = true
	case "--no-tests":
		c.scan.noTests = true
		c.scanOptionSeen(a)
	case "-h", "--help":
		c.help = true
	default:
		if strings.HasPrefix(a, "-") {
			return 0, unknownOption(a)
		}
		c.inputs = append(c.inputs, a)
	}
	return 0, nil
}

func (c *checkOptions) set(a, v string) {
	switch a {
	case "--cp", "-cp", "--classpath":
		c.scan.cp, c.scan.hasCP = v, true
		c.scanOptionSeen(a)
	case "--title":
		c.scan.title, c.scan.hasTitle = v, true
		c.scanOptionSeen(a)
	case "--view":
		c.view, c.hasView = v, true
	default:
		p := c.value(a)
		*p = v
		c.given[map[*string]string{&c.rules: "rules", &c.model: "model", &c.out: "out", &c.baseline: "baseline", &c.before: "before",
			&c.changed: "changed"}[p]] = true
	}
}

// value is where an option with a value that is not a scan option keeps it.
func (c *checkOptions) value(a string) *string {
	switch a {
	case "--rules":
		return &c.rules
	case "--model":
		return &c.model
	case "--format":
		return &c.format
	case "--out", "-o":
		return &c.out
	case "--baseline":
		return &c.baseline
	case "--before":
		return &c.before
	case "--changed":
		return &c.changed
	}
	return &c.failOn
}

func (c *checkOptions) scanOptionSeen(a string) {
	if c.scanOption == "" {
		c.scanOption = a
	}
}

func (c *checkOptions) validate() error {
	failOns := map[string]bool{"error": true, "warning": true, "never": true}
	formats := map[string]bool{"text": true, "json": true, "sarif": true}
	problems := []struct {
		bad bool
		msg string
	}{
		{!formats[c.format], "--format must be text, json or sarif"},
		{!failOns[c.failOn], "--fail-on must be error, warning or never"},
		{c.update && !c.given["baseline"], "--update-baseline needs --baseline <file>"},
		{c.update && c.given["before"], "--before does not apply to --update-baseline"},
		{c.update && c.given["changed"], "--changed does not apply to --update-baseline"},
		{c.given["out"] && !isViewer(c.out), "--out " + c.out + ": the viewer file must end in .html or .htm"},
		{c.given["model"] && len(c.inputs) > 0, "check takes either project directories or --model, not both"},
		{c.given["model"] && c.scanOption != "", c.scanOption + " only applies when check scans project directories"},
	}
	for _, p := range problems {
		if p.bad {
			return bad(p.msg)
		}
	}
	return nil
}

// rulesFile is --rules, else architecture.json in the first project directory.
func (c *checkOptions) rulesFile() (string, error) {
	if c.given["rules"] {
		return c.rules, nil
	}
	if c.given["model"] {
		return "", bad("check --model needs --rules")
	}
	dir := "."
	if len(c.inputs) > 0 {
		dir = c.inputs[0]
	}
	f := dir + string(filepath.Separator) + "architecture.json" // as given: nosuch/.. stays a folder that does not exist
	if _, err := os.Stat(f); err != nil {
		return "", bad("no architecture.json in " + dir + " (pass --rules <file>)")
	}
	return f, nil
}

// checkRun is one check: the architecture file and the views it checks.
type checkRun struct {
	*checkOptions
	arch       *arch.Architecture
	views      []*jsonv.Object
	checked    map[*jsonv.Object]bool
	patterned  map[*jsonv.Object]bool
	baselineIn []string
	inBaseline map[string]bool
	earlier    *checkModel   // --before, read before the scan (spec FR-080)
	changed    *changedFiles // --changed, read before the scan (FR-050)
}

func (c *checkOptions) run(stdout, stderr io.Writer) (int, error) {
	r, err := c.prepare()
	if err != nil {
		return 0, err
	}
	info := stdout
	if c.format != "text" {
		info = stderr
	}
	if r.changed != nil && len(r.changed.paths) == 0 {
		// An empty list is mostly a git diff that failed in a pipe: then nothing would be checked.
		_, _ = fmt.Fprintln(stderr, "note: --changed "+c.changed+" lists no file, so no violation is reported")
	}
	if r.nothingToDo() {
		return 0, r.nothing(stdout)
	}
	m, err := r.loadModel(stderr)
	if err != nil {
		return 0, err
	}
	found := r.check(m, info)
	r.markAccepted(found.all)
	if err := r.writeViewer(m, found); err != nil {
		return 0, err
	}
	if r.earlier != nil {
		arch.MarkNew(found.all, m.graph, r.earlier.graph)
	}
	if c.update {
		return 0, r.updateBaseline(found.all, info)
	}
	return r.report(m, found, stdout)
}

// markAccepted marks what the baseline accepts. The viewer shows it apart, too (spec FR-143).
func (r *checkRun) markAccepted(vs []*arch.Violation) {
	for _, v := range vs {
		v.Baselined = r.update || r.inBaseline[v.Fingerprint]
	}
}

// prepare loads the architecture file, picks the views and reads the baseline.
func (c *checkOptions) prepare() (*checkRun, error) {
	rules, err := c.rulesFile()
	if err != nil {
		return nil, err
	}
	c.rules = rules
	a, err := arch.Load(rules)
	if err != nil {
		return nil, bad(err.Error())
	}
	// Pass the architecture file's exclude globs to the scan (spec FR-116)
	c.scan.arch = &archExcludes{a.Excludes(), filepath.Dir(absolute(rules))}
	r := &checkRun{checkOptions: c, arch: a, checked: map[*jsonv.Object]bool{}, patterned: map[*jsonv.Object]bool{}}
	if err := r.pickViews(); err != nil {
		return nil, err
	}
	if c.given["before"] {
		if r.earlier, err = loadModel(true, c.before, options{}, nil, "", io.Discard); err != nil {
			return nil, err
		}
	}
	if c.given["changed"] {
		if r.changed, err = readChanged(c.changed); err != nil {
			return nil, err
		}
	}
	return r, r.readBaseline()
}

// picks tells whether the run checks the view: all views, or the one --view names by its string id.
func (r *checkRun) picks(v *jsonv.Object) bool {
	id, ok := v.Get("id").(string)
	return !r.hasView || ok && id == r.view
}

func (r *checkRun) pickViews() error {
	for _, v := range r.arch.Views {
		if !r.picks(v) {
			continue
		}
		r.views = append(r.views, v)
		if rs, ok := v.Get("rules").([]any); ok && len(rs) > 0 {
			r.checked[v] = true
		}
	}
	if r.hasView && len(r.views) == 0 {
		return bad(`no view "` + r.view + `" in ` + r.rules)
	}
	picked := map[*jsonv.Object]bool{}
	for _, v := range r.views {
		picked[v] = true
	}
	for _, v := range r.arch.ViewsWithPatterns() {
		r.patterned[v] = picked[v] // only the views this run checks
	}
	return nil
}

// nothingToDo tells whether the run needs no model: no view checked has patterns or rules, and
// neither --out nor --update-baseline asks for a file.
func (r *checkRun) nothingToDo() bool {
	return !r.anyPatterned() && len(r.checked) == 0 && !r.given["out"] && !r.update
}

func (r *checkRun) anyPatterned() bool {
	for _, p := range r.patterned {
		if p {
			return true
		}
	}
	return false
}

// nothing is the report of a file without patterns and rules in the views checked.
func (r *checkRun) nothing(stdout io.Writer) error {
	switch r.format {
	case "json":
		_, err := fmt.Fprintln(stdout, jsonv.Write(arch.JSONReport(nil, nil, nil, nil, nil, 0)))
		return err
	case "sarif":
		_, err := fmt.Fprintln(stdout, jsonv.Write((&arch.SARIF{Version: version()}).Report(nil)))
		return err
	}
	_, err := fmt.Fprintln(stdout, "no rules in "+r.rules)
	return err
}

// checkModel is the model check reads: its text, as the viewer embeds it, its parsed form, and the
// folders of its modules when check scanned.
type checkModel struct {
	text       string
	root       *jsonv.Object
	nodes      []any
	graph      *arch.Graph
	dirs       map[string][]string   // the folders of the modules by name, empty for --model
	plainFiles map[moduleFile]string // the files of the plain source roots, empty for --model
	paths      map[int]string        // what locate found
	cwd        string                // the current folder, for locate
}

// loadModel reads --model, or scans the project directories into a temporary model.
func (r *checkRun) loadModel(stderr io.Writer) (*checkModel, error) {
	return loadModel(r.given["model"], r.model, r.scan, r.inputs, r.template, stderr)
}

// loadModel reads the model file when given, else scans the project directories with the scan
// options into a temporary model; check and query share it.
func loadModel(given bool, file string, o options, inputs []string, template string, stderr io.Writer) (*checkModel, error) {
	if !given {
		tmp, err := scanToJSON(&o, inputs, template, stderr)
		if err != nil {
			return nil, err
		}
		defer func() { _ = os.Remove(tmp) }()
		file = tmp
	}
	text, err := readText(file)
	if err != nil {
		return nil, err
	}
	v, err := jsonv.Parse(text)
	if err != nil {
		return nil, bad(file + ": " + err.Error())
	}
	if why := arch.FormatProblem(v); why != "" { // first: another format can have another structure
		return nil, bad(file + ": " + why)
	}
	if why := arch.ModelProblem(v); why != "" {
		return nil, bad(file + ": not a depviewer model (" + why + ")")
	}
	root := v.(*jsonv.Object)
	if dropTrusted(root) {
		text = jsonv.Write(root)
	}
	arch.DropFormatFields(root)
	nodes, _ := root.Get("nodes").([]any)
	return &checkModel{text: text, root: root, nodes: nodes, graph: arch.NewGraph(root), dirs: o.dirs, plainFiles: o.plainFiles}, nil
}

// scanToJSON is scanTemp for the commands that exit 2 when the scan fails.
func scanToJSON(o *options, inputs []string, template string, stderr io.Writer) (string, error) {
	file, err := scanTemp(o, inputs, template, stderr)
	if err != nil {
		return "", bad(err.Error())
	}
	return file, nil
}

// scanTemp scans the project directories with the scan options into a temporary JSON model and
// returns it. The options then hold the places of its modules and files.
func scanTemp(o *options, inputs []string, template string, stderr io.Writer) (string, error) {
	f, err := os.CreateTemp("", "depviewer-check*.json")
	if err != nil {
		return "", fail("scan failed: " + err.Error())
	}
	_ = f.Close()
	o.inputs, o.out, o.template, o.internal = inputs, f.Name(), template, true
	if len(o.inputs) == 0 {
		o.inputs = []string{"."}
	}
	if err := scan(o, stderr); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// checkFound is what the views checked found: each view's groups and violations, and the overlaps.
type checkFound struct {
	groups   map[string][]string
	byView   map[string][]*arch.Violation
	all      []*arch.Violation
	overlaps int
}

func (r *checkRun) check(m *checkModel, info io.Writer) *checkFound {
	f := &checkFound{groups: map[string][]string{}, byView: map[string][]*arch.Violation{}}
	for _, view := range r.views {
		if !r.patterned[view] && !r.checked[view] {
			continue
		}
		res := arch.Resolve(view, m.nodes)
		id := jsonv.Show(view.Get("id"))
		for _, o := range res.Overlaps {
			_, _ = fmt.Fprintln(info, o.Message(id))
		}
		f.overlaps += len(res.Overlaps)
		if !r.checked[view] {
			continue
		}
		id, _ = view.Get("id").(string) // a view with rules has a string id (FR-026)
		vs := arch.Check(view, m.graph, res)
		f.groups[id], f.byView[id] = res.Group, vs
		f.all = append(f.all, vs...)
	}
	return f
}

// writeViewer writes --out, if given: the viewer with the model and the resolved views (spec FR-040).
func (r *checkRun) writeViewer(m *checkModel, f *checkFound) error {
	if !r.given["out"] {
		return nil
	}
	template := r.template
	if template == "" {
		var err error
		if template, err = (&options{}).templatePath(resources()); err != nil {
			return bad(err.Error())
		}
	}
	html, err := viewerHTML(template, m.text, arch.Embed(r.arch.Root, m.nodes, f.byView, m.graph), true)
	if err != nil {
		return bad(err.Error())
	}
	if err := os.WriteFile(r.out, []byte(html), 0o644); err != nil {
		return bad(r.out + ": cannot write (" + err.Error() + ")")
	}
	return nil
}
