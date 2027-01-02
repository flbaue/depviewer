package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// changesOptions are the command line of depviewer changes
// (spec/wiki/functional-requirements/FR-158-review-changes-to-the-architecture-one-by-one.md): options of check, and
// what to compare with.
type changesOptions struct {
	*checkOptions
	sinceOptions
}

// runChanges prints what the architecture file changed: exit 0 when it could compare, 2 otherwise.
func runChanges(args []string, stdout, stderr io.Writer) int {
	o, err := parseChanges(args)
	if err == nil && o.help {
		_, _ = io.WriteString(stdout, help(changesHelp))
		return 0
	}
	if err == nil {
		err = o.run(stdout, stderr)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "depviewer changes: "+jsonv.OneLine(err.Error()))
		return 2
	}
	return 0
}

// changesTakes are the options changes shares with check.
var changesTakes = map[string]bool{"--rules": true, "--model": true, "--format": true, "--baseline": true, "--cp": true, "-cp": true, "--classpath": true,
	"--classes": true, "--no-tests": true, "--exclude": true, "--title": true, "-h": true, "--help": true}

func parseChanges(args []string) (*changesOptions, error) {
	o := &changesOptions{checkOptions: &checkOptions{command: "changes", format: "text", failOn: "error", given: map[string]bool{}}}
	for i := 0; i < len(args); i++ {
		n, err := o.option(args, i)
		if err != nil || o.help {
			return o, err
		}
		i += n
	}
	if o.format != "text" && o.format != "json" {
		return nil, bad("--format must be text or json")
	}
	if len(o.inputs) == 0 && !o.given["model"] {
		o.inputs = []string{"."}
	}
	return o, o.validate()
}

// option reads the argument at i and returns how many values it took.
func (o *changesOptions) option(args []string, i int) (int, error) {
	if ok, err := o.sinceOptions.option(args, i); ok || err != nil {
		return 1, err
	}
	if a := args[i]; strings.HasPrefix(a, "-") && !changesTakes[a] {
		return 0, unknownOption(a)
	}
	return o.checkOptions.option(args, i)
}

func (o *changesOptions) run(stdout, stderr io.Writer) error {
	r, err := o.prepare()
	if err != nil {
		return err
	}
	base, err := o.base(o.rules)
	if err != nil {
		return err
	}
	m, err := r.loadModel(stderr)
	if err != nil {
		return err
	}
	v, err := newCounter(r, m).review(base.root, r.arch.Root)
	if err != nil {
		return err
	}
	gaps := arch.GapsOf(m.root, m.graph)
	if o.format == "json" {
		_, err = fmt.Fprintln(stdout, jsonv.Write(v.json(base, gaps)))
		return err
	}
	_, err = io.WriteString(stdout, v.text(base)+gaps.Text()+v.summary(base)+"\n")
	return err
}

// counter finds the violations of versions of an architecture file. Most versions differ in one view, so it keeps what
// it found in each.
type counter struct {
	run   *checkRun // its file name, for messages, and its baseline
	model *checkModel
	found map[string][]*arch.Violation // by the text of the view
}

func newCounter(r *checkRun, m *checkModel) *counter {
	return &counter{r, m, map[string][]*arch.Violation{}}
}

// open is the violations of a version that the baseline does not accept.
func (c *counter) open(root *jsonv.Object) ([]*arch.Violation, error) {
	if root == nil {
		return nil, nil
	}
	ar, err := arch.FromJSON(c.run.rules, "", arch.Unresolved(root))
	if err != nil {
		return nil, err
	}
	var out []*arch.Violation
	for _, v := range ar.Views {
		if rules, _ := v.Get("rules").([]any); len(rules) == 0 {
			continue
		}
		key := jsonv.Write(v)
		vs, ok := c.found[key]
		if !ok {
			vs = arch.Check(v, c.model.graph, arch.Resolve(v, c.model.nodes))
			c.found[key] = vs
		}
		out = append(out, vs...)
	}
	return c.notAccepted(out), nil
}

func (c *counter) notAccepted(vs []*arch.Violation) []*arch.Violation {
	var out []*arch.Violation
	for _, v := range vs {
		if !c.run.inBaseline[v.Fingerprint] {
			out = append(out, v)
		}
	}
	return out
}

// beyond is the violations of a that b does not have.
func beyond(a, b []*arch.Violation) []*arch.Violation {
	left := map[string]int{}
	for _, v := range b {
		left[v.Fingerprint]++
	}
	var out []*arch.Violation
	for _, v := range a {
		if left[v.Fingerprint]--; left[v.Fingerprint] < 0 {
			out = append(out, v)
		}
	}
	return out
}

// counted is a review with its numbers: the violations of the file and of base, and what each entry does to them.
type counted struct {
	*arch.Review
	now, before []*arch.Violation
	entries     []entryCount
}

// entryCount is what the file has with an entry and would not have without it, and the entries that would go back with
// it. why tells why there are no numbers.
type entryCount struct {
	adds, removes []*arch.Violation
	with          []int
	why           string
}

const needsScan = "its effect needs a new scan"

// review compares a file with base, nil when there was none, and counts.
func (c *counter) review(base, file *jsonv.Object) (*counted, error) {
	v := &counted{Review: arch.NewReview(base, file)}
	var err error
	if v.now, err = c.open(file); err != nil {
		return nil, err
	}
	if v.before, err = c.open(base); err != nil {
		return nil, err
	}
	for i := range v.Changes {
		v.entries = append(v.entries, c.entry(v.Review, file, i, true, v.now))
	}
	return v, nil
}

// entry compares a version, whose violations are now, with itself after entry i turned, back to base or to what the
// file has. Either way it is what the file's version adds and removes.
func (c *counter) entry(r *arch.Review, version *jsonv.Object, i int, back bool, now []*arch.Violation) entryCount {
	if x := r.Changes[i]; x.Kind == "field" && x.Name == "exclude" {
		return entryCount{why: needsScan}
	}
	turned, with, err := r.Turn(version, i, back)
	var vs []*arch.Violation
	if err == nil {
		vs, err = c.open(turned)
	}
	switch {
	case err != nil && back:
		return entryCount{why: "the file is not valid without it"}
	case err != nil:
		return entryCount{why: "your draft is not valid with it"}
	case back:
		return entryCount{adds: beyond(now, vs), removes: beyond(vs, now), with: with}
	}
	return entryCount{adds: beyond(vs, now), removes: beyond(now, vs), with: with}
}
