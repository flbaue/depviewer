---
id: ISS-055
type: issue
title: Kotlin reads the type arguments of an alias only roughly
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

# Kotlin reads the type arguments of an alias only roughly

**What's unresolved.** How exactly should the scanner tell whether an alias names a library class or a library type of a project type?

**Affects.** [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** Found while fixing [[ISS-048-kotlin-loses-calls-to-an-extension-on-a-type-alias]]. An import of an extension on an alias counts for calls on the library class only when no type argument of the alias is a project type. With `class User` and `typealias Box<T> = List<T>` in package `a`, four forms go wrong:

1. The generic alias does not use its parameter. After `typealias Id<T> = String` and `typealias UserId = Id<User>`, a call to an extension on `UserId` with a `String` gets no edge, although `UserId` is `String`.
2. The argument stands on the receiver. An extension declared as `fun Box<User>.last()` also links from a `List<String>` when it is imported.
3. The argument is named with its package. An extension on `typealias Users = List<a.User>` also links from a `List<String>` when it is imported.
4. The extension is on an alias of a generic alias. After `typealias Users = Box<User>`, an extension on `Users` also links from a value declared as `Box<String>`, without an import.

None of them changes the models of Okio, Arrow or Kotest. Before the fix of ISS-048 no call linked to such an extension.

**Options.**
1. Substitute the arguments of each alias and compare the full type. This needs a representation of generic types, which the scanner does not have.
2. Fix forms 2 to 4 one by one: read the receiver's own arguments, read names with a package, and stop at an alias with a project type as argument.
3. Document the gap and leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 3, because the forms are rare.

**Resolution.** The maintainer chose option 2 on 2026-12-22, when they accepted the recommendations on all open Issues. Forms 2 to 4 are fixed, and the step `kotlin` of `scripts/check.sh` tests them. Form 1 stays a limit, which [[FR-061-resolve-kotlin-names-in-a-fixed-order]] states, until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].
