---
id: ISS-094
type: issue
title: A byte order mark hides the package and imports of a Kotlin file
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-008-kotlin-scanner]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A byte order mark hides the package and imports of a Kotlin file

**What's unresolved.** Should the Kotlin scanner accept a UTF-8 byte order mark?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-004-analyse-kotlin-by-name]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. A file that starts with a byte order mark loses its package and all its imports. `val d = Dep()` then has no edge, and the scan reports 0 errors. Java counts an error for such a file, and the Go core strips the mark. The code is in `extractors/jvm/src/depviewer/KotlinDeclarations.java:28`.

**Options.**
1. Strip the mark when reading the file. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Open.
