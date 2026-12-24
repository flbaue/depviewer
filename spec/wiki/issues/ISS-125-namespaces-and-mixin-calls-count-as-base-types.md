---
id: ISS-125
type: issue
title: Namespaces and mixin calls count as base types
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]", "[[ISS-039-java-and-typescript-treat-type-arguments-as-base-types]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Namespaces and mixin calls count as base types

**What's unresolved.** Which names in an `extends` clause are base types?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[ISS-039-java-and-typescript-treat-type-arguments-as-base-types]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3.

- `class D extends ns.A` gives `extends` to the file of the namespace import, besides `A`.
- `class F extends mixin(A, config())` gives `extends` to `mixin`, `A` and `config()`.

[[ISS-039-java-and-typescript-treat-type-arguments-as-base-types]] settled type arguments only. The code is in `extractors/typescript/extract.mjs:274-281`.

**Options.**
1. Give `extends` only to the last name of the expression itself. The mixin and its arguments get `call` or `uses`. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
