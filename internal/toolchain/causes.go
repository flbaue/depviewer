package toolchain

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
)

// advice is what depviewer says about a cause: what happened, what it means for the result and what to
// try, "" when the code alone does not say it.
type advice struct{ what, means, fix string }

const lost = "Dependencies can be missing or unresolved."

// causes are the reasons a scan is not complete, by their stable codes
// (spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md). Extractors name the code,
// the texts are here. docs/incomplete-results.md explains each one.
var causes = map[string]advice{
	"java-library-missing":   {"A library is not on the classpath", lost, "Let the build write target/classpath.txt, or pass the jars with --cp."},
	"kotlin-library-missing": {"A library is not on the classpath", lost, "Let the build write target/classpath.txt, or pass the jars with --cp."},
	"processor-crashed":      {"An annotation processor threw an exception", "Dependencies on generated members can be missing.", "Check that the project builds with the same JDK."},
	"go-module-missing":      {"A module is not downloaded", lost, "Run go mod download in the module, or go get for a package that no module in go.mod provides."},
	"go-too-old":             {"The module needs a newer Go", "It is not scanned.", "Install the version that its go.mod names, or let GOTOOLCHAIN switch to it."},
	"dart-packages-missing":  {"The package has no package configuration", lost, "Run dart pub get or flutter pub get in the package."},
	"npm-packages-missing":   {"An imported package is not installed", lost, "Run npm install, or the install command of the project's package manager. Add a package that package.json does not list."},
	"toolchain-missing":      {"No supported toolchain was found", "The module is not scanned.", ""}, // its fix names the tool
	"extractor-not-prepared": {"depviewer could not install or start its extractor", "The module is not scanned.", "Allow the one-time download, or delete depviewer's cache folder so that the next scan writes it again."},
	"extractor-failed":       {"depviewer's extractor broke off", "The module is not scanned.", "Report it to depviewer with the messages of the scan."},
	"other-errors":           {"The language's tool reported errors of another kind", lost, "Build the project and fix the first error it shows."},
}

// maxNames holds the text of a cause short.
const maxNames = 10

// newCause is a cause as the model holds it. module is nil when it is not known.
func newCause(code string, module any, names []string, fix string) *jsonv.Object {
	return causeOf(causes[code], code, module, names, fix)
}

// reportedCause is a cause that an extractor reported.
func reportedCause(c reported, module any) *jsonv.Object {
	if a, ok := kotlinSkipped[c.language]; ok && c.code == "toolchain-missing" {
		return causeOf(a, c.code, module, c.names, "")
	}
	return newCause(c.code, module, c.names, "")
}

func causeOf(a advice, code string, module any, names []string, fix string) *jsonv.Object {
	what := a.what
	if n := len(names); n > maxNames {
		names = append(slices.Clone(names[:maxNames]), "and "+strconv.Itoa(n-maxNames)+" more")
	}
	if len(names) > 0 {
		what += ": " + strings.Join(names, ", ")
	}
	c := jsonv.NewObject().Set("code", code).Set("module", module).Set("message", what+". "+a.means)
	if fix == "" {
		fix = a.fix
	}
	if fix == "" {
		return c.Set("fix", nil)
	}
	return c.Set("fix", fix)
}

// reported is a cause as an extractor names it (CC-002).
type reported struct {
	code, module, language string // module and language are "" when the extractor does not say them
	names                  []string
}

// reportedBy are the causes of a fragment that the core knows, each once, without those of a module
// that is not in the run or has nothing to scan.
func (t *Toolchain) reportedBy(frag *jsonv.Object, r *run) []reported {
	inRun := map[string]bool{"": true}
	for _, m := range r.modules {
		inRun[m.Name] = !t.hollow[m.Name]
	}
	var out []reported
	for _, o := range list(frag, "causes") {
		c := reported{code: str(o, "code"), module: str(o, "module"), language: str(o, "language")}
		if _, known := causes[c.code]; !known || !inRun[c.module] ||
			slices.ContainsFunc(out, func(x reported) bool { return x.code == c.code && x.module == c.module && x.language == c.language }) {
			continue
		}
		names, _ := o.Get("names").([]any)
		for _, n := range names {
			if s, ok := n.(string); ok {
				c.names = append(c.names, s)
			}
		}
		out = append(out, c)
	}
	slices.SortStableFunc(out, inOrder)
	return out
}

// inOrder sorts causes by module and code, other-errors last. A language's tool reports its errors in an
// order that can differ between machines, and the same code must give the same report.
func inOrder(a, b reported) int {
	last := func(c reported) int {
		if c.code == "other-errors" {
			return 1
		}
		return 0
	}
	return cmp.Or(cmp.Compare(a.module, b.module), cmp.Compare(last(a), last(b)), cmp.Compare(a.code, b.code), cmp.Compare(a.language, b.language))
}

func str(o *jsonv.Object, field string) string {
	s, _ := o.Get(field).(string)
	return s
}

// place gives each entry with errors its causes: those of its modules, then those of a module no such
// entry names, which go to an entry without modules, else to the first one of the language.
func (t *Toolchain) place(entries []model.Provenance, found []reported) {
	for _, c := range found {
		if i := entryOf(entries, c); i >= 0 {
			var module any
			if c.module != "" {
				module = c.module
			}
			entries[i].Causes = append(entries[i].Causes, reportedCause(c, module))
		}
	}
	for i := range entries {
		e := &entries[i]
		if e.Errors > 0 && len(e.Causes) == 0 { // the extractor does not say
			var module any
			if len(e.Modules) == 1 {
				module = e.Modules[0]
			}
			e.Causes = []any{newCause("other-errors", module, nil, "")}
		}
	}
}

func entryOf(entries []model.Provenance, c reported) int {
	first := func(is func(modules []string) bool) int {
		return slices.IndexFunc(entries, func(e model.Provenance) bool {
			return e.Errors > 0 && (c.language == "" || e.Language == c.language) && is(e.Modules)
		})
	}
	i := -1
	if c.module != "" {
		if i = first(func(ms []string) bool { return slices.Contains(ms, c.module) }); i < 0 {
			i = first(func(ms []string) bool { return len(ms) == 0 }) // the modules that did not load
		}
	}
	if i < 0 {
		i = first(func([]string) bool { return true })
	}
	return i
}

// noChoiceCause is the cause to noChoice.
func (t *Toolchain) noChoiceCause() (code, fix string) {
	if t.incompat || t.notPrepared() {
		return "extractor-not-prepared", ""
	}
	return "toolchain-missing", sentence(t.hint())
}

// sentence writes a hint as a sentence.
func sentence(s string) string { return strings.ToUpper(s[:1]) + s[1:] + "." }
