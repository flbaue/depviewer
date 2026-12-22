---
id: ISS-044
type: issue
title: Dart omits calls to overloaded operators
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[FR-065-map-dart-declarations-to-model-elements]]", "[[FR-066-derive-dart-dependencies-from-the-analyzer]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Dart omits calls to overloaded operators

**What's unresolved.** How should rules see calls that use operator syntax?

**Affects.** [[FR-065-map-dart-declarations-to-model-elements]], [[FR-066-derive-dart-dependencies-from-the-analyzer]].

**Context / evidence.** [Reviewed extractors/dart/bin/extract.dart](https://github.com/flbaue/depviewer/blob/b5063298a0e98c45abd997dee37e7f7e7e9110e5/extractors/dart/bin/extract.dart#L334-L385). Declare `class Value { Value operator +(Value other) => this; Value combine(Value other) => this; }`. In separate functions taking two Values compare `a + b` with `a.combine(b)`. Analyzer 14.5.0 produced nodes for both methods. Only combine received a call edge. The visitor relies on identifiers for calls.

**Options.**
1. Visit operator expressions and record a call to the resolved declaration. Test binary, unary and indexing forms without double counting operands.
2. Define operator calls as a separate kind. Rules and consumers need to opt in.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-066-derive-dart-dependencies-from-the-analyzer]] states it, and `test/checks/dart.py` tests it. Operators of `dart:core` and comparisons with `null` give no edge.
