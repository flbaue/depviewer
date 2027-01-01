---
id: RS-004
type: runtime-scenario
title: Draw groups in the viewer and share them
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-008-usage-reference]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [runtime-scenario]
steps:
  - {from: "[[STK-001-software-architects]]", to: "[[BB-018-edit-server]]", message: depviewer edit <dir>}
  - {from: "[[STK-001-software-architects]]", to: "[[BB-013-viewer]]", message: "create groups, drag packages onto them"}
  - {from: "[[BB-013-viewer]]", to: "[[BB-018-edit-server]]", message: send each step to the draft}
  - {from: "[[STK-001-software-architects]]", to: "[[BB-018-edit-server]]", message: Save to architecture.json}
  - {from: "[[STK-001-software-architects]]", to: "[[BB-016-go-scanner-core]]", message: "depviewer -o out.html <dir>"}
realizes: ["[[FR-021-draw-the-architecture-as-views-and-groups]]", "[[FR-153-save-the-draft-to-the-architecture-file]]"]
decisions: []
state: current
superseded-by:
---

# Draw groups in the viewer and share them

> follows [[arc42]] (section 6)

## Notes

Once the architecture file is committed, every scan shows the same views. The viewer file changes nothing.
