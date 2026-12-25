---
id: ISS-081
type: issue
title: Kotlin callable references without a receiver give no edge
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

# Kotlin callable references without a receiver give no edge

**What's unresolved.** How should `::Name` without a receiver resolve?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice. With `class Dto(val s: String)`, `l.map(::Dto)` gives no edge to `Dto`. `.map(::toDto)` and `.map(::privateFun)` give none either. This form is the usual way to map a list. `Dep::go` works. `extractors/jvm/src/depviewer/KotlinScanner.java:335-376` treats a name after `::` as the member of a receiver, even when there is none.

**Options.**
1. Resolve a name after `::` as a bare name when no receiver precedes it: a type gives `new`, a function gives `call`. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
