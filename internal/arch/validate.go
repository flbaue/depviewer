package arch

import (
	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
	"strconv"
	"strings"
)

// RuleKinds are the rule kinds a view can hold.
var RuleKinds = map[string]bool{
	"layers": true, "forbid": true, "allow-only": true, "independent": true, "no-cycles": true, "no-ungrouped": true,
}

// Levels are the levels a no-cycles rule can look at.
var Levels = map[string]bool{"package": true, "file": true, "type": true}

// Validate rejects a view whose rules cannot be checked; the message names the view and the rule.
func Validate(file string, view *jsonv.Object) error {
	rs := view.Get("rules")
	if rs == nil {
		return nil
	}
	where := file + ": view \"" + Show(view.Get("id")) + "\": "
	list, ok := rs.([]any)
	if !ok {
		return &Invalid{where + "\"rules\" must be an array"}
	}
	if len(list) > 0 {
		if err := needsID(where, view); err != nil {
			return err
		}
	}
	groups := groupIDs(view)
	ids := map[string]bool{}
	for n, o := range list {
		r, ok := o.(*jsonv.Object)
		if !ok {
			return &Invalid{where + "rule " + strconv.Itoa(n+1) + " must be an object"}
		}
		if err := validateRule(where, r, n+1, groups, ids); err != nil {
			return err
		}
	}
	return nil
}

func needsID(where string, view *jsonv.Object) error {
	id, ok := view.Get("id").(string)
	if !ok || id == "" || strings.Contains(id, "|") {
		return &Invalid{where + "a view with rules needs an id, which must not contain \"|\""}
	}
	return nil
}

func groupIDs(view *jsonv.Object) map[string]bool {
	groups := map[string]bool{}
	if gs, ok := view.Get("groups").([]any); ok {
		for _, g := range gs {
			if gm, ok := g.(*jsonv.Object); ok {
				if id, ok := gm.Get("id").(string); ok {
					groups[id] = true
				}
			}
		}
	}
	return groups
}

func validateRule(where string, r *jsonv.Object, n int, groups map[string]bool, ids map[string]bool) error {
	id, ok := r.Get("id").(string)
	if !ok || id == "" {
		return &Invalid{where + "rule " + strconv.Itoa(n) + ": \"id\" is required"}
	}
	at := where + "rule \"" + id + "\": "
	if strings.Contains(id, "|") {
		return &Invalid{at + "the id must not contain \"|\""}
	}
	if ids[id] {
		return &Invalid{at + "the id is used twice in this view"}
	}
	ids[id] = true
	kind, _ := r.Get("kind").(string)
	if !RuleKinds[kind] {
		return &Invalid{at + "unknown kind \"" + Show(r.Get("kind")) + "\" (layers, forbid, allow-only, independent, no-cycles or no-ungrouped)"}
	}
	if err := validateFields(at, r); err != nil {
		return err
	}
	return validateByKind(at, r, kind, groups)
}

func validateFields(at string, r *jsonv.Object) error {
	if sev := r.Get("severity"); sev != nil {
		s, ok := sev.(string)
		if !ok || s != "error" && s != "warning" {
			return &Invalid{at + "\"severity\" must be error or warning"}
		}
	}
	for _, b := range []string{"tests", "strict"} {
		if r.Has(b) {
			if _, ok := r.Get(b).(bool); !ok {
				return &Invalid{at + "\"" + b + "\" must be true or false"}
			}
		}
	}
	if r.Has("edgeKinds") {
		return validateEdgeKinds(at, r)
	}
	return nil
}

func validateEdgeKinds(at string, r *jsonv.Object) error {
	ek, ok := r.Get("edgeKinds").([]any)
	if !ok {
		return &Invalid{at + "\"edgeKinds\" must be an array"}
	}
	if len(ek) == 0 {
		return &Invalid{at + "\"edgeKinds\" needs at least 1 entry"}
	}
	for _, k := range ek {
		s, ok := k.(string)
		if !ok || !contains(model.EdgeKinds, s) {
			return &Invalid{at + "unknown dependency kind \"" + Show(k) + "\" in \"edgeKinds\" (" + strings.Join(model.EdgeKinds, ", ") + ")"}
		}
	}
	return nil
}

func validateByKind(at string, r *jsonv.Object, kind string, groups map[string]bool) error {
	switch kind {
	case "layers":
		return validateStrings(at, r, "order", 1, groups)
	case "forbid", "allow-only":
		for _, f := range []string{"from", "to"} {
			if err := validateEndpoints(at, r, f, groups); err != nil {
				return err
			}
		}
	case "independent":
		return validateStrings(at, r, "groups", 2, groups)
	case "no-cycles":
		return validateCycles(at, r, groups)
	default: // no-ungrouped
		return validateUngrouped(at, r)
	}
	return nil
}

func validateStrings(at string, r *jsonv.Object, field string, min int, groups map[string]bool) error {
	ss, err := stringsOf(r, field, at, min)
	if err != nil {
		return err
	}
	for _, s := range ss {
		if err := wantGroup(s, groups, at); err != nil {
			return err
		}
	}
	return nil
}

func validateEndpoints(at string, r *jsonv.Object, field string, groups map[string]bool) error {
	ss, err := stringsOf(r, field, at, 1)
	if err != nil {
		return err
	}
	for _, s := range ss {
		if err := wantEndpoint(s, groups, at); err != nil {
			return err
		}
	}
	return nil
}

func validateCycles(at string, r *jsonv.Object, groups map[string]bool) error {
	level, ok := r.Get("level").(string)
	if !ok || !Levels[level] {
		return &Invalid{at + "\"level\" must be package, file or type"}
	}
	if r.Has("within") {
		w, ok := r.Get("within").(string)
		if !ok {
			return &Invalid{at + "\"within\" must be a group id"}
		}
		if err := wantGroup(w, groups, at); err != nil {
			return err
		}
	}
	return nil
}

func validateUngrouped(at string, r *jsonv.Object) error {
	if !r.Has("scope") {
		return nil
	}
	sc, ok := r.Get("scope").(string)
	if !ok {
		return &Invalid{at + "\"scope\" must be a selector"}
	}
	if _, err := Parse(sc); err != nil {
		return &Invalid{at + err.Error()}
	}
	return nil
}

// stringsOf is a field that holds one string or an array of strings; at least min of them.
func stringsOf(r *jsonv.Object, field, at string, min int) ([]string, error) {
	v := r.Get(field)
	var out []string
	switch v := v.(type) {
	case string:
		out = []string{v}
	case []any:
		for _, o := range v {
			s, ok := o.(string)
			if !ok {
				return nil, &Invalid{at + "\"" + field + "\" must hold strings"}
			}
			out = append(out, s)
		}
	case nil:
	default:
		return nil, &Invalid{at + "\"" + field + "\" must be a string or an array of strings"}
	}
	if len(out) < min {
		s := "entry"
		if min > 1 {
			s = "entries"
		}
		return nil, &Invalid{at + "\"" + field + "\" needs at least " + strconv.Itoa(min) + " " + s}
	}
	return out, nil
}

func wantGroup(g string, groups map[string]bool, at string) error {
	if !groups[g] {
		return &Invalid{at + "unknown group \"" + g + "\""}
	}
	return nil
}

func wantEndpoint(s string, groups map[string]bool, at string) error {
	if strings.HasPrefix(s, "ext:") {
		if _, err := Parse(s); err != nil {
			return &Invalid{at + err.Error()}
		}
		return nil
	}
	return wantGroup(s, groups, at)
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
