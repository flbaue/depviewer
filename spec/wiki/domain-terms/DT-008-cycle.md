---
id: DT-008
type: domain-term
title: Cycle
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [domain-term]
aliases: []
bounded-context: depviewer
agreed: false
stereotype:
---

# Cycle

**Definition.** A set of elements that depend on each other directly or indirectly.

**In context.** Highlighted in the viewer with red arcs and a red bar on each row, with [[FR-140-switch-the-viewer-between-rules-and-cycles]] only in the focus Cycles. The `no-cycles` rule reports one violation per cycle.

**Distinguish from.** An upward dependency that is not part of a cycle, shown blue.
