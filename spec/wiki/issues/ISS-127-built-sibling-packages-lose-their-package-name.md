---
id: ISS-127
type: issue
title: Built sibling packages lose their package name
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

# Built sibling packages lose their package name

**What's unresolved.** How are declarations outside `node_modules` and outside the scan named?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[FR-012-link-the-modules-of-a-monorepo]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `@m/app` imports `@m/core`, whose `types` point to `dist/index.d.ts`. The external is `(other)#Core`, because the real path of the link is not under `node_modules`. `docs/languages.md` says that such a package shows up as an external. Files left out with `--exclude` end in `(other)` too. The code is in `extractors/typescript/extract.mjs:240-252`.

**Options.**
1. Name the external after the package that owns the file. (Recommended.)
2. Map the built file to its source through `declarationMap` or `outDir`, and link the declaration. More exact, but it depends on the build settings.

**Resolution.** Open.
