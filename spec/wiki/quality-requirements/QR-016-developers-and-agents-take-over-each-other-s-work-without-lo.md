---
id: QR-016
type: quality-requirement
title: Developers and agents take over each other's work without loss
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [quality-requirement]
dimensions: [usable, reliable]
priority: must
testable: true
---

# Developers and agents take over each other's work without loss

**Q42 dimensions.** Usable, reliable.

A developer and an AI agent work on the same architecture in turns. Neither may need the other's tool, redo the other's work or lose a change ([[GOAL-003-ai-agents-check-and-explain-their-own-changes]], [[GOAL-004-one-answer-in-every-interface]]).

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** A developer with [[DT-032-edit-mode]] and an agent with the command line, MCP and file edits only.
- **Stimulus.** The agent adds a pattern and a rule to the architecture file. The developer rejects the rule, renames a group and saves. The agent then continues.
- **Environment.** The fixture in a Git repository. Once both work in one folder, where the changes are not committed yet. Once they work on two machines, where each commits to a shared branch and names the commit it last saw with `--since`.
- **Response.** Each side sees what the other changed and its effect, corrects it and goes on.
- **Measure.** Each side lists all of the other's changes, with the same entries and numbers of violations in edit mode, on the command line and over MCP. No change is lost or undone unless one of them chose that. The handover needs nothing but the files in the repository. Every function that changes the architecture is available to both, which the table of [[FR-159-let-agents-edit-the-architecture-as-developers-do]] shows.

**Applies to.** [[FR-149-shape-the-architecture-in-edit-mode]], [[FR-158-review-changes-to-the-architecture-one-by-one]], [[FR-159-let-agents-edit-the-architecture-as-developers-do]], [[BB-015-mcp-server]], [[BB-018-edit-server]]. It also holds for later functions that change the architecture, such as [[FR-093-try-moving-an-element-and-see-the-effect]].
**Tensions.** A function that is quick to build for one side only has to wait for the other.
