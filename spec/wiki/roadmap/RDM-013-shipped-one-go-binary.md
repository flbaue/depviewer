---
id: RDM-013
type: roadmap-entry
title: "shipped: one Go binary"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: []
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "shipped-go-binary"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-072-scan-with-the-go-core]]"}, {"to": "[[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]]"}, {"to": "[[FR-074-run-check-in-the-go-core]]"}, {"to": "[[FR-075-replace-the-java-core-with-the-binary]]"}, {"to": "[[FR-076-build-release-binaries-for-six-platforms]]"}, {"to": "[[FR-108-build-depviewer-from-a-clone-like-a-release]]"}]
uses: []
---

# shipped: one Go binary

**Deliverable.** The scanner core is one Go binary that scans, resolves views and the architecture file and runs `check`. It replaced the Java core, ships for six platforms, and a clone builds it like a release with `scripts/build.sh`.

> [!assumption] The grouping by topic comes from the maintainer's request of 2026-12-13 in chat to put every requirement on a release grouped by topic. No source record holds it yet, see [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]].
