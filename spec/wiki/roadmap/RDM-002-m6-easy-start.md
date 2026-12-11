---
id: RDM-002
type: roadmap-entry
title: "m6: easy start"
status: draft
created: 2026-12-10
updated: 2026-12-11
sources: []
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m6-easy-start"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-085-propose-a-draft-architecture-file]]"}, {"to": "[[FR-086-validate-the-architecture-file-with-a-json-schema]]"}, {"to": "[[FR-087-edit-patterns-and-rules-in-the-viewer]]"}, {"to": "[[FR-094-guide-first-time-users-in-the-viewer]]"}, {"to": "[[FR-116-exclude-folders-from-a-scan]]"}, {"to": "[[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]"}, {"to": "[[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]"}, {"to": "[[FR-119-count-errors-per-language-and-mark-incomplete-languages]]"}]
uses: []
---

# m6: easy start

**Deliverable.** Starting and maintaining the architecture file gets easy: depviewer proposes a draft architecture file from the scanned code, validates the file against a JSON Schema, guides first-time users in the viewer and lets them edit patterns and rules there. The first scan of a mixed repository comes out right without workarounds: folders can be excluded, Java and Kotlin files outside the usual layout are found and named after their project, and a language with errors is marked incomplete.
