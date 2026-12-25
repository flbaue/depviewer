---
id: ISS-082
type: issue
title: Kotlin ignores the receiver of an extension function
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

# Kotlin ignores the receiver of an extension function

**What's unresolved.** Which members does a bare name see inside an extension or a lambda with a receiver?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice. `fun Order.a1() { cancel() }` has no edge to `Order.cancel()`. For an extension inside a class, `this.total()` is looked up in the class, not in the receiver. Members called in `x.apply { }`, `with(x) { }` or a lambda of type `Row.() -> Unit` are lost too. The code is in `extractors/jvm/src/depviewer/KotlinScanner.java:243` and `extractors/jvm/src/depviewer/KotlinDeclarations.java:317`.

**Options.**
1. Make the declared receiver type the innermost scope of an extension's body. Name the limit for lambdas in `docs/languages.md`, because their receiver needs type inference. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
