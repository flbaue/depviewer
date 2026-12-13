---
id: RDM-012
type: roadmap-entry
title: "shipped: code review"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: []
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "shipped-code-review"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-049-report-violations-as-sarif]]"}, {"to": "[[FR-050-check-only-the-files-a-change-touches]]"}, {"to": "[[FR-079-run-the-check-in-a-github-action]]"}]
uses: []
---

# shipped: code review

**Deliverable.** `check` reports violations as SARIF, can report only what the changed files cause, and a GitHub Action runs it and shows the violations on the pull request.

> [!assumption] The grouping by topic comes from the maintainer's request of 2026-12-13 in chat to put every requirement on a release grouped by topic. No source record holds it yet, see [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]].
