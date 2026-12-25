---
id: FR-062
type: functional-requirement
title: "Link Java references to Kotlin declarations"
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-012-spec-kotlin-support]]", "[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]"]
related: ["[[ISS-087-java-loses-common-references-to-kotlin-declarations]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]"]
building-blocks: ["[[BB-007-java-scanner]]", "[[BB-008-kotlin-scanner]]"]
priority: Must
lane: backbone
order: 3
goal: []
delivery: implemented
delivery-checked: "2026-12-24T20:45:00+00:00"
---

# Link Java references to Kotlin declarations

## Rationale

`javac` does not read Kotlin sources, so Java references to Kotlin would arrive as compile errors and end up under *External › (unresolved)*.

## Requirement

`javac` gets the declarations of the project's Kotlin code from the Kotlin compiler ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]), with the names, types and exceptions that Java code sees. A Java reference then resolves as one to Java does and links to the Kotlin declaration it means:

- A reference to a Kotlin type links to that type, and `new` to the constructor.
- A member reference links to the Kotlin member, through `INSTANCE`, `Companion`, file facades (`NotificationsKt.format(...)`), getters and setters, `@JvmName`, `@JvmStatic`, `@JvmField` and `@JvmOverloads`.
- None of them appears as an unresolved external such as `?NotificationService.INSTANCE`.

Without a supported Kotlin compiler the Kotlin code is not scanned and these references are unresolved.

## Acceptance criteria

- [ ] `NotificationService.INSTANCE.register(...)` links to `NotificationService.register(Notifier)`.
- [ ] `NotificationsKt.format(...)` links to the top-level `format(...)`.
- [ ] A call of the getter or the `@JvmName` of a Kotlin property or function links to that property or function.

## Hierarchy

- **Parent:** [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]
- **Children:** none.
