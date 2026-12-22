---
id: ISS-036
type: issue
title: How can CI catch new violations in unchanged callers?
status: resolved
created: 2026-12-21
updated: 2026-12-22
sources: []
related: ["[[FR-050-check-only-the-files-a-change-touches]]", "[[FR-039-accept-existing-violations-in-a-baseline]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# How can CI catch new violations in unchanged callers?

**What's unresolved.** How should a team detect a regression when only the target or the rules change?

**Affects.** [[FR-050-check-only-the-files-a-change-touches]], [[FR-039-accept-existing-violations-in-a-baseline]].

**Context / evidence.** [Static review of internal/cli/review.go](https://github.com/flbaue/depviewer/blob/f17ecfdc7ce6299e9a49b64ad3ccc21351063fcd/internal/cli/review.go#L175-L192). Move Customer from an allowed group to a forbidden group in the architecture file. Its caller stays unchanged. Compare a full check with `--changed` listing only the architecture file. The source filter intentionally omits the caller.

**Options.**
1. Compare complete evaluations of base and head with their respective rules and report newly failing dependencies.
2. Keep the source filter and document a full baseline check for changes to targets or rules.

**Resolution.** The maintainer chose option 2 on 2026-12-22, when they accepted the recommendations on all open Issues. `docs/code-review.md` says which violations `--changed` does not report and that the whole project needs a check as well.
