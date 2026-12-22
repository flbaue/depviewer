---
id: ISS-056
type: issue
title: Kotlin drops an object on the line after an operator or else
status: wontfix
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]", "[[ISS-050-kotlin-drops-an-object-on-the-line-after-a-property-s-equals]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Kotlin drops an object on the line after an operator or else

**What's unresolved.** Should the Kotlin scanner read an `object` or `fun` on a new line as a value when the line before ends in an operator, a condition or `else`?

**Affects.** [[FR-060-map-kotlin-declarations-to-model-elements]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** Found by the review of the fix for [[ISS-050-kotlin-drops-an-object-on-the-line-after-a-property-s-equals]]. Scan this file:

```kotlin
package a
class Dep
interface Face { fun x(): Dep }
class Next(val n: Int) {
    val elvis: Any = System.getenv("x") ?:
        object : Face { override fun x() = Dep() }
    val either: Any = if (n == 1)
        object : Face { override fun x() = Dep() }
    else
        object : Face { override fun x() = Dep() }
}
```

Neither property depends on `Face` or `Dep`. The scan reports no error. `declEnd` takes only what follows a `=` for a value. No such property was found in Okio, Arrow core, Arrow optics or Kotest assertions.

**Options.**
1. Treat a token after a binary operator, `else`, or the condition of an `if` as a value, too. Test each form.
2. Accept it as a limit until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 2. The form is rare, and each operator needs a rule of its own.

**Resolution.** The maintainer accepted this on 2026-12-22 as a limit of analysis by name (option 2) until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]. [[FR-060-map-kotlin-declarations-to-model-elements]] and `docs/languages.md` state it.
