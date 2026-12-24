---
id: ISS-126
type: issue
title: Some TypeScript externals get the wrong package or name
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

# Some TypeScript externals get the wrong package or name

**What's unresolved.** Which package and type name does an external of a type package get?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3.

| Code | External |
|---|---|
| `_.map` with `@types/lodash` | package `../index` |
| `Buffer`, `process.env` | `buffer.global`, `process.global` |
| `import fs from "node:fs"` | `node.node:fs` |
| `useState`, `Component` of React | both `react.React` |
| `bb` of `declare const aa, bb` | `aa` |

A rule on `ext:lodash.**` misses the first. The code is in `extractors/typescript/extract.mjs:255-272`.

**Options.**
1. Take the package from the file when a module name is relative. Look through `global` and exported namespaces, and use the name of the variable itself. Keys of externals (`XT:`) change ([[CON-006-persisted-view-keys-keep-their-meaning]]). (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
