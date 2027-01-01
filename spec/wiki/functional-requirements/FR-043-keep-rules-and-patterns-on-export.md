---
id: FR-043
type: functional-requirement
title: Keep rules and patterns on export
status: deprecated
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-050-chat-strategic-product-review]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[FR-087-edit-patterns-in-the-viewer]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-040-show-rule-violations-in-the-viewer]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 3
goal: []
delivery: removed
delivery-checked: "2027-01-01T06:16:39+00:00"
---

# Keep rules and patterns on export

> Replaced by [[FR-156-make-the-viewer-read-only]]. In [[DT-032-edit-mode]] *Export views* writes the draft, and [[FR-153-save-the-draft-to-the-architecture-file]] keeps every field it does not edit.

## Rationale

The viewer edits groups, manual assignments and patterns ([[FR-087-edit-patterns-in-the-viewer]]), but must not lose what it cannot edit.

## Requirement

*Export views* writes `rules` and `version` back unchanged, and `match` unless the user edited it, and leaves out what the scanner resolved ([[FR-041-show-pattern-assignments-as-by-pattern]]).

## Acceptance criteria

- [ ] Exporting the fixture's architecture file without changes gives the same `match` and `rules`.

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
