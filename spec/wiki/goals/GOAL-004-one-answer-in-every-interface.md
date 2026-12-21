---
id: GOAL-004
type: goal
title: One answer in every interface
status: accepted
created: 2026-11-27
updated: 2026-12-14
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: ["[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]", "[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [goal]
stereotype: objective
parent: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]"]
beneficiary: ["[[STK-001-software-architects]]", "[[STK-002-developers]]", "[[STK-003-ai-coding-agents]]"]
metric: violations that differ between viewer and CLI
baseline: no check exists (2026-11-27)
target: "0"
horizon: "delivered in v0.1.0 (2026-12-05)"
short-title: Same result everywhere
---

# One answer in every interface

## Objective

- **Purpose.** Viewer, CLI and agent interface read the same scan model and the same architecture
  file and report the same violations.
- **Advantage.** Nobody has to decide which of two answers is right: what the
  [[STK-001-software-architects|architect]] sees in the viewer is what CI and the [[STK-003-ai-coding-agents|agent]] enforce.
- **Metric.** Violations that differ between viewer and CLI on the same model and file.

**Parent.** see `parent:`.

## Impact

- **Addressed stakeholders:** see `beneficiary:`.
- **Served by:** projected from the FR backlinks.
