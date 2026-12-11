---
id: RDM-005
type: roadmap-entry
title: "m9: build and speed"
status: draft
created: 2026-12-10
updated: 2026-12-11
sources: []
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m9-build-and-speed"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-096-reuse-the-results-of-unchanged-files]]"}, {"to": "[[FR-097-rescan-when-files-change]]"}, {"to": "[[FR-098-remove-old-cache-folders]]"}, {"to": "[[FR-101-read-declared-module-dependencies-from-build-files]]"}, {"to": "[[FR-102-show-undeclared-and-unused-module-dependencies]]"}, {"to": "[[FR-103-check-module-dependencies-against-the-build-files]]"}]
uses: []
---

# m9: build and speed

**Deliverable.** depviewer compares the module dependencies the build files declare with the ones the code uses, and repeated scans get faster: they reuse the results of unchanged files, rescan when files change and remove old cache folders.
