---
id: ISS-089
type: issue
title: Some Kotlin declaration forms lose their body or name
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

# Some Kotlin declaration forms lose their body or name

**What's unresolved.** Which declaration forms must the parser read in full?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-060-map-kotlin-declarations-to-model-elements]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21.

| Input | Result | `extractors/jvm/src/depviewer/KotlinDeclarations.java` |
|---|---|---|
| `class Handler : (Dep) -> Unit { override fun invoke... }` | all members are lost | 203-219 |
| `companion object` without a body, then `private val x` | an object named `private` | 177 |
| `val List<Dep>.third: Dep`, `val <T> List<T>.second` | one shared node named `List` | 332 |
| `fun (() -> Unit).fifth()` | a method named `fun(?)` | 290-296 |
| `context(c: Ctx) fun f() { c.log() }` | no dependency on `Ctx` | 164-166 |

**Options.**
1. Read receivers and supertypes with a type parser, end a nameless companion at the next modifier, and parse `context(...)`. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. One result was right before too: the Kotlin compiler also names a companion object `private` when the next line starts with that word. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
