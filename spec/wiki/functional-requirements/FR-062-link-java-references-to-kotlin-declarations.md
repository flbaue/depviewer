---
id: FR-062
type: functional-requirement
title: "Link Java references to Kotlin declarations"
status: accepted
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-012-spec-kotlin-support]]", "[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]"]
related: ["[[ISS-087-java-loses-common-references-to-kotlin-declarations]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-004-analyse-kotlin-by-name]]"]
building-blocks: ["[[BB-007-java-scanner]]", "[[BB-008-kotlin-scanner]]"]
priority: Must
lane: backbone
order: 3
goal: []
delivery: outdated
delivery-checked: "2026-11-28T08:27:38Z"
---

# Link Java references to Kotlin declarations

## Rationale

javac cannot see Kotlin sources, so Java references to Kotlin arrive as compile errors and would end up under *External › (unresolved)*.

## Requirement

Java references that javac reports as unresolved are matched to Kotlin declarations by name. The qualified name comes from the Java file's imports, star imports or package.

- A Java reference to a Kotlin type links to that type. `new` links to its constructor if it has exactly one, else to the type.
- A member reference on a Kotlin type links to the Kotlin member of that name, through `INSTANCE`, `Companion` and file facades (`NotificationsKt.format(...)`).
- None of the references that match appear as unresolved externals such as `?NotificationService.INSTANCE`.

Other generated names Java may call are not matched. Some common references also stay unresolved, such as those that need the type of an expression. [[ISS-087-java-loses-common-references-to-kotlin-declarations]] lists them, and [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] resolves them with the Kotlin compiler.

## Acceptance criteria

- [ ] `NotificationService.INSTANCE.register(...)` links to `NotificationService.register(Notifier)`.
- [ ] `NotificationsKt.format(...)` links to the top-level `format(...)`.

## Hierarchy

- **Parent:** [[FR-004-analyse-kotlin-by-name]]
- **Children:** none.
