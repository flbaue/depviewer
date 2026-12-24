package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestReportsOfAnOldModel: a model from before FR-147 can hold "trusted" in its provenance. No report and
// no viewer written from it does, and nothing else of the entry is lost.
func TestReportsOfAnOldModel(t *testing.T) {
	newEnv(t)
	dir := t.TempDir()
	m, page := filepath.Join(dir, "old.json"), filepath.Join(dir, "check.html")
	writeFile(t, m, strings.Replace(queryModel, `{`, `{"analysis": [{"language": "java", "modules": ["m"], "tool": "javac", "trusted": true}, null, "odd"], `, 1), 0o644)
	r := writeArch(t, `{"views": [{"id": "v", "groups": [], "rules": []}]}`)
	const want = `"analysis":[{"language":"java","modules":["m"],"tool":"javac"},null,"odd"]`
	_, query, _ := scanWith("query", "cycles", "--format", "json", "--model", m)
	code, report, errOut := scanWith("check", "--allow-incomplete", "--format", "json", "--rules", r, "--model", m, "--out", page)
	if code != 0 {
		t.Fatalf("%d %s", code, errOut)
	}
	for name, got := range map[string]string{"query": query, "check": report, "viewer": read(t, page)} {
		if !strings.Contains(got, want) || strings.Contains(got, "trusted") {
			t.Errorf("%s: %s", name, got)
		}
	}
}
