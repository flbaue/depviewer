---
id: FR-072
type: functional-requirement
title: "Scan with the Go core"
status: draft
created: 2026-11-28
updated: 2026-11-28
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
release: unscheduled
lane: backbone
order: 16
goal: []
delivery:
delivery-checked:
---

# Scan with the Go core

## Rationale

Slice 1 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]: scanning is most of the core and what every other command builds on.

## Requirement

The Go core discovers modules ([[FR-002-find-modules-by-their-build-markers]]), chooses toolchains ([[FR-010-choose-the-toolchain-in-a-fixed-order]]), runs the extractors over the contract ([[CC-002-extractor-contract]]), merges their fragments and writes the model or the viewer ([[FR-009-write-the-viewer-or-the-model]]). It accepts the scan options of the Java core and prints the same messages.

## Acceptance criteria

- [ ] On each project of the parity check, `-o x.json` gives the same JSON from both cores, ignoring `generated` and `analysis`.
- [ ] `-o x.html` gives the same HTML from both cores apart from `generated` and `analysis`.
- [ ] The toolchain cases of `scripts/check.sh` (broken `DEPVIEWER_JAVA`, broken `java` on the `PATH`, failing jvm extractor) give the same messages and exit codes from both cores.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
