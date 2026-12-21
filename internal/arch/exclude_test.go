package arch

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeArch(t *testing.T, text string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "architecture.json")
	if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

// TestExcludeValidation: Load and ReadExcludes reject an "exclude" that is not a list of usable
// globs, and name the file (spec FR-116).
func TestExcludeValidation(t *testing.T) {
	for _, text := range []string{
		`{"exclude": "build"}`,
		`{"exclude": [1]}`,
		`{"exclude": [""]}`,
		`{"exclude": ["a//b"]}`,
		`{"exclude": ["/abs"]}`,
	} {
		f := writeArch(t, text)
		if _, err := Load(f); err == nil || !strings.Contains(err.Error(), f) || !strings.Contains(err.Error(), "exclude") {
			t.Errorf("Load(%s): %v", text, err)
		}
		if _, err := ReadExcludes(f); err == nil || !strings.Contains(err.Error(), f) || !strings.Contains(err.Error(), "exclude") {
			t.Errorf("ReadExcludes(%s): %v", text, err)
		}
	}
}

// TestReadExcludesOnly: ReadExcludes reads only "exclude"; what Load rejects elsewhere does not
// matter to it (spec FR-116).
func TestReadExcludesOnly(t *testing.T) {
	f := writeArch(t, `{"version": 2, "views": 3, "exclude": ["test/**", "build"]}`)
	if _, err := Load(f); err == nil {
		t.Fatal("Load should reject version 2")
	}
	got, err := ReadExcludes(f)
	if err != nil || !reflect.DeepEqual(got, []string{"test/**", "build"}) {
		t.Errorf("ReadExcludes = %v, %v", got, err)
	}
	none, err := ReadExcludes(writeArch(t, `{"views": []}`))
	if err != nil || none != nil {
		t.Errorf("without exclude: %v, %v", none, err)
	}
	for _, text := range []string{`not json`, `[]`} {
		if _, err := ReadExcludes(writeArch(t, text)); err == nil {
			t.Errorf("ReadExcludes(%s): expected an error", text)
		}
	}
	a, err := Load(writeArch(t, `{"exclude": ["gen"]}`))
	if err != nil || !reflect.DeepEqual(a.Excludes(), []string{"gen"}) {
		t.Errorf("Load: %v, %v", a, err)
	}
}
