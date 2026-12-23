---
id: BB-018
type: building-block
title: Edit server
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [building-block]
parent: "[[BB-016-go-scanner-core]]"
drivers: ["[[FR-149-shape-the-architecture-in-edit-mode]]", "[[QR-015-edit-mode-answers-only-its-own-browser-tab]]"]
decisions: ["[[DR-003-viewing-and-editing-are-two-modes-of-one-viewer]]"]
uses: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
location:
state: planned
superseded-by:
---

# Edit server

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

The web server of `depviewer edit`. It serves the app of [[BB-013-viewer]] on `127.0.0.1`, holds the scanned model and the [[DT-033-draft]], and lets [[BB-016-go-scanner-core]] resolve and check each change. It writes the architecture file and the baseline.

## Interfaces

- **Provides:** the app and its requests, to one browser with the secret of the session ([[QR-015-edit-mode-answers-only-its-own-browser-tab]]).
- **Needs:** the scan, the resolver and the check of [[BB-016-go-scanner-core]] in the same process.
