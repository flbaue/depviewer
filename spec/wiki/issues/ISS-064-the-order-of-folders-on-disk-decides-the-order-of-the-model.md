---
id: ISS-064
type: issue
title: The order of folders on disk decides the order of the model
status: open
created: 2026-12-22
updated: 2026-12-25
sources: []
related: ["[[BB-016-go-scanner-core]]", "[[ISS-063-modules-with-the-same-name-lose-code]]", "[[ISS-084-private-kotlin-functions-of-the-same-name-link-to-the-wrong]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The order of folders on disk decides the order of the model

**What's unresolved.** Discovery walks folders in the order the file system lists them. Should the same code give the same model order on every machine?

**Affects.** [[BB-016-go-scanner-core]], [[ISS-063-modules-with-the-same-name-lose-code]].

**Context / evidence.**
- `internal/discover/discover.go:73` reads folders unsorted. The package comment gives the reason: the former Java core walked them so.
- The order decides the order of modules and Java and Kotlin files in the model. In the Java test of [[ISS-063-modules-with-the-same-name-lose-code]] the file system listed `b` before `a`, and the copy from `b` stayed in the model both times.
- The files of TypeScript, Dart and plain-root modules are sorted already.
- [[ISS-009-results-can-differ-between-machines]] accepted differences that come from the toolchain, which the provenance shows. Nothing shows this one.
- The order also changes edges, not only positions: it decides which of two private Kotlin functions of the same name a call links to ([[ISS-084-private-kotlin-functions-of-the-same-name-link-to-the-wrong]], found on 2026-12-24). This part ended with [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]: a call links to the function of its own file.

**Options.**
1. Sort the entries of each folder by name. (Recommended: the same code then gives the same order.) The order in saved models changes once. Keys and fingerprints do not depend on it, except where [[ISS-063-modules-with-the-same-name-lose-code]] loses a copy.
2. Keep the order of the file system, and compare models only as sets.

**Resolution.** Open.
