---
id: FR-087
type: functional-requirement
title: "Edit patterns in the viewer"
status: draft
created: 2026-12-06
updated: 2027-01-01
sources: ["[[SRC-050-chat-strategic-product-review]]", "[[SRC-069-chat-edit-patterns-in-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[CON-005-selectors-are-resolved-only-in-the-scanner-core]]", "[[FR-024-share-views-as-a-file]]", "[[FR-043-keep-rules-and-patterns-on-export]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-084-start-and-maintain-the-architecture-file-easily]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Could
lane: backbone
order: 3
goal: []
delivery: implemented
delivery-checked: "2027-01-01T06:16:39+00:00"
---

# Edit patterns in the viewer

## Rationale

Patterns place whole packages at once, but a wrong one is hard to see in JSON.

## Requirement

- In [[DT-032-edit-mode]] the details of a group have a field with its patterns, one per line. They go into the [[DT-033-draft]]. A line that is no selector is named and stays out of it.
- The core resolves the patterns at once, as [[CON-005-selectors-are-resolved-only-in-the-scanner-core]] requires, and the tree shows the result ([[FR-151-group-code-on-a-draft]]).
- The viewer shows the patterns as text ([[FR-156-make-the-viewer-read-only]]).

Until [[FR-156-make-the-viewer-read-only]] the viewer stored edited patterns in the browser and named what differed from the file. What the file changed meanwhile is now in the lists of [[FR-153-save-the-draft-to-the-architecture-file]] and [[FR-158-review-changes-to-the-architecture-one-by-one]].

## Acceptance criteria

- [ ] A pattern added in edit mode places the elements it selects in that group, also in a scan after the save.
- [ ] A line `packages:com.example` is named as wrong, and neither the draft nor an export holds it.

## Hierarchy

- **Parent:** [[FR-084-start-and-maintain-the-architecture-file-easily]]
- **Children:** none.
