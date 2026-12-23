---
id: DT-032
type: domain-term
title: Edit mode
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[DT-033-draft]]"]
tags: [domain-term]
aliases: []
translations: {}
bounded-context: depviewer
agreed: false
stereotype:
---

# Edit mode

**Definition.** The mode of depviewer in which a user changes the architecture of a project: `depviewer edit` scans it, serves the app to a browser on the same machine and saves to the [[DT-014-architecture-file]] ([[FR-149-shape-the-architecture-in-edit-mode]]).

**In context.** It shares its code with the viewer, which only shows a scan ([[DR-003-viewing-and-editing-are-two-modes-of-one-viewer]]).

**Distinguish from.** The viewer, a file that works without depviewer and changes nothing.
