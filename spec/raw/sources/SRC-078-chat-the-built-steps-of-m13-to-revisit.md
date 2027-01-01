---
id: SRC-078
type: source
title: "Chat: The built steps of m13 to revisit"
status: ingested
created: 2027-01-01
updated: 2027-01-01
tags: [source]
source-type: transcript
origin: "raw/ingested/2027-01-01-built-steps-of-m13-to-revisit.md"
captured: "2027-01-01"
sha256: dba0e64f3748a0bef9bb83de3f261965f1b2ff48e0f21f18892c0b7c41514b19
ingested-pages: ["[[FR-148-say-how-to-complete-a-scan]]", "[[FR-150-open-a-project-in-edit-mode]]", "[[FR-151-group-code-on-a-draft]]", "[[FR-164-report-when-kotlin-is-read-with-another-version]]", "[[RDM-020-m13-edit-mode]]", "[[ISS-223-the-roadmap-does-not-say-when-the-save-conflict-is-rebuilt]]"]
---

# Chat: The built steps of m13 to revisit

The maintainer's decisions on the eight screens of m13 that were built before they had a design and differ from it.

## Closing round
1. Does an empty view offer the rule "no cycles", which needs no group? → No rules before a group. A rule that is already in the file still shows and can be edited.
2. How is the code delivered? → In three pull requests: the start, groups and patterns, the causes of a scan.
3. Does the answer that PR 184 rebuilds the save conflict together with [[FR-158-review-changes-to-the-architecture-one-by-one]] close [[ISS-223-the-roadmap-does-not-say-when-the-save-conflict-is-rebuilt]]? → Yes.
4. Does the line "Scan incomplete" in the header replace the languages with their errors ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]])? → No. It comes next to them and leads to the list of causes.
5. When are two entries the same cause in that list? → When message and advice are the same, whatever the code. A skipped module counts with its reason.

## Decisions in the opening round
- All eight screens are changed to match the design, and the wiki comes first.
- The next steps after the draft stay until the first save. Undoing back to the two starts takes them away too.
- The box with the effect of a step shows for the selected element, when the last step changed it. The bar always has the numbers.
- The app suggests a pattern line only for a wrong word before the colon.
- On a phone the choice of a start comes before the code.
- A group offers the code that is in no group while it is empty. After the first addition the list stays until the user selects something else.
