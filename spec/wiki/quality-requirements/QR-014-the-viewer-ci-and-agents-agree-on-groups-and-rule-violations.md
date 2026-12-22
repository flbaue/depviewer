---
id: QR-014
type: quality-requirement
title: The viewer, CI and agents agree on groups and rule violations
status: draft
created: 2026-12-22
updated: 2026-12-22
sources: ["[[SRC-065-chat-consistent-architecture-checks]]"]
related: []
tags: [quality-requirement]
dimensions: [reliable]
priority: must
testable: true
---

# The viewer, CI and agents agree on groups and rule violations

**Q42 dimensions.** Reliable.

[[GOAL-004-one-answer-in-every-interface]] covers both where code belongs and which dependencies break a rule.

**Scenario (Q42 quality scenario).**
- **Source.** A developer investigating a CI failure with an AI coding agent.
- **Stimulus.** The developer opens the generated HTML view and asks the agent which dependency breaks the rule and why.
- **Environment.** Use one scan, one architecture file with a single view. Start with clean browser storage, no baseline and no filters. In `Orders.kt`, `OrderService` inherits Application from its file. Assign `Repository` to Infrastructure by its type key ([[FR-132-group-types-independently-in-the-viewer]]). Each type calls `Database` in Storage once. One `forbid` rule with severity `error` prohibits dependencies from Application to Storage.
- **Response.** The expanded viewer shows the two types in their respective groups. Only the arc from `OrderService` to `Database` carries the violation. CI runs `depviewer check --model deps.json --rules architecture.json --format json` and exits 1. The agent’s MCP `check` returns the same violation ([[FR-047-serve-scan-query-and-check-over-mcp]]). Both `query allowed` and MCP `is_allowed` reject the first dependency under that rule and allow the second ([[FR-081-ask-whether-a-dependency-is-allowed]]).
- **Measure.** Compare the viewer’s rows and arc details with both check reports. Require exactly one violation in each, with zero differences in view, rule, source, target, groups, severity or exactness. Both agent queries must report the same rule and groups for the forbidden dependency and allow the other dependency. Repeat with a `type:` pattern replacing the explicit assignment and require the same results.

**Applies to.** [[BB-013-viewer]], [[BB-016-go-scanner-core]], [[BB-015-mcp-server]].
**Tensions.** Collapsing rows combines arcs. Compare expanded endpoints before counting violations.
