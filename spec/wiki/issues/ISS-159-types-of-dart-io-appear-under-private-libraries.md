---
id: ISS-159
type: issue
title: Types of dart:io appear under private libraries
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

# Types of dart:io appear under private libraries

**What's unresolved.** Which library does an external of the Dart SDK belong to?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. `HttpClient` becomes `dart:_http` and `HttpStatus` becomes `dart:_internal`. A rule on `ext:dart:io` misses them, and `allow-only` with `ext:dart:io` flags them. The code is in `extractors/dart/bin/extract.dart:253-270`.

> [!assumption]
> A package that re-exports another one probably has the same problem. The review did not test it.

**Options.**
1. Name the public library that exports the type. Keys of externals (`XT:`) change ([[CON-006-persisted-view-keys-keep-their-meaning]]). (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
