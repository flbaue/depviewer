---
id: ISS-114
type: issue
title: One unreadable folder may fail the scan of every language
status: open
created: 2026-12-24
updated: 2027-01-02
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

Reproduced on 2027-01-02 at commit `60bcbe6` as a user without rights: a project with one Java file and a folder `secret` with mode `000` ends the scan with `permission denied`, exit code 1 and no model.

`walkEntry` in `internal/discover/discover.go` returns the error of `os.Open` for a folder, which ends the walk.

**Options.**
1. Skip the folder and name it in a note. (Recommended.)
2. Fail with a message that names the folder and `--exclude`.

**Resolution.** Open.
