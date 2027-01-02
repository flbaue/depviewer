---
id: ISS-154
type: issue
title: Dart dot shorthands get the wrong edge kind
status: resolved
created: 2026-12-24
updated: 2027-01-02
sources: []
related: ["[[BB-010-dart-extractor]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Dart dot shorthands get the wrong edge kind

**What's unresolved.** Which edge kinds do `.named(1)` and `.parse('a')` give?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. `Base b = .named(1)`, `.new(3)` and `const .zero()` give `access` to the constructor instead of `new`. `Color c = .parse('a')` gives `access` instead of `call`. Rules and queries that filter by `edgeKinds` miss them. The code is in `extractors/dart/bin/extract.dart:430-448`.

**Options.**
1. Handle the invocation nodes of dot shorthands. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** The maintainer chose option 1 on 2027-01-02. A dot shorthand gives the kind of the written-out form: `new` for a constructor call, `call` for a method and `access` for a value. `test/checks/dart.py` tests it. Criterion 2 of [[FR-066-derive-dart-dependencies-from-the-analyzer]] already asks for this, so the page does not change.
