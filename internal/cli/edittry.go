package cli

import (
	"errors"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// The effect of a rule before it is in the draft (spec/wiki/functional-requirements/FR-152-edit-rules-with-forms.md).

// try answers what the rule of an open form would give: {count, accepted, violations}, as the viewer gets the
// violations of a view. A rule that check would refuse gives its message as the problem. The draft stays as it is.
func (a *editApp) try(s edit.Step) (string, error) {
	answer := jsonv.NewObject()
	err := edit.ErrStale
	if s.At == a.at {
		if err = a.tried(s.Body, answer); err != nil {
			err = &edit.Refused{Err: err}
		}
	}
	if err != nil {
		answer.Set("problem", err.Error())
	}
	return jsonv.Write(answer), err
}

func (a *editApp) tried(body string, answer *jsonv.Object) error {
	was := a.run()
	if was.arch == nil {
		return errors.New("there is no view yet")
	}
	v, err := jsonv.Parse(body)
	if err != nil {
		return err
	}
	req, _ := v.(*jsonv.Object)
	if req == nil || req.Get("rule") == nil {
		return errors.New("expected a view and a rule")
	}
	root, view, err := withRule(was.arch.Root, req.Get("view"), req.Get("was"), req.Get("rule"))
	if err != nil {
		return err
	}
	if _, err := arch.FromJSON(was.rules, "", root); err != nil {
		return err
	}
	only := jsonv.NewObject()
	copyFields(only, view)
	only.Set("rules", []any{req.Get("rule")})
	found := arch.Check(only, a.model.graph, arch.Resolve(only, a.model.nodes))
	was.markAccepted(found)
	accepted := 0
	for _, x := range found {
		if x.Baselined {
			accepted++
		}
	}
	answer.Set("count", float64(len(found))).Set("accepted", float64(accepted)).Set("violations", arch.ViolationList(found, a.model.graph))
	return nil
}

// withRule is the architecture with a rule in the view with this id, and that view: in place of the rule was, or
// after the others when was is null. The given one does not change.
func withRule(root *jsonv.Object, id, was, rule any) (*jsonv.Object, *jsonv.Object, error) {
	views, _ := root.Get("views").([]any)
	for i, o := range views {
		if !isID(o, id) {
			continue
		}
		rules, err := putRule(o.(*jsonv.Object), was, rule)
		if err != nil {
			return nil, nil, err
		}
		view, out := jsonv.NewObject(), jsonv.NewObject()
		copyFields(view, o.(*jsonv.Object))
		view.Set("rules", rules)
		copyFields(out, root)
		return out.Set("views", append(append(append([]any{}, views[:i]...), view), views[i+1:]...)), view, nil
	}
	return nil, nil, errors.New("the draft has no view with this id")
}

func putRule(view *jsonv.Object, was, rule any) ([]any, error) {
	list, _ := view.Get("rules").([]any)
	rules := append([]any{}, list...)
	if was == nil {
		return append(rules, rule), nil
	}
	for i, r := range rules {
		if isID(r, was) {
			rules[i] = rule
			return rules, nil
		}
	}
	return nil, errors.New("the view has no rule with this id")
}

// isID tells whether a view or a rule has this id. Only a text is one.
func isID(o, id any) bool {
	is, ok := viewID(o).(string)
	return ok && is == id
}
