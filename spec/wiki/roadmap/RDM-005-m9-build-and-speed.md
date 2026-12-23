---
id: RDM-005
type: roadmap-entry
title: "m9: module dependencies"
status: draft
created: 2026-12-10
updated: 2026-12-23
sources: ["[[SRC-050-chat-strategic-product-review]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m9-build-and-speed"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-101-read-declared-module-dependencies-from-build-files]]"}, {"to": "[[FR-102-show-undeclared-and-unused-module-dependencies]]"}, {"to": "[[FR-103-check-module-dependencies-against-the-build-files]]"}]
uses: []
---

# m9: module dependencies

**Deliverable.** depviewer reads the module dependencies the build files declare, shows the undeclared and unused ones and checks module dependencies against the build files. The release key is still the one of the release that also held the scan speed, now [[RDM-015-m9-scan-speed-and-the-cache]]. When it and [[RDM-015-m9-scan-speed-and-the-cache]] are both delivered, the maintainer tags them together. The tag is planned as `v0.10.0`.
