package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// mcpTool is one tool of the MCP server and the command line it runs (spec FR-047).
type mcpTool struct {
	name, description string
	command           []string // the words that start the command line
	words             []string // required arguments, the words after the command, in order
	options           []string // optional arguments, each an option of the command
	folders           string   // "folders" (any number), "folder" (one) or "": the last words
	failsAt           int      // the exit code from which the run failed: 1 for a scan, 2 for the others
	readOnly          bool
	reports           bool // exit 2 with output is an answer: check writes its report also for an incomplete scan (FR-145)
}

// mcpArg is what an argument of a tool is: its JSON type, the option it becomes and its description.
type mcpArg struct{ kind, flag, doc string }

var mcpArgs = map[string]mcpArg{
	"selector":        {"string", "", "the selected elements, e.g. package:com.example.domain (module:, package:, path:, type:, ext:; ** takes in subpackages)"},
	"from":            {"string", "", "a selector for the elements the dependency starts in"},
	"to":              {"string", "", "a selector for the elements the dependency ends in"},
	"out":             {"string", "-o", "the file to write: .json for the model, .html or .htm for the viewer"},
	"model":           {"string", "--model", "a model written by scan to a .json file, instead of scanning the folders"},
	"folders":         {"array", "", "the project folders to scan (default: the folder the server runs in)"},
	"folder":          {"string", "", "the project folder with architecture.json (default: the folder the server runs in)"},
	"rules":           {"string", "--rules", "the architecture file (default: architecture.json in the first project folder; needed with model)"},
	"view":            {"string", "--view", "only this view of the architecture file"},
	"baseline":        {"string", "--baseline", "a baseline file: the violations in it are reported as baselined"},
	"before":          {"string", "--before", "a model from before the change: the new dependencies of a cycle are marked new"},
	"since":           {"string", "--since", "the commit to compare with (default: the last one); with a branch, the commit where the work left it"},
	"sinceFile":       {"string", "--since-file", "a file to compare with instead of a commit"},
	"failOn":          {"string", "--fail-on", "which violations fail the check: error (default), warning or never"},
	"level":           {"string", "--level", "the level of the answer: module, package, file or type"},
	"noTests":         {"boolean", "--no-tests", "leave test code out"},
	"classpath":       {"string", "--cp", "scan option: extra classpath for Java and Kotlin libraries"},
	"classes":         {"boolean", "--classes", "scan option: also read the compiled classes of a build; Java code next to Kotlin needs it together with classpath"},
	"title":           {"string", "--title", "scan option: the model's title"},
	"allowIncomplete": {"boolean", "--allow-incomplete", "write the baseline although the scan skipped code; it then loses the entries of that code"},
	"exclude":         {"array", "--exclude", "scan option: globs of folders and files to leave out of the scan (FR-116)"},
}

var queryScan = []string{"model", "noTests", "classpath", "classes", "title", "exclude"}

// gapsHint tells an agent that an answer can miss code (FR-148).
const gapsHint = "gaps says what the scan did not see, and its causes what to try: an answer can miss dependencies of that code."

var mcpTools = []*mcpTool{
	{name: "scan", description: "Scans project folders into a model (.json) or the viewer (.html); returns the scan's log. " +
		"The viewer shows the groups, rules and violations of the architecture file. " +
		"Write the model once and pass it as model to check and the queries, so they need no scan.",
		words: []string{"out"}, options: []string{"noTests", "classpath", "classes", "title", "rules", "exclude"}, folders: "folders", failsAt: 1},
	{name: "check", description: "Checks the code against the rules of the architecture file; returns the JSON report of " +
		"check --format json. Violations with baselined false are not in the baseline. gaps says what the scan did not see, and its causes what to try: " +
		"with skipped code, no violations prove nothing.",
		command: []string{"check", "--format", "json"}, options: []string{"rules", "view", "baseline", "before", "failOn", "model", "noTests", "classpath", "classes", "title", "exclude"},
		folders: "folders", failsAt: 2, readOnly: true, reports: true},
	{name: "update_baseline", description: "Records the violations there are now in a baseline file, so that check later " +
		"reports only the new ones as not baselined (check --update-baseline). Call it before you change code.",
		command: []string{"check", "--update-baseline"}, words: []string{"baseline"}, options: []string{"rules", "view", "model", "noTests", "classpath", "classes", "title", "exclude", "allowIncomplete"},
		folders: "folders", failsAt: 2},
	{name: "describe", description: "Describes the architecture file in a few lines: its groups, what puts code in them, and its rules.",
		command: []string{"describe"}, options: []string{"rules", "view"}, folders: "folder", failsAt: 2, readOnly: true},
	{name: "query_dependents", description: "The elements that depend on the selected ones, with their dependencies, as JSON. " + gapsHint,
		command: []string{"query", "dependents", "--format", "json"}, words: []string{"selector"}, options: append([]string{"level"}, queryScan...),
		folders: "folders", failsAt: 2, readOnly: true},
	{name: "query_dependencies", description: "The elements the selected ones depend on, externals included, with their dependencies, as JSON. " + gapsHint,
		command: []string{"query", "dependencies", "--format", "json"}, words: []string{"selector"}, options: append([]string{"level"}, queryScan...),
		folders: "folders", failsAt: 2, readOnly: true},
	{name: "query_path", description: "One shortest chain of dependencies from the elements from selects to those to selects, as JSON; an empty path when there is none. " + gapsHint,
		command: []string{"query", "path", "--format", "json"}, words: []string{"from", "to"}, options: append([]string{"level"}, queryScan...),
		folders: "folders", failsAt: 2, readOnly: true},
	{name: "query_cycles", description: "The cycles at package (default), file or type level, with the dependencies that close them, as JSON. " + gapsHint,
		command: []string{"query", "cycles", "--format", "json"}, options: append([]string{"level"}, queryScan...),
		folders: "folders", failsAt: 2, readOnly: true},
	{name: "is_allowed", description: "Whether a dependency from the elements from selects to those to selects would break a rule of the " +
		"architecture file, before you write it; the rules it would break with their groups or cycle, as JSON. " + gapsHint,
		command: []string{"query", "allowed", "--format", "json"}, words: []string{"from", "to"}, options: append([]string{"rules", "view"}, queryScan...),
		folders: "folders", failsAt: 2, readOnly: true},
	{name: "changes", description: "Lists what changed in the architecture file since the last commit, or since another commit, branch or file: " +
		"each view, group, rule and other field, with the violations it adds and removes, as JSON. " +
		"Call it before you edit the file, to see what the developer changed, and after, to see what your change does. " + gapsHint,
		command: []string{"changes", "--format", "json"}, options: []string{"since", "sinceFile", "rules", "baseline", "model", "noTests", "classpath", "classes", "title", "exclude"},
		folders: "folders", failsAt: 2, readOnly: true},
	{name: "init", description: "Starts an architecture: scans the project and writes architecture.json with one group per package and rules that fit the code as it is. " +
		"It never replaces a file. Then edit the file, and check a draft of it with check and rules before you save it.",
		command: []string{"init"}, options: []string{"noTests", "classpath", "classes", "title", "exclude"}, folders: "folder", failsAt: 1},
}

func findTool(name string) *mcpTool {
	for _, t := range mcpTools {
		if t.name == name {
			return t
		}
	}
	return nil
}

// args are every argument the tool takes.
func (t *mcpTool) args() []string {
	all := append(append([]string{}, t.words...), t.options...)
	if t.folders != "" {
		all = append(all, t.folders)
	}
	return all
}

// commandLine turns the tool's arguments into the command line it runs.
func (t *mcpTool) commandLine(args *jsonv.Object) ([]string, error) {
	if err := t.checkArgs(args); err != nil {
		return nil, err
	}
	line := append([]string{}, t.command...)
	for _, w := range t.words {
		if a := mcpArgs[w]; a.flag != "" {
			line = append(line, a.flag)
		}
		line = append(line, args.Get(w).(string))
	}
	for _, o := range t.options {
		line = append(line, optionWords(o, args.Get(o))...)
	}
	return append(line, folderWords(args.Get(t.folders))...), nil
}

func optionWords(name string, v any) []string {
	switch v := v.(type) {
	case string:
		return []string{mcpArgs[name].flag, v}
	case bool:
		if v {
			return []string{mcpArgs[name].flag}
		}
	case []any: // repeatable option: one flag per value (e.g. --exclude)
		var out []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, mcpArgs[name].flag, s)
			}
		}
		return out
	}
	return nil
}

func folderWords(v any) []string {
	switch v := v.(type) {
	case string:
		return []string{v}
	case []any:
		var out []string
		for _, f := range v {
			if s, ok := f.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// checkArgs rejects an argument the tool does not take or of the wrong type, and a missing one it needs.
func (t *mcpTool) checkArgs(args *jsonv.Object) error {
	for _, k := range args.Keys() {
		if !slices.Contains(t.args(), k) {
			return fmt.Errorf("%s takes no argument %q", t.name, k)
		}
		if v := args.Get(k); v != nil && !hasType(v, mcpArgs[k].kind) {
			return fmt.Errorf("argument %s must be %s", k, map[string]string{"string": "a string", "boolean": "true or false", "array": "an array of strings"}[mcpArgs[k].kind])
		}
	}
	for _, w := range t.words {
		if _, ok := args.Get(w).(string); !ok {
			return fmt.Errorf("argument %s is required", w)
		}
	}
	return t.checkWords(args)
}

// checkWords rejects a selector or folder that starts with "-": it would become an option of the
// command line, such as --help or --out, and the answer would not be the one asked for.
// An option's value may: options.option always takes the next argument as the value (ISS-208).
func (t *mcpTool) checkWords(args *jsonv.Object) error {
	for _, k := range t.args() {
		if mcpArgs[k].flag != "" {
			continue // an option's value may start with "-"
		}
		for _, v := range folderWords(args.Get(k)) {
			if strings.HasPrefix(v, "-") {
				return fmt.Errorf("argument %s must not start with \"-\" (a folder: ./-x)", k)
			}
		}
	}
	return nil
}

func hasType(v any, kind string) bool {
	switch kind {
	case "string":
		_, ok := v.(string)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	}
	list, ok := v.([]any)
	for _, f := range list {
		if _, isString := f.(string); !isString {
			return false
		}
	}
	return ok
}

// toolList is the tools as tools/list gives them, each with its JSON Schema.
func toolList() []any {
	var out []any
	for _, t := range mcpTools {
		props := jsonv.NewObject()
		for _, a := range t.args() {
			props.Set(a, argSchema(mcpArgs[a]))
		}
		schema := jsonv.NewObject().Set("type", "object").Set("properties", props).
			Set("required", append([]string{}, t.words...)).Set("additionalProperties", false)
		out = append(out, jsonv.NewObject().Set("name", t.name).Set("description", t.description).Set("inputSchema", schema).
			Set("annotations", jsonv.NewObject().Set("readOnlyHint", t.readOnly)))
	}
	return out
}

func argSchema(a mcpArg) *jsonv.Object {
	s := jsonv.NewObject().Set("type", a.kind).Set("description", a.doc)
	if a.kind == "array" {
		s.Set("items", jsonv.NewObject().Set("type", "string"))
	}
	return s
}
