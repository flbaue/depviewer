---
id: ISS-120
type: issue
title: Declaration files of a project are never loaded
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

# Declaration files of a project are never loaded

**What's unresolved.** Should the extractor read the project's own `.d.ts` files?

**Affects.** [[BB-009-typescript-extractor]], [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `src/globals.d.ts` declares `declare const api: import("./api").Api` and `declare module "*.svg"`. A file that calls `api.run()` gets no edge, and the scan counts 3 errors where `tsc -p .` reports none. `extractors/typescript/extract.mjs:402` passes only the scanned files, and discovery drops `.d.ts`.

**Options.**
1. Load the `.d.ts` files that the config includes, without adding them to the model. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
