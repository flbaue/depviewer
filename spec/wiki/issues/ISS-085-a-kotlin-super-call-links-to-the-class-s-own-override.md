---
id: ISS-085
type: issue
title: A Kotlin super call links to the class's own override
status: resolved
created: 2026-12-24
updated: 2026-12-25
sources: []
related: ["[[BB-008-kotlin-scanner]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-25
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

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
