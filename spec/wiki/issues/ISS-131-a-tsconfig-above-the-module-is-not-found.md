---
id: ISS-131
type: issue
title: A tsconfig above the module is not found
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

# A tsconfig above the module is not found

**What's unresolved.** Where does the extractor look for the `tsconfig.json` of a module?

**Affects.** [[BB-009-typescript-extractor]], [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `apps/app` has a `package.json` and no `tsconfig.json`. The config at the root has `paths`. The import of `@lib/l` is lost with 1 error. Editors use the nearest config above a file.

**Options.**
1. Search the parent folders up to the scanned folder. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
