package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// With a package_config.json for every Dart package the extractor prints no hint, so the closing
// note gives it, once.
func TestDartHintOnce(t *testing.T) {
	e := newEnv(t)
	t.Setenv("DEPVIEWER_DART", e.toolchain(t, "dart", describe("dart", "3.11.0"), `{"contract": 1, "errors": 4}`))
	writeFile(t, filepath.Join(e.home, "extractors", "dart", ".dart_tool", "package_config.json"), "{}", 0o644)
	p := e.project(t, "ws", "app/lib/a.dart")
	writeFile(t, filepath.Join(p, "app", "pubspec.yaml"), "name: app\n", 0o644)
	writeFile(t, filepath.Join(p, ".dart_tool", "package_config.json"), "{}", 0o644) // a pub workspace's
	// Packages the extractor gets no files of, which it gives no hint for: one with test files only,
	// scanned with --no-tests, and one without files. Neither has a package_config.json.
	q := e.project(t, "testonly", "test/a_test.dart")
	writeFile(t, filepath.Join(q, "pubspec.yaml"), "name: testonly\n", 0o644)
	r := e.project(t, "nofiles", "README.md")
	writeFile(t, filepath.Join(r, "pubspec.yaml"), "name: nofiles\n", 0o644)
	code, _, errOut := scanWith("--no-tests", "-o", filepath.Join(e.dir, "o.json"), p, q, r)
	if code != 0 {
		t.Fatal(errOut)
	}
	hint := "note: 4 Dart errors reported by the Dart toolchain (unresolved imports? run 'dart pub get' / 'flutter pub get' in the project)\n"
	if strings.Count(errOut, hint) != 1 {
		t.Errorf("log should hold the hint once:\n%s", errOut)
	}
}

// hasPackageConfig counts what Dart's File.existsSync counts: anything at the path but a folder.
func TestHasPackageConfig(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs /dev/null")
	}
	dir := t.TempDir()
	pkg := filepath.Join(dir, "pkg")
	if err := os.MkdirAll(filepath.Join(pkg, ".dart_tool"), 0o755); err != nil {
		t.Fatal(err)
	}
	if hasPackageConfig(pkg) {
		t.Error("no package_config.json counts")
	}
	config := filepath.Join(pkg, ".dart_tool", "package_config.json")
	if err := os.Mkdir(config, 0o755); err != nil {
		t.Fatal(err)
	}
	if hasPackageConfig(pkg) {
		t.Error("a folder named package_config.json counts")
	}
	if err := os.Remove(config); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(os.DevNull, config); err != nil { // a device, not a regular file
		t.Fatal(err)
	}
	if !hasPackageConfig(pkg) {
		t.Error("a device named package_config.json does not count")
	}
}
