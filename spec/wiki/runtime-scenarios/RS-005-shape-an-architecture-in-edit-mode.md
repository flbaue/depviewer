---
id: RS-005
type: runtime-scenario
title: Shape an architecture in edit mode
status: draft
created: 2026-12-23
updated: 2027-01-02
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-225-building-blocks-miss-the-rescan-and-the-review-of-changes]]"]
tags: [runtime-scenario]
steps: 
  - {from: "[[STK-001-software-architects]]", to: "[[BB-016-go-scanner-core]]", message: "depviewer edit --baseline baseline.json <dir>"}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[BB-018-edit-server]]", message: "scan the project, start the server"}
  - {from: "[[STK-001-software-architects]]", to: "[[BB-018-edit-server]]", message: "drag a package into a group, add a rule"}
  - {from: "[[BB-018-edit-server]]", to: "[[BB-016-go-scanner-core]]", message: "resolve groups and check the draft"}
  - {from: "[[BB-018-edit-server]]", to: "[[STK-001-software-architects]]", message: "new groups and number of violations"}
  - {from: "[[STK-001-software-architects]]", to: "[[BB-018-edit-server]]", message: "Save"}
  - {from: "[[BB-018-edit-server]]", to: "[[EIF-001-scanned-code-base]]", message: "write architecture.json"}
  - {from: "[[STK-001-software-architects]]", to: "[[BB-018-edit-server]]", message: "Accept current violations"}
  - {from: "[[BB-018-edit-server]]", to: "[[EIF-001-scanned-code-base]]", message: "write baseline.json"}
realizes: ["[[FR-149-shape-the-architecture-in-edit-mode]]", "[[FR-151-group-code-on-a-draft]]", "[[FR-152-edit-rules-with-forms]]", "[[FR-153-save-the-draft-to-the-architecture-file]]", "[[FR-154-accept-violations-in-edit-mode]]"]
decisions: ["[[DR-003-viewing-and-editing-are-two-modes-of-one-viewer]]"]
state: current
superseded-by:
---

# Shape an architecture in edit mode

> follows [[arc42]] (section 6)

## Notes

The user commits both files. From then on `check` enforces the rules in CI and for agents ([[RS-002-check-a-change-in-ci-against-the-baseline]], [[RS-003-an-agent-checks-its-own-change-and-explains-a-violation]]). [[RS-006-review-the-architecture-changes-of-an-agent]] shows how they review what an agent changed in the file.
