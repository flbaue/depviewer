---
id: DT-007
type: domain-term
title: Levelization
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [domain-term]
aliases: [levelize, level]
bounded-context: depviewer
agreed: false
stereotype:
---

# Levelization

**Definition.** Ordering siblings so that each depends only on the siblings below it. Siblings in a cycle share a level.

**In context.** The viewer's default sort. [[FR-144-order-the-groups-as-in-the-rules]] adds the intended order as another. Separator lines mark the levels.

**Distinguish from.** The `layers` [[DT-015-rule|rule]], which is the intended order. Levelization shows the actual one.
