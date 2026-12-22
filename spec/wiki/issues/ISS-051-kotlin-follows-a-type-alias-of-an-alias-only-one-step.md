---
id: ISS-051
type: issue
title: Kotlin follows a type alias of an alias only one step
status: open
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Kotlin follows a type alias of an alias only one step

**What's unresolved.** Should a member called on an alias of an alias link to the class at the end of the chain?

**Affects.** [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** Found while fixing [[ISS-048-kotlin-loses-calls-to-an-extension-on-a-type-alias]]. Scan this file:

```kotlin
package a
class Foo { fun own() { } }
typealias Bar = Foo
typealias Baz = Bar
class Chain {
    fun c(z: Baz) { z.own() }
    fun d(z: Bar) { z.own() }
}
```

`Chain.d` links to `Foo.own`, `Chain.c` does not. The scan reports no error. `aliasTarget` replaces an alias by its target once.

**Options.**
1. Follow the aliases to the end and stop at a cycle. Test a chain that ends in a project class, one that ends in a library class and a cycle.
2. Document the gap and leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 1, with low priority.

**Resolution.** Open.
