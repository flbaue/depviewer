---
id: ISS-028
type: issue
title: Selectors cannot name npm scoped modules
status: resolved
created: 2026-12-21
updated: 2026-12-21
sources: []
related: ["[[FR-116-exclude-folders-from-a-scan]]", "[[FR-027-select-code-by-patterns]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-21
---

# Selectors cannot name npm scoped modules

**What's unresolved.** A selector cannot name a module whose name starts with `@`, such as the npm scoped package `@acme/core`. [[FR-027-select-code-by-patterns]] allows `@` only after a `type:` selector, as its `@kind` suffix, and the core rejects `module:@acme/core` with `"@" is only allowed after type: selectors`.

**Affects.** [[FR-027-select-code-by-patterns]], [[FR-116-exclude-folders-from-a-scan]] (its second acceptance criterion uses `module:@acme/core`), and every `match` or `query` selector for a module of a TypeScript monorepo ([[FR-012-link-the-modules-of-a-monorepo]]).

**Context / evidence.**
- [[FR-027-select-code-by-patterns]], line 31: "`type:` with optional `@kind`".
- `internal/arch/selector.go` rejects any `@` in the glob of a selector whose kind is not `type`.
- `module:*acme/core` selects `@acme/core` today, but also a module named `xacme/core`.
- Found while checking FR-116 in [PR 80](https://github.com/flbaue/depviewer/pull/80). Its check in `scripts/check/scan.sh` uses `module:*acme/core`.

**Options.**
1. Read `@` as a plain character in the glob of every selector kind except `type:` — recommended: no selector that parses today changes its meaning, and scoped modules get exact selectors.
2. Keep the grammar and document `module:*<scope>/<name>` as the way to select a scoped module — no code change, but the selector also matches other names.

**Resolution.** The maintainer chose option 1 on 2026-12-21, in the conversation that resolved this Issue: outside `type:`, `@` is a plain character in a selector's glob. No selector that parses today changes its meaning, and scoped npm modules get exact selectors. [[FR-027-select-code-by-patterns]] says so and has a criterion for it, and goes back to `review`, and its delivery claim is checked again.
