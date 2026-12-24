---
id: ISS-150
type: issue
title: Dart writes through a qualifier give no edge
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-010-dart-extractor]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Dart writes through a qualifier give no edge

**What's unresolved.** Which edge does `b.g = 1` give?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5, the main case twice. `b.g = 1`, `b.g += 1`, `b.g++`, `b..g = 2`, `this.q = 1` and `Pl.dbg = true` give no `access` edge to the member. `prefix.top = true` gives no edge at all. Reading `b.g` and writing a bare `q = 1` work. In the package `analyzer`, about 1,900 names in this position were dropped. `extractors/dart/bin/extract.dart:430-438` looks for the written element only at the direct parent.

**Options.**
1. Take the written element from the enclosing assignment. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
