---
id: DT-024
type: domain-term
title: Exact
status: accepted
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-009-supported-languages]]", "[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[DT-026-complete]]", "[[ISS-033-how-should-checks-report-incomplete-go-coverage]]"]
tags: [domain-term]
aliases: [exactness, name-based]
bounded-context: depviewer
agreed: false
stereotype:
---

# Exact

**Definition.** Resolved by the language's compiler or type checker, as opposed to by name.

**In context.** Every language is exact. Kotlin was name-based before [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]. A violation carries `exact: false` when its source is name-based, today only in a model from before that change.

**Distinguish from.** [[DT-026-complete]]: an exact scan can still miss references to libraries that are not on the classpath.
