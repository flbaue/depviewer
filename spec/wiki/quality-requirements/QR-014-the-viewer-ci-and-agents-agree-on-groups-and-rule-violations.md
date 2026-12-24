---
id: QR-014
type: quality-requirement
title: The viewer, CI and agents agree on groups and rule violations
status: accepted
created: 2026-12-22
updated: 2026-12-24
sources: ["[[SRC-065-chat-consistent-architecture-checks]]"]
related: ["[[ISS-069-evaluation-in-the-viewer-would-compute-the-scores-a-second-t]]", "[[ISS-175-the-usage-guide-says-the-viewer-cannot-group-a-type-on-its-o]]"]
tags: [quality-requirement]
dimensions: [reliable]
priority: must
testable: true
---

# The viewer, CI and agents agree on groups and rule violations

**Q42 dimensions.** Reliable.

For the same scan and architecture, the HTML viewer, CI and agent tools must agree on group assignments and rule violations ([[GOAL-004-one-answer-in-every-interface]]).

**Scenario (Q42 quality scenario).**
- **Source.** A developer investigating a CI failure with an AI coding agent.
- **Stimulus.** The developer opens the generated HTML view and asks why one of two calls to the same target fails the check.
- **Environment.** Use one scan, one view, clean browser storage, no baseline and no filters. In module `shop`, assign `Orders.kt` to Application. Its two types each call `storage.Database` in Storage once. Assign `T:shop:orders.Repository` to Infrastructure ([[FR-132-group-types-independently-in-the-viewer]]). The only rule, `no-direct-storage`, forbids Application from depending on Storage with severity `error`.
- **Response.** Expand the viewer to the type level. Compare its rows and arc details with CI’s `depviewer check --model deps.json --rules architecture.json --format json` and MCP `check` on the same inputs ([[FR-047-serve-scan-query-and-check-over-mcp]]). Ask both `query allowed` and MCP `is_allowed` about each pair using `type:` selectors ([[FR-081-ask-whether-a-dependency-is-allowed]]).

| Call to `storage.Database` | Source group | Viewer, CI and MCP check | Both permission queries |
|---|---|---|---|
| `orders.OrderService` | Application, inherited from the file | One error under `no-direct-storage` | Denied, Application to Storage |
| `orders.Repository` | Infrastructure | No violation | Allowed |

- **Measure.** CI exits 1. Each check report and the viewer show exactly one violation. Compare view, rule, source and target types, groups, severity and exactness. Require zero differences. Both permission queries must return the decisions above and name the same rule for the denied call. Repeat with the Infrastructure pattern `type:orders.Repository` replacing the manual type assignment. All results must stay the same.

**Applies to.** [[BB-013-viewer]], [[BB-016-go-scanner-core]], [[BB-015-mcp-server]].
**Tensions.** Collapsing rows combines arcs. Compare expanded endpoints before counting violations.
