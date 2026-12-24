---
id: ISS-153
type: issue
title: Dart redirecting factories lose their target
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

# Dart redirecting factories lose their target

**What's unresolved.** Which edge does `factory A() = B;` give?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5, the main case twice. `factory RF() = RFI;` gives no edge to `RFI`. Classes made with `freezed` have this form (`const factory Model(...) = _Model;`). `extractors/dart/bin/extract.dart:343` and `extractors/dart/bin/extract.dart:418` skip the constructor name.

**Options.**
1. Give a `new` edge to the constructor it redirects to. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
