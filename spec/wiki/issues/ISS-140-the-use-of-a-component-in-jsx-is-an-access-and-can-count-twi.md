---
id: ISS-140
type: issue
title: The use of a component in JSX is an access and can count twice
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]"]
tags: [issue]
severity: minor
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The use of a component in JSX is an access and can count twice

**What's unresolved.** Which edge kind does `<Foo/>` give?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `<Foo/>` gives an `access` edge to the component. `<Foo></Foo>` gives it with the count 2. A rule or query on `call` misses components.

**Options.**
1. Give one `call` edge per element. (Recommended.)
2. Keep `access`, count it once and document it.

**Resolution.** Open.
