---
id: FR-102
type: functional-requirement
title: "Show undeclared and unused module dependencies"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-051-chat-dependencies-between-maven-modules]]"]
related: ["[[FR-103-check-module-dependencies-against-the-build-files]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-100-compare-declared-and-used-module-dependencies]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Could
release: m9-build-and-speed
lane: backbone
order: 2
goal: []
delivery:
delivery-checked:
---

# Show undeclared and unused module dependencies

## Rationale

A user should see at module level where the code and the build files disagree.

## Requirement

The viewer marks a module dependency the code uses but the build file does not declare, and one the build file declares but the code does not use.

## Acceptance criteria

- [ ] In a Maven fixture where `app` uses `api` without declaring it, the arc from `app` to `api` is marked as undeclared.

## Hierarchy

- **Parent:** [[FR-100-compare-declared-and-used-module-dependencies]]
- **Children:** none.
