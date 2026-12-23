---
id: DT-033
type: domain-term
title: Draft
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[DT-032-edit-mode]]"]
tags: [domain-term]
aliases: []
translations: {}
bounded-context: depviewer
agreed: false
stereotype:
---

# Draft

**Definition.** The architecture a user is changing in [[DT-032-edit-mode]] and has not saved yet: views, groups, assignments, patterns and rules.

**In context.** It starts as a copy of the architecture file. depviewer holds it while edit mode runs, and only *Save* writes it ([[FR-153-save-the-draft-to-the-architecture-file]]).

**Distinguish from.** The draft architecture file that `depviewer init` writes ([[FR-085-propose-a-draft-architecture-file]]), which is a saved file, and the page status `draft`.
