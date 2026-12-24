---
id: ISS-141
type: issue
title: The count of module.exports depends on the TypeScript version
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

# The count of module.exports depends on the TypeScript version

**What's unresolved.** How often does `module.exports = Cart` use `Cart`?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. TypeScript 5.4 and later give 3 uses, 5.3 and earlier give 1. The same code therefore has different counts with different versions.

**Options.**
1. Count the assignment once. (Recommended.)
2. Accept it as a difference between toolchains, which the provenance shows.

**Resolution.** Open.
