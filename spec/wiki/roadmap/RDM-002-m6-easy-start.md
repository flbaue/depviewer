---
id: RDM-002
type: roadmap-entry
title: "m6: easy start"
status: draft
created: 2026-12-10
updated: 2026-12-22
sources: ["[[SRC-050-chat-strategic-product-review]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m6-easy-start"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-085-propose-a-draft-architecture-file]]"}, {"to": "[[FR-086-validate-the-architecture-file-with-a-json-schema]]"}, {"to": "[[FR-094-guide-first-time-users-in-the-viewer]]"}]
uses: []
---

# m6: easy start

**Deliverable.** Starting and maintaining the architecture file gets easy: depviewer proposes a draft architecture file from the scanned code, validates the file against a JSON Schema and guides first-time users in the viewer. [[FR-087-edit-patterns-and-rules-in-the-viewer]] was first planned here. On 2026-12-22 the maintainer moved it to [[RDM-019-m12-viewer-redesign]], so that its editor is built once, in the new design. When it and [[RDM-014-m6-mixed-repositories]] are both delivered, the maintainer tags them together. The tag is planned as `v0.5.0`.
