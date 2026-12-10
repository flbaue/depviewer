package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// embedded sets Embedded for one test, with the cache in a temporary folder.
func embedded(t *testing.T, files fstest.MapFS) string {
	t.Helper()
	old := Embedded
	Embedded = files
	t.Cleanup(func() { Embedded = old })
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)         // macOS: Library/Caches below it
	t.Setenv("LocalAppData", cache) // Windows
	return cache
}

// FR-076: the embedded files are the last fallback; the lookup of FR-072 comes first.
func TestEmbeddedViewer(t *testing.T) {
	embedded(t, fstest.MapFS{"viewer/10-page.html": {Data: []byte("<script>/*DEPS_DATA*/null /*DEPS_VIEWS*/null</script>")}})
	t.Setenv("DEPVIEWER_HOME", "")
	t.Setenv("DEPVIEWER_JVM_EXTRACTOR", "")
	res := resources()
	if res.Bundle == nil || res.Home != "" || res.JVMExtractor != "" {
		t.Fatalf("resources = %+v", res)
	}
	template, err := (&options{}).templatePath(res)
	if err != nil || filepath.Base(template) != "viewer" {
		t.Fatalf("templatePath = %s, %v", template, err)
	}
	if data, err := readTemplate(template); err != nil || !strings.Contains(data, "DEPS_DATA") {
		t.Errorf("the unpacked viewer: %q, %v", data, err)
	}
	if again, _ := res.Bundle(); filepath.Dir(template) != again {
		t.Errorf("the second call gives %s, the first %s", again, filepath.Dir(template))
	}
}

func TestEmbeddedViewerComesLast(t *testing.T) {
	embedded(t, fstest.MapFS{"viewer/10-page.html": {Data: []byte("x")}})
	t.Setenv("DEPVIEWER_HOME", "home")
	if template, _ := (&options{}).templatePath(resources()); template != filepath.Join(absolute("home"), "viewer") {
		t.Errorf("with a home: %s", template)
	}
	if template, _ := (&options{template: "t.html"}).templatePath(resources()); template != "t.html" {
		t.Errorf("with --template: %s", template)
	}
}

func TestEmbeddedFilesThatCannotBeUnpacked(t *testing.T) {
	embedded(t, fstest.MapFS{"viewer/10-page.html": {Data: []byte("x")}})
	t.Setenv("DEPVIEWER_HOME", "")
	cache, err := os.UserCacheDir() // in the test's folder, but not the same on every system (macOS: Library/Caches)
	must(t, err)
	must(t, os.MkdirAll(cache, 0o755))
	must(t, os.WriteFile(filepath.Join(cache, "depviewer"), nil, 0o644)) // a file where the folder goes
	res := resources()
	_, err = (&options{}).templatePath(res)
	if err == nil || !strings.HasPrefix(err.Error(), "could not unpack the embedded viewer: ") {
		t.Errorf("templatePath = %v", err)
	}
	if _, err2 := res.Bundle(); err2 == nil || err2.Error() != strings.TrimPrefix(err.Error(), "could not unpack the embedded viewer: ") {
		t.Errorf("the second call: %v", err2)
	}
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("LocalAppData", "")
	t.Setenv("DEPVIEWER_HOME", "")
	if _, err := (&options{}).templatePath(resources()); err == nil {
		t.Error("no user cache folder: no error")
	}
	code, _, errOut := scanWith("-o", filepath.Join(t.TempDir(), "x.html"), t.TempDir())
	if code != 1 || !strings.Contains(errOut, "could not unpack the embedded viewer") {
		t.Errorf("scan without a cache folder: %d %s", code, errOut)
	}
}

func TestPlainBuildEmbedsNothing(t *testing.T) {
	if Embedded != nil {
		t.Skip("a release build")
	}
	t.Setenv("DEPVIEWER_HOME", "")
	if res := resources(); res.Bundle != nil {
		t.Error("a plain build has embedded files")
	}
}

// FR-108: whether the embedded files hold the jar decides "built without a JDK", not the cache folder.
func TestResourcesKnowWhetherTheJarIsEmbedded(t *testing.T) {
	t.Setenv("DEPVIEWER_HOME", "")
	embedded(t, fstest.MapFS{"viewer/10-page.html": {Data: []byte("x")}})
	if r := resources(); !r.NoJar {
		t.Errorf("no jar embedded: NoJar = false")
	}
	embedded(t, fstest.MapFS{"build/depviewer.jar": {Data: []byte("x")}})
	if r := resources(); r.NoJar {
		t.Errorf("jar embedded: NoJar = true")
	}
}
