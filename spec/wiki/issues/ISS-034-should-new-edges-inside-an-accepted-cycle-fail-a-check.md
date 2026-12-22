---
id: ISS-034
type: issue
title: Should new edges inside an accepted cycle fail a check?
status: resolved
created: 2026-12-21
updated: 2026-12-22
sources: []
related: ["[[FR-039-accept-existing-violations-in-a-baseline]]", "[[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]", "[[DT-018-fingerprint]]"]
tags: [issue]
severity: major
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Should new edges inside an accepted cycle fail a check?

**What's unresolved.** Can a team reject additional edges while accepting the existing cycle?

**Affects.** [[FR-039-accept-existing-violations-in-a-baseline]], [[FR-080-mark-the-new-dependencies-of-a-grown-cycle]], [[DT-018-fingerprint]].

**Context / evidence.** [Static review of internal/arch/rules.go](https://github.com/flbaue/depviewer/blob/f17ecfdc7ce6299e9a49b64ad3ccc21351063fcd/internal/arch/rules.go#L81-L104). Baseline A → B → C → A and add A → C. The fingerprint lists the same members. Compare the exit code with the new reference that `--before` can mark.

**Options.**
1. Offer an opt-in check for new internal edges against an earlier model, keeping one report per component.
2. Keep membership as the gate and leave edge review to consumers of the comparison report.

**Resolution.** The maintainer chose option 2 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-039-accept-existing-violations-in-a-baseline]] says that a cycle is accepted by its members and that `check --before` marks a new dependency inside it. A check that fails on new dependencies can still become a requirement of its own, as [[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]] plans for pairs of groups.
