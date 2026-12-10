---
id: DT-026
type: domain-term
title: Complete
status: draft
created: 2026-12-10
updated: 2026-12-10
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[DT-024-exact]]", "[[FR-119-count-errors-per-language-and-mark-incomplete-languages]]"]
tags: [domain-term]
aliases: [completeness, incomplete]
bounded-context: depviewer
agreed: false
stereotype:
parent: []
source-of-truth:
attributes: []
relationships: []
---

# Complete

**Definition.** A language's scan is complete when its toolchain reported no errors, so every reference could be resolved.

**In context.** The model counts errors per language, and the viewer marks a language with errors as incomplete ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]). Typical causes: a Dart package without `dart pub get`, a Java library missing from the classpath, a Go module that is not downloaded.

**Distinguish from.** [[DT-024-exact]]: exact says how references are resolved, complete says whether all of them were. A Dart scan without its package configuration is exact and incomplete.
