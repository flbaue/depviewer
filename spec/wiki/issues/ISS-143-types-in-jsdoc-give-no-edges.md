---
id: ISS-143
type: issue
title: Types in JSDoc give no edges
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

# Types in JSDoc give no edges

**What's unresolved.** Do JSDoc types in JavaScript count as dependencies?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `@param {import("./cls").Cls} x` in a `.js` file gives no edge to `Cls`. In projects that check JavaScript, JSDoc is the only place for types.

**Options.**
1. Give `uses` edges for JSDoc types in JavaScript files. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
