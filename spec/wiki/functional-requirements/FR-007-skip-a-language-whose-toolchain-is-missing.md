---
id: FR-007
type: functional-requirement
title: Skip a language whose toolchain is missing
status: accepted
created: 2026-11-27
updated: 2026-12-10
sources: ["[[SRC-011-spec-multi-language-architecture]]", "[[SRC-008-usage-reference]]"]
related: ["[[CC-009-fragment-format]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Must
lane: backbone
order: 6
goal: []
delivery: implemented
delivery-checked: "2026-12-10T18:33:02Z"
---

# Skip a language whose toolchain is missing

## Rationale

A missing Node or Dart must not stop a Java user ([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]).

## Requirement

When the toolchain of a language is not found, its modules are skipped with a note on stderr and the remaining languages are still scanned. It is never a scan failure, except for Java and Kotlin: when no JDK can run their extractor, or it fails, the scan stops with an error and writes no model, and `check` exits 2 ([[CC-002-extractor-contract]]). A scan or check without them would look clean.

## Acceptance criteria

- [ ] Without `node` on the `PATH`, a repository with a Java and a TypeScript module produces a model with the Java module and a note about TypeScript.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
