---
id: ISS-053
type: issue
title: Kotlin loses calls to an extension imported under another name
status: resolved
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
resolved: 2026-12-22
---

# Kotlin loses calls to an extension imported under another name

**What's unresolved.** Should a call to an extension function through its import alias link to it?

**Affects.** [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** Found while fixing [[ISS-048-kotlin-loses-calls-to-an-extension-on-a-type-alias]]. `Foo.kt` in package `a` declares `class Foo` and `fun Foo.ext()`. Scan this file beside it:

```kotlin
package b
import a.Foo
import a.ext as renamed
class O { fun o(f: Foo) { f.renamed() } }
```

`O.o` has no edge to `ext`, and the scan reports no error. A member is looked up by the name in the call only. An extension on an alias of a library class already links through such an import.

**Options.**
1. Look up the imported name when the receiver's type has no member with the name in the call. Test a function, a property and a member of the same name.
2. Document the gap and leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 1, with low priority.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-061-resolve-kotlin-names-in-a-fixed-order]] states it, and the step `kotlin` of `scripts/check.sh` tests it.
