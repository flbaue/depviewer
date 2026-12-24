---
id: ISS-136
type: issue
title: TypeScript declarations that share a name become one node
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

# TypeScript declarations that share a name become one node

**What's unresolved.** How are declarations with the same name kept apart?

**Affects.** [[BB-009-typescript-extractor]], [[FR-063-map-typescript-and-javascript-declarations-to-model-elements]], [[CC-002-extractor-contract]], [[CC-009-fragment-format]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `const User` and `type User` (usual with zod), `interface Foo` and `const Foo`, and a static and an instance `make()` each share an id. The fragment repeats the id, although [[CC-002-extractor-contract]] requires unique ones. The core merges the nodes: for `User`, the kind comes from the first and the line from the last.

**Options.**
1. Merge type and value in the extractor, as TypeScript does, and give a static member its own id. (Recommended.)
2. Give each declaration its own id. Nothing is mixed, but a use of `User` has to choose one.

**Resolution.** Open.
