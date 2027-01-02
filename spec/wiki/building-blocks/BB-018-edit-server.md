---
id: BB-018
type: building-block
title: Edit server
status: review
created: 2026-12-23
updated: 2027-01-02
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-189-save-rounds-long-numbers-and-can-overwrite-a-change-to-them]]", "[[ISS-206-save-review-dialog-interpolates-change-kind-without-escaping]]", "[[ISS-209-edit-server-session-key-travels-in-the-url]]", "[[ISS-222-a-view-with-rules-does-not-offer-its-order-as-layers]]", "[[ISS-225-building-blocks-miss-the-rescan-and-the-review-of-changes]]"]
tags: [building-block]
parent: "[[BB-016-go-scanner-core]]"
drivers: ["[[FR-149-shape-the-architecture-in-edit-mode]]", "[[QR-015-edit-mode-answers-only-its-own-browser-tab]]"]
decisions: ["[[DR-003-viewing-and-editing-are-two-modes-of-one-viewer]]"]
uses: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
location: internal/edit/, internal/cli/edit.go, internal/cli/editapp.go, internal/cli/editdraft.go, internal/cli/editsave.go, internal/cli/edittry.go, internal/cli/editaccept.go, viewer/23-ruleforms.js, viewer/24-accept.js, viewer/25-edit.js, viewer/26-draft.js, viewer/27-save.js, viewer/28-rules.js
state: current
superseded-by:
---

# Edit server

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

The web server of `depviewer edit`. It serves the app of [[BB-013-viewer]] on `127.0.0.1`, holds the scanned model and the [[DT-033-draft]], and lets [[BB-016-go-scanner-core]] resolve and check each change. It writes the architecture file and the baseline.

Today it serves the app ([[FR-150-open-a-project-in-edit-mode]]) and holds the draft with its undo steps ([[FR-151-group-code-on-a-draft]]). The page sends its views after each change and names the state it shows. A step on an older state is refused. It saves the draft, and compares it with a file that changed meanwhile ([[FR-153-save-the-draft-to-the-architecture-file]]). It checks the rule of an open form alone and leaves the draft as it is ([[FR-152-edit-rules-with-forms]]). It says what a new baseline would accept and drop, and writes it once the user confirms ([[FR-154-accept-violations-in-edit-mode]]). It scans again beside the draft ([[FR-155-rescan-in-edit-mode]]), and lists the changes since the last commit with their numbers and puts them back ([[FR-158-review-changes-to-the-architecture-one-by-one]]).

## Interfaces

- **Provides:** the app and its requests, to one browser with the secret of the session ([[QR-015-edit-mode-answers-only-its-own-browser-tab]]).
- **Needs:** the scan, the resolver and the check of [[BB-016-go-scanner-core]] in the same process.
