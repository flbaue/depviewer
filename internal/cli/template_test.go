package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// QR-013: the viewer's source is split into parts; the core joins the files in viewer/ in name order.
func TestViewerFromParts(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.home, "viewer")
	must(t, os.RemoveAll(dir))
	writeFile(t, filepath.Join(dir, "20-data.js"), "const D = /*DEPS_DATA*/null;\n", 0o644)
	writeFile(t, filepath.Join(dir, "10-page.html"), "<script>\n", 0o644)
	writeFile(t, filepath.Join(dir, "30-end.html"), "</script>\n", 0o644)
	must(t, os.MkdirAll(filepath.Join(dir, "15-folder"), 0o755)) // a folder is not a part
	// Only NN-name.html and NN-name.js are parts: not Finder's, an editor's or a merge's leftovers.
	for _, other := range []string{".DS_Store", "_draft.html", "20-data.js~", "20-data.js.orig", "25-notes.txt"} {
		writeFile(t, filepath.Join(dir, other), "leftover\n", 0o644)
	}
	writeFile(t, filepath.Join(e.dir, "linked.js"), "leftover\n", 0o644)
	must(t, os.Symlink(filepath.Join(e.dir, "linked.js"), filepath.Join(dir, "25-link.js"))) // a link is not a part
	p := e.project(t, "shop", "A.java")
	out := filepath.Join(e.dir, "x.html")
	code, _, errOut := scanWith("-o", out, p)
	html := read(t, out)
	if code != 0 || !strings.HasPrefix(html, "<script>\nconst D = {") || !strings.HasSuffix(html, "};\n</script>\n") || strings.Contains(html, "leftover") {
		t.Errorf("viewer from parts: %d %s\n%s", code, errOut, html)
	}
}

// QR-013: --template still takes one finished file.
func TestTemplateFileBesideParts(t *testing.T) {
	e := newEnv(t)
	writeFile(t, filepath.Join(e.dir, "t.html"), "<b>/*DEPS_DATA*/null</b>", 0o644)
	p := e.project(t, "shop", "A.java")
	out := filepath.Join(e.dir, "x.html")
	if code, _, errOut := scanWith("--template", filepath.Join(e.dir, "t.html"), "-o", out, p); code != 0 || !strings.HasPrefix(read(t, out), "<b>{") {
		t.Errorf("--template: %d %s", code, errOut)
	}
}

func TestViewerWithoutParts(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.home, "viewer")
	p := e.project(t, "shop", "A.java")
	for _, empty := range []bool{true, false} {
		must(t, os.RemoveAll(dir))
		if empty {
			must(t, os.MkdirAll(dir, 0o755))
		}
		code, _, errOut := scanWith("-o", filepath.Join(e.dir, "x.html"), p)
		if code != 1 || !strings.Contains(errOut, "viewer template not found: "+dir) {
			t.Errorf("empty %v: %d %s", empty, code, errOut)
		}
	}
}
