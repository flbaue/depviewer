---
id: SRC-077
type: source
title: "Chat: Design review of m13"
status: ingested
created: 2026-12-31
updated: 2026-12-31
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-31-design-review-of-m13.md"
captured: "2026-12-31"
sha256: 0275589194ca1b91a9eca2ccef5fe4fe449fd329dd4b33e12392a9f1f1f6a722
ingested-pages: ["[[FR-150-open-a-project-in-edit-mode]]", "[[FR-153-save-the-draft-to-the-architecture-file]]", "[[FR-154-accept-violations-in-edit-mode]]", "[[FR-158-review-changes-to-the-architecture-one-by-one]]", "[[RDM-020-m13-edit-mode]]"]
---

# Chat: Design review of m13

The maintainer's decisions to end m13 with a design review, to let edit mode start with a baseline that does not exist yet, and to answer a save conflict in the list of [[FR-158-review-changes-to-the-architecture-one-by-one]].

## Closing round
1. Should a pull request add the review step to the roadmap entry of m13, with the new wording of the three requirements? → Yes.
2. Each answer in a save conflict becomes its own undo step, and a change that depends on another names it right away. Is that OK? → Yes. This replaces two decisions of 2026-12-26 in [[FR-153-save-the-draft-to-the-architecture-file]]: that the answers together are one step, and that an invalid mix is refused.
3. Should the review of changes say *Keep change* and *Put back*, and the save conflict *Take into my draft* and *Leave out*, so that *Accept* is only used for the baseline? → The wording should be clear. The agent takes this as a yes to the wording it recommended.
4. In a save conflict, does taking a rule that needs a group name the group and then take both, and does the app say that *Save* undoes a change that is left out? → Yes, both.

## Decisions in the opening round
- May edit mode start with `--baseline` and a file that does not exist? → Yes, if no other requirement defines it. None does.
- Does a save conflict use the list of FR-158? → Yes.
- What ends m13? → A design review.
