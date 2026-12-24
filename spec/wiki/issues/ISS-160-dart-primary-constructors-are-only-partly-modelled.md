---
id: ISS-160
type: issue
title: Dart primary constructors are only partly modelled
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

# Dart primary constructors are only partly modelled

**What's unresolved.** Which elements does `class Point(final Dep x)` give?

**Affects.** [[BB-010-dart-extractor]], [[FR-065-map-dart-declarations-to-model-elements]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. With Dart 3.14, `class Point(final Dep x)` has no element for the constructor or the field `x`. `p.x` counts as an access to the class. The representation field of an extension type, `Id(int raw)`, is missing too. The code is in `extractors/dart/bin/extract.dart:140-168`.

**Options.**
1. Add the constructor and its declaring parameters as elements. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
