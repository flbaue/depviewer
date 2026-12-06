package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/query"
)

// queryOptions are the command line of depviewer query
// (spec/wiki/functional-requirements/FR-045-query-dependents-dependencies-paths-and-cycles.md).
type queryOptions struct {
	command, model, format, level string
	selectors, inputs             []string
	hasModel, help                bool
	scan                          options // the scan options, which apply when query scans
	scanOption                    string  // the first of --cp and --title given, for the message
}

// selectorCount is the number of selectors each command takes.
var selectorCount = map[string]int{"dependents": 1, "dependencies": 1, "path": 2, "cycles": 0}

// queryValues are the options of query that take a value, with what the value is.
var queryValues = map[string]string{"--model": "a file", "--format": "text or json", "--level": "a level",
	"--cp": "a value", "-cp": "a value", "--classpath": "a value", "--title": "a value"}

// runQuery runs depviewer query and returns its exit code: 0 an answer, 1 an empty answer, 2 invalid input.
func runQuery(args []string, stdout, stderr io.Writer) int {
	o, err := parseQuery(args)
	if err == nil && o.help {
		_, _ = io.WriteString(stdout, help(queryHelp))
		return 0
	}
	code := 2
	if err == nil {
		code, err = o.run(stdout, stderr)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "depviewer query: "+err.Error())
		return 2
	}
	return code
}

func parseQuery(args []string) (*queryOptions, error) {
	o := &queryOptions{format: "text"}
	var words []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if what, ok := queryValues[a]; ok {
			if i+1 >= len(args) {
				return nil, bad(a + " needs " + what)
			}
			o.set(a, args[i+1])
			i++
			continue
		}
		switch {
		case a == "-h" || a == "--help":
			o.help = true
			return o, nil
		case a == "--no-tests":
			o.scan.noTests = true
		case strings.HasPrefix(a, "-"):
			return nil, bad("unknown option " + a)
		default:
			words = append(words, a)
		}
	}
	return o, o.words(words)
}

func (o *queryOptions) set(a, v string) {
	switch a {
	case "--model":
		o.model, o.hasModel = v, true
	case "--format":
		o.format = v
	case "--level":
		o.level = v
	case "--title":
		o.scan.title, o.scan.hasTitle = v, true
		o.scanOptionSeen(a)
	default:
		o.scan.cp, o.scan.hasCP = v, true
		o.scanOptionSeen(a)
	}
}

func (o *queryOptions) scanOptionSeen(a string) {
	if o.scanOption == "" {
		o.scanOption = a
	}
}

// words takes the command, its selectors and the project directories.
func (o *queryOptions) words(words []string) error {
	if len(words) == 0 {
		return bad("query needs a command: dependents, dependencies, path or cycles")
	}
	o.command = words[0]
	n, ok := selectorCount[o.command]
	switch {
	case !ok:
		return bad(fmt.Sprintf("unknown query command %q", o.command))
	case len(words) <= n && n == 2:
		return bad("path needs two selectors")
	case len(words) <= n:
		return bad(o.command + " needs a selector")
	}
	o.selectors, o.inputs = words[1:1+n], words[1+n:]
	return o.validate()
}

func (o *queryOptions) validate() error {
	levels := map[string]bool{"": true, "module": true, "package": true, "file": true, "type": true}
	problems := []struct {
		bad bool
		msg string
	}{
		{o.format != "text" && o.format != "json", "--format must be text or json"},
		{o.command == "cycles" && (o.level == "module" || !levels[o.level]), "--level must be package, file or type for cycles"},
		{!levels[o.level], "--level must be module, package, file or type"},
		{o.hasModel && len(o.inputs) > 0, "query takes either project directories or --model, not both"},
		{o.hasModel && o.scanOption != "", o.scanOption + " only applies when query scans project directories"},
	}
	for _, p := range problems {
		if p.bad {
			return bad(p.msg)
		}
	}
	return nil
}

func (o *queryOptions) run(stdout, stderr io.Writer) (int, error) {
	m, err := loadModel(o.hasModel, o.model, o.scan, o.inputs, "", stderr)
	if err != nil {
		return 0, err
	}
	q := query.New(m.graph, o.scan.noTests)
	a, err := o.answer(q)
	if err != nil {
		return 0, err
	}
	out := q.Text(a)
	if o.format == "json" {
		out = jsonv.Write(q.JSON(m.root, a)) + "\n"
	}
	if _, err := io.WriteString(stdout, out); err != nil {
		return 0, err
	}
	if a.Empty() {
		return 1, nil
	}
	return 0, nil
}

// answer runs the command on the model.
func (o *queryOptions) answer(q *query.Query) (*query.Answer, error) {
	a := &query.Answer{Command: o.command, Selectors: o.selectors, Level: o.level}
	var sel []*query.Selection
	for _, text := range o.selectors {
		s, err := q.Select(text)
		if err != nil {
			return nil, bad(err.Error())
		}
		sel = append(sel, s)
	}
	switch o.command {
	case "cycles":
		a.Level = or(a.Level, "package")
		a.Cycles = q.Cycles(a.Level)
	case "path":
		a.Level = or(a.Level, query.PathLevel(sel[0], sel[1]))
		a.Path = q.Path(sel[0], sel[1], a.Level)
	default:
		a.Level = or(a.Level, sel[0].Level)
		a.Elements = q.Dependencies(sel[0], a.Level)
		if o.command == "dependents" {
			a.Elements = q.Dependents(sel[0], a.Level)
		}
	}
	return a, nil
}

func or(s, otherwise string) string {
	if s == "" {
		return otherwise
	}
	return s
}
