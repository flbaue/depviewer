---
id: RDM-015
type: roadmap-entry
title: "m9: scan speed and the cache"
status: draft
created: 2026-12-13
updated: 2026-12-23
sources: ["[[SRC-050-chat-strategic-product-review]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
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

**Deliverable.** Repeated scans get faster and leave less behind: they reuse the results of unchanged files, rescan when files change and remove old cache folders. These requirements were planned for [[RDM-005-m9-build-and-speed]] and ship with it. They are a release of their own because their topic is speed and the cache, not the build files. When it and [[RDM-005-m9-build-and-speed]] are both delivered, the maintainer tags them together. The tag is planned as `v0.10.0`.
