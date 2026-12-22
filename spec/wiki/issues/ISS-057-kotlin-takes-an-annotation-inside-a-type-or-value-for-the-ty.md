---
id: ISS-057
type: issue
title: Kotlin takes an annotation inside a type or value for the type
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

# Kotlin takes an annotation inside a type or value for the type

**What's unresolved.** Should the Kotlin scanner skip an annotation inside a type argument or parentheses when it looks for the type of a value?

**Affects.** [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[QR-004-no-dependency-is-invented]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** Found by the review of the fix for ISS-050. Scan this file:

```kotlin
package a
@Target(AnnotationTarget.TYPE, AnnotationTarget.EXPRESSION)
annotation class Ann(val v: String = "")
class Dep { val v = 1 }
class U(val d: List<@Ann Dep>) {
    val inner = (@Ann Dep())
    fun list() { d.first().v }
    fun value() { inner.v }
}
```

`U.list` and `U.value` link to `Ann.v`, not to `Dep.v`. `firstProjectType` skips annotations only at the start. Annotations of libraries are not affected.

**Options.**
1. Skip an annotation wherever `firstProjectType` meets one. Test both forms.
2. Accept it as a limit until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 1, with the next change to the Kotlin scanner. It is a small fix, but the form is rare.

**Resolution.** Open.
