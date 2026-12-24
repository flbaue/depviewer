---
id: ISS-117
type: issue
title: A tsconfig that only references other configs is read as empty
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

# A tsconfig that only references other configs is read as empty

**What's unresolved.** Which options apply to a module whose `tsconfig.json` has only `references`?

**Affects.** [[BB-009-typescript-extractor]], [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3, the main case twice. The templates of Vite use `{"files": [], "references": [{"path": "./tsconfig.app.json"}]}`, with `paths` and `lib` in `tsconfig.app.json`. With `import { store } from "@/store"`, the call `store()` gives no edge and one error. `tsc -p tsconfig.app.json` reports none. `extractors/typescript/extract.mjs:79-88` reads only the root config.

**Options.**
1. Read the referenced configs, assign each file to the config that includes it, and build one program per config. (Recommended.)
2. Use the options of the first referenced config for the whole module. Simpler, but wrong when the configs differ.

**Resolution.** Open.
