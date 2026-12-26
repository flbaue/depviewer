---
id: FR-119
type: functional-requirement
title: "Count errors per language and mark incomplete languages"
status: draft
created: 2026-12-10
updated: 2026-12-25
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[DT-026-complete]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-011-jvm-extractor]]", "[[BB-013-viewer]]"]
priority: Should
lane: backbone
order:
goal: []
delivery: implemented
delivery-checked: "2026-12-26T01:44:03+00:00"
---

# Count errors per language and mark incomplete languages

## Rationale

A Dart package without `.dart_tool/package_config.json` gave 108 errors for 2 files, and its `analysis` entry looked the same as a clean one: `exact: true` and nothing else. Only the model's overall `errors` count and a console note showed that the scan was not [[DT-026-complete|complete]].

## Requirement

Each entry of the `analysis` list ([[FR-011-record-the-provenance-of-every-language-and-module]]) carries `errors`: the errors its toolchain reported for its language and modules. The field is left out at 0, as every default is. The model's overall `errors` stays the sum. An extractor that covers several languages reports its errors per language through the extractor contract ([[CC-002-extractor-contract]]): the jvm extractor counts the errors of `.kt` files for Kotlin and all others, also those without a source file, for Java. Errors of modules that are not in the model, such as a Go module whose load fails, are in an entry of their language with an empty `modules` list, also when no module loaded.

The viewer's header marks a language with errors as incomplete and shows the count, next to the mark for name-based languages. The tooltip names the causes and what to try ([[FR-148-say-how-to-complete-a-scan]]). In a model of v0.6 or older, whose Java errors have no causes, it says that those for references to Kotlin code are expected, because `javac` did not see Kotlin. Whether a language is [[DT-024-exact|exact]] does not change.

## Acceptance criteria

- [x] A scan of a copy of `test/fixture-dart/` without `.dart_tool/` has a `dart` entry with `errors` above 0 and `exact: true`, and the viewer's header marks Dart as incomplete with that count.
- [x] After `dart pub get` in that copy, the `dart` entry has no `errors` field and the header shows no mark.
- [x] In a scan of `test/fixture/` with one unresolvable import added to a `.java` file, the `java` entry's `errors` is 1 higher and the `kotlin` entry's is unchanged.
- [x] A Go module whose load fails gives a `go` entry with an empty `modules` list and `errors: 1`, also when it is the scan's only module.
- [x] In every scan, the sum of the entries' `errors` equals the model's `errors`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
