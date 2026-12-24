---
id: ISS-164
type: issue
title: Implicit Dart constructor calls give no edge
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

# Implicit Dart constructor calls give no edge

**What's unresolved.** Do constructor calls that the code does not write count?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. `Impl(super.v)` and a constructor without `super(...)` give no `new` edge to the super constructor. The enum constant `red(1)` gives none to the constructor of the enum.

**Options.**
1. Link the enum constant and a constructor with super parameters, because the code names an argument. Give no edge for a call without any text. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
