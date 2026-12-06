package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// checkOptions are the command line of depviewer check
// (spec/wiki/functional-requirements/FR-074-run-check-in-the-go-core.md).
type checkOptions struct {
	rules, model, out, baseline, view, template string
	format, failOn                              string
	hasView, update, help                       bool
	given                                       map[string]bool // --rules, --model, --out and --baseline, also with an empty value
	inputs                                      []string
	scan                                        options // the scan options, which apply when check scans
	scanOption                                  string  // the first scan option given, for the message
}

// invalid is input check cannot use: exit 2 (spec FR-036).
type invalid struct{ msg string }

func (e *invalid) Error() string { return e.msg }

func bad(msg string) error { return &invalid{msg} }

// checkCommand tells whether the command line is a check: then it returns the arguments from "check"
// on and the template the wrapper puts before it.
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
	"--rules": "a file", "--model": "a file", "--view": "a view id", "--format": "text or json",
	"--out": "a file", "-o": "a file", "--baseline": "a file", "--fail-on": "error, warning or never",
	"--cp": "a value", "-cp": "a value", "--classpath": "a value", "--title": "a value",
}

// option reads the argument at i and returns how many values it took.
func (c *checkOptions) option(args []string, i int) (int, error) {
	a := args[i]
	if what, ok := checkValues[a]; ok {
		if i+1 >= len(args) {
			return 0, bad(a + " needs " + what)
		}
		c.set(a, args[i+1])
		return 1, nil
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
			return 0, bad("unknown option " + a)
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
		c.given[map[*string]string{&c.rules: "rules", &c.model: "model", &c.out: "out", &c.baseline: "baseline"}[p]] = true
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
	problems := []struct {
		bad bool
		msg string
	}{
		{c.format != "text" && c.format != "json", "--format must be text or json"},
		{!failOns[c.failOn], "--fail-on must be error, warning or never"},
		{c.update && !c.given["baseline"], "--update-baseline needs --baseline <file>"},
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
}

func (c *checkOptions) run(stdout, stderr io.Writer) (int, error) {
	r, err := c.prepare()
	if err != nil {
		return 0, err
	}
	info := stdout
	if c.format == "json" {
		info = stderr
	}
	if r.nothingToDo() {
		return 0, r.nothing(stdout)
	}
	m, err := r.loadModel(stderr)
	if err != nil {
		return 0, err
	}
	found := r.check(m, info)
	if err := r.writeViewer(m, found); err != nil {
		return 0, err
	}
	if c.update {
		return 0, r.updateBaseline(found.all, info)
	}
	return r.report(m, found, stdout)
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
	r := &checkRun{checkOptions: c, arch: a, checked: map[*jsonv.Object]bool{}, patterned: map[*jsonv.Object]bool{}}
	if err := r.pickViews(); err != nil {
		return nil, err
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

// readBaseline reads the fingerprints of --baseline; --update-baseline may create the file.
func (r *checkRun) readBaseline() error {
	r.inBaseline = map[string]bool{}
	if !r.given["baseline"] {
		return nil
	}
	if _, err := os.Stat(r.baseline); r.update && errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	v, err := readJSON(r.baseline)
	if err != nil {
		return err
	}
	list, ok := v.([]any)
	if !ok {
		return bad(r.baseline + ": a baseline is a JSON array of fingerprints")
	}
	for _, f := range list {
		s, ok := f.(string)
		if !ok {
			return bad(r.baseline + ": a baseline is a JSON array of fingerprints")
		}
		if !r.inBaseline[s] {
			r.inBaseline[s] = true
			r.baselineIn = append(r.baselineIn, s)
		}
	}
	return nil
}

// readJSON reads and parses a JSON file; it fails as invalid input.
func readJSON(file string) (any, error) {
	text, err := readText(file)
	if err != nil {
		return nil, err
	}
	v, err := jsonv.Parse(text)
	if err != nil {
		return nil, bad(file + ": " + err.Error())
	}
	return v, nil
}

func readText(file string) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) { // the reason alone: the message names the file already
			err = pe.Err
		}
		return "", bad(file + ": cannot read (" + err.Error() + ")")
	}
	if !utf8.Valid(data) {
		return "", bad(file + ": cannot read (not UTF-8)")
	}
	return string(data), nil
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
	if r.format == "json" {
		_, err := fmt.Fprintln(stdout, jsonv.Write(arch.JSONReport(nil, nil, nil, nil, nil, 0)))
		return err
	}
	_, err := fmt.Fprintln(stdout, "no rules in "+r.rules)
	return err
}

// checkModel is the model check reads: its text, as the viewer embeds it, and its parsed form.
type checkModel struct {
	text  string
	root  *jsonv.Object
	nodes []any
	graph *arch.Graph
}

// loadModel reads --model, or scans the project directories into a temporary model.
func (r *checkRun) loadModel(stderr io.Writer) (*checkModel, error) {
	return loadModel(r.given["model"], r.model, r.scan, r.inputs, r.template, stderr)
}

// loadModel reads the model file when given, else scans the project directories with the scan
// options into a temporary model; check and query share it.
func loadModel(given bool, file string, o options, inputs []string, template string, stderr io.Writer) (*checkModel, error) {
	if !given {
		tmp, err := scanToJSON(o, inputs, template, stderr)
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
	if why := arch.ModelProblem(v); why != "" {
		return nil, bad(file + ": not a depviewer model (" + why + ")")
	}
	root := v.(*jsonv.Object)
	nodes, _ := root.Get("nodes").([]any)
	return &checkModel{text: text, root: root, nodes: nodes, graph: arch.NewGraph(root)}, nil
}

// scanToJSON scans the project directories with the scan options into a temporary JSON model.
func scanToJSON(o options, inputs []string, template string, stderr io.Writer) (string, error) {
	f, err := os.CreateTemp("", "depviewer-check*.json")
	if err != nil {
		return "", bad("scan failed: " + err.Error())
	}
	_ = f.Close()
	o.inputs, o.out, o.template, o.internal = inputs, f.Name(), template, true
	if len(o.inputs) == 0 {
		o.inputs = []string{"."}
	}
	if err := scan(&o, stderr); err != nil {
		_ = os.Remove(f.Name())
		return "", bad(err.Error())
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

// ours tells whether a fingerprint belongs to a view this run checks: a fingerprint starts with its
// view, and entries of other views stay as they are.
func (r *checkRun) ours(fp string) bool {
	view, _, found := strings.Cut(fp, "|")
	if !found {
		view = "" // as in the former Java core: an entry without "|" names the view ""
	}
	for v := range r.checked {
		if id, _ := v.Get("id").(string); id == view {
			return true
		}
	}
	return false
}

// updateBaseline writes the fingerprints of all violations, and keeps those of other views (spec FR-039).
func (r *checkRun) updateBaseline(all []*arch.Violation, info io.Writer) error {
	fps := map[string]bool{}
	for _, f := range r.baselineIn {
		if !r.ours(f) {
			fps[f] = true
		}
	}
	kept := len(fps)
	for _, v := range all {
		fps[v.Fingerprint] = true
	}
	sorted := make([]string, 0, len(fps))
	for f := range fps {
		sorted = append(sorted, f)
	}
	sort.Strings(sorted)
	var sb strings.Builder
	sb.WriteByte('[')
	for i, f := range sorted {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString("\n  " + jsonv.JS(f))
	}
	if len(sorted) > 0 {
		sb.WriteByte('\n')
	}
	sb.WriteString("]\n")
	if err := os.WriteFile(r.baseline, []byte(sb.String()), 0o644); err != nil {
		return bad(r.baseline + ": cannot write (" + err.Error() + ")")
	}
	msg := fmt.Sprintf("wrote %d fingerprints to %s", len(sorted)-kept, r.baseline)
	if kept > 0 {
		msg += fmt.Sprintf(" (kept %d of other views)", kept)
	}
	_, err := fmt.Fprintln(info, msg)
	return err
}

// report marks the baselined violations, writes the report and returns the exit code.
func (r *checkRun) report(m *checkModel, f *checkFound, stdout io.Writer) (int, error) {
	current := map[string]bool{}
	for _, v := range f.all {
		v.Baselined = r.inBaseline[v.Fingerprint]
		current[v.Fingerprint] = true
	}
	resolved := []string{}
	for _, fp := range r.baselineIn {
		if !current[fp] && r.ours(fp) {
			resolved = append(resolved, fp)
		}
	}
	sort.Strings(resolved)
	var err error
	if r.format == "json" {
		_, err = fmt.Fprintln(stdout, jsonv.Write(arch.JSONReport(m.root, f.all, m.graph, f.groups, resolved, f.overlaps)))
	} else {
		err = r.text(f, m, resolved, stdout)
	}
	return r.exitCode(f.all), err
}

func (r *checkRun) text(f *checkFound, m *checkModel, resolved []string, stdout io.Writer) error {
	var sb strings.Builder
	if len(r.checked) == 0 {
		sb.WriteString("no rules in " + r.rules + "\n")
	}
	sb.WriteString(arch.Text(f.all, m.graph, f.groups))
	for _, fp := range resolved {
		sb.WriteString("resolved  " + fp + "\n")
	}
	s := arch.Summarize(f.all, len(resolved), f.overlaps)
	fmt.Fprintf(&sb, "errors: %d, warnings: %d, baselined: %d, resolved: %d, overlaps: %d\n",
		s.Error, s.Warning, s.Baselined, s.Resolved, s.Overlaps)
	_, err := io.WriteString(stdout, sb.String())
	return err
}

// exitCode is 1 when a violation not in the baseline fails the check at --fail-on, else 0.
func (r *checkRun) exitCode(all []*arch.Violation) int {
	for _, v := range all {
		if !v.Baselined && (r.failOn == "warning" || r.failOn == "error" && v.Severity == "error") {
			return 1
		}
	}
	return 0
}
