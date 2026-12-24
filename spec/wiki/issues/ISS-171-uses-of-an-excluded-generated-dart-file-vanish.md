---
id: ISS-171
type: issue
title: Uses of an excluded generated Dart file vanish
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-010-dart-extractor]]"]
tags: [issue]
severity: minor
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Uses of an excluded generated Dart file vanish

**What's unresolved.** What does a reference into an excluded Dart file give?

**Affects.** [[BB-010-dart-extractor]], [[FR-116-exclude-folders-from-a-scan]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. With `*.g.dart` excluded, a call of `_$MF(j)` gives no edge. Only a note about the skipped file hints at it. The code is in `extractors/dart/bin/extract.dart:52`.

**Options.**
1. Give an external for such a reference. (Recommended.)
2. Give no edge, and say so in [[FR-116-exclude-folders-from-a-scan]], because the user left the file out.

**Resolution.** Open.
