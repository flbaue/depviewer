---
id: ISS-078
type: issue
title: Kotlin types a variable by the first name of its initialiser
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

# Kotlin types a variable by the first name of its initialiser

**What's unresolved.** Which type does a variable get when its initialiser is more than a constructor call?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice.

```kotlin
class Conn { fun close() {}; fun name() = 1 }
object Factory { fun make(): Conn = Conn(); fun name() = 2 }
fun f() { val c = Factory.make(); c.close() }
fun g() { val c = Factory.make(); c.name() }
```

`f()` has no edge to `Conn.close()`. `g()` has a `call` edge to `Factory.name()`, which it never calls. A companion (`Db.connect()`) and a property behave the same. `Factory.make().close()` in one chain resolves correctly. [[FR-061-resolve-kotlin-names-in-a-fixed-order]] promises a type only for `val x = Type(...)`. The code is in `extractors/jvm/src/depviewer/KotlinScanner.java:331` and `extractors/jvm/src/depviewer/KotlinTypes.java:37`.

**Options.**
1. Take the type from the name only when the initialiser is exactly `Type(...)`. Otherwise take the type at the end of the call chain, which `refs` already computes, or none. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
