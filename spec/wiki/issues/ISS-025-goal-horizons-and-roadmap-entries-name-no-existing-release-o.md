---
id: ISS-025
type: issue
title: Goal horizons and roadmap entries name no existing release or source
status: resolved
created: 2026-12-11
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: ["[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]", "[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]", "[[GOAL-004-one-answer-in-every-interface]]", "[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]", "[[RDM-002-m6-easy-start]]", "[[RDM-003-m7-more-languages]]", "[[RDM-004-m8-explore-and-share]]", "[[RDM-005-m9-build-and-speed]]", "[[RDM-006-shipped-scanning]]", "[[RDM-007-shipped-languages]]", "[[RDM-008-shipped-explore-the-structure]]", "[[RDM-009-shipped-views-and-the-architecture-file]]", "[[RDM-010-shipped-rules-and-check]]", "[[RDM-011-shipped-agent-interface]]", "[[RDM-012-shipped-code-review]]", "[[RDM-013-shipped-one-go-binary]]", "[[RDM-014-m6-mixed-repositories]]", "[[RDM-015-m9-scan-speed-and-the-cache]]", "[[RDM-016-m10-answers-at-a-glance]]", "[[RDM-017-m11-structure-over-time]]", "[[RDM-018-m12-modularity-summary]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-14
---

# Goal horizons and roadmap entries name no existing release or source

**What's unresolved.** Since the move to roadmap entries, the goals' horizons name releases that have no roadmap entry, and the roadmap entries name no source.

**Affects.**
- [[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]], line 17: `horizon: "release delivered"`. That release became RDM-001, which `_system/retired-ids.md` retired on 2026-12-10.
- [[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]] and [[GOAL-004-one-answer-in-every-interface]], line 17: `horizon: "release m1-rules-and-check"`. [[GOAL-003-ai-agents-check-and-explain-their-own-changes]]: `horizon: "release m3-agent-interface"`. No roadmap entry exists for m1 to m5. Since 2026-12-13 the delivered requirements are on `shipped-` releases grouped by topic ([[RDM-006-shipped-scanning]] to [[RDM-013-shipped-one-go-binary]]), whose keys name no historical release.
- [[RDM-002-m6-easy-start]] to [[RDM-017-m11-structure-over-time]] have empty `sources:`. Since 2026-12-13 each carries a `> [!assumption]`. The entries of m6 to m9 credit their scope to the roadmap report of 2026-12-06, and [[RDM-014-m6-mixed-repositories]] cites [[SRC-058-findings-from-scanning-depviewer-with-itself]]. The grouping by topic, the splits and the tags come from the maintainer's requests in chat of 2026-12-13, which no source record holds. [[RDM-016-m10-answers-at-a-glance]] marks its place after m9 as the agent's assumption.

**Context / evidence.** The maintainer chose the releases m3 to m9 in the roadmap report of 2026-12-06 (`_system/log.md`), which followed [[SRC-050-chat-strategic-product-review]]. In the same report the maintainer decided that [[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]] "keeps the horizon `m1-rules-and-check`, which delivered `check` and the baseline". Option 1 revisits that decision. Later capture runs wrote the deliverable texts. The maintainer decided on 2026-12-10 that the roadmap holds the releases from m6 on, and that `delivery` says whether a requirement is built (`_system/retired-ids.md`). On 2026-12-13 the maintainer asked to put every requirement on a release grouped by topic, which put the delivered requirements on the roadmap again. No page links the roadmap entries. That is expected, because the reverse of `targets:` is a projection. A roadmap entry states a plan, which needs a source. An Issue raised by an inspect rests on the pages and the code it cites, so it names no source.

**Options.**
1. Give the four goals a horizon as a date, or as "delivered" with the date, and link [[SRC-050-chat-strategic-product-review]] and the capture sources in the entries' `sources:` — recommended: the `shipped-` releases are grouped by topic, so they cannot stand for the historical releases m1 to m5.
2. Give the `shipped-` releases the keys of m1 to m5 where the topic matches, so that the horizons point to them — the keys would then name a scope those releases did not have.

**Resolution.** Decided by the maintainer in chat on 2026-12-14 ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]), a variant of option 1. Each goal's horizon names the tag that delivered it: [[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]] and [[GOAL-004-one-answer-in-every-interface]] `delivered in v0.1.0 (2026-12-05)`, the first tag with `check` and the baseline, [[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]] the same, the first release binary, and [[GOAL-003-ai-agents-check-and-explain-their-own-changes]] `delivered in v0.2.0 (2026-12-08)`, the first tag with the agent interface. The four goals are back to `review`. Every roadmap entry cites [[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]] for the grouping by topic and the tags, and [[RDM-002-m6-easy-start]], [[RDM-003-m7-more-languages]], [[RDM-004-m8-explore-and-share]], [[RDM-005-m9-build-and-speed]] and [[RDM-015-m9-scan-speed-and-the-cache]] also cite [[SRC-050-chat-strategic-product-review]], which the roadmap report of 2026-12-06 followed. [[RDM-014-m6-mixed-repositories]] cites [[SRC-058-findings-from-scanning-depviewer-with-itself]] and [[RDM-016-m10-answers-at-a-glance]] [[SRC-057-chat-query-and-check-output-an-agent-can-read-at-a-glance]], which planned their requirements. The assumption markers are gone.
