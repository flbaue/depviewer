---
id: ISS-054
type: issue
title: Kotlin reads a nested library class as its outer class
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Kotlin reads a nested library class as its outer class

**What's unresolved.** Should a type such as `Map.Entry` count as the nested class it names?

**Affects.** [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** Found while fixing [[ISS-048-kotlin-loses-calls-to-an-extension-on-a-type-alias]]. The scanner stops at the outer class of a library type written as `Outer.Inner`. An extension on an alias of the nested class then counts as one on the outer class:

```kotlin
// package a
typealias Ent = Map.Entry<String, String>
fun Ent.isEmpty() = false
// package b
import a.isEmpty
class U { fun m(x: Map<String, String>) { x.isEmpty() } }
```

`U.m` gets an edge to the extension, but it calls `Map.isEmpty`. Before the fix of ISS-048 no call linked to such an extension.

**Options.**
1. Read `Outer.Inner` of a library class as the external type `Outer.Inner`, in declared types and in aliases alike. Models then name more external types.
2. Document the gap and leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 1, with low priority.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-061-resolve-kotlin-names-in-a-fixed-order]] states it, and the step `kotlin` of `scripts/check.sh` tests it. The severity is raised to major, because calls on a `Map` linked to extensions on `Map.Entry`, a dependency that is not there. A name in capitals only counts as a constant of the class. An enum constant in another spelling is still read as a nested class.
