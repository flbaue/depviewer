---
id: FR-162
type: functional-requirement
title: Analyse projects on TypeScript 7
status: draft
created: 2026-12-24
updated: 2026-12-24
sources: ["[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-009-typescript-extractor]]"]
priority: Should
lane: backbone
order:
goal: []
delivery:
delivery-checked:
---

# Analyse projects on TypeScript 7

## Rationale

TypeScript 7 is the current release (npm's `latest` was 7.1.2 on 2026-12-24), but the supported range ends before 7.0.0. Projects on it are analysed with the pinned 5.9.3, not with the version their build uses. The maintainer decided on 2026-12-24 to support TypeScript 7 before [[FR-161-use-only-the-project-s-typescript]] removes the pinned download.

## Requirement

The TypeScript extractor supports TypeScript 7 in addition to the versions it supports today, and analyses a project on TypeScript 7 with the project's own `typescript` ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]). What [[FR-063-map-typescript-and-javascript-declarations-to-model-elements]] and [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]] say holds for it too.

The delivery updates `docs/languages.md`, which says that TypeScript 7 has no JavaScript compiler API, and the recorded exception in [[QR-017-every-supported-toolchain-version-is-tested]].

## Acceptance criteria

- [ ] With TypeScript 7 in the project's `node_modules`, a scan uses it and records its version and `source: project`.
- [ ] `test/checks/typescript.py` passes on `test/fixture-ts/` with TypeScript 7 and with a version supported before.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> TypeScript 7 has a new JavaScript API (`typescript/sync`, `typescript/async`) that differs from the one the extractor uses. A short trial comes first and answers:
>
> 1. Does this API give the declarations, symbols and types the extractor needs?
> 2. Can one extractor serve both APIs, and which 7.x versions?
> 3. How much slower or faster is a scan?
>
> If the API is not enough, the maintainer decides again about [[FR-161-use-only-the-project-s-typescript]].
