---
id: ISS-163
type: issue
title: Calls of Dart callable objects give no edge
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

# Calls of Dart callable objects give no edge

**What's unresolved.** Does `b(1)` call the method `call()` of the object?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. For a class with a method `call()`, `b(1)` gives no edge, and neither does the implicit tear-off of `b` as a function. `b.call(1)` works.

**Options.**
1. Link both to the method `call()`. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
