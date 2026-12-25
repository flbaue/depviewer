package arch

import (
	"slices"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Gaps are what a scan did not see
// (spec/wiki/functional-requirements/FR-145-report-the-gaps-of-a-scan-in-check.md).
type Gaps struct {
	Unknown bool           // the model is from before FR-160 and does not say what was skipped
	Skipped []Skipped      // the modules that were not scanned
	Empty   []ScannedEmpty // the modules that were scanned, without any file of the language in the model
	Errors  []LanguageErrors
	Limits  []Limit
	// Versions are no missing code: another version than the declared one read it.
	Versions        []OtherVersion
	VersionsUnknown bool // the model does not carry the declared versions
}

// Skipped is a module of a language that was not scanned.
type Skipped struct {
	Module, Language, Reason string
	Causes                   []Cause
}

// ScannedEmpty is a module that lost every file of a language, for example to Go build constraints.
type ScannedEmpty struct{ Module, Language string }

// LanguageErrors is the number of errors of a language, whose name is "" when the model does not say it.
type LanguageErrors struct {
	Language string
	Count    int
	Causes   []Cause
}

// Limit is a kind of dependency that the extractor of a language never records.
type Limit struct{ Language, Kind string }

// knownLimits are the limits of each language by its name in the provenance. Step gaps of
// scripts/check.sh scans an example of each, so an extractor that learns one has to change this list.
var knownLimits = map[string][]string{
	"go":         {"side-effect imports"},
	"typescript": {"side-effect imports", "re-exports"},
	"dart":       {"exports"},
}

// kotlinByName is a limit of a model from before FR-052, which found Kotlin's references by name.
const kotlinByName = "operator and infix calls that no compiled class shows"

// kotlinReturns is one of its Java code that refers to Kotlin code: javac did not know the types of such
// code, so a call that needs one is lost.
const kotlinReturns = "some calls and accesses in expressions that use Kotlin code or its types"

// GapsOf reads the gaps from the model alone, so that check --model reports those of the scan.
func GapsOf(root *jsonv.Object, g *Graph) *Gaps {
	skipped, ok := root.Get("skipped").([]any)
	out := &Gaps{Unknown: root.Get("format") == nil || !ok}
	for _, o := range skipped {
		s, ok := o.(*jsonv.Object)
		if ok {
			_, ok = s.Get("module").(string) // "" is a name: a package.json can have it
		}
		if !ok {
			out.Unknown = true // not a list depviewer wrote
		} else {
			out.Skipped = append(out.Skipped, Skipped{text(s, "module"), text(s, "language"), text(s, "reason"), causesOf(s)})
		}
	}
	analysis, _ := root.Get("analysis").([]any)
	files := g.filesByModule()
	versions, known := otherVersions(analysis)
	out.Versions, out.VersionsUnknown = versions, !known || root.Get("format") == nil
	for _, o := range analysis {
		if a, ok := o.(*jsonv.Object); ok {
			out.addEntry(a, files)
		}
	}
	// A model from before FR-119 has only the sum: what the entries do not say has no language.
	rest := jsonv.Int(root.Get("errors"))
	for _, e := range out.Errors {
		rest -= e.Count
	}
	out.addErrors("", rest, nil)
	return out
}

func text(o *jsonv.Object, field string) string {
	s, _ := o.Get(field).(string)
	return s
}

// addEntry adds the gaps of an entry of the provenance.
func (g *Gaps) addEntry(a *jsonv.Object, files map[ScannedEmpty]bool) {
	language := text(a, "language")
	g.addErrors(language, jsonv.Int(a.Get("errors")), causesOf(a))
	modules, _ := a.Get("modules").([]any)
	for _, o := range modules {
		name, _ := o.(string)
		if m := (ScannedEmpty{name, language}); !files[m] && !slices.Contains(g.Empty, m) {
			g.Empty = append(g.Empty, m)
		}
	}
	limits := knownLimits[language]
	if language == "kotlin" && a.Get("exact") == false {
		limits = []string{kotlinByName}
	}
	for _, k := range limits {
		if l := (Limit{language, k}); len(modules) > 0 && !slices.Contains(g.Limits, l) {
			g.Limits = append(g.Limits, l)
		}
	}
}

func (g *Gaps) addErrors(language string, n int, causes []Cause) {
	if n <= 0 {
		return
	}
	l := Limit{language, kotlinReturns}
	if !slices.Contains(g.Limits, l) && slices.ContainsFunc(causes, func(c Cause) bool { return c.Code == "java-kotlin-references" }) {
		g.Limits = append(g.Limits, l)
	}
	for i := range g.Errors {
		if g.Errors[i].Language == language {
			e := &g.Errors[i]
			e.Count += n
			for _, c := range causes {
				if !slices.Contains(e.Causes, c) {
					e.Causes = append(e.Causes, c)
				}
			}
			return
		}
	}
	g.Errors = append(g.Errors, LanguageErrors{language, n, causes})
}

// filesByModule holds each module and language with a file in the model.
func (g *Graph) filesByModule() map[ScannedEmpty]bool {
	out := map[ScannedEmpty]bool{}
	for i, k := range g.Kind {
		if k == "file" {
			out[ScannedEmpty{g.Module[i], g.language(i)}] = true
		}
	}
	return out
}

// ErrorLanguages names the languages with errors.
func (g *Gaps) ErrorLanguages() string {
	names := make([]string, len(g.Errors))
	for i, e := range g.Errors {
		names[i] = or(e.Language, "an unknown language")
	}
	return strings.Join(names, ", ")
}

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// gapLine is a gap as the text report and SARIF show it. id is its stable name.
type gapLine struct{ id, level, text string }

func (g *Gaps) lines() []gapLine {
	var ls []gapLine
	if g.Unknown {
		ls = append(ls, gapLine{"skipped", "error", "unknown: the model does not say it, like one from an earlier version of depviewer"})
	}
	for _, s := range g.Skipped {
		ls = append(ls, gapLine{"skipped", "error", or(s.Module, "(no name)") + " (" + s.Language + "): " + s.Reason + codeList(s.Causes)})
	}
	for _, e := range g.Empty {
		ls = append(ls, gapLine{"empty", "warning", or(e.Module, "(no name)") + " (" + e.Language + "): every file was left out, the messages of the scan say why"})
	}
	for _, e := range g.Errors {
		ls = append(ls, gapLine{"errors", "warning", or(e.Language, "unknown language") + ": " + strconv.Itoa(e.Count) + codeList(e.Causes)})
	}
	for _, l := range g.Limits {
		ls = append(ls, gapLine{"not recorded", "note", l.Language + ": " + l.Kind})
	}
	for _, v := range g.Versions {
		ls = append(ls, gapLine{"version", "note", v.String()})
	}
	for i := range ls {
		ls[i].text = jsonv.OneLine(ls[i].text)
	}
	return ls
}

// Text is the gaps in the text report, one line each.
func (g *Gaps) Text() string {
	var sb strings.Builder
	for _, l := range g.lines() {
		sb.WriteString("gap  " + l.id + "  " + l.text + "\n")
	}
	return sb.String()
}

// JSON is the field gaps of the JSON reports: null when no model was read, and skipped is null when the
// model does not say.
func (g *Gaps) JSON() any {
	if g == nil {
		return nil
	}
	skipped, empty, errors, limits := []any{}, []any{}, []any{}, []any{}
	for _, s := range g.Skipped {
		skipped = append(skipped, jsonv.NewObject().Set("module", s.Module).Set("language", s.Language).Set("reason", s.Reason).Set("causes", causesJSON(s.Causes)))
	}
	for _, e := range g.Empty {
		empty = append(empty, jsonv.NewObject().Set("module", e.Module).Set("language", e.Language))
	}
	for _, e := range g.Errors {
		errors = append(errors, jsonv.NewObject().Set("language", orNull(e.Language)).Set("count", e.Count).Set("causes", causesJSON(e.Causes)))
	}
	for _, l := range g.Limits {
		limits = append(limits, jsonv.NewObject().Set("language", l.Language).Set("kind", l.Kind))
	}
	out := jsonv.NewObject().Set("skipped", skipped)
	if g.Unknown {
		out.Set("skipped", nil)
	}
	return out.Set("empty", empty).Set("errors", errors).Set("limits", limits).Set("versions", g.versionsJSON())
}

// notifications are the gaps in SARIF: messages of the run, not results, so they annotate no line of code.
func (g *Gaps) notifications() []any {
	out := []any{}
	for _, l := range g.lines() {
		id := strings.ReplaceAll(l.id, " ", "-")
		out = append(out, jsonv.NewObject().Set("descriptor", jsonv.NewObject().Set("id", id)).
			Set("level", l.level).Set("message", jsonv.NewObject().Set("text", l.id+" "+l.text)))
	}
	return out
}
