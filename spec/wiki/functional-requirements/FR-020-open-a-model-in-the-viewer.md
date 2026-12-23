---
id: FR-020
type: functional-requirement
title: Open a model in the viewer
status: accepted
created: 2026-11-27
updated: 2026-12-23
sources: ["[[SRC-034-quick-start-guide]]", "[[SRC-008-usage-reference]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-013-explore-the-dependency-structure]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 7
goal: []
delivery: implemented
delivery-checked: "2026-12-23T16:41:51Z"
---

# Open a model in the viewer

## Rationale

A model written as JSON in CI should open without rescanning.

## Requirement

A viewer written by depviewer opens a `.json` model with *Open…*, by drag and drop, or with `?data=<url>` over HTTP. `?level=1` to `4` opens the tree at Packages, Files, Types or Members. [[FR-134-choose-view-depth-and-order-in-one-header]] adds `0` for Groups.

## Acceptance criteria

- [ ] Dropping `deps.json` on a viewer written by another scan shows the same tree as the HTML written by the same scan.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
