---
id: FR-150
type: functional-requirement
title: Open a project in edit mode
status: review
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-077-chat-design-review-of-m13]]", "[[SRC-078-chat-the-built-steps-of-m13-to-revisit]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-149-shape-the-architecture-in-edit-mode]]"]
building-blocks: ["[[BB-018-edit-server]]", "[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]", "[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery: implemented
delivery-checked: "2027-01-01T16:59:59+00:00"
---

# Open a project in edit mode

## Rationale

One command must lead from a project to an app that can edit its architecture.

## Requirement

`depviewer edit [options] [<project-dir>...]` scans the folders, starts a web server on `127.0.0.1` with a free port, prints its address and opens it in the browser. It runs until Ctrl+C. It takes the scan options of `check`, `--rules <file>` (default: `architecture.json` in the first folder), `--baseline <file>`, `--port <n>` for a fixed port and `--no-browser`, which only prints the address. [[FR-158-review-changes-to-the-architecture-one-by-one]] adds the options for the base of a comparison.

- **The app** is the viewer with its functions, plus editing. A scan that fails ends the command with the exit code of `check`. A scan that skipped code opens, and the section Scan says what is missing. Views in the browser storage do not count.
- **Without an architecture file** the app offers two starts: the draft `depviewer init` would write ([[FR-085-propose-a-draft-architecture-file]]), or an empty view. Neither writes a file. This also holds for a file that `--rules` names and that does not exist yet.
- **The choice** says what the draft would hold, its groups and rules, and which violations it has today. *Start with a draft* is the main button. On a phone only the choice shows, and the tree follows after it ([[SRC-078-chat-the-built-steps-of-m13-to-revisit]]).
- **After the draft** the app shows three next steps: name the groups (*Rename*), correct the order (*Edit layers*), save. Each says what it is about, such as why one group holds two packages. *Overview* leads to the rules, and *Next steps* back. They go with the first save, or when undo leads back to the two starts ([[SRC-078-chat-the-built-steps-of-m13-to-revisit]]).
- **After the empty view** the app leads to the first group. *Add rule* is not offered while the view has no group, and the app says that rules come after the groups. A rule the file already has still shows and can be edited ([[SRC-078-chat-the-built-steps-of-m13-to-revisit]]).
- **A baseline that does not exist yet** accepts nothing, and the app says that it does not exist. Edit mode writes the file only with *Accept current violations* ([[FR-154-accept-violations-in-edit-mode]]). A folder that does not exist, or a file that cannot be read or is no baseline, exits 2. `check --baseline` still exits 2 for a missing file, because a wrong path in CI must not pass unnoticed ([[SRC-077-chat-design-review-of-m13]]).
- **With an invalid file** the command exits 2, as `check` does, and changes nothing.
- **One user, one machine.** No option opens the server to the network. On a remote machine a user forwards the port. [[QR-015-edit-mode-answers-only-its-own-browser-tab]] says who may talk to it.

The maintainer confirmed `--port` and `--no-browser` on 2026-12-26. They serve port forwarding.

## Acceptance criteria

- [x] `depviewer edit test/fixture` prints an address on `127.0.0.1`, and the page there shows the same tree as the viewer of a scan.
- [x] In a copy of the fixture without an architecture file, both starts work, and no file is written before a save.
- [x] With an architecture file that is malformed JSON, the command exits 2 and leaves the file byte-identical.
- [x] After Ctrl+C the port is closed and no process is left.
- [ ] In a copy of the fixture without an architecture file, the choice names the five groups and both rules of the draft and its violation, as `check` reports it for the file `depviewer init` writes.
- [ ] After *Start with a draft* the three steps show, *Rename* and *Edit layers* open their controls, and *Overview* and *Next steps* lead to the rules and back. After a save there is no *Next steps*, and after undo back to the two starts neither.
- [ ] After *Start with an empty view* the app offers *New group* and no *Add rule*. With the first group, *Add rule* is there. A view that has a rule and no group shows the rule with its controls.
- [ ] On a phone the page shows the choice and no tree. After a start the tree shows, and undo leads back to the choice.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
