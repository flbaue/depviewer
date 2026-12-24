---
id: ISS-166
type: issue
title: A Dart mixin application is read as a type alias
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

# A Dart mixin application is read as a type alias

**What's unresolved.** Which element does `class CA = Base with M;` give?

**Affects.** [[BB-010-dart-extractor]], [[FR-065-map-dart-declarations-to-model-elements]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. The element has the kind `typealias`, and `Base` gets `uses` instead of `extends`. The code is in `extractors/dart/bin/extract.dart:169` and `extractors/dart/bin/extract.dart:346`.

**Options.**
1. Give a class with an `extends` edge to `Base`. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
