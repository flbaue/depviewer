---
id: RDM-014
type: roadmap-entry
title: "m6: mixed repositories"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m6-mixed-repositories"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-116-exclude-folders-from-a-scan]]"}, {"to": "[[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]"}, {"to": "[[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]"}, {"to": "[[FR-119-count-errors-per-language-and-mark-incomplete-languages]]"}]
uses: []
---

# m6: mixed repositories

**Deliverable.** The first scan of a mixed repository comes out right without workarounds: folders can be excluded, Java and Kotlin files outside every source root are found, a plain source root's module is named after its project folder, and a language with errors is counted and marked incomplete. These requirements were planned for [[RDM-002-m6-easy-start]] and ship with it. They are a release of their own because their topic is the scan, not the architecture file. When it and [[RDM-002-m6-easy-start]] are both delivered, the maintainer tags them together. The tag is planned as `v0.5.0`.

> [!assumption] Its requirements were planned for m6 when [[SRC-058-findings-from-scanning-depviewer-with-itself]] was captured. The split into a release of its own and the tag come from the maintainer's requests of 2026-12-13 in chat to put every requirement on a release grouped by topic and to end each release with a tag. No source record holds them yet, see [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]].
