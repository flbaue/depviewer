---
id: ISS-225
type: issue
title: Building blocks miss the rescan and the review of changes
status: resolved
created: 2027-01-02
updated: 2027-01-02
sources: []
related: ["[[BB-015-mcp-server]]", "[[BB-016-go-scanner-core]]", "[[BB-018-edit-server]]", "[[RS-005-shape-an-architecture-in-edit-mode]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Building blocks miss the rescan and the review of changes

**What's unresolved.** [[FR-155-rescan-in-edit-mode]], [[FR-158-review-changes-to-the-architecture-one-by-one]] and [[FR-159-let-agents-edit-the-architecture-as-developers-do]] are delivered. Three building blocks and one runtime scenario do not show them in full. Should they be completed?

**Affects.** [[BB-015-mcp-server]], [[BB-016-go-scanner-core]], [[BB-018-edit-server]], [[RS-005-shape-an-architecture-in-edit-mode]].

**Context / evidence.** Read on 2027-01-02 at commit `60bcbe63`.

- **The files of the edit server.** [[BB-018-edit-server]] describes the rescan and the review in its text, but its `location:` names single files and lacks the newer ones: `editrescan.go`, `editreview.go`, `editstart.go` and `edittaking.go` in `internal/cli/`, and `22-rescan.js`, `27-changes.js` and `27-changewords.js` in `viewer/`. A reader who looks for the code of the rescan or the review does not find it there.
- **The command.** [[BB-016-go-scanner-core]] lists the commands it provides. `depviewer changes` is missing.
- **The MCP tools.** [[BB-015-mcp-server]] says that it exposes "scan, check, the baseline, describe and the queries". The tools `changes` and `init` ([`internal/cli/mcptools.go`](https://github.com/flbaue/depviewer/blob/60bcbe63/internal/cli/mcptools.go#L87-L92)) are missing. [[FR-047-serve-scan-query-and-check-over-mcp]] names both.
- **The runtime view.** [[RS-005-shape-an-architecture-in-edit-mode]] ends with the baseline. No scenario shows the fourth use case of [[FR-149-shape-the-architecture-in-edit-mode]], in which an agent and a developer review each other's changes.

The delivered requirements are linked from this text only, because a back-link would set off a drift check.

**Options.**
1. Complete the three building blocks, name `internal/cli/edit*.go` in `location:` instead of each file, and add a runtime scenario for the review. (Recommended: a pattern does not go stale with the next file.)
2. Complete the building blocks only. The steps of the review stay in the requirement and in `docs/edit-mode.md`.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: the three building blocks are complete, and [[RS-006-review-the-architecture-changes-of-an-agent]] shows the review. [[BB-018-edit-server]] names `internal/cli/edit*.go` as a pattern. Its viewer files stay single names, because they share no pattern.
