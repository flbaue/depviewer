package arch

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
)

// The values the JSON Schemas in schema/ list are those of this package and the model (spec FR-086).
// scripts/check.sh schema validates files and reports with them.

func schemaAt(t *testing.T, name string, path ...string) any {
	t.Helper()
	var v any = parseModelObject(t, readFile(t, "../../schema/"+name+".schema.json"))
	for _, p := range path {
		o, ok := v.(*jsonv.Object)
		if !ok || !o.Has(p) {
			t.Fatalf("%s: no %s in %s", name, p, strings.Join(path, "."))
		}
		v = o.Get(p)
	}
	return v
}

func wantEnum(t *testing.T, want []string, name string, path ...string) {
	t.Helper()
	var got []string
	for _, v := range schemaAt(t, name, append(path, "enum")...).([]any) {
		got = append(got, v.(string))
	}
	slices.Sort(got)
	want = slices.Sorted(slices.Values(want))
	if !slices.Equal(got, want) {
		t.Errorf("%s %s: %v, want %v", name, strings.Join(path, "."), got, want)
	}
}

func keys(m map[string]bool) []string { return slices.Collect(maps.Keys(m)) }

func TestSchemaEnums(t *testing.T) {
	rule := []string{"definitions", "rule", "properties"}
	wantEnum(t, keys(RuleKinds), "architecture", append(rule, "kind")...)
	wantEnum(t, model.EdgeKinds, "architecture", append(rule, "edgeKinds", "items")...)
	wantEnum(t, model.EdgeKinds, "check-report", "definitions", "reference", "properties", "kind")
	wantEnum(t, model.EdgeKinds, "check-report", "definitions", "cycleReference", "properties", "kind")
	wantEnum(t, model.EdgeKinds, "query-report", "definitions", "dependency", "properties", "kind")
	wantEnum(t, keys(Levels), "query-report", "definitions", "cycles", "properties", "level")
	kinds := slices.Concat([]string{"module", "package", "file", "ext-root", "ext-package", "ext-type"}, keys(TypeKinds), keys(MemberKinds))
	wantEnum(t, kinds, "query-report", "definitions", "elementKind")
}

// TestSchemaReportEnums: every other list of values in the reports, so that none can miss a value.
func TestSchemaReportEnums(t *testing.T) {
	severities := []string{"error", "warning"}
	groupRules := []string{"allow-only", "forbid", "independent", "layers"} // those about two groups
	levels := append(keys(Levels), "module")
	for def, kinds := range map[string][]string{"pair": groupRules, "cycle": {"no-cycles"}, "ungrouped": {"no-ungrouped"}} {
		wantEnum(t, kinds, "check-report", "definitions", def, "properties", "kind")
		wantEnum(t, severities, "check-report", "definitions", def, "properties", "severity")
	}
	for def, kinds := range map[string][]string{"brokenByGroups": groupRules, "brokenByCycle": {"no-cycles"}} {
		wantEnum(t, kinds, "query-report", "definitions", def, "properties", "kind")
		wantEnum(t, severities, "query-report", "definitions", def, "properties", "severity")
		wantEnum(t, model.EdgeKinds, "query-report", "definitions", def, "properties", "edgeKinds", "items")
	}
	for _, def := range []string{"elements", "path", "allowed"} {
		wantEnum(t, levels, "query-report", "definitions", def, "properties", "level")
	}
	wantEnum(t, severities, "architecture", "definitions", "rule", "properties", "severity")
	if n := len(groupRules) + 2; n != len(RuleKinds) {
		t.Errorf("%d rule kinds in the reports, want %d", n, len(RuleKinds))
	}
}

// TestSchemaRules: each rule kind has its fields, and no-cycles the levels of the check.
func TestSchemaRules(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range schemaAt(t, "architecture", "definitions", "rule", "allOf").([]any) {
		o := c.(*jsonv.Object)
		kind := o.Get("if").(*jsonv.Object).Get("properties").(*jsonv.Object).Get("kind").(*jsonv.Object).Get("const").(string)
		seen[kind] = true
		if kind != "no-cycles" {
			continue
		}
		level := o.Get("then").(*jsonv.Object).Get("properties").(*jsonv.Object).Get("level").(*jsonv.Object)
		for _, l := range level.Get("enum").([]any) {
			if !Levels[l.(string)] {
				t.Errorf("no-cycles: unknown level %v", l)
			}
		}
		if n := len(level.Get("enum").([]any)); n != len(Levels) {
			t.Errorf("no-cycles: %d levels, want %d", n, len(Levels))
		}
	}
	if !maps.Equal(seen, RuleKinds) {
		t.Errorf("rule kinds with fields: %v, want %v", seen, RuleKinds)
	}
}

// TestSchemaSelectors: the pattern of a selector lists the selector and type kinds of Parse.
func TestSchemaSelectors(t *testing.T) {
	pattern := schemaAt(t, "architecture", "definitions", "selector", "pattern").(string)
	for k := range selectorKinds {
		if !strings.Contains(pattern, k) {
			t.Errorf("selector kind %s is not in %s", k, pattern)
		}
	}
	_, types, _ := strings.Cut(pattern, "@(?:")
	types, _, _ = strings.Cut(types, ")")
	if got, want := slices.Sorted(slices.Values(strings.Split(types, "|"))), slices.Sorted(maps.Keys(TypeKinds)); !slices.Equal(got, want) {
		t.Errorf("type kinds %v, want %v", got, want)
	}
}

func TestSchemaFormats(t *testing.T) {
	if v := schemaAt(t, "architecture", "properties", "version", "const"); v != float64(Version) {
		t.Errorf("version %v, want %d", v, Version)
	}
	if v := schemaAt(t, "check-report", "properties", "format", "const"); v != float64(ReportFormat) {
		t.Errorf("format %v, want %d", v, ReportFormat)
	}
	check, query := schemaAt(t, "check-report", "definitions", "analysis"), schemaAt(t, "query-report", "definitions", "analysis")
	if jsonv.Write(check) != jsonv.Write(query) {
		t.Error("the reports describe analysis differently")
	}
}
