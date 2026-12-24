---
id: ISS-165
type: issue
title: A named super constructor call in Dart counts twice
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-010-dart-extractor]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A named super constructor call in Dart counts twice

**What's unresolved.** How many edges does `super.named()` give?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5, the main case twice. `RFI() : super._();` gives a `new` edge and an `access` edge to the same constructor. The code is in `extractors/dart/bin/extract.dart:368` and `extractors/dart/bin/extract.dart:430`.

**Options.**
1. Give only `new`. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
