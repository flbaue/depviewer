---
id: ISS-161
type: issue
title: Dart object patterns do not count member access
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

# Dart object patterns do not count member access

**What's unresolved.** Does `case Circle(:var r)` read the member `r`?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. `case Circle(:var r)` and `Sq(side: 2.0)` give only `uses` of the type. The package `analyzer` has 764 such fields.

**Options.**
1. Give an `access` edge to the getter of each field in the pattern. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
