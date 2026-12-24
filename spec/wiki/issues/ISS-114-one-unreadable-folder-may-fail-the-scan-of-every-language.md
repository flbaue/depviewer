---
id: ISS-114
type: issue
title: One unreadable folder may fail the scan of every language
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-016-go-scanner-core]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# One unreadable folder may fail the scan of every language

**What's unresolved.** What should discovery do with a folder it may not read?

**Affects.** [[BB-016-go-scanner-core]], [[FR-002-find-modules-by-their-build-markers]], [[FR-116-exclude-folders-from-a-scan]].

**Context / evidence.** Reviewed on 2026-12-24 at commit `527586f`.

> [!assumption]
> Found by reading the code, not reproduced: the review ran as root, who may read every folder.

`walkEntry` in `internal/discover/discover.go` returns the error of `os.Open` for a folder, which ends the walk.

**Options.**
1. Skip the folder and name it in a note. (Recommended.)
2. Fail with a message that names the folder and `--exclude`.

**Resolution.** Open.
