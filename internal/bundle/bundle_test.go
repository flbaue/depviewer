package bundle

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

func files() fstest.MapFS {
	return fstest.MapFS{
		"viewer.html":                       {Data: []byte("<html>/*DEPS_DATA*/null</html>")},
		"build/depviewer.jar":               {Data: []byte("PK jar")},
		"extractors/typescript/extract.mjs": {Data: []byte("// ts")},
		"extractors/dart/bin/extract.dart":  {Data: []byte("// dart")},
	}
}

func TestHashIsTwelveHexDigits(t *testing.T) {
	h, err := Hash(files())
	if err != nil || len(h) != 12 || strings.Trim(h, "0123456789abcdef") != "" {
		t.Fatalf("Hash = %q, %v", h, err)
	}
	again, _ := Hash(files())
	if again != h {
		t.Fatalf("Hash is not stable: %q, %q", h, again)
	}
}

// FR-076: a change to any embedded file, the jar included, unpacks into a new cache folder.
func TestHashChangesWithEveryFile(t *testing.T) {
	base, _ := Hash(files())
	seen := map[string]string{base: "unchanged"}
	for name := range files() {
		changed := files()
		changed[name] = &fstest.MapFile{Data: append(changed[name].Data, '!')}
		h, err := Hash(changed)
		if err != nil {
			t.Fatal(err)
		}
		if other, dup := seen[h]; dup {
			t.Errorf("a change to %s gives the hash of %s", name, other)
		}
		seen[h] = name
	}
	// A file moved to another path, with the same contents, is a change too.
	moved := files()
	moved["build/other.jar"], moved["build/depviewer.jar"] = moved["build/depviewer.jar"], nil
	delete(moved, "build/depviewer.jar")
	if h, _ := Hash(moved); seen[h] != "" {
		t.Errorf("a renamed file keeps the hash of %s", seen[h])
	}
	// The boundary between a path and its contents counts.
	a := fstest.MapFS{"ab": {Data: []byte("c")}}
	b := fstest.MapFS{"a": {Data: []byte("bc")}}
	if ha, _ := Hash(a); ha == func() string { h, _ := Hash(b); return h }() {
		t.Error("ab=c and a=bc have the same hash")
	}
}

func TestHashOfABrokenFS(t *testing.T) {
	if _, err := Hash(broken{}); err == nil {
		t.Error("Hash of an FS that cannot be read: no error")
	}
}

func TestDirUnpacksAllFiles(t *testing.T) {
	root := filepath.Join(t.TempDir(), "depviewer")
	dir, err := Dir(files(), root)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := Hash(files())
	if dir != filepath.Join(root, h) {
		t.Fatalf("Dir = %s, want %s", dir, filepath.Join(root, h))
	}
	for name, f := range files() {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil || string(got) != string(f.Data) {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	if left := leftovers(t, root); len(left) != 0 {
		t.Errorf("temporary folders left: %v", left)
	}
}

// A Go module is embedded with its go.mod as go.mod.embed, because go:embed takes no other module.
func TestDirWritesGoModEmbedAsGoMod(t *testing.T) {
	fsys := fstest.MapFS{"build/_go-extractor/go.mod.embed": {Data: []byte("module x\n")}}
	dir, err := Dir(fsys, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "build", "_go-extractor", "go.mod"))
	if err != nil || string(got) != "module x\n" {
		t.Errorf("go.mod: %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "build", "_go-extractor", "go.mod.embed")); err == nil {
		t.Error("go.mod.embed is written as it is")
	}
}

func TestDirKeepsAnUnpackedFolder(t *testing.T) {
	root := t.TempDir()
	dir, _ := Dir(files(), root)
	mark := filepath.Join(dir, "extractors", "typescript", "node_modules")
	if err := os.MkdirAll(mark, 0o755); err != nil {
		t.Fatal(err)
	}
	again, err := Dir(files(), root)
	if err != nil || again != dir {
		t.Fatalf("second Dir = %s, %v", again, err)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Error("the second Dir replaced the folder")
	}
}

// FR-076: old folders are left alone.
func TestDirLeavesOldFolders(t *testing.T) {
	root := t.TempDir()
	old, _ := Dir(fstest.MapFS{"viewer.html": {Data: []byte("old")}}, root)
	if _, err := Dir(files(), root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(old, "viewer.html")); err != nil {
		t.Error("the old folder is gone")
	}
}

// FR-076: an interrupted unpack leaves no folder at the final path, and the next scan unpacks again
// and removes the leftover temporary folder.
func TestAnInterruptedUnpackLeavesNoFolder(t *testing.T) {
	root := t.TempDir()
	h, _ := Hash(files())
	// The hash reads every file once, so the second read is the unpack's.
	if _, err := Dir(&failing{m: files(), bad: "extractors/typescript/extract.mjs", after: 1}, root); err == nil {
		t.Fatal("an unpack that fails: no error")
	}
	if _, err := os.Stat(filepath.Join(root, h)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a failed unpack left the final folder: %v", err)
	}
	if left := leftovers(t, root); len(left) != 0 {
		t.Fatalf("a failed unpack left %v", left)
	}
	// A scan that was killed cannot clean up: its temporary folder stays, half written.
	killed := filepath.Join(root, "."+h+"-tmp-123")
	if err := os.MkdirAll(filepath.Join(killed, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, ".aaaaaaaaaaaa-tmp-1") // another version's, in the middle of its unpack
	if err := os.Mkdir(other, 0o755); err != nil {
		t.Fatal(err)
	}
	dir, err := Dir(files(), root)
	if err != nil || dir != filepath.Join(root, h) {
		t.Fatalf("Dir after a killed unpack = %s, %v", dir, err)
	}
	if _, err := os.Stat(killed); !errors.Is(err, fs.ErrNotExist) {
		t.Error("the killed scan's temporary folder is still there")
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("another version's temporary folder was removed")
	}
}

// A folder at the final path, left by a scan that finished first, also removes the leftovers.
func TestDirRemovesLeftoversWhenUnpacked(t *testing.T) {
	root := t.TempDir()
	dir, _ := Dir(files(), root)
	h := filepath.Base(dir)
	left := filepath.Join(root, "."+h+"-tmp-9")
	if err := os.Mkdir(left, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Dir(files(), root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(left); !errors.Is(err, fs.ErrNotExist) {
		t.Error("the leftover temporary folder is still there")
	}
}

// FR-076: two scans started at once on an empty cache both succeed.
func TestDirAtOnce(t *testing.T) {
	root := filepath.Join(t.TempDir(), "depviewer")
	const n = 8
	dirs, errs := make([]string, n), make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dirs[i], errs[i] = Dir(files(), root)
		}()
	}
	wg.Wait()
	for i := range n {
		if errs[i] != nil || dirs[i] != dirs[0] {
			t.Errorf("scan %d: %s, %v", i, dirs[i], errs[i])
		}
	}
	got, err := os.ReadFile(filepath.Join(dirs[0], "build", "depviewer.jar"))
	if err != nil || string(got) != "PK jar" {
		t.Errorf("jar: %q, %v", got, err)
	}
	if left := leftovers(t, root); len(left) != 0 {
		t.Errorf("temporary folders left: %v", left)
	}
}

// A scan whose temporary folder another scan removed uses the folder that scan unpacked.
func TestDirUsesTheWinnersFolder(t *testing.T) {
	root := t.TempDir()
	h, _ := Hash(files())
	var dir string
	// The unpack's first file read finds the winner done: it unpacked the same files into the final
	// path and removed this scan's temporary folder.
	racing := &hook{m: files(), after: len(files()), before: func() {
		if dir == "" {
			var err error
			if dir, err = Dir(files(), root); err != nil {
				t.Error(err)
			}
		}
	}}
	got, err := Dir(racing, root)
	if err != nil || got != filepath.Join(root, h) || dir != got {
		t.Fatalf("Dir = %s, %v; the winner's = %s", got, err, dir)
	}
	if left := leftovers(t, root); len(left) != 0 {
		t.Errorf("temporary folders left: %v", left)
	}
}

func TestDirFailsWithoutACacheFolder(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Dir(files(), filepath.Join(file, "depviewer")); err == nil {
		t.Error("Dir below a file: no error")
	}
	if _, err := Dir(broken{}, t.TempDir()); err == nil {
		t.Error("Dir of an FS that cannot be read: no error")
	}
	if _, err := Dir(&failing{m: files(), bad: "viewer.html"}, t.TempDir()); err == nil {
		t.Error("Dir of an FS that cannot be read: no error")
	}
}

func TestRenameIsRetried(t *testing.T) {
	defer func(r func(string, string) error, w time.Duration) { rename, retryWait = r, w }(rename, retryWait)
	retryWait = time.Millisecond
	calls := 0
	rename = func(from, to string) error {
		calls++
		if calls < renameTries {
			return errors.New("busy")
		}
		return os.Rename(from, to)
	}
	root := t.TempDir()
	if _, err := Dir(files(), root); err != nil || calls != renameTries {
		t.Fatalf("Dir = %v after %d renames, want success after %d", err, calls, renameTries)
	}
	calls = 0
	rename = func(string, string) error { calls++; return errors.New("busy") }
	if _, err := Dir(fstest.MapFS{"x": {Data: []byte("x")}}, root); err == nil || calls != renameTries {
		t.Fatalf("Dir = %v after %d renames, want an error after %d", err, calls, renameTries)
	}
	if left := leftovers(t, root); len(left) != 0 {
		t.Errorf("temporary folders left: %v", left)
	}
}

func leftovers(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var left []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			left = append(left, e.Name())
		}
	}
	return left
}

// broken is an FS that cannot be read.
type broken struct{}

func (broken) Open(string) (fs.File, error) { return nil, errors.New("broken") }

// failing and hook implement only Open: fs.ReadFile would bypass it on an fstest.MapFS.

// failing fails to read one file once it has been read after times.
type failing struct {
	m     fstest.MapFS
	bad   string
	after int
}

func (f *failing) Open(name string) (fs.File, error) {
	if name == f.bad {
		if f.after == 0 {
			return nil, errors.New("read error")
		}
		f.after--
	}
	return f.m.Open(name)
}

// hook runs a function before each file it opens once after files have been opened.
type hook struct {
	m      fstest.MapFS
	after  int
	before func()
}

func (h *hook) Open(name string) (fs.File, error) {
	if _, file := h.m[name]; file {
		if h.after == 0 {
			h.before()
		} else {
			h.after--
		}
	}
	return h.m.Open(name)
}
