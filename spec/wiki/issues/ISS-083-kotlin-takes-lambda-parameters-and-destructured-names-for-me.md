---
id: ISS-083
type: issue
title: Kotlin takes lambda parameters and destructured names for members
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

# Kotlin takes lambda parameters and destructured names for members

**What's unresolved.** How should names without a declared type hide the members of a class?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice. In a class with the properties `order` and `repo`, each of these gives an `access` edge to the property:
- `orders.forEach { order -> ... }`
- `m.forEach { (repo, v) -> ... }`
- `val (order, repo) = zz()`
- `for ((order, repo) in x)`

The wrong binding can also hide the right edge: `repos.forEach { order -> order.save() }` has no edge to `Repo.save()`. The code is in `extractors/jvm/src/depviewer/KotlinScanner.java:325-334`.

**Options.**
1. Register these names as locals of unknown type. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
