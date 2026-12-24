---
id: ISS-137
type: issue
title: A call on a union type links only to its first member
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

# A call on a union type links only to its first member

**What's unresolved.** Which declarations does `x.run()` mean when `x` is `A | B`?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. For `(x: A | B) => x.run()`, the model has an edge to `A.run()` and none to `B.run()`. `extractors/typescript/extract.mjs:368` takes one declaration.

**Options.**
1. Give an edge to the member of each type. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
