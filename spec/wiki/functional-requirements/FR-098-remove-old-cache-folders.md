---
id: FR-098
type: functional-requirement
title: "Remove old cache folders"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-095-keep-the-scan-loop-short]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: unscheduled
lane: backbone
order: 3
goal: []
delivery:
delivery-checked:
---

# Remove old cache folders

## Rationale

Each release unpacks into its own cache folder, and old ones stay until removed by hand (`docs/usage.md`).

## Requirement

The release binary removes cache folders of other releases that it unpacked.

## Acceptance criteria

- [ ] After a run of a new release, the folder of the previous release is gone and the new one stays.

## Hierarchy

- **Parent:** [[FR-095-keep-the-scan-loop-short]]
- **Children:** none.
