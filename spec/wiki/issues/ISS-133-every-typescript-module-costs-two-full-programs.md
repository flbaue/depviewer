---
id: ISS-133
type: issue
title: Every TypeScript module costs two full programs
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Every TypeScript module costs two full programs

**What's unresolved.** How long may a scan of many small packages take?

**Affects.** [[BB-009-typescript-extractor]], [[QR-003-the-check-takes-about-as-long-as-a-scan]], [[FR-012-link-the-modules-of-a-monorepo]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. 20 modules with one file each took 11.3 s and 60 took 26.7 s, while other work ran on the machine. That is about 0.4 s per module. `extractors/typescript/extract.mjs:396-419` parses the library files and the `node_modules` again for each one.

**Options.**
1. Share the parsed files between the programs with a caching compiler host. (Recommended.)
2. Accept it, because few projects have that many packages.

**Resolution.** Open.
