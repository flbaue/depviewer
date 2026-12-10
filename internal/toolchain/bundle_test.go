package toolchain

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/discover"
)

// bundled points a rig at an unpacked folder of embedded files instead of a home (FR-076).
func bundled(r *rig, dir string, calls *int) {
	r.tc.res = Resources{Bundle: func() (string, error) { *calls++; return dir, nil }}
}

// FR-076: the lookup of FR-072 comes first, resource by resource, and the embedded file is the last fallback.
func TestEmbeddedFilesAreTheLastFallback(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	calls := 0
	unpacked := filepath.Join(r.dir, "cache", "abc")
	must(t, os.MkdirAll(filepath.Join(unpacked, "build"), 0o755))
	must(t, os.WriteFile(filepath.Join(unpacked, "build", "depviewer.jar"), nil, 0o644))
	bundled(r, unpacked, &calls)
	must(t, r.tc.checkResources())
	if r.tc.jvm != filepath.Join(unpacked, "build", "depviewer.jar") || !r.tc.bundled || calls != 1 {
		t.Errorf("jvm without DEPVIEWER_JVM_EXTRACTOR: %s, bundled %v, %d unpacks", r.tc.jvm, r.tc.bundled, calls)
	}
	r = newRig(t, "jvm", "Java/Kotlin")
	calls = 0
	bundled(r, unpacked, &calls)
	r.tc.res.JVMExtractor = r.dir
	must(t, r.tc.checkResources())
	if r.tc.jvm != r.dir || r.tc.bundled || calls != 0 {
		t.Errorf("jvm with DEPVIEWER_JVM_EXTRACTOR: %s, bundled %v, %d unpacks", r.tc.jvm, r.tc.bundled, calls)
	}
}

// FR-108: a build without a JDK embeds no jar; Java and Kotlin then stop the scan like a missing JDK.
func TestABuildWithoutTheJarStopsJavaAndKotlin(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	calls := 0
	unpacked := filepath.Join(r.dir, "cache", "abc")
	bundled(r, unpacked, &calls)
	r.tc.res.NoJar = true
	err := r.tc.Scan([]discover.Module{module("a", "/a")}, true)
	var f *Failed
	if !errors.As(err, &f) || f.Msg != "Java/Kotlin: this build has no jvm extractor, it was built without a JDK; "+
		"use a release binary, or build with a JDK 17+ (scripts/build.sh)" {
		t.Errorf("built without a JDK: Scan = %v", err)
	}
	// A build with the jar whose cache folder lost it names the folder, not a build without a JDK.
	r.tc.res.NoJar = false
	err = r.tc.Scan([]discover.Module{module("a", "/a")}, true)
	if !errors.As(err, &f) || f.Msg != "Java/Kotlin: the jvm extractor is missing in the cache folder "+unpacked+
		"; delete that folder, and the next scan unpacks it again" {
		t.Errorf("a cache folder without the jar: Scan = %v", err)
	}
}

func TestEmbeddedExtractorsAreTheLastFallback(t *testing.T) {
	for _, lang := range []string{"typescript", "dart"} {
		r := newRig(t, lang, "L")
		calls := 0
		unpacked := filepath.Join(r.dir, "cache", "abc")
		bundled(r, unpacked, &calls)
		r.tc.res.Home = filepath.Join(r.dir, "home")
		must(t, r.tc.checkResources())
		if r.tc.dir != r.tc.res.Home || r.tc.bundled || calls != 0 {
			t.Errorf("%s with a home: %s, bundled %v, %d unpacks", lang, r.tc.dir, r.tc.bundled, calls)
		}
		r.tc.res.Home = ""
		must(t, r.tc.checkResources())
		if r.tc.dir != unpacked || !r.tc.bundled || calls != 1 {
			t.Errorf("%s without a home: %s, bundled %v, %d unpacks", lang, r.tc.dir, r.tc.bundled, calls)
		}
		if got := r.tc.home("extractors"); got != filepath.Join(unpacked, "extractors") {
			t.Errorf("%s: home = %s", lang, got)
		}
	}
}

func TestAnUnpackThatFailsStopsTheScan(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	r.tc.res = Resources{Bundle: func() (string, error) { return "", errors.New("disk full") }}
	err := r.tc.Scan([]discover.Module{module("a", "/a")}, true)
	var f *Failed
	if !errors.As(err, &f) || f.Msg != "could not unpack the embedded extractors: disk full" {
		t.Errorf("Scan = %v", err)
	}
}

// FR-076: a cache folder without a done marker for npm ci gets it run again on the next scan, also
// when an interrupted npm ci left the TypeScript package behind.
func TestPinnedTypeScriptInTheEmbeddedFiles(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	unpacked := filepath.Join(r.dir, "cache")
	dir := filepath.Join(unpacked, "extractors", "typescript")
	write(t, filepath.Join(dir, "node_modules", "typescript", "package.json"), "{}")
	bin := filepath.Join(r.dir, "nodebin")
	node := script(t, filepath.Join(bin, "node"), "")
	npm := filepath.Join(bin, "npm")
	script(t, npm, `echo ci >> "`+r.dir+`/npm-runs"; exit 1`)
	scan := func() bool {
		calls := 0
		r = &rig{dir: r.dir, m: r.m, log: r.log, tc: New("typescript", "TypeScript/JavaScript", Resources{}, r.m, r.log)}
		bundled(r, unpacked, &calls)
		must(t, r.tc.checkResources())
		r.tc.node = node
		return r.tc.pinnedTypeScript()
	}
	if scan() {
		t.Fatal("a failing npm ci gives a pinned TypeScript")
	}
	if _, err := os.Stat(filepath.Join(dir, npmCIDone)); err == nil {
		t.Fatal("a failing npm ci wrote the done marker")
	}
	script(t, npm, `echo ci >> "`+r.dir+`/npm-runs"; exit 0`)
	if second, third := scan(), scan(); !second || !third {
		t.Fatal("npm ci that succeeds gives no pinned TypeScript")
	}
	if got := read(t, filepath.Join(r.dir, "npm-runs")); got != "ci\nci\n" {
		t.Errorf("npm ci runs until it succeeds once, then never: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, npmCIDone+".lock")); err == nil {
		t.Error("the lock is left")
	}
}

// FR-076: the same for dart pub get; a failed one lets the next Dart SDK try in the same scan.
func TestDartPubGetInTheEmbeddedFiles(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	unpacked := filepath.Join(r.dir, "cache")
	dir := filepath.Join(unpacked, "extractors", "dart")
	write(t, filepath.Join(dir, ".dart_tool", "package_config.json"), "{}") // left by an interrupted pub get
	calls := 0
	bundled(r, unpacked, &calls)
	must(t, r.tc.checkResources())
	bad := script(t, filepath.Join(r.dir, "bad"), `echo bad >> "`+r.dir+`/pub"; exit 1`)
	good := script(t, filepath.Join(r.dir, "good"), `echo good >> "`+r.dir+`/pub"; exit 0`)
	if r.tc.dartCommand(bad) != nil {
		t.Error("a failed dart pub get gives a command")
	}
	if cmd := r.tc.dartCommand(good); len(cmd) != 3 || cmd[0] != good {
		t.Errorf("the next SDK: command = %v", cmd)
	}
	r2 := newRig(t, "dart", "Dart")
	bundled(r2, unpacked, &calls)
	must(t, r2.tc.checkResources())
	if cmd := r2.tc.dartCommand(bad); len(cmd) != 3 {
		t.Errorf("the next scan with a done marker: command = %v", cmd)
	}
	if got := read(t, filepath.Join(r.dir, "pub")); got != "bad\ngood\n" {
		t.Errorf("dart pub get runs until it succeeds once: %q", got)
	}
	if !strings.Contains(r.log.String(), "'dart pub get' failed in "+dir) {
		t.Errorf("log = %s", r.log.String())
	}
}
