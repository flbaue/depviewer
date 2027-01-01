package cli

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
)

// TestReplaceFilePlanted: what somebody put at the name of the temporary file is not written through and stays.
func TestReplaceFilePlanted(t *testing.T) {
	t.Cleanup(func() { tempName = rand.Text })
	tempName = func() string { return "x" }
	file, other := filepath.Join(t.TempDir(), "a.json"), filepath.Join(t.TempDir(), "other")
	writeFile(t, file, "old", 0o644)
	writeFile(t, other, "mine", 0o644)
	must(t, os.Symlink(other, file+".x.tmp"))
	if err := replaceFile(file, []byte("new")); err == nil || err.Error() != "cannot write "+file+": file exists" {
		t.Errorf("error %v", err)
	}
	if read(t, file) != "old" || read(t, file+".x.tmp") != "mine" {
		t.Errorf("the file: %q, the other file: %q", read(t, file), read(t, other))
	}
}

// TestReplaceFileAgain: each write has a temporary file of its own and leaves none.
func TestReplaceFileAgain(t *testing.T) {
	if a, b := tempName(), tempName(); a == b || len(a) < 20 {
		t.Errorf("names %q and %q", a, b)
	}
	file := filepath.Join(t.TempDir(), "a.json")
	for _, text := range []string{"a longer text", "short"} {
		must(t, replaceFile(file, []byte(text)))
		if got := files(t, filepath.Dir(file)); read(t, file) != text || len(got) != 1 {
			t.Errorf("%q in %v", read(t, file), got)
		}
	}
	// A folder cannot be replaced, and the temporary file goes again.
	folder := filepath.Join(t.TempDir(), "b.json")
	must(t, os.MkdirAll(filepath.Join(folder, "x"), 0o755))
	if err := replaceFile(folder, nil); err == nil {
		t.Error("a folder was replaced")
	}
	if entries, err := os.ReadDir(filepath.Dir(folder)); err != nil || len(entries) != 1 {
		t.Errorf("left %v, %v", entries, err)
	}
}
