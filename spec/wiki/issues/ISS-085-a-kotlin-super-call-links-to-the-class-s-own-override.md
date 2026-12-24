---
id: ISS-085
type: issue
title: A Kotlin super call links to the class's own override
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-008-kotlin-scanner]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A Kotlin super call links to the class's own override

**What's unresolved.** Where should the scanner look up a member after `super.`?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice.

```kotlin
open class Par { open fun other() {} }
class Chi : Par() { override fun other() {}; fun z() { super.other() } }
```

`z()` has a `call` edge to `Chi.other()` instead of `Par.other()`. An override that calls `super.hook()` has no edge, because the target is itself. `extractors/jvm/src/depviewer/KotlinScanner.java:318` gives `super` the type of `this`.

**Options.**
1. Look up members after `super.` only in the supertypes. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Open.
