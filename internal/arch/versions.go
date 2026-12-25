package arch

import (
	"slices"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// OtherVersion is code that another version of its language read than its modules declare
// (spec/wiki/functional-requirements/FR-164-report-when-kotlin-is-read-with-another-version.md). Declared is ""
// when it is not known, Fix when there is nothing to try.
type OtherVersion struct {
	Language, Declared, Used, Source string
	Modules                          []string
	Message, Fix                     string
}

// otherVersions reads them from the model's analysis. known is false when an entry of Kotlin does not carry the
// declared versions, as in a model from before FR-164.
func otherVersions(analysis []any) (out []OtherVersion, known bool) {
	known = true
	for _, o := range analysis {
		a, ok := o.(*jsonv.Object)
		if !ok {
			continue
		}
		declared, ok := a.Get("declared").([]any)
		known = known && (ok || text(a, "language") != "kotlin")
		for _, d := range declared {
			if d, ok := d.(*jsonv.Object); ok && text(d, "message") != "" {
				out = append(out, OtherVersion{text(a, "language"), text(d, "version"), text(a, "version"), text(a, "source"),
					textsOf(d, "modules"), text(d, "message"), text(d, "fix")})
			}
		}
	}
	return out, known
}

func textsOf(o *jsonv.Object, field string) []string {
	l, _ := o.Get(field).([]any)
	out := []string{}
	for _, x := range l {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

var lineBreaks = strings.NewReplacer("\r", " ", "\n", " ")

// OneLine keeps a name of the scanned code in its line: a folder's name can have a line break.
func OneLine(s string) string { return lineBreaks.Replace(s) }

// String is the entry in a line: its modules, what happened and what to try.
func (v OtherVersion) String() string {
	names := slices.Clone(v.Modules)
	for i, n := range names {
		names[i] = or(n, "(no name)")
	}
	return strings.TrimSpace(OneLine(strings.Join(names, ", ") + " (" + v.Language + "): " + v.Message + " " + v.Fix))
}

// VersionNotes are the lines a scan prints about code that another version read.
func VersionNotes(analysis []any) []string {
	var out []string
	versions, _ := otherVersions(analysis)
	for _, v := range versions {
		out = append(out, "note: "+v.String())
	}
	return out
}

// versionsJSON is the field versions of the gaps, null when the model does not say.
func (g *Gaps) versionsJSON() any {
	if g.VersionsUnknown {
		return nil
	}
	out := []any{}
	for _, v := range g.Versions {
		out = append(out, jsonv.NewObject().Set("language", v.Language).Set("declared", orNull(v.Declared)).Set("used", v.Used).
			Set("source", v.Source).Set("modules", v.Modules).Set("message", v.Message).Set("fix", orNull(v.Fix)))
	}
	return out
}
