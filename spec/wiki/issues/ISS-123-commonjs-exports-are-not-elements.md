---
id: ISS-123
type: issue
title: CommonJS exports are not elements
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

# CommonJS exports are not elements

**What's unresolved.** Should functions assigned to `exports` be elements?

**Affects.** [[BB-009-typescript-extractor]], [[FR-063-map-typescript-and-javascript-declarations-to-model-elements]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3, the main case twice. `exports.add = function () {}`, `module.exports.sub = () => 2` and `module.exports = { twice() {} }` give no element. Their bodies and the calls to them count for the file. In Express, `response.js` lists none of its `res.x = function` methods. Fields assigned as `this.items = []` are missing too, and their use counts as an access to the constructor. Rules on files and packages still work. The code is in `extractors/typescript/extract.mjs:162-191`.

**Options.**
1. Declare assignments to `exports.x`, `module.exports`, `X.prototype.y` and `this.x`. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
