---
id: RDM-014
type: roadmap-entry
title: "m6: mixed repositories"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: []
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

**Deliverable.** The first scan of a mixed repository comes out right without workarounds: folders can be excluded, Java and Kotlin files outside every source root are found, a plain source root's module is named after its project folder, and a language with errors is counted and marked incomplete. These requirements were planned for [[RDM-002-m6-easy-start]] and ship with it. They are a release of their own because their topic is the scan, not the architecture file. Once all of it is delivered, it ends with the tag `v0.5.0`, which it shares with the other release of the same number.

> [!assumption] The grouping by topic comes from the maintainer's request of 2026-12-13 in chat to put every requirement on a release grouped by topic, and to end each planned release with a tag. No source record holds it yet, see [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]].
