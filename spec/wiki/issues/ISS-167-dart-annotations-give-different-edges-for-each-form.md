---
id: ISS-167
type: issue
title: Dart annotations give different edges for each form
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

# Dart annotations give different edges for each form

**What's unresolved.** Which edges does an annotation give?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. `@Meta()` gives `uses` to the class. `@Meta.n()` also gives `access` to the constructor. `@p.Meta.n()` with an import prefix does not.

**Options.**
1. Give `uses` to the class in all three forms. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
