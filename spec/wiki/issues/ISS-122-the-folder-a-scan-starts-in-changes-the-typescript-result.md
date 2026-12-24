---
id: ISS-122
type: issue
title: The folder a scan starts in changes the TypeScript result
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

# The folder a scan starts in changes the TypeScript result

**What's unresolved.** Which `@types` folders does the extractor see?

**Affects.** [[BB-009-typescript-extractor]], [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]], [[FR-147-use-the-project-s-toolchain-on-every-scan]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `packages/app/node_modules/@types/tg` declares `describe`, and a test calls it. A scan from the root of the repository gives no edge and 1 error. A scan from `packages/app` gives the edge and no error. `extractors/typescript/extract.mjs:85` parses the config without its path, so TypeScript searches from the working directory. The default options at `extractors/typescript/extract.mjs:87` have the same gap.

**Options.**
1. Pass the path of the config. Without a config, use the folder of the module as the working directory. (Recommended.)
2. Set the working directory of the extractor per module. This needs one process per module.

**Resolution.** Open.
