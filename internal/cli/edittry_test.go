package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// tryRule asks what a rule of the view v would give, in place of the rule was.
func (d *drafting) tryRule(was, rule string) error {
	d.t.Helper()
	return d.try(edit.Step{What: "try", Body: `{"view": "v", "was": ` + was + `, "rule": ` + rule + `}`})
}

// TestTryCountsAsCheck: for each of the six kinds the answer has the violations that check gives once the rule is in the draft (FR-152).
func TestTryCountsAsCheck(t *testing.T) {
	for kind, x := range map[string]struct {
		rule string
		want float64
	}{
		"layers":       {`"order": ["two", "one"]`, 1},
		"forbid":       {`"from": "one", "to": ["two"]`, 1},
		"allow-only":   {`"from": ["one"], "to": ["one"]`, 1},
		"independent":  {`"groups": ["one", "two"]`, 1},
		"no-cycles":    {`"level": "file"`, 0},
		"no-ungrouped": {`"scope": "package:b"`, 0},
	} {
		d := newDrafting(t, strings.Replace(matching, `{"id": "r", "kind": "forbid", "from": "one", "to": "two"}`, "", 1))
		rule := `{"id": "n", "kind": "` + kind + `", ` + x.rule + `}`
		must(t, d.tryRule("null", rule))
		list, _ := d.last.Get("violations").([]any)
		if d.last.Get("count") != x.want || float64(len(list)) != x.want || d.last.Get("accepted") != 0.0 {
			t.Errorf("%s: %s, want %v", kind, jsonv.Write(d.last), x.want)
		}
		root := jsonv.Write(d.run().arch.Root)
		d.take("draft", strings.Replace(root, `"rules":[]`, `"rules":[`+rule+`]`, 1))
		d.effect(x.want, 0)
	}
}

// TestTryUngrouped: code in no group is named by its key (FR-152).
func TestTryUngrouped(t *testing.T) {
	d := newDrafting(t, draftRules)
	must(t, d.tryRule("null", `{"id": "all", "kind": "no-ungrouped"}`))
	if got := jsonv.Write(d.last); !strings.Contains(got, `"count":1`) || !strings.Contains(got, `"keys":["P:m:b"]`) {
		t.Error(got)
	}
}

// TestTryChangesNothing: neither the draft nor its steps change, so that cancelling a form leaves no trace (FR-152).
func TestTryChangesNothing(t *testing.T) {
	d := newDrafting(t, matching)
	before := jsonv.Write(d.run().arch.Root)
	must(t, d.tryRule(`"r"`, `{"id": "r", "kind": "forbid", "from": "two", "to": "one"}`))
	if d.last.Get("count") != 0.0 {
		t.Errorf("the changed rule: %s", jsonv.Write(d.last))
	}
	must(t, d.tryRule("null", `{"id": "new", "kind": "forbid", "from": "one", "to": "two"}`))
	if got := jsonv.Write(d.run().arch.Root); got != before || d.at != 0 || len(d.steps) != 1 {
		t.Errorf("at %d, %d states, %s", d.at, len(d.steps), got)
	}
}

// TestTryAccepted: what the baseline accepts is counted apart, and no longer under another id (FR-152).
func TestTryAccepted(t *testing.T) {
	d := newDrafting(t, matching)
	fp := ""
	for f := range d.show().open {
		fp = f
	}
	d = newDrafting(t, matching, fp)
	for id, accepted := range map[string]float64{"r": 1, "other": 0} {
		must(t, d.tryRule(`"r"`, `{"id": "`+id+`", "kind": "forbid", "from": "one", "to": "two"}`))
		if d.last.Get("count") != 1.0 || d.last.Get("accepted") != accepted {
			t.Errorf("%s: %s", id, jsonv.Write(d.last))
		}
	}
}

// TestTryRefuses: an invalid rule is refused with the message of check (FR-152).
func TestTryRefuses(t *testing.T) {
	d := newDrafting(t, draftRules)
	for rule, want := range map[string]string{
		`{"id": "r", "kind": "forbid", "from": "one", "to": "two"}`:    `rule "r": the id is used twice in this view`,
		`{"id": "x", "kind": "independent", "groups": ["one"]}`:        `rule "x": "groups" needs at least 2 entries`,
		`{"id": "x", "kind": "layers", "order": ["gone"]}`:             `rule "x": unknown group "gone"`,
		`{"id": "x", "kind": "no-ungrouped", "scope": "package"}`:      `rule "x": selector "package"`,
		`{"id": "", "kind": "no-cycles", "level": "type"}`:             `"id" is required`,
		`{"id": "x", "kind": "no-cycles", "level": "type", "tests":1}`: `"tests" must be true or false`,
	} {
		err := d.tryRule("null", rule)
		var refused *edit.Refused
		if !errors.As(err, &refused) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", rule, err, want)
		}
		// The very message of check for a file with this rule.
		text := strings.Replace(draftRules, `"rules": [`, `"rules": [`+rule+`,`, 1)
		if strings.Contains(want, "twice") {
			text = strings.Replace(draftRules, `"to": "two"}]`, `"to": "two"},`+rule+`]`, 1)
		}
		root, e := jsonv.Parse(text)
		must(t, e)
		if _, e := arch.FromJSON("a.json", text, root); want != `"id" is required` && (e == nil || e.Error() != err.Error()) {
			t.Errorf("check says %v, the form %v", e, err)
		}
		if d.last.Get("problem") != err.Error() || d.at != 0 {
			t.Errorf("at %d: %s", d.at, jsonv.Write(d.last))
		}
	}
}

// TestTryOddRequests: a request the page never sends is refused, and one on an old state too (FR-152).
func TestTryOddRequests(t *testing.T) {
	d := newDrafting(t, draftRules)
	rule := `{"id": "x", "kind": "no-cycles", "level": "type"}`
	for body, want := range map[string]string{
		`{`: "", `[]`: "expected", `{"view": "v"}`: "expected", `{"view": "w", "rule": ` + rule + `}`: "no view",
		`{"view": ["v"], "rule": ` + rule + `}`: "no view", `{"view": "v", "was": [], "rule": ` + rule + `}`: "no rule",
		`{"view": "v", "was": "gone", "rule": ` + rule + `}`: "no rule",
	} {
		var refused *edit.Refused
		if err := d.try(edit.Step{What: "try", Body: body}); !errors.As(err, &refused) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", body, err)
		}
	}
	if _, err := d.do(edit.Step{What: "try", At: 7, Body: `{"view": "v", "rule": ` + rule + `}`}); !errors.Is(err, edit.ErrStale) {
		t.Errorf("an old state: %v", err)
	}
	var refused *edit.Refused
	if err := newDrafting(t, "").tryRule("null", rule); !errors.As(err, &refused) {
		t.Errorf("without an architecture: %v", err)
	}
}
