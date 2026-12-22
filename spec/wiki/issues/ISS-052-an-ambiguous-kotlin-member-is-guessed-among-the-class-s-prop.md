---
id: ISS-052
type: issue
title: An ambiguous Kotlin member is guessed among the class's properties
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

# An ambiguous Kotlin member is guessed among the class's properties

**What's unresolved.** Should the Kotlin scanner still look at the property types of the class when a member matches several types the declaration uses?

**Affects.** [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[QR-004-no-dependency-is-invented]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** Found by comparing scans of Okio. Scan this file:

```kotlin
package a
class P { val size = 1 }
class Q { val size = 1 }
class R { val size = 1 }
class Amb(val r: R) {
    fun f(p: List<P>, q: List<Q>) { p.map { it.size }; q.first() }
}
```

`Amb.f` links to `R.size`, which it never uses. [[FR-061-resolve-kotlin-names-in-a-fixed-order]] gives no edge when `it.name` matches members of two used types. `unique` returns -1 both for no match and for several, so `guess` goes on to the property types. In Okio 3.9.1, `Options.buildTrieRecursive` links to `Options.size` this way.

**Options.**
1. Stop at an ambiguous match among the used types. Test it and compare a real project, as wrong dependencies disappear.
2. Accept it as a limit of analysis by name until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 1. The scan invents a dependency against its own rule.

**Resolution.** The maintainer chose option 1 on 2026-12-22. A member that matches several used types gives no edge, and the property types are not asked. The step `kotlin` of `scripts/check.sh` tests it.
