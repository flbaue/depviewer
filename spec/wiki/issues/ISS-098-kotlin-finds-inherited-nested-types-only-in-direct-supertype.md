---
id: ISS-098
type: issue
title: Kotlin finds inherited nested types only in direct supertypes
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-008-kotlin-scanner]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Kotlin finds inherited nested types only in direct supertypes

**What's unresolved.** How far up should the scanner search for a nested type?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. A nested type that a class inherits over two levels stays unresolved. `extractors/jvm/src/depviewer/KotlinTypes.java:217` searches only the direct supertypes.

**Options.**
1. Search all supertypes, with a guard against cycles. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Open.
