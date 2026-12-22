---
id: ISS-049
type: issue
title: An ambiguous Kotlin call drops guessed links after it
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

# An ambiguous Kotlin call drops guessed links after it

**What's unresolved.** How much should one ambiguous call stop the Kotlin scanner from guessing in the rest of the same declaration?

**Affects.** [[FR-131-keep-classes-with-the-same-name-in-different-source-sets]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** Found by the last review of FR-131. `debug` and `release` each declare `fun logger()`, one returning `Logdebug` and the other `Logrelease`. `Repo.all()` returns `List<Item>`. In `main`:

```kotlin
class M(val r: Repo) {
    fun m() { logger().log()
        r.all().first().save() }
    fun n() { r.all().first().save() }
}
```

`n` links to `Item.save()` and `m` does not. The type of `first()` is unknown, so the scanner takes the only used type with a member `save`. After `logger()` it no longer guesses, as the call could belong to a type it does not know. This leaves a dependency out and invents none ([[QR-004-no-dependency-is-invented]]). It needs source sets with copies.

**Options.**
1. Remember the types the copies return, and stop guessing only for a member one of them has. Test a member both have, one has, and none has.
2. Accept it as a limit of analysis by name until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 1, with low priority.

**Resolution.** Open.
