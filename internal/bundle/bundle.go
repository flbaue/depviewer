// Package bundle unpacks the files a release build embeds into the user's cache, once per set of
// files, and runs the extractors' one-time setup there
// (spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md).
package bundle

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Hash is the first 12 hex digits of the sha256 of all files: their paths and contents.
func Hash(fsys fs.FS) (string, error) {
	sum := sha256.New()
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(data)))
		sum.Write([]byte(path))
		sum.Write([]byte{0})
		sum.Write(size[:])
		sum.Write(data)
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil))[:12], nil
}

// Dir is the folder in root that holds the files, unpacked on first use. It unpacks into a
// temporary folder next to it and renames that, so an interrupted unpack leaves no folder at the
// final path. When another scan renamed its folder first, Dir uses that one. Temporary folders of
// the same files are removed once the final folder exists. Folders of other files are left alone.
func Dir(fsys fs.FS, root string) (string, error) {
	h, err := Hash(fsys)
	if err != nil {
		return "", err
	}
	final := filepath.Join(root, h)
	if !isDir(final) {
		if err := unpack(fsys, root, h); err != nil && !isDir(final) {
			return "", err
		}
	}
	removeLeftovers(root, h)
	return final, nil
}

func unpack(fsys fs.FS, root, h string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(root, tmpPrefix(h))
	if err != nil {
		return err
	}
	err = write(fsys, tmp)
	if err == nil {
		err = renameRetried(tmp, filepath.Join(root, h))
	}
	if err != nil {
		_ = os.RemoveAll(tmp)
	}
	return err
}

func tmpPrefix(h string) string { return "." + h + "-tmp-" }

// write copies the files into dir. It creates no folder above dir, so it fails when another scan
// removed dir.
func write(fsys fs.FS, dir string) error {
	return fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}
		to := filepath.Join(dir, filepath.FromSlash(path))
		if d.IsDir() {
			return os.Mkdir(to, 0o755)
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		if d.Name() == "go.mod.embed" { // a Go module, which go:embed only takes under another name
			to = filepath.Join(filepath.Dir(to), "go.mod")
		}
		return os.WriteFile(to, data, 0o644)
	})
}

// rename, renameTries and retryWait are variables for the tests.
var (
	rename      = os.Rename
	renameTries = 5
	retryWait   = 200 * time.Millisecond
)

// renameRetried renames a folder. Windows refuses a rename while a virus scanner holds a file, so it
// tries again a few times, unless another scan's folder is already there.
func renameRetried(from, to string) error {
	for i := 1; ; i++ {
		err := rename(from, to)
		if err == nil || i == renameTries || isDir(to) {
			return err
		}
		time.Sleep(retryWait)
	}
}

func removeLeftovers(root, h string) {
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), tmpPrefix(h)) {
			_ = os.RemoveAll(filepath.Join(root, e.Name()))
		}
	}
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// staleAfter, pollWait, openLock and chtimes are variables for the tests.
var (
	staleAfter = time.Minute
	pollWait   = 200 * time.Millisecond
	openLock   = func(path string) (*os.File, error) {
		return os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	}
	chtimes = os.Chtimes
)

// Once runs setup in dir until it succeeds once: then it writes the done marker, and later calls
// return true without running setup. A lock next to the marker keeps two scans from running setup in
// the same folder at once. The scan that holds it touches it while setup runs, so a lock that has
// not been touched for staleAfter was left by a killed scan and is broken. note tells the user that
// the scan waits for another one, or why it could not take the lock.
func Once(dir, marker string, note func(string), setup func() bool) bool {
	done := filepath.Join(dir, marker)
	if exists(done) {
		return true
	}
	unlock, err := lock(done+".lock", note)
	if err != nil {
		if exists(done) { // Windows refuses the lock while another scan still removes its own
			return true
		}
		note("could not lock " + dir + ": " + err.Error())
		return false
	}
	defer unlock()
	if exists(done) {
		return true
	}
	if !setup() {
		return false
	}
	return os.WriteFile(done, nil, 0o644) == nil
}

// lock creates the lock file and keeps touching it until the returned function removes it.
func lock(path string, note func(string)) (func(), error) {
	noted := false
	for {
		f, err := openLock(path)
		if err == nil {
			_ = f.Close()
			return touching(path), nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) > staleAfter {
			_ = os.Remove(path)
			continue
		}
		if !noted {
			noted = true
			note("waiting for another depviewer that installs the same files (or delete " + path + ")")
		}
		time.Sleep(pollWait)
	}
}

// touching refreshes the lock's time until the returned function stops it and removes the lock.
// When Chtimes fails (a filesystem without support, ISS-203), a write to the file refreshes the
// time instead, so a second scan does not break the lock of a setup that is still running.
func touching(path string) func() {
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		tick := time.NewTicker(staleAfter / 4)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case now := <-tick.C:
				if chtimes(path, now, now) != nil {
					// A write refreshes the mtime on filesystems without Chtimes. The lock's
					// content is never read, so a byte does no harm.
					if f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
						_, _ = f.Write([]byte{' '})
						_ = f.Close()
					}
				}
			}
		}
	}()
	return func() {
		close(stop)
		<-stopped
		_ = os.Remove(path)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
