---
id: RS-006
type: runtime-scenario
title: Review the architecture changes of an agent
status: draft
created: 2027-01-02
updated: 2027-01-02
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-079-chat-the-differences-between-m13-and-its-design]]"]
related: []
tags: [runtime-scenario]
steps:
  - {from: "[[STK-003-ai-coding-agents]]", to: "[[EIF-001-scanned-code-base]]", message: "change architecture.json, with the reason in the description of a rule"}
  - {from: "[[STK-003-ai-coding-agents]]", to: "[[BB-015-mcp-server]]", message: "tool changes: what does my change do?"}
  - {from: "[[BB-015-mcp-server]]", to: "[[BB-016-go-scanner-core]]", message: depviewer changes --format json}
  - {from: "[[STK-001-software-architects]]", to: "[[BB-018-edit-server]]", message: "depviewer edit, then open Changes"}
  - {from: "[[BB-018-edit-server]]", to: "[[EIF-009-git]]", message: "read architecture.json of the last commit"}
  - {from: "[[BB-018-edit-server]]", to: "[[BB-016-go-scanner-core]]", message: "check the file as it is and with each change put back"}
  - {from: "[[BB-018-edit-server]]", to: "[[STK-001-software-architects]]", message: "one entry per change, with the violations it adds and removes"}
  - {from: "[[STK-001-software-architects]]", to: "[[BB-018-edit-server]]", message: "keep, edit or put back each change, then Save"}
  - {from: "[[BB-018-edit-server]]", to: "[[EIF-001-scanned-code-base]]", message: "write architecture.json"}
realizes: ["[[FR-149-shape-the-architecture-in-edit-mode]]", "[[FR-158-review-changes-to-the-architecture-one-by-one]]"]
decisions: ["[[DR-003-viewing-and-editing-are-two-modes-of-one-viewer]]"]
state: current
superseded-by:
---

# Review the architecture changes of an agent

> follows [[arc42]] (section 6)

## Notes

The user commits the file, which settles the changes. It also works the other way round: the developer changes the file and the agent reads the list. Without Git, edit mode compares with the file as it was opened. [[RS-005-shape-an-architecture-in-edit-mode]] shows how the file is made.
