---
id: ISS-149
type: issue
title: Dart packages linked by path lose every edge between them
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

# Dart packages linked by path lose every edge between them

**What's unresolved.** How do references between separately resolved Dart packages find their declaration?

**Affects.** [[BB-010-dart-extractor]], [[FR-006-analyse-dart-with-the-dart-analyzer]], [[FR-012-link-the-modules-of-a-monorepo]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5, the main case twice. Package `a` depends on `b` with `path: ../b`, without a pub workspace, and `dart pub get` ran in both. `class A extends B` has no `extends` edge and `B().m()` no `call` edge. The scan reports 0 errors and no note. A scan of `a` alone gives an external. A Flutter plugin with its `example/` has this layout. [[FR-006-analyse-dart-with-the-dart-analyzer]] names `path:` dependencies. The fixture covers only a workspace.

Each package gets its own analysis context and its own `Element` objects, and `extractors/dart/bin/extract.dart:61-68` looks up declarations by object. The code at `extractors/dart/bin/extract.dart:235-250` then drops the edge.

**Options.**
1. Look up declarations by file and position. Count an error when a reference into a scanned file finds none, and add a fixture without a workspace. (Recommended.)
2. Analyse all packages in one context. This needs one resolution for all of them, which such projects do not have.

**Resolution.** Open.
