---
id: RDM-014
type: roadmap-entry
title: "m7: mixed repositories"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: []
related: []
tags: [roadmap-entry]
kind: "release"
release-key: "m7-mixed-repositories"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-116-exclude-folders-from-a-scan]]"}, {"to": "[[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]"}, {"to": "[[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]"}, {"to": "[[FR-119-count-errors-per-language-and-mark-incomplete-languages]]"}]
uses: []
---

# m7: mixed repositories

**Deliverable.** The first scan of a mixed repository comes out right without workarounds: folders can be excluded, Java and Kotlin files outside every source root are found, a plain source root's module is named after its project folder, and a language with errors is counted and marked incomplete.
