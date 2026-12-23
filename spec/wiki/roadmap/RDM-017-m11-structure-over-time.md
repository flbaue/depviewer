---
id: RDM-017
type: roadmap-entry
title: "m11: structure over time"
status: draft
created: 2026-12-13
updated: 2026-12-23
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m11-structure-over-time"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-059-diff-two-scans-or-branches]]"}, {"to": "[[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]]"}, {"to": "[[FR-123-evaluate-the-architecture-with-an-evaluation-model]]"}, {"to": "[[FR-122-evaluate-with-the-modularity-maturity-index]]"}, {"to": "[[FR-130-record-the-cyclomatic-complexity-of-methods]]"}, {"to": "[[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]]"}]
uses: []
---

# m11: structure over time

**Deliverable.** depviewer evaluates and compares the structure. `depviewer evaluate mmi` scores the code after Carola Lilienthal's Modularity Maturity Index from 0 to 10: how much code is assigned to domain groups and layers, how balanced their sizes are, the proportions, the layering violations, the cycles and the pattern consistency, each criterion with its value and score, and with `--before` how they changed against an earlier model. The viewer shows the evaluation, which edit mode updates while the user edits a view, and lists removed dependencies, and the MCP server gets an `evaluate` tool. More evaluation models can follow under the same command. `depviewer diff` shows the dependencies a change added and removed, rolled up to a level, and the violations it added and resolved, and the viewer colours the added and removed arcs. `no-cycles` takes a limit on the size of a cycle, and `no-growth` warns on each new pair of groups. When it is delivered, the maintainer tags it. The tag is planned as `v0.12.0`.
