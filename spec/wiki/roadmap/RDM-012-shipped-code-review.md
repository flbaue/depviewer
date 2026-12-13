---
id: RDM-012
type: roadmap-entry
title: "shipped: code review"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: []
related: []
tags: [roadmap-entry]
kind: "release"
release-key: "m4-code-review"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-049-report-violations-as-sarif]]"}, {"to": "[[FR-050-check-only-the-files-a-change-touches]]"}, {"to": "[[FR-079-run-the-check-in-a-github-action]]"}]
uses: []
---

# shipped: code review

**Deliverable.** `check` reports violations as SARIF, can report only what the changed files cause, and a GitHub Action runs it and shows the violations on the pull request.
