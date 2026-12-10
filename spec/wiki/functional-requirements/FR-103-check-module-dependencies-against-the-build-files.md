---
id: FR-103
type: functional-requirement
title: "Check module dependencies against the build files"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-051-chat-dependencies-between-maven-modules]]"]
related: ["[[FR-102-show-undeclared-and-unused-module-dependencies]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-100-compare-declared-and-used-module-dependencies]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: m9-build-and-speed
lane: backbone
order: 3
goal: []
delivery:
delivery-checked:
---

# Check module dependencies against the build files

## Rationale

Teams want CI to fail when code uses a module the build files do not allow.

## Requirement

A new rule kind in the architecture file reports module dependencies that are used but not declared, and optionally those declared but not used, as violations of `check`.

## Acceptance criteria

- [ ] In a Maven fixture where `app` uses `api` without declaring it, `check` with the rule reports one violation from `app` to `api` and exits 1.

## Hierarchy

- **Parent:** [[FR-100-compare-declared-and-used-module-dependencies]]
- **Children:** none.
