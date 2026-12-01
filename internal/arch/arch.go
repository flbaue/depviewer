// Package arch reads the architecture file (spec FR-026), matches selectors (FR-027), decides each
// element's group (FR-028), checks the rules of a view (FR-029 to FR-034) and embeds the resolved
// views in the viewer (FR-041, FR-042) — the same as the Java core's Architecture, Rules and Report,
// so the Go core writes the same bytes (spec FR-073).
package arch

import (
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Version is the architecture file format this core reads.
const Version = 1

// Invalid is an architecture file that cannot be used; Msg is meant for the user.
type Invalid struct{ Msg string }

func (e *Invalid) Error() string { return e.Msg }

// Architecture is a loaded architecture file: its text, its root object and its views.
type Architecture struct {
	Text  string
	Root  *jsonv.Object
	Views []*jsonv.Object
}

// Load reads and validates an architecture file, as the Java core's Architecture.load does.
func Load(file string) (*Architecture, error) {
	path := file
	if path == "" {
		path = "." // Java's empty path is the current folder
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &Invalid{file + ": cannot read (" + readReason(file, err) + ")"}
	}
	if n := malformedLength(data); n > 0 { // Java's Files.readString does not replace, it stops
		return nil, &Invalid{file + ": cannot read (Input length = " + strconv.Itoa(n) + ")"}
	}
	text := string(data)
	root, err := jsonv.Parse(text)
	if err != nil {
		return nil, &Invalid{file + ": " + err.Error()}
	}
	obj, ok := root.(*jsonv.Object)
	if !ok {
		return nil, &Invalid{file + ": expected a JSON object with a \"views\" array"}
	}
	if err := checkVersion(file, obj); err != nil {
		return nil, err
	}
	parsed, err := loadViews(file, obj)
	if err != nil {
		return nil, err
	}
	for _, view := range parsed {
		if err := Validate(file, view); err != nil {
			return nil, err
		}
	}
	return &Architecture{Text: text, Root: obj, Views: parsed}, nil
}

func loadViews(file string, obj *jsonv.Object) ([]*jsonv.Object, error) {
	var views any = []any{}
	if obj.Has("views") {
		views = obj.Get("views")
	}
	list, ok := views.([]any)
	if !ok {
		return nil, &Invalid{file + ": \"views\" must be an array"}
	}
	var parsed []*jsonv.Object
	for _, v := range list {
		view, ok := v.(*jsonv.Object)
		if !ok {
			return nil, &Invalid{file + ": every view must be an object"}
		}
		if err := checkGroups(file, view); err != nil {
			return nil, err
		}
		parsed = append(parsed, view)
	}
	if err := checkViewIDs(file, list); err != nil {
		return nil, err
	}
	return parsed, nil
}

func checkVersion(file string, obj *jsonv.Object) error {
	v := obj.Get("version")
	if v == nil {
		return nil
	}
	f, ok := v.(float64)
	if !ok || f != math.Trunc(f) {
		return &Invalid{file + ": \"version\" must be a whole number"}
	}
	major := jsonv.Int(v)
	if major != Version {
		return &Invalid{file + ": version " + strconv.Itoa(major) + " is not supported (this depviewer reads version " + strconv.Itoa(Version) + ")"}
	}
	return nil
}

func checkGroups(file string, view *jsonv.Object) error {
	groups, ok := view.Get("groups").([]any)
	if !ok {
		return nil
	}
	for _, g := range groups {
		gm, ok := g.(*jsonv.Object)
		if !ok {
			continue
		}
		if !gm.Has("match") {
			continue
		}
		where := file + ": group \"" + Show(gm.Get("id")) + "\": "
		match, ok := gm.Get("match").([]any)
		if !ok {
			return &Invalid{where + "\"match\" must be an array of strings"}
		}
		for _, s := range match {
			str, ok := s.(string)
			if !ok {
				return &Invalid{where + "\"match\" must be an array of strings"}
			}
			if _, err := Parse(str); err != nil {
				return &Invalid{where + err.Error()}
			}
		}
	}
	return nil
}

func checkViewIDs(file string, list []any) error {
	seen := map[string]bool{}
	for _, v := range list {
		id := v.(*jsonv.Object).Get("id")
		if id == nil {
			continue
		}
		k := equalsKey(id)
		if seen[k] {
			return &Invalid{file + ": view id \"" + Show(id) + "\" is used twice"}
		}
		seen[k] = true
	}
	return nil
}

// HasRules tells whether at least one view has a non-empty rules array.
func (a *Architecture) HasRules() bool {
	for _, view := range a.Views {
		if r, ok := view.Get("rules").([]any); ok && len(r) > 0 {
			return true
		}
	}
	return false
}

// ViewsWithPatterns returns the views that have at least one match: only they need a model to resolve.
func (a *Architecture) ViewsWithPatterns() []*jsonv.Object {
	var out []*jsonv.Object
	for _, view := range a.Views {
		if hasPatterns(view) {
			out = append(out, view)
		}
	}
	return out
}

// TrimSpace is Java's String.trim: every character up to the space at both ends goes.
func TrimSpace(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return r <= ' ' })
}

// Show is a value as Java's string concatenation prints it: null, true, 1.0, text, [a, b] or {k=v}.
func Show(v any) string { return jsonv.Show(v) }
