---
id: FR-003
type: functional-requirement
title: Analyse Java with the JDK compiler
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-009-supported-languages]]", "[[SRC-004-guide-for-ai-coding-agents]]"]
related: ["[[ISS-038-java-omits-the-types-named-in-a-permits-clause]]", "[[ISS-039-java-and-typescript-treat-type-arguments-as-base-types]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-007-java-scanner]]"]
priority: Must
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Analyse Java with the JDK compiler

## Rationale

Java is the main language and the JDK is always there, so Java can be exact at no extra cost.

## Requirement

Java sources are parsed and attributed with javac's Trees API, so overloads, inherited members and static imports resolve the way javac sees them. Library types resolve when their jars are on the classpath ([[FR-008-resolve-library-types-from-the-classpath]]). Without them the scan still works and unresolved references are listed as unresolved externals.

Only the base type itself is `extends` or `implements`. A type argument of it, such as `Payload` in `extends Box<Payload>`, is `uses`. Each type a `permits` clause names is `uses` too. As the permitted type extends the sealed one, a sealed type and its subtypes in other files form a cycle at type and file level.

## Acceptance criteria

- [ ] `test/checks/jvm.py` passes on `test/fixture/`.
- [ ] A call to an overloaded method links to the overload javac selects.
- [ ] `class Child extends Box<Payload>` gives `extends` to `Box` and `uses` to `Payload`.
- [ ] `sealed interface S permits A` gives `uses` from `S` to `A`. Without the clause there is no such edge.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
