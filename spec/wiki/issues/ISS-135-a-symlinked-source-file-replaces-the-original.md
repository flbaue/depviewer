---
id: ISS-135
type: issue
title: A symlinked source file replaces the original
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

# A symlinked source file replaces the original

**What's unresolved.** Which path does a file with a symlink get?

**Affects.** [[BB-009-typescript-extractor]], [[FR-063-map-typescript-and-javascript-declarations-to-model-elements]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. With `link.ts` as a symlink to `h.ts`, the model has `link.ts` twice and no `h.ts`. All edges point to `link.ts`. `extractors/typescript/extract.mjs:99` keys files by their real path.

**Options.**
1. Keep one node, with the real path when it is part of the scan. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
