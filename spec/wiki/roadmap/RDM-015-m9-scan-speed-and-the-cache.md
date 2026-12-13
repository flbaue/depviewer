---
id: RDM-015
type: roadmap-entry
title: "m9: scan speed and the cache"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: []
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m9-scan-speed"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-096-reuse-the-results-of-unchanged-files]]"}, {"to": "[[FR-097-rescan-when-files-change]]"}, {"to": "[[FR-098-remove-old-cache-folders]]"}]
uses: []
---

# m9: scan speed and the cache

**Deliverable.** Repeated scans get faster and leave less behind: they reuse the results of unchanged files, rescan when files change and remove old cache folders. These requirements were planned for [[RDM-005-m9-build-and-speed]] and ship with it. They are a release of their own because their topic is speed and the cache, not the build files. When it and [[RDM-005-m9-build-and-speed]] are both delivered, the maintainer tags them together. The tag is planned as `v0.8.0`.

> [!assumption] Its requirements were planned for m9 in the maintainer's roadmap report of 2026-12-06 (`_system/log.md`). The split into a release of its own and the tag come from the maintainer's requests of 2026-12-13 in chat to put every requirement on a release grouped by topic and to end each release with a tag. No source record holds them yet, see [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]].
