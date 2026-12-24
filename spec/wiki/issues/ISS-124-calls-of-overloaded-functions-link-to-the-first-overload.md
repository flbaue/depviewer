---
id: ISS-124
type: issue
title: Calls of overloaded functions link to the first overload
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Calls of overloaded functions link to the first overload

**What's unresolved.** Which node does a call of an overloaded function mean?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. With `over(a: string)`, `over(a: number)` and an implementation that calls `new B()`, the call `over(1)` links to `over(string)`. The implementation holds the outgoing edges and has no caller, so paths and cycles through overloads break. Constructors behave the same. The analysis is marked exact. The code is in `extractors/typescript/extract.mjs:368` and `extractors/typescript/extract.mjs:383`.

**Options.**
1. Resolve the call with `getResolvedSignature`, and make the overloads and their implementation one node. The keys of the merged nodes change ([[CON-006-persisted-view-keys-keep-their-meaning]]). (Recommended.)
2. Link every call to the implementation and keep the overloads as nodes. No key changes, but the overloads have no callers.

**Resolution.** Open.
