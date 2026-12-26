---
id: FR-087
type: functional-requirement
title: "Edit patterns in the viewer"
status: draft
created: 2026-12-06
updated: 2026-12-26
sources: ["[[SRC-050-chat-strategic-product-review]]", "[[SRC-069-chat-edit-patterns-in-the-viewer]]"]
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
delivery-checked: "2026-12-26T16:04:57+00:00"
---

# Edit patterns in the viewer

## Rationale

Views made by drag and drop and `match` in the file are two worlds. Views stored in the browser win over the file, so a changed file needs a deleted view to show.

## Requirement

- The details of a group have a field with its patterns, one per line. The viewer stores them in the browser and *Export views* writes them. A line that is no selector is named and not stored.
- The core resolves the patterns at the next scan, as [[CON-005-selectors-are-resolved-only-in-the-scanner-core]] requires. Until then the tree stays as the scan placed it, and the details say so.
- Rules are not edited here. They stay in the architecture file and come from it.
- Edited patterns win over the file's, also when the file changed since, until the file has the same ones. The details of the group say that they differ, show the file's if those changed too, and offer to take them ([[SRC-069-chat-edit-patterns-in-the-viewer]]).
- Without a selection, the details list the groups of a view that differ from the file, and in what: name, colour, parent, patterns, assignments, or that the group is only on one side. A button takes the file's version of the view.

This changes what [[FR-024-share-views-as-a-file]] and [[FR-043-keep-rules-and-patterns-on-export]] allowed before.

## Acceptance criteria

- [ ] A pattern added in the viewer, exported and scanned with `--rules`, places the elements it selects in that group.
- [ ] A pattern edited in the browser stays after a scan with a file whose patterns of the same group changed. The details of the group show the file's patterns, and one button takes them.
- [ ] After a drag and an edited pattern, the overview names the groups that differ from the file, and in what. Taking the file's version leaves no difference.
- [ ] A line `packages:com.example` is named as wrong, and neither the browser nor an export holds it.

## Hierarchy

- **Parent:** [[FR-084-start-and-maintain-the-architecture-file-easily]]
- **Children:** none.
