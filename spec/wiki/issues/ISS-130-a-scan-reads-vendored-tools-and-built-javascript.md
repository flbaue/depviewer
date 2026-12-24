---
id: ISS-130
type: issue
title: A scan reads vendored tools and built JavaScript
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-016-go-scanner-core]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A scan reads vendored tools and built JavaScript

**What's unresolved.** Which JavaScript files are not the project's own sources?

**Affects.** [[BB-016-go-scanner-core]], [[FR-063-map-typescript-and-javascript-declarations-to-model-elements]], [[FR-116-exclude-folders-from-a-scan]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f`. A project with one source file and Yarn's `.yarn/releases/yarn-4.cjs` (3.7 MB) gives 14,188 dependencies and 1,011 errors in 10.9 s. `.pnp.cjs` is scanned too, and so is build output in `lib/` when the config has `"outDir": "lib"`.

**Options.**
1. Skip `.yarn`, `.pnp.*` and the `outDir` of the config. (Recommended.)
2. Leave it to `--exclude` and name these folders in `docs/usage.md`.

**Resolution.** Open.
