package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// TestCauseNotes: a scan prints one note per cause and module, once, with what to try
// (spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md).
func TestCauseNotes(t *testing.T) {
	e := newEnv(t)
	t.Setenv("DEPVIEWER_DART", e.toolchain(t, "dart", describe("dart", "3.11.0"), `{"contract": 1, "errors": 4,
	  "skipped": [{"module": "lib", "reason": "r"}],
	  "causes": [{"code": "dart-packages-missing", "module": "app"}, {"code": "dart-packages-missing", "module": "lib"}]}`))
	writeFile(t, filepath.Join(e.home, "extractors", "dart", ".dart_tool", "package_config.json"), "{}", 0o644)
	p := e.project(t, "ws", "app/lib/a.dart", "lib/lib/b.dart", "web/a.ts")
	writeFile(t, filepath.Join(p, "app", "pubspec.yaml"), "name: app\n", 0o644)
	writeFile(t, filepath.Join(p, "lib", "pubspec.yaml"), "name: lib\n", 0o644)
	writeFile(t, filepath.Join(p, "web", "package.json"), `{"name": "web"}`, 0o644)
	t.Setenv("DEPVIEWER_NODE", filepath.Join(e.dir, "no-node"))
	code, _, errOut := scanWith("-o", filepath.Join(e.dir, "o.json"), p)
	if code != 0 {
		t.Fatal(errOut)
	}
	const missing = "The package has no package configuration. Dependencies can be missing or unresolved. Run dart pub get or flutter pub get in the package.\n"
	for _, want := range []string{
		"note: 4 Dart errors reported by the Dart toolchain\n",
		"note: app (dart): dart-packages-missing: " + missing,
		"note: lib (dart): dart-packages-missing: " + missing,
		"note: web (typescript): toolchain-missing: No supported toolchain was found. The module is not scanned. Install Node 18+ or set DEPVIEWER_NODE.\n",
	} {
		if strings.Count(errOut, want) != 1 {
			t.Errorf("not once: %q\n%s", want, errOut)
		}
	}
}

// TestCauseNoteInOneLine: a module's name comes from a folder, which can have a line break in it.
func TestCauseNoteInOneLine(t *testing.T) {
	v, err := jsonv.Parse(`[{"language": "java", "causes": [{"code": "other-errors", "module": "m\n::error::x", "message": "M.", "fix": "F."}]}]`)
	if err != nil {
		t.Fatal(err)
	}
	if got := arch.CauseNotes(nil, v.([]any)); len(got) != 1 || got[0] != "note: m ::error::x (java): other-errors: M. F." {
		t.Errorf("%q", got)
	}
}
