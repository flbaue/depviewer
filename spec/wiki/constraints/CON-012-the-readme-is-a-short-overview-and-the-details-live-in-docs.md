---
id: CON-012
type: constraint
title: The README is a short overview and the details live in docs
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-024-github-issue-8-clean-up-readme-short-overview-and-goal-move-details-into-separate]]", "[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-074-the-readme-is-longer-than-its-constraint-allows]]", "[[ISS-176-three-links-and-references-name-headings-that-no-longer-exis]]"]
tags: [constraint]
category: organizational
---

# The README is a short overview and the details live in docs

**Constraint.** The README answers only what depviewer is, why to use it and how to try it, in about 80 lines: description, screenshot, one line per language, three lines of usage, what the beta means for exported views, a list of the documents, a short AI notice, contributing and license. Everything else lives in the files in `docs/`. The README links to those a user starts from. Text is not repeated between the README, the quick start and the reference docs.

**Rationale / origin.** The README had grown into a 120-line manual, so a newcomer had to read a lot before knowing whether depviewer was for them. The maintainer ([[STK-004-maintainer]]) moved the details out in issue 8 and kept the rule in the agent guide's workflow.

**Impact.** A behaviour change updates the matching file in `docs/`, and the README only when the overview changes. Repeated text would drift apart, so the docs link to each other instead.
