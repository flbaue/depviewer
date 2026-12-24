---
id: ISS-152
type: issue
title: Dart doc comments create dependencies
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

# Dart doc comments create dependencies

**What's unresolved.** Do names in doc comments count as dependencies?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5, the main case twice. `/// Shows what a [Repo] holds.` above `class View {}` gives a `uses` edge from `View` to `Repo`. The rule `forbid ui -> data` fails because of it. Names imported only with `@docImport` count too. In `bloc`, 4 of 17 dependencies between files exist only in comments. The extractor has no `visitComment` (`extractors/dart/bin/extract.dart:273`).

**Options.**
1. Skip comments. (Recommended.)
2. Keep them with a kind of their own. This changes the model format.

**Resolution.** Open.
