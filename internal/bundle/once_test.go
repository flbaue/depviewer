package bundle

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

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

func quiet(string) {}

// longStale leaves a busy machine time to refresh a lock. With 40 ms a short stall let the second scan break it.
const longStale = 500 * time.Millisecond

// ISS-203: when Chtimes fails (a filesystem without support), the lock stays fresh through a
// write-based fallback, so a long setup is not broken by a second scan.
func TestALongSetupKeepsItsLockWhenChtimesFails(t *testing.T) {
	defer func(s, w time.Duration, c func(string, time.Time, time.Time) error) {
		staleAfter, pollWait, chtimes = s, w, c
	}(staleAfter, pollWait, chtimes)
	staleAfter, pollWait = longStale, 2*time.Millisecond
	chtimes = func(string, time.Time, time.Time) error { return fs.ErrPermission } // Chtimes unsupported
	dir := t.TempDir()
	var mu sync.Mutex
	inside, twice := 0, false
	setup := func() bool {
		mu.Lock()
		inside++
		twice = twice || inside > 1
		mu.Unlock()
		time.Sleep(3 * staleAfter)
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
		t.Error("a second scan broke the lock although Chtimes failed: the fallback did not keep it fresh")
	}
}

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
	staleAfter, pollWait = longStale, 2*time.Millisecond
	dir := t.TempDir()
	var mu sync.Mutex
	inside, twice := 0, false
	setup := func() bool {
		mu.Lock()
		inside++
		twice = twice || inside > 1
		mu.Unlock()
		time.Sleep(3 * staleAfter)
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
