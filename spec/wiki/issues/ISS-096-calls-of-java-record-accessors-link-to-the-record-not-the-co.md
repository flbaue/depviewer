---
id: ISS-096
type: issue
title: Calls of Java record accessors link to the record, not the component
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

# Calls of Java record accessors link to the record, not the component

**What's unresolved.** Where should a call of an implicit record accessor point?

**Affects.** [[BB-007-java-scanner]], [[FR-003-analyse-java-with-the-jdk-compiler]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. For `record P(int x)`, `p.x()` gives a `call` edge to `P`. The node of the component `x` has no incoming edge and looks unused.

**Options.**
1. Link the call to the component. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
