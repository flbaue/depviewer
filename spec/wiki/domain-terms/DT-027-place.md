---
id: DT-027
type: domain-term
title: Place
status: draft
created: 2026-12-22
updated: 2026-12-22
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [domain-term]
aliases: []
translations: {}
bounded-context: depviewer
agreed: false
stereotype:
---

# Place

**Definition.** A pair of files, the one a dependency starts in and the one it leads to, that stands for all references between them.

**In context.** The viewer counts broken rules in places, at every depth. For a target outside the project, its external package takes the place of the second file. Both files can be the same one, for example when its types have different groups.

**Distinguish from.** [[DT-016-violation]], which `check` counts: one per rule and pair of innermost elements, so its number can be higher. [[DT-003-dependency]] stays the word for a single reference.
