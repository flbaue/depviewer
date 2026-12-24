---
id: ISS-095
type: issue
title: Java anonymous classes lose their constructor call and base type
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-007-java-scanner]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Java anonymous classes lose their constructor call and base type

**What's unresolved.** Which edges does `new B(1) { ... }` give?

**Affects.** [[BB-007-java-scanner]], [[FR-003-analyse-java-with-the-jdk-compiler]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. `new B(1) { ... }` gives a `new` edge to the enclosing class and only `uses` to `B`. The constructor call and the `extends` or `implements` edge are missing. An enum constant with a body loses its constructor call too. Rules that filter by `edgeKinds` miss both. The code is in `extractors/jvm/src/depviewer/JavaScanner.java:484-490`.

**Options.**
1. Link `new` to the constructor of `B`, and give `extends` or `implements` to the base type. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
