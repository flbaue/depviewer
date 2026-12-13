---
id: ISS-025
type: issue
title: Goal horizons and roadmap entries name no existing release or source
status: open
created: 2026-12-11
updated: 2026-12-11
sources: []
related: ["[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]", "[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]", "[[GOAL-004-one-answer-in-every-interface]]", "[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]", "[[RDM-002-m6-easy-start]]", "[[RDM-003-m8-more-languages]]", "[[RDM-004-m9-explore-and-share]]", "[[RDM-005-m10-module-dependencies]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Goal horizons and roadmap entries name no existing release or source

**What's unresolved.** Since the move to roadmap entries, the goals' horizons name releases that have no roadmap entry, and the roadmap entries name no source.

**Affects.**
- [[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]], line 17: `horizon: "release delivered"`. That release became RDM-001, which `_system/retired-ids.md` retired on 2026-12-10.
- [[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]] and [[GOAL-004-one-answer-in-every-interface]], line 17: `horizon: "release m1-rules-and-check"`. [[GOAL-003-ai-agents-check-and-explain-their-own-changes]]: `horizon: "release m3-agent-interface"`. No roadmap entry exists for m1 to m5, because the migration made entries only for the releases from m6 on.
- [[RDM-002-m6-easy-start]], [[RDM-003-m8-more-languages]], [[RDM-004-m9-explore-and-share]] and [[RDM-005-m10-module-dependencies]] have empty `sources:` and no `> [!assumption]`.

**Context / evidence.** The maintainer chose the releases m3 to m9 in the roadmap report of 2026-12-06 (`_system/log.md`), which followed [[SRC-050-chat-strategic-product-review]]. In the same report the maintainer decided that GOAL-002 "keeps the horizon `m1-rules-and-check`, which delivered `check` and the baseline". Option 1 revisits that decision. Later capture runs wrote the deliverable texts. The maintainer decided that the roadmap holds the releases from m6 on, and that `delivery` says whether a requirement is built (`_system/retired-ids.md`). No page links the roadmap entries. That is expected, because the reverse of `targets:` is a projection. A roadmap entry states a plan, which needs a source. An Issue raised by an inspect rests on the pages and the code it cites, so it names no source.

**Options.**
1. Give the four goals a horizon as a date, or as "delivered" with the date, and link SRC-050 and the capture sources in the entries' `sources:` — recommended: it keeps the decision that the roadmap starts at m6.
2. Create roadmap entries for m1 to m5 so that the horizons point to them — this reverses the decision behind retiring RDM-001.

**Resolution.**
