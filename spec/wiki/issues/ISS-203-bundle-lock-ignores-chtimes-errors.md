---
id: ISS-203
type: issue
title: Bundle lock ignores Chtimes errors, stale lock detection may fail
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-016-go-scanner-core]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# Bundle lock ignores Chtimes errors, stale lock detection may fail

**What's unresolved.** The `touching` goroutine in `internal/bundle/bundle.go` refreshes the lock file's modification time with `os.Chtimes`, ignoring the error (`_ = os.Chtimes(...)`). On a filesystem that does not support `Chtimes` (some network filesystems), the lock time is never refreshed. The stale lock detection in `lock` then removes the lock after `staleAfter` (1 minute) even while the owner is still running setup, allowing two scans to run the one-time setup concurrently. Should `Chtimes` errors be handled?

**Affects.** [[BB-016-go-scanner-core]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `f620853`.

In [`internal/bundle/bundle.go:214`](https://github.com/flbaue/depviewer/blob/f620853948137252c2e8fd8532d06b908f80d900/internal/bundle/bundle.go#L214):

```go
go func() {
	defer close(stopped)
	tick := time.NewTicker(staleAfter / 4)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case now := <-tick.C:
			_ = os.Chtimes(path, now, now)  // error ignored
		}
	}
}()
```

The stale detection in `lock` relies on `ModTime`:

```go
if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) > staleAfter {
	_ = os.Remove(path)
	continue
}
```

If `Chtimes` fails silently, `ModTime` stays at the lock creation time. After `staleAfter` (1 minute), a second scan would see the lock as stale, remove it, and run setup concurrently with the first scan. The one-time setup (`npm ci`, `dart pub get`) could then corrupt the shared cache folder.

The risk is low: most local filesystems support `Chtimes`, and the cache folder is under `os.UserCacheDir()`, which is typically local. But network filesystems or unusual mounts could trigger it.

**Options.**
1. Log or count `Chtimes` failures and fall back to removing the lock only after a longer timeout when refreshes fail. (Recommended: handles the edge case without changing the common path.)
2. Use a different liveness signal instead of `ModTime`, such as a heartbeat file with content writes.
3. Accept the risk: document that the cache folder must be on a filesystem that supports `Chtimes`.

**Resolution.** Option 1, applied on 2026-12-29: `chtimes` is a replaceable variable; when it fails, `touching()` falls back to a write to the lock file, which refreshes the mtime on filesystems without Chtimes support. Test `TestALongSetupKeepsItsLockWhenChtimesFails` in `internal/bundle/once_test.go`.