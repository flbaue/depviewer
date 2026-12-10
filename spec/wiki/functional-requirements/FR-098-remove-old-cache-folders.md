---
id: FR-098
type: functional-requirement
title: "Remove old cache folders"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-076-build-release-binaries-for-six-platforms]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-076-build-release-binaries-for-six-platforms]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: m9-build-and-speed
lane: backbone
order: 1
goal: []
delivery:
delivery-checked:
---

# Remove old cache folders

## Rationale

Each release unpacks into its own cache folder, and old ones stay until removed by hand (`docs/usage.md`).

## Requirement

The release binary removes the cache folders of other releases that no run has used for 30 days. Each run marks its folder as used.

## Acceptance criteria

- [ ] After a run of a new release, a folder of another release unused for 30 days is gone, and one used yesterday stays.

## Hierarchy

- **Parent:** [[FR-076-build-release-binaries-for-six-platforms]]
- **Children:** none.
