package arch

import (
	"slices"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Cause is why a module was skipped or a language has errors, as the model says it
// (spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md). Module is "" when it is
// not known, Fix when there is nothing to try.
type Cause struct{ Code, Module, Message, Fix string }

// causesOf reads the causes of an entry of skipped or analysis; an earlier version wrote none.
func causesOf(entry *jsonv.Object) []Cause {
	var out []Cause
	l, _ := entry.Get("causes").([]any)
	for _, o := range l {
		if c, ok := o.(*jsonv.Object); ok && text(c, "code") != "" {
			out = append(out, Cause{text(c, "code"), text(c, "module"), text(c, "message"), text(c, "fix")})
		}
	}
	return out
}

func causesJSON(cs []Cause) []any {
	out := []any{}
	for _, c := range cs {
		out = append(out, jsonv.NewObject().Set("code", c.Code).Set("module", orNull(c.Module)).Set("message", c.Message).Set("fix", orNull(c.Fix)))
	}
	return out
}

func orNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// codeList names the codes of the causes in parentheses, each once, "" without any.
func codeList(cs []Cause) string {
	var codes []string
	for _, c := range cs {
		if !slices.Contains(codes, c.Code) {
			codes = append(codes, c.Code)
		}
	}
	if codes == nil {
		return ""
	}
	return " (" + strings.Join(codes, ", ") + ")"
}

// CauseNotes are the lines a scan prints: one per cause, module and language.
func CauseNotes(skipped, analysis []any) []string {
	var out []string
	for _, l := range [][]any{skipped, analysis} {
		for _, o := range l {
			e, _ := o.(*jsonv.Object)
			for _, c := range causesOf(e) {
				line := text(e, "language") + ": "
				if c.Module != "" {
					line = c.Module + " (" + text(e, "language") + "): "
				}
				line = jsonv.OneLine(strings.TrimSpace("note: " + line + c.Code + ": " + c.Message + " " + c.Fix))
				if !slices.Contains(out, line) {
					out = append(out, line)
				}
			}
		}
	}
	return out
}
