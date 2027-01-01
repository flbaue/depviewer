---
id: CC-008
type: crosscutting-concept
title: Themes and browser storage in the viewer
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-008-usage-reference]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-071-projects-with-the-same-title-share-saved-views]]"]
tags: [crosscutting-concept]
category: user-experience
applies-to: ["[[BB-013-viewer]]"]
drivers: ["[[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]]", "[[CON-002-the-viewer-is-one-self-contained-html-file]]"]
decisions: []
state: current
superseded-by:
---

# Themes and browser storage in the viewer

> follows [[arc42]] (section 8)

## Concept


- Colours are CSS variables on `:root` with light and dark variants. A new colour goes into all three blocks.
- Browser storage access is wrapped in `try/catch`, because it throws in some contexts such as sandboxed previews.
- Views are not stored ([[FR-156-make-the-viewer-read-only]]). Those that older versions left are neither read nor deleted.
- That the user closed the guide ([[FR-094-guide-first-time-users-in-the-viewer]]) is stored once for all projects. Without browser storage it holds until the page reloads.
