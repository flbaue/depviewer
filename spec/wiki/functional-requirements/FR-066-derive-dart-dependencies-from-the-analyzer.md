---
id: FR-066
type: functional-requirement
title: "Derive Dart dependencies from the analyzer"
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-014-spec-dart-support]]"]
related: ["[[ISS-044-dart-omits-calls-to-overloaded-operators]]", "[[ISS-045-dart-assigns-a-shared-field-type-only-to-the-first-field]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-006-analyse-dart-with-the-dart-analyzer]]"]
building-blocks: ["[[BB-010-dart-extractor]]"]
priority: Must
lane: backbone
order: 2
goal: []
delivery: outdated
delivery-checked: "2026-11-28T08:27:38Z"
---

# Derive Dart dependencies from the analyzer

## Rationale

The analyzer resolves every identifier, so Dart dependencies are exact.

## Requirement

Every identifier the analyzer resolves gives an edge from the innermost declaring element. Project elements are the target (a `part` resolves to its declaring file). Other packages give an external `<package>` from the `package:<name>/` URI with the top-level name, and `dart:` libraries give `dart:core`, `dart:async` and so on.

Edge kinds: `extends`; `implements`, `with` and `on` are `implements`; function and method invocations are `call`; constructor invocations, with or without `new`/`const`, are `new` to the constructor; an overloaded operator is `call` to its declaration, and `a[i] += 1` calls both `[]` and `[]=`; getter, setter, field and variable access is `access`; everything else is `uses`. Import, export and part directives give no edge. Neither do operators that `dart:core` declares, and a comparison with `null`, which calls nothing. The type several variables share counts for each of them, an initializer only for its own.

## Acceptance criteria

- [ ] A `with` clause gives an `implements` edge to the mixin.
- [ ] A `const` constructor call gives a `new` edge to that constructor.
- [ ] `a + b` on a class with `operator +` gives a `call` edge to it, and `1 + 2` gives none.
- [ ] In `late Vector first, second;` both fields depend on `Vector`.

## Hierarchy

- **Parent:** [[FR-006-analyse-dart-with-the-dart-analyzer]]
- **Children:** none.
