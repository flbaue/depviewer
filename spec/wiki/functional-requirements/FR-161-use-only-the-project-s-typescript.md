---
id: FR-161
type: functional-requirement
title: Use only the project's TypeScript
status: draft
created: 2026-12-24
updated: 2026-12-24
sources: []
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-009-typescript-extractor]]"]
priority: Should
lane: backbone
order:
goal: []
delivery:
delivery-checked:
---

# Use only the project's TypeScript

## Rationale

A scan uses the project's toolchain ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]). TypeScript is the only language with a downloaded fallback ([[FR-010-choose-the-toolchain-in-a-fixed-order]]). With it, a project on an unsupported version is analysed with another version than its build uses. The maintainer decided on 2026-12-24 to drop the download.

## Requirement

For TypeScript and JavaScript a scan tries the override `DEPVIEWER_TYPESCRIPT`, the project's own `typescript` and the `tsc` on the `PATH`, in this order. depviewer downloads no TypeScript.

Without a supported version the language is skipped with the cause `toolchain-missing` ([[FR-148-say-how-to-complete-a-scan]]). The message names each unsupported version it found and the supported range. It suggests to install the project's packages, or a supported `typescript` with its version, such as `typescript@6`, where the project has none, or to set `DEPVIEWER_TYPESCRIPT`.

The user docs and the release notes name the projects that scan with the download today and then need a supported TypeScript:

- projects on a version outside the range, such as TypeScript 4 or 7
- projects scanned before their packages are installed, as in a CI job without that step
- JavaScript projects without TypeScript

The delivery of this requirement updates the pages that describe the fallback: [[FR-010-choose-the-toolchain-in-a-fixed-order]], [[FR-011-record-the-provenance-of-every-language-and-module]] (the source `pinned`, which Kotlin records until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]), [[FR-072-scan-with-the-go-core]], [[FR-076-build-release-binaries-for-six-platforms]], [[CON-003-no-network-access-during-a-scan]], [[CON-010-extractors-pin-their-dependencies]], [[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]], [[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]], [[EIF-003-node-js-with-the-typescript-compiler]], [[EIF-006-package-registries]], [[DN-001-developer-machine]], [[DN-003-node-js-process]], [[DN-007-depviewer-process]], [[DT-022-toolchain]], [[SOL-002-each-language-is-analysed-by-its-own-toolchain]] and [[SOL-003-zero-setup-and-small-enough-to-inspect]].

## Acceptance criteria

- [ ] Without TypeScript in the project and on the `PATH`, a scan of a TypeScript project starts no `npm`, skips the language with `toolchain-missing` and still scans the other languages.
- [ ] With only an unsupported TypeScript in the project, the scan names its version and the supported range, and skips the language.
- [ ] With a supported `tsc` on the `PATH` and none in the project, the scan uses it and records `source: path`.
- [ ] No model has a TypeScript toolchain with `source: pinned`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> Must depviewer support TypeScript 7 before the download goes? On 2026-12-24 npm's `latest` is 7.1.2 and the supported range ends before 7.0.0. Projects on TypeScript 7 are analysed with the pinned 5.9.3 today and would be skipped. TypeScript 7 has a new JavaScript API (`typescript/sync`, `typescript/async`) that differs from the one the extractor uses. A trial has to show whether it is enough. Recommended: support TypeScript 7 first.
