package toolchain

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/flbaue/depviewer/internal/discover"
)

// onWindows makes the toolchain look up programs as on Windows for one test (FR-076: the Windows
// binary scans test/fixture and test/fixture-ts).
func onWindows(t *testing.T) {
	old := windows
	windows = true
	t.Cleanup(func() { windows = old })
	t.Setenv("PATHEXT", ".COM;.EXE;;.BAT;.CMD")
}

// plain writes a file without execute permission, as every file is on Windows.
func plain(t *testing.T, path string) string {
	t.Helper()
	write(t, path, "")
	return path
}

func TestProgramOnWindows(t *testing.T) {
	dir := t.TempDir()
	java := plain(t, filepath.Join(dir, "java.exe"))
	plain(t, filepath.Join(dir, "npm"))
	npm := plain(t, filepath.Join(dir, "npm.cmd"))
	must(t, os.MkdirAll(filepath.Join(dir, "dart.exe"), 0o755))
	if program(filepath.Join(dir, "java")) != "" {
		t.Error("a file without execute permission runs outside Windows")
	}
	onWindows(t)
	if got := program(filepath.Join(dir, "java")); got != java {
		t.Errorf("java = %q", got)
	}
	if got := program(filepath.Join(dir, "npm")); got != npm {
		t.Errorf("npm = %q: a file without an extension of PATHEXT does not run", got)
	}
	if got := program(filepath.Join(dir, "dart")); got != "" {
		t.Errorf("dart = %q: a folder does not run", got)
	}
	if got := program(filepath.Join(dir, "")); got != "" {
		t.Errorf("an empty extension in PATHEXT: %q", got)
	}
	t.Setenv("PATHEXT", "")
	if got := program(filepath.Join(dir, "java")); got != java {
		t.Errorf("without PATHEXT: java = %q", got)
	}
}

func TestJDKOnWindows(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	onWindows(t)
	java := plain(t, filepath.Join(r.dir, "path", "java.exe"))
	home := plain(t, filepath.Join(r.dir, "jdk", "bin", "java.exe"))
	t.Setenv("JAVA_HOME", filepath.Join(r.dir, "jdk"))
	got := jvmCandidates()
	if len(got) != 2 || got[0] != (candidate{"path", java}) || got[1] != (candidate{"path", home}) {
		t.Errorf("candidates = %v", got)
	}
	must(t, os.Rename(filepath.Join(r.dir, "path"), filepath.Join(r.dir, "bin")))
	t.Setenv("PATH", filepath.Join(r.dir, "bin"))
	t.Setenv("JAVA_HOME", r.dir)
	if got := jvmCandidates(); len(got) != 1 || got[0].location != filepath.Join(r.dir, "bin", "java.exe") {
		t.Errorf("one JDK reached both ways: %v", got)
	}
	t.Setenv("JAVA_HOME", filepath.Join(r.dir, "nojdk"))
	if got := jvmCandidates(); len(got) != 2 || got[1].location != filepath.Join(r.dir, "nojdk", "bin", "java") {
		t.Errorf("a JAVA_HOME without java: %v", got)
	}
}

func TestNpmAndDartOnWindows(t *testing.T) {
	dir := t.TempDir()
	onWindows(t)
	npm := plain(t, filepath.Join(dir, "npm.cmd"))
	if got := npmBeside(filepath.Join(dir, "node.exe")); got != npm {
		t.Errorf("npm = %q", got)
	}
	fvm := plain(t, filepath.Join(dir, "p", ".fvm", "flutter_sdk", "bin", "dart.exe"))
	if got := projectDart(filepath.Join(dir, "p")); got != fvm {
		t.Errorf("fvm dart = %q", got)
	}
	flutter := filepath.Join(dir, "flutter")
	dart := plain(t, filepath.Join(flutter, "bin", "dart.bat"))
	write(t, filepath.Join(dir, "q", ".dart_tool", "package_config.json"), `{"flutterRoot": "file://`+filepath.ToSlash(flutter)+`"}`)
	if got := projectDart(filepath.Join(dir, "q")); got != dart {
		t.Errorf("flutter dart = %q", got)
	}
	tc := &Toolchain{Language: "dart", Trusted: true, reported: map[string]bool{}}
	if got := tc.dartCandidates(&discover.Module{Dir: filepath.Join(dir, "q")}); len(got) == 0 || got[0].location != dart {
		t.Errorf("candidates = %v", got)
	}
}

// A file: URI names a Windows drive as /C:/..., which is C:/... as a path.
func TestFlutterRootWithADrive(t *testing.T) {
	onWindows(t)
	dir := t.TempDir()
	config := filepath.Join(dir, "package_config.json")
	write(t, config, `{"flutterRoot": "file:///C:/flutter"}`)
	// On a system without drives the path does not exist; what counts is that no slash is put before it.
	if got := flutterDart(config); got != "" {
		t.Errorf("flutterDart = %q", got)
	}
	write(t, config, `{"flutterRoot": "file:///C"}`) // too short for a drive
	if got := flutterDart(config); got != "" {
		t.Errorf("flutterDart of /C = %q", got)
	}
	write(t, config, `{"flutterRoot": "file:///C:/flutter"}`)
	cwd, err := os.Getwd()
	must(t, err)
	must(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	dart := plain(t, filepath.Join(dir, "C:", "flutter", "bin", "dart.exe"))
	if got := flutterDart(config); got == "" || filepath.Join(dir, got) != dart {
		t.Errorf("flutterDart = %q, want the relative C:/flutter/bin/dart.exe", got)
	}
}

// npm installs a global tsc on Windows as tsc.cmd beside node_modules/typescript.
func TestTscOnWindows(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	npm := filepath.Join(r.dir, "npm")
	plain(t, filepath.Join(npm, "tsc.cmd"))
	write(t, filepath.Join(npm, "node_modules", "typescript", "package.json"), "{}")
	t.Setenv("PATH", npm)
	if got, _ := r.tc.candidates(&discover.Module{Dir: "/"}); len(got) != 1 {
		t.Errorf("outside Windows a tsc.cmd is no tsc: %v", got)
	}
	onWindows(t)
	got, err := r.tc.candidates(&discover.Module{Dir: "/"})
	if err != nil || len(got) != 2 || got[0] != (candidate{"path", filepath.Join(npm, "node_modules", "typescript")}) {
		t.Errorf("candidates = %v, %v", got, err)
	}
	must(t, os.Remove(filepath.Join(npm, "node_modules", "typescript", "package.json")))
	if got, _ := r.tc.candidates(&discover.Module{Dir: "/"}); len(got) != 1 || got[0].source != "pinned" {
		t.Errorf("a tsc.cmd without its package: %v", got)
	}
}
