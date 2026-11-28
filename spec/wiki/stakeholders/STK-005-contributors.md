---
id: STK-005
type: stakeholder
title: Contributors
status: accepted
created: 2026-11-27
updated: 2026-11-28
sources: ["[[SRC-006-contributing-guide]]"]
related: []
tags: [stakeholder]
aliases:
role: contributor
influence: low
interest: medium
provides:
receives:
nature: person
context_role: none
---

# Contributors

**Snapshot.** People who report issues or send pull requests, with or without AI assistance. This is
a small hobby project, so responses can take time.

**Goals.**
- Get a wrong or missing dependency fixed by reporting a minimal snippet.
- Get a change merged by following the workflow in AGENTS.md.

**Concerns / pains.**
- They are responsible for AI-generated code they submit and must disclose the tool.
- `scripts/check.sh` must pass, and they must say what they tried by hand.
- For a feature or behaviour change, they open an issue first and wait for the maintainer to approve the plan there.

**Interactions.** [[CC-005-spec-first-then-test-driven]].
