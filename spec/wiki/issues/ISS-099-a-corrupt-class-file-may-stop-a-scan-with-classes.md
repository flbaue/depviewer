---
id: ISS-099
type: issue
title: A corrupt class file may stop a scan with --classes
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-011-jvm-extractor]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A corrupt class file may stop a scan with --classes

**What's unresolved.** How should `--classes` treat a class file that claims an impossible size?

**Affects.** [[BB-011-jvm-extractor]], [[CC-002-extractor-contract]].

**Context / evidence.** Reviewed on 2026-12-24 at commit `527586f`.

> [!assumption]
> Found by reading the code, not reproduced. 120 random mutations of one class file did not trigger it.

`readDir` in `extractors/jvm/src/depviewer/ClassMode.java` catches `IOException` and `RuntimeException`. A code length that is far too large could raise an `OutOfMemoryError`, which would end the scan.

**Options.**
1. Check a length against the size of the file before allocating. (Recommended.)
2. Close this Issue as `wontfix`, because nobody has seen the case.

**Resolution.** Open.
