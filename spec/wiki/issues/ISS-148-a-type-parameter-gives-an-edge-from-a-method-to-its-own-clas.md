---
id: ISS-148
type: issue
title: A type parameter gives an edge from a method to its own class
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A type parameter gives an edge from a method to its own class

**What's unresolved.** Does the use of a class's type parameter count?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. In `class G<T> { get(x: T) {} }`, the method has a `uses` edge to `G`. The code names no class there. Go gives no edge for a type parameter ([[FR-112-derive-go-dependencies-from-the-type-checker]]).

**Options.**
1. Give no edge. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
