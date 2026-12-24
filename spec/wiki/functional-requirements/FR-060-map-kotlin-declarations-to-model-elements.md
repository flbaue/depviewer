---
id: FR-060
type: functional-requirement
title: "Map Kotlin declarations to model elements"
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-012-spec-kotlin-support]]"]
related: ["[[ISS-029-source-sets-that-declare-one-class-share-one-node]]", "[[ISS-047-kotlin-drops-the-declaration-after-a-property-without-an-ini]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]"]
building-blocks: ["[[BB-008-kotlin-scanner]]"]
priority: Must
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: "2026-12-24T20:45:00+00:00"
---

# Map Kotlin declarations to model elements

## Rationale

Kotlin code must show up in the same tree as Java, with the same kinds and qualified names.

## Requirement

Kotlin sources come from `src/<set>/kotlin` (test sets flagged), from Java source roots and from folders outside every such root ([[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]). Each declaration becomes one [[DT-002-element]]:

| Kotlin | Kind |
|---|---|
| `class`, `data`, `sealed`, `value class` | `class` |
| `interface`, `fun interface` | `interface` |
| `enum class` (entries `enumconst`) | `enum` |
| `annotation class` | `annotation` |
| `object`, `companion object` (unnamed: `Companion`) | `object` |
| `typealias` | `typealias` |
| primary and secondary constructors, named `Order(String, Int)` | `ctor` |
| `fun`, extension functions as `Receiver.name(...)`, with the receiver's own name and its type arguments, such as `Entry<String,Int>.name(...)` | `method` |
| `val`/`var`, constructor `val`/`var` parameters | `field` |

Top-level functions and properties are children of their file. Types are qualified `pkg.Outer.Inner`, top-level members belong to the file facade `pkg.FileNameKt` or the `@file:JvmName`. `private`, `protected` and default map to the Java visibilities, `internal` to package level. Local functions and classes are not elements; their references count for the enclosing declaration.

## Acceptance criteria

- [ ] `test/checks/jvm.py` finds an unnamed companion as `Companion` with kind `object`.
- [ ] A top-level function's qualified name starts with its file facade, e.g. `com.example.NotificationsKt`.
- [ ] A declaration on the line after `lateinit var z: String` has its own node and dependencies.
- [ ] The dependencies of an `object : Face { … }` on the line after a property's `=` or `by` belong to the property.

## Hierarchy

- **Parent:** [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]
- **Children:** none.
