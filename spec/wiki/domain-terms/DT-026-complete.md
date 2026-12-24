---
id: DT-026
type: domain-term
title: Complete
status: draft
created: 2026-12-10
updated: 2026-12-24
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]", "[[SRC-067-chat-gaps-in-a-scan]]"]
related: ["[[DT-024-exact]]", "[[FR-119-count-errors-per-language-and-mark-incomplete-languages]]", "[[FR-145-report-the-gaps-of-a-scan-in-check]]", "[[FR-148-say-how-to-complete-a-scan]]"]
tags: [domain-term]
aliases: [completeness, incomplete]
bounded-context: depviewer
agreed: false
stereotype:
---

# Complete

**Definition.** A language's scan is complete when its toolchain reported no errors, so every reference could be resolved. A scan is complete when none of its inputs was skipped and each of its languages is complete ([[FR-145-report-the-gaps-of-a-scan-in-check]]).

**In context.** The model counts errors per language, and the viewer marks a language with errors as incomplete ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]). Typical causes: a Dart package without `dart pub get`, a Java library missing from the classpath, a Go module that is not downloaded. depviewer names the cause and what to try ([[FR-148-say-how-to-complete-a-scan]]).

**Distinguish from.** [[DT-024-exact]]: exact says how references are resolved, complete says whether all of them were. A Dart scan without its package configuration is exact and incomplete.
