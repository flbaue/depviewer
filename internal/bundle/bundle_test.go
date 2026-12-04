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

// FR-076: a cache folder without a done marker gets its setup run again on the next scan.
func TestOnceRunsUntilDone(t *testing.T) {
	dir := t.TempDir()
	runs := 0
	if Once(dir, ".done", quiet, func() bool { runs++; return false }) || runs != 1 {
		t.Fatalf("a failing setup: runs %d", runs)
	}
	if _, err := os.Stat(filepath.Join(dir, ".done")); err == nil {
		t.Fatal("a failing setup wrote the marker")
	}
	if !Once(dir, ".done", quiet, func() bool { runs++; return true }) || runs != 2 {
		t.Fatalf("setup after a failure: runs %d", runs)
	}
	if !Once(dir, ".done", quiet, func() bool { runs++; return true }) || runs != 2 {
		t.Fatalf("setup with a marker ran again: runs %d", runs)
	}
	if _, err := os.Stat(filepath.Join(dir, ".done.lock")); err == nil {
		t.Error("the lock is left")
	}
}

func TestOnceAtOnceRunsSetupOnce(t *testing.T) {
	dir := t.TempDir()
	var mu sync.Mutex
	runs, inside := 0, 0
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok := Once(dir, ".done", quiet, func() bool {
				mu.Lock()
				runs++
				inside++
				twice := inside > 1
				mu.Unlock()
				time.Sleep(20 * time.Millisecond)
				mu.Lock()
				inside--
				mu.Unlock()
				return !twice
			})
			if !ok {
				t.Error("a setup ran while another one did")
			}
		}()
	}
	wg.Wait()
	if runs != 1 {
		t.Errorf("setup ran %d times", runs)
	}
}

// A lock left by a killed scan is broken once it is stale.
func TestOnceBreaksAStaleLock(t *testing.T) {
	defer func(s, w time.Duration) { staleAfter, pollWait = s, w }(staleAfter, pollWait)
	staleAfter, pollWait = time.Hour, time.Millisecond
	dir := t.TempDir()
	lock := filepath.Join(dir, ".done.lock")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	if !Once(dir, ".done", quiet, func() bool { return true }) {
		t.Fatal("setup behind a stale lock failed")
	}
	// A fresh lock of another marker is waited for too.
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !Once(dir, ".other", quiet, func() bool { return true }) {
		t.Fatal("setup with another marker failed")
	}
	// A fresh lock is waited for.
	dir = t.TempDir()
	lock = filepath.Join(dir, ".done.lock")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	go func() { time.Sleep(30 * time.Millisecond); _ = os.Remove(lock) }()
	start := time.Now()
	ran := false
	if !Once(dir, ".done", quiet, func() bool { ran = true; return true }) || !ran {
		t.Fatal("setup behind a fresh lock did not run")
	}
	if waited := time.Since(start); waited < 20*time.Millisecond {
		t.Errorf("a fresh lock was not waited for (%s)", waited)
	}
}

func TestOnceWithoutAFolder(t *testing.T) {
	ran := false
	if Once(filepath.Join(t.TempDir(), "missing"), ".done", quiet, func() bool { ran = true; return true }) || ran {
		t.Error("setup ran in a folder that does not exist")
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

func quiet(string) {}

// A lock left by a killed scan is broken after staleAfter; a scan that waits says so, once.
func TestOnceSaysItWaits(t *testing.T) {
	defer func(s, w time.Duration) { staleAfter, pollWait = s, w }(staleAfter, pollWait)
	staleAfter, pollWait = 80*time.Millisecond, 5*time.Millisecond
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".done.lock"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, ".done.lock"))
	if err != nil {
		t.Fatal(err)
	}
	start := info.ModTime() // the file system's time of the lock, which may be rounded down
	var notes []string
	if !Once(dir, ".done", func(m string) { notes = append(notes, m) }, func() bool { return true }) {
		t.Fatal("setup behind a lock of a killed scan failed")
	}
	if waited := time.Since(start); waited < staleAfter {
		t.Errorf("the lock was broken after %s, before it was stale", waited)
	}
	if len(notes) != 1 || !strings.HasPrefix(notes[0], "waiting for another depviewer") {
		t.Errorf("notes = %q", notes)
	}
}

// The scan that runs setup keeps its lock fresh, so a setup that runs longer than staleAfter is not
// run a second time at once.
func TestALongSetupKeepsItsLock(t *testing.T) {
	defer func(s, w time.Duration) { staleAfter, pollWait = s, w }(staleAfter, pollWait)
	staleAfter, pollWait = 40*time.Millisecond, 2*time.Millisecond
	dir := t.TempDir()
	var mu sync.Mutex
	inside, twice := 0, false
	setup := func() bool {
		mu.Lock()
		inside++
		twice = twice || inside > 1
		mu.Unlock()
		time.Sleep(5 * staleAfter)
		mu.Lock()
		inside--
		mu.Unlock()
		return true
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); Once(dir, ".done", quiet, setup) }()
	}
	wg.Wait()
	if twice {
		t.Error("a second scan broke the lock of a setup that was still running")
	}
	if _, err := os.Stat(filepath.Join(dir, ".done.lock")); err == nil {
		t.Error("the lock is left")
	}
}

// A lock that cannot be created is reported, unless the other scan has finished in the meantime.
func TestOnceWhenTheLockFails(t *testing.T) {
	defer func(o func(string) (*os.File, error)) { openLock = o }(openLock)
	dir := t.TempDir()
	openLock = func(string) (*os.File, error) {
		_ = os.WriteFile(filepath.Join(dir, ".done"), nil, 0o644) // the other scan finishes
		return nil, fs.ErrPermission
	}
	var notes []string
	note := func(m string) { notes = append(notes, m) }
	if !Once(dir, ".done", note, func() bool { t.Error("setup ran"); return true }) || len(notes) != 0 {
		t.Errorf("a lock refused while the other scan finished: notes %q", notes)
	}
	other := t.TempDir()
	openLock = func(string) (*os.File, error) { return nil, fs.ErrPermission }
	if Once(other, ".done", note, func() bool { t.Error("setup ran"); return true }) ||
		len(notes) != 1 || !strings.HasPrefix(notes[0], "could not lock "+other+": ") {
		t.Errorf("a lock refused: notes %q", notes)
	}
}
