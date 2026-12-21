---
id: GOAL-005
type: goal
title: The real structure of a code base at a glance
status: accepted
created: 2026-11-27
updated: 2026-12-14
sources: ["[[SRC-005-readme-of-depviewer]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: ["[[ISS-013-how-is-structure-at-a-glance-measured]]", "[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [goal]
stereotype: objective
parent: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]"]
beneficiary: ["[[STK-001-software-architects]]", "[[STK-002-developers]]"]
metric: steps from a checkout to a viewer that marks every package cycle
baseline: one command with only a JDK, cycles marked on first open (2026-11-27)
target: one depviewer command with only the depviewer binary and the project's own toolchain, every package cycle marked on first open without a click
horizon: "delivered in v0.1.0 (2026-12-05)"
short-title: Structure at a glance
---

# The real structure of a code base at a glance

## Objective

- **Purpose.** Anyone can open one file and see how a code base is really structured: cycles and
  layer violations at package, file, type or member level, down to the exact `file:line`.
- **Advantage.** [[STK-001-software-architects|Architects]] find where the design erodes, and a team agrees on its
  architecture looking at the same picture, without installing anything but the depviewer binary.
- **Metric.** Steps from a checkout to a viewer that marks every package cycle. Target: one `depviewer` command with only the depviewer binary and the project's own toolchain ([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]), and the cycles are marked on first open without a click ([[ISS-013-how-is-structure-at-a-glance-measured]]).

**Parent.** see `parent:`.

## Impact

- **Addressed stakeholders:** see `beneficiary:`.
- **Served by:** projected from the FR backlinks.
