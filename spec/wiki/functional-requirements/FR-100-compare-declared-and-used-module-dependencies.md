---
id: FR-100
type: functional-requirement
title: "Compare declared and used module dependencies"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-051-chat-dependencies-between-maven-modules]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: feature
parent: []
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Could
release: m9-build-and-speed
lane: backbone
order: 19
goal: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]"]
delivery:
delivery-checked:
---

# Compare declared and used module dependencies

## Rationale

Build files declare which modules may use which. depviewer ignores them, so it neither shows where the code and the build files differ nor flags code that the build tool would not compile.

## Requirement

depviewer reads the declared module dependencies, shows where they differ from the used ones and can check them.

## Hierarchy

- **Parent:** none.
- **Children:** see `parent:` backlinks.
