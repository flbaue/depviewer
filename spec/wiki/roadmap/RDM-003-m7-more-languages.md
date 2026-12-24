---
id: RDM-003
type: roadmap-entry
title: "m7: more languages"
status: draft
created: 2026-12-10
updated: 2026-12-24
sources: ["[[SRC-050-chat-strategic-product-review]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-068-chat-external-packages-by-ecosystem]]"]
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m7-more-languages"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-146-tell-external-packages-of-different-ecosystems-apart]]"}, {"to": "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]"}, {"to": "[[FR-162-analyse-projects-on-typescript-7]]"}, {"to": "[[FR-161-use-only-the-project-s-typescript]]"}, {"to": "[[FR-054-analyse-c]]"}, {"to": "[[FR-055-analyse-python]]"}, {"to": "[[FR-056-analyse-swift]]"}]
uses: []
---

# m7: more languages

**Deliverable.** The extractors grow from name-based Kotlin to the Kotlin compiler, and to C#, Python and Swift. Projects on TypeScript 7 are analysed with their own version ([[FR-162-analyse-projects-on-typescript-7]]). After that, depviewer no longer downloads a TypeScript of its own ([[FR-161-use-only-the-project-s-typescript]]). [[FR-146-tell-external-packages-of-different-ecosystems-apart]] comes first, so that external packages are told apart before more ecosystems join ([[SRC-068-chat-external-packages-by-ecosystem]]). When it is delivered, the maintainer tags it. The tag is planned as `v0.8.0`.
