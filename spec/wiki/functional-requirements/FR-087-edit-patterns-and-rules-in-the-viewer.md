---
id: FR-087
type: functional-requirement
title: "Edit patterns and rules in the viewer"
status: draft
created: 2026-12-06
updated: 2026-12-22
sources: ["[[SRC-050-chat-strategic-product-review]]"]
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
delivery:
delivery-checked:
---

# Edit patterns and rules in the viewer

## Rationale

Views made by drag and drop and `match`/`rules` in the file are two worlds. Views stored in the browser win over the file, so a changed file needs a deleted view to show.

## Requirement

The viewer edits the patterns and rules of a group and exports them as an architecture file. The core resolves the patterns at the next scan, as [[CON-005-selectors-are-resolved-only-in-the-scanner-core]] requires. The viewer makes clear when the file and the browser's copy differ. This changes what [[FR-024-share-views-as-a-file]] and [[FR-043-keep-rules-and-patterns-on-export]] allow today.

## Acceptance criteria

- [ ] A pattern added in the viewer, exported and scanned with `--views`, places the elements it selects in that group.

## Hierarchy

- **Parent:** [[FR-084-start-and-maintain-the-architecture-file-easily]]
- **Children:** none.

> [!note] Open points
> To decide before it is built:
>
> - Does the viewer edit patterns only, or all six kinds of rules too?
> - What does it show, and which version wins, when the file and the browser's copy differ?
> - Does *Export views* keep the other fields of the file? Today it writes only `version` and `views`, so `exclude` ([[FR-116-exclude-folders-from-a-scan]]) and `$schema` ([[FR-086-validate-the-architecture-file-with-a-json-schema]]) are lost.
