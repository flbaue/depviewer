// Package arch reads the architecture file (spec FR-026), matches selectors (FR-027), decides each
// element's group (FR-028), checks the rules of a view (FR-029 to FR-034) and embeds the resolved
// views in the viewer (FR-041, FR-042), with the results the former Java core gave (spec FR-071,
// FR-073).
package arch

import (
	"errors"
	"io/fs"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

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

// Load reads and validates an architecture file.
func Load(file string) (*Architecture, error) {
	text, root, err := read(file)
	if err != nil {
		return nil, err
	}
	return FromJSON(file, text, root)
}

// FromText parses and validates the text of an architecture file. name names it in the messages.
func FromText(name, text string) (*Architecture, error) {
	root, err := parse(name, text)
	if err != nil {
		return nil, err
	}
	return FromJSON(name, text, root)
}

// FromJSON validates the parsed JSON of an architecture file. file names it in the messages.
func FromJSON(file, text string, root any) (*Architecture, error) {
	obj, ok := root.(*jsonv.Object)
	if !ok {
		return nil, &Invalid{file + ": expected a JSON object with a \"views\" array"}
	}
	if err := checkVersion(file, obj); err != nil {
		return nil, err
	}
	if _, err := excludeList(file, obj); err != nil {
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

// read reads and parses the JSON of an architecture file.
func read(file string) (string, any, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) { // the reason alone: the message names the file already
			err = pe.Err
		}
		return "", nil, &Invalid{file + ": cannot read (" + err.Error() + ")"}
	}
	root, err := parse(file, string(data))
	return string(data), root, err
}

func parse(name, text string) (any, error) {
	if !utf8.ValidString(text) {
		return nil, &Invalid{name + ": cannot read (not UTF-8)"}
	}
	root, err := jsonv.Parse(text)
	if err != nil {
		return nil, &Invalid{name + ": " + err.Error()}
	}
	return root, nil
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
		if gm.Get("id") == "" { // "" in assign means "explicitly ungrouped" (spec FR-026, ISS-016)
			return &Invalid{file + ": a group id must not be empty"}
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
		k := valueKey(id)
		if seen[k] {
			return &Invalid{file + ": view id \"" + Show(id) + "\" is used twice"}
		}
		seen[k] = true
	}
	return nil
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

// valueKey is equal for two JSON values exactly when they are the same value: numbers by value,
// objects whatever the order of their keys, a number never the same as a string.
func valueKey(v any) string {
	switch v := v.(type) {
	case string:
		return "s" + jsonv.JS(v)
	case float64:
		if v == 0 {
			v = 0 // -0 is the same value as 0
		}
		return "d" + strconv.FormatFloat(v, 'g', -1, 64)
	case bool:
		return "b" + strconv.FormatBool(v)
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = valueKey(x)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case *jsonv.Object:
		keys := append([]string{}, v.Keys()...)
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = jsonv.JS(k) + ":" + valueKey(v.Get(k))
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	return "null"
}

// Show is a value as text, for messages and keys.
func Show(v any) string { return jsonv.Show(v) }
