---
id: ISS-155
type: issue
title: Dart libraries with many parts take quadratic time
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-010-dart-extractor]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Dart libraries with many parts take quadratic time

**What's unresolved.** How long may the scan of a library with many `part` files take?

**Affects.** [[BB-010-dart-extractor]], [[QR-003-the-check-takes-about-as-long-as-a-scan]], [[FR-006-analyse-dart-with-the-dart-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. A library with 100 parts and 6,000 methods took 39 s, one with 200 parts 121 s. `extractors/dart/bin/extract.dart:66-70` resolves the whole library again for each part. A trial that resolves each library once took 11 s for 100 parts and gave the same nodes and edges.

**Options.**
1. Resolve each library once with `getResolvedLibraryContaining`. (Recommended.)
2. Accept it, because few libraries have that many parts.

**Resolution.** Open.
