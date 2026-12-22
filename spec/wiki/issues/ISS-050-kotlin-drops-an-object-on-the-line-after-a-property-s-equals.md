---
id: ISS-050
type: issue
title: Kotlin drops an object on the line after a property's equals sign
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]", "[[ISS-056-kotlin-drops-an-object-on-the-line-after-an-operator-or-else]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Kotlin drops an object on the line after a property's equals sign

**What's unresolved.** How should the Kotlin scanner read an initialiser that starts with `object` on the line after the `=`?

**Affects.** [[FR-060-map-kotlin-declarations-to-model-elements]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** Found while fixing [[ISS-047-kotlin-drops-the-declaration-after-a-property-without-an-ini]]. Scan this file:

```kotlin
package a
class Dep
interface Face { fun x(): Dep }
class NextLine {
    val h: Any =
        object : Face { override fun x() = Dep() }
    val same: Any = object : Face { override fun x() = Dep() }
}
```

`NextLine.same` depends on `Face` and `Dep`, `NextLine.h` on neither. The scan reports no error. `declareProp` passes the position of the `=` to `declEnd`, which then takes `object` on the next line for a new declaration. `declareFun` passes the token after the `=` and has no such gap.

**Options.**
1. Pass the token after the `=`, as `declareFun` does. Test `object`, `fun` and a `by` delegate on the next line. Models of Kotlin projects gain dependencies.
2. Document the gap and leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 1. It is a small fix of specified behaviour.

**Resolution.** The maintainer chose option 1 on 2026-12-22. What follows a `=` or `by` on the next line is the value of the property, also after annotations. This holds for the `=` of an accessor, too. The step `kotlin` of `scripts/check.sh` tests each form. Values after other operators stay open in [[ISS-056-kotlin-drops-an-object-on-the-line-after-an-operator-or-else]].
