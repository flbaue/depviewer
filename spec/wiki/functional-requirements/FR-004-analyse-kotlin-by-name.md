---
id: FR-004
type: functional-requirement
title: Analyse Kotlin by name
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-012-spec-kotlin-support]]", "[[SRC-009-supported-languages]]"]
related: ["[[FR-131-keep-classes-with-the-same-name-in-different-source-sets]]", "[[ISS-004-should-name-based-violations-fail-the-build-by-default]]", "[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]", "[[ISS-040-kotlin-resolves-calls-against-a-local-after-its-block-ends]]", "[[ISS-029-source-sets-that-declare-one-class-share-one-node]]", "[[ISS-077-one-unreadable-kotlin-file-stops-the-whole-scan]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-008-kotlin-scanner]]"]
priority: Must
lane: backbone
order: 3
goal: []
delivery: outdated
delivery-checked: "2026-12-06T17:42:54Z"
---

# Analyse Kotlin by name

## Rationale

Kotlin projects must be scannable with only a JDK ([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]), and there is no Kotlin compiler in the JDK.

## Requirement

`.kt` files are read by the built-in parser and references are resolved by name: imports, the same package, declared types of parameters, variables and properties, and call chains. When a name is ambiguous no edge is produced ([[QR-004-no-dependency-is-invented]]). Java and Kotlin reference each other in both directions. A file that cannot be read or parsed in full is named and counts as one error of Kotlin ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]), and the scan goes on with the others. `.kts` files are not scanned. The source sets of a Multiplatform project are scanned like any other ([[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]).

## Acceptance criteria

- [ ] `test/checks/jvm.py` passes for the Kotlin parts of `test/fixture/`.
- [ ] `NotificationService.INSTANCE.register(...)` from Java links to the Kotlin member, not to *External › (unresolved)*.
- [ ] With one `.kt` file that has a byte that is not UTF-8 in a comment, the scan writes a model with the declarations of every file, names the file and counts one error for Kotlin.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** [[FR-060-map-kotlin-declarations-to-model-elements]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[FR-062-link-java-references-to-kotlin-declarations]].

> [!note] Open points
> Results are approximate until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], see [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].
