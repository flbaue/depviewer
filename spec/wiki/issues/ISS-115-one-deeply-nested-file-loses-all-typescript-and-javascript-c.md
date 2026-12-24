---
id: ISS-115
type: issue
title: One deeply nested file loses all TypeScript and JavaScript code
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

# One deeply nested file loses all TypeScript and JavaScript code

**What's unresolved.** How should the extractor treat a file it cannot walk?

**Affects.** [[BB-009-typescript-extractor]], [[CC-002-extractor-contract]], [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]], [[FR-119-count-errors-per-language-and-mark-incomplete-languages]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3, the main case twice. Two modules are scanned. One holds `export const big = "x" + "x" + ...` with 3,000 terms. The extractor ends with `RangeError: Maximum call stack size exceeded`. The scan skips both modules and exits 0. 1,500 terms pass, 2,000 fail, and `tsc` compiles 20,000. A chain of 1,000 `.then(1)` calls fails too, inside TypeScript itself. `visitRefs` (`extractors/typescript/extract.mjs:349-355`) is recursive, and nothing catches an error per file (`extractors/typescript/extract.mjs:409-418`). `extractors/AGENTS.md` says that one bad file never stops an extractor.

**Options.**
1. Walk the tree with an explicit stack. Catch errors per file and per module, and count them. (Recommended.)
2. Only catch the errors. The healthy files stay in the model, but the deep file is lost although `tsc` can read it.

**Resolution.** Open.
