---
id: DT-019
type: domain-term
title: Extractor
status: accepted
created: 2026-11-27
updated: 2026-12-11
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-011-spec-multi-language-architecture]]"]
related: ["[[ISS-019-architecture-and-term-pages-still-call-delivered-work-planne]]"]
tags: [domain-term]
aliases: []
bounded-context: depviewer
agreed: false
stereotype:
---

# Extractor

**Definition.** A separate process that analyses the languages of one ecosystem and prints one fragment, run once per scan and chosen toolchain.

**In context.** Today Java and Kotlin in the `jvm` extractor, TypeScript, Dart and Go ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]).

**Distinguish from.** The scanner core, which discovers, runs extractors, merges and writes, but analyses no language itself once [[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]] is done.
