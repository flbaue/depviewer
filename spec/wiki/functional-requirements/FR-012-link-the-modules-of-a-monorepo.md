---
id: FR-012
type: functional-requirement
title: Link the modules of a monorepo
status: accepted
created: 2026-11-27
updated: 2026-12-10
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-020-github-issue-4-typescript-link-references-between-packages-of-a-monorepo]]", "[[SRC-027-github-issue-11-run-extractors-once-per-scan-typescript-monorepo-links]]"]
related: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[CC-002-extractor-contract]]", "[[CC-009-fragment-format]]", "[[SOL-002-each-language-is-analysed-by-its-own-toolchain]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-009-typescript-extractor]]"]
priority: Must
lane: backbone
order: 11
goal: []
delivery: implemented
delivery-checked: "2026-12-05T10:23:01Z"
---

# Link the modules of a monorepo

## Rationale

TypeScript ran once per module, so references between packages of a monorepo point to `node_modules` or externals ([[SRC-020-github-issue-4-typescript-link-references-between-packages-of-a-monorepo|issue #4]]).

## Requirement

Each extractor runs once per scan and chosen toolchain ([[FR-010-choose-the-toolchain-in-a-fixed-order]]) with all modules that use it and reports the module of every file, so references between modules of one ecosystem resolve to the real declarations.

## Acceptance criteria

- [ ] In a TypeScript monorepo fixture, an import of a sibling workspace package links to its declaration, not to an external.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
