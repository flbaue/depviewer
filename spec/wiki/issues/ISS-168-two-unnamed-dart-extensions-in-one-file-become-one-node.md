---
id: ISS-168
type: issue
title: Two unnamed Dart extensions in one file become one node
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

# Two unnamed Dart extensions in one file become one node

**What's unresolved.** How are unnamed extensions on one type kept apart?

**Affects.** [[BB-010-dart-extractor]], [[FR-065-map-dart-declarations-to-model-elements]], [[CC-002-extractor-contract]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. Two unnamed extensions on the same type in one file share an id, and the core merges them. [[CC-002-extractor-contract]] requires unique ids. The code is in `extractors/dart/bin/extract.dart:161`.

**Options.**
1. Add a counter to the id of the second one. (Recommended.)
2. Merge them on purpose in the extractor, and say so in [[FR-065-map-dart-declarations-to-model-elements]].

**Resolution.** Open.
