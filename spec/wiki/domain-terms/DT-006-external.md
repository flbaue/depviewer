---
id: DT-006
type: domain-term
title: External
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-008-usage-reference]]", "[[SRC-010-viewer-reference]]", "[[SRC-068-chat-external-packages-by-ecosystem]]"]
related: ["[[ISS-035-should-external-packages-have-distinct-identities-by-ecosyst]]", "[[FR-146-tell-external-packages-of-different-ecosystems-apart]]"]
tags: [domain-term]
aliases: []
bounded-context: depviewer
agreed: false
stereotype:
---

# External

**Definition.** A package or type that is used by the scanned code but not part of it, such as JDK or library types.

**In context.** Listed under *External* in the viewer. References that could not be resolved appear under *External › (unresolved)*. Packages with the same name in different ecosystems, such as Go's and Node's `os`, are one external until [[FR-146-tell-external-packages-of-different-ecosystems-apart]] is built.

**Distinguish from.** An [[DT-002-element]] of the scanned code.
