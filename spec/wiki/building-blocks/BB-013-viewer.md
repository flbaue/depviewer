---
id: BB-013
type: building-block
title: Viewer
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-010-viewer-reference]]", "[[SRC-016-spec-viewer-performance-on-large-projects]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-071-projects-with-the-same-title-share-saved-views]]", "[[ISS-188-architecture-pages-do-not-know-edit-mode]]", "[[ISS-204-viewer-icon-interpolates-node-kind-without-escaping]]", "[[ISS-205-esc-does-not-prevent-css-injection-through-group-colors]]", "[[ISS-206-save-review-dialog-interpolates-change-kind-without-escaping]]", "[[ISS-207-object-assign-with-imported-views-can-pollute-prototype]]"]
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[FR-013-explore-the-dependency-structure]]", "[[FR-021-draw-the-architecture-as-views-and-groups]]", "[[FR-040-show-rule-violations-in-the-viewer]]", "[[CON-002-the-viewer-is-one-self-contained-html-file]]", "[[QR-001-the-viewer-stays-responsive-on-large-projects]]", "[[QR-002-arcs-never-cover-the-labels]]", "[[QR-013-hand-written-files-have-at-most-500-lines]]"]
decisions: []
uses: []
location: viewer/
state: current
superseded-by:
---

# Viewer

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

`viewer/`: one self-contained HTML file with inline CSS and vanilla JS, kept in parts that the core joins in name order that renders the model as tree and arcs, levelizes, highlights cycles and shows views, groups and rules. The same code edits them in [[DT-032-edit-mode]], which the core turns on with `/*DEPS_EDIT*/null`. The viewer file is read-only ([[FR-156-make-the-viewer-read-only]]). The scanner replaces `/*DEPS_DATA*/null` and `/*DEPS_VIEWS*/null`.

## Interfaces

- **Provides:** the UI of [[FR-013-explore-the-dependency-structure]], [[FR-021-draw-the-architecture-as-views-and-groups]], [[FR-040-show-rule-violations-in-the-viewer]], and `document.body.dataset.rows/arcs/view/labels/bench` for the smoke test.
- **Needs:** nothing at runtime. Browser storage for the closed guide.
