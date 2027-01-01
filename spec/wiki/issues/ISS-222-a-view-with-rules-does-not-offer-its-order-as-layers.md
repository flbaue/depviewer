---
id: ISS-222
type: issue
title: A view with rules does not offer its order as layers
status: open
created: 2027-01-01
updated: 2027-01-01
sources: []
related: ["[[BB-018-edit-server]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A view with rules does not offer its order as layers

**What's unresolved.** [[FR-152-edit-rules-with-forms]] says that the view offers its present order of groups as `layers`. Edit mode offers it only while the view has no rule at all. Which one is meant?

**Affects.** [[FR-152-edit-rules-with-forms]], [[BB-018-edit-server]].

**Context / evidence.** Read and tried on 2027-01-01 at commit `7d0b898`.

- **The requirement**, under "From the picture": "The view offers its present order of groups as `layers`." It names no condition, and no criterion covers the offer.
- **The code.** `rulesSection()` shows *Use this order as layers* only when the view has no rules ([`viewer/28-rules.js`](https://github.com/flbaue/depviewer/blob/7d0b898/viewer/28-rules.js#L59)). `docs/edit-mode.md` and the description of [PR 176](https://github.com/flbaue/depviewer/pull/176) say "a view without rules". The deviations listed there do not name it.
- **Trial** in headless Chromium with the draft that `depviewer init` writes for `test/fixture`. Without rules, the button shows. With only its `no-cycles` rule, it does not, although the view has no `layers` rule.
- **Another way exists.** *Add rule* with the kind `layers` opens the form with the same order filled in.

The delivered requirement is linked from this text only, because a back-link would set off a drift check.

**Options.**
1. Write the condition into the requirement and confirm its delivery in the same run. (Recommended: the form for a new `layers` rule gives the same result, so nothing is out of reach.)
2. Offer the button in every view without a `layers` rule. This is a small change in the viewer, and the design needs a place for it in the list of rules.

**Resolution.** Open.
