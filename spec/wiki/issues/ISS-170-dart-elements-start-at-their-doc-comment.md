---
id: ISS-170
type: issue
title: Dart elements start at their doc comment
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

# Dart elements start at their doc comment

**What's unresolved.** At which line does a Dart element start?

**Affects.** [[BB-010-dart-extractor]], [[FR-065-map-dart-declarations-to-model-elements]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. The line of an element is that of its doc comment, and its number of lines includes the comment. The code is in `extractors/dart/bin/extract.dart:116`.

**Options.**
1. Start at the first token after the comment. (Recommended.)
2. Keep it and say so in [[FR-065-map-dart-declarations-to-model-elements]].

**Resolution.** Open.
