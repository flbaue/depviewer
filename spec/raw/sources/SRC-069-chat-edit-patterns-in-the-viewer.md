---
id: SRC-069
type: source
title: "Chat: Edit patterns in the viewer"
status: ingested
created: 2026-12-23
updated: 2026-12-23
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-23-edit-patterns-in-the-viewer.md"
captured: "2026-12-23"
sha256: 7f7540a3f7f93d7cd8a1dabd72a5cc11b740c48edc70009746df5c1083f473b5
ingested-pages: ["[[FR-087-edit-patterns-in-the-viewer]]", "[[FR-024-share-views-as-a-file]]", "[[FR-043-keep-rules-and-patterns-on-export]]", "[[CON-005-selectors-are-resolved-only-in-the-scanner-core]]", "[[RDM-019-m12-viewer-redesign]]"]
---

# Chat: Edit patterns in the viewer

The maintainer's decisions on the two open points of [[FR-087-edit-patterns-in-the-viewer]].

## Decisions in the opening round
- Does the viewer edit patterns only, or all six kinds of rules too? → Patterns only. Rules stay in the architecture file (recommended option).
- Which version wins when the file and the browser's copy differ? → The browser's, with a note which groups differ and an offer to take the file's version (recommended option).
