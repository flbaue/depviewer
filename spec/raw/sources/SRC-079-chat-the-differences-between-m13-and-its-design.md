---
id: SRC-079
type: source
title: "Chat: The differences between m13 and its design"
status: ingested
created: 2027-01-01
updated: 2027-01-02
tags: [source]
source-type: transcript
origin: "raw/ingested/2027-01-01-differences-between-m13-and-its-design.md"
captured: "2027-01-01"
sha256: fd1effbe2a4ec5ee8227032967990eb2fb0b98be637fcdc4ec5c01e3d7ab89ff
ingested-pages: ["[[FR-134-choose-view-depth-and-order-in-one-header]]", "[[FR-135-isolate-the-arcs-of-a-selection]]", "[[FR-148-say-how-to-complete-a-scan]]", "[[FR-153-save-the-draft-to-the-architecture-file]]", "[[FR-154-accept-violations-in-edit-mode]]", "[[FR-155-rescan-in-edit-mode]]", "[[FR-158-review-changes-to-the-architecture-one-by-one]]", "[[RDM-020-m13-edit-mode]]", "[[RS-006-review-the-architecture-changes-of-an-agent]]"]
---

# Chat: The differences between m13 and its design

The maintainer's decisions on the differences that the design review of m13 found.

## Closing round
1. [[FR-135-isolate-the-arcs-of-a-selection]] hides the other arcs of a selection. Where does the app dim them instead? → Only for a violation chosen in an open change: in the list of changes, in a save conflict and in the baseline step.
2. When are a skipped module and the errors that follow from it one cause? → When both have the code `toolchain-missing` and the same advice. Everything else keeps the rule of [[SRC-078-chat-the-built-steps-of-m13-to-revisit]].
3. Which entries of a save conflict count their violations against the draft? → All of them. The list of changes since a commit keeps its numbers for the file.
4. How is this delivered? → The wiki first, then three pull requests: the review of changes with the save conflict, the rescan and the causes, and the small differences.

## Decisions in the opening round
- All differences are fixed before the release, the small ones in one pull request.
- A new view stays one entry. The design and [[FR-158-review-changes-to-the-architecture-one-by-one]] change.
