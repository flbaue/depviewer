---
id: ISS-151
type: issue
title: Dart constructor tear-offs give no edge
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

# Dart constructor tear-offs give no edge

**What's unresolved.** Which edge does a constructor used as a value give?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5, the main case twice. `list.map(Repo.of)`, `list.map(A.fromJson)` and `Base.new` give no edge to the constructor or its class. With the rule `forbid ui -> data`, a file with only such uses passes. `extractors/dart/bin/extract.dart:343-352` and `extractors/dart/bin/extract.dart:430-432` skip constructor names, and no visitor handles the reference.

**Options.**
1. Add a visitor that gives an edge to the constructor and to its type arguments. Use the same kind as for other function tear-offs. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
