---
id: DT-004
type: domain-term
title: Arc
status: review
created: 2026-11-27
updated: 2026-12-23
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-015-spec-viewer-arc-geometry]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [domain-term]
aliases: []
bounded-context: depviewer
agreed: false
stereotype:
---

# Arc

**Definition.** The line the viewer draws between two visible rows for all dependencies between them and their contents.

**In context.** Downward arcs are grey on the left, upward arcs blue on the right, upward arcs that close a cycle red. Captions above the arcs name the colours ([[FR-133-show-a-plain-tree-with-captioned-arcs]]). [[FR-140-switch-the-viewer-between-rules-and-cycles]] gives red a second meaning. Thicker arcs stand for more references.

**Distinguish from.** [[DT-003-dependency]], the single reference in the code.
