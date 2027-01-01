# The differences between m13 and its design

Source: chat between the maintainer and Claude on 2027-01-01, in the design review of m13. Drafted by the agent.

## Background

RDM-020 says that every screen of edit mode and the viewer is compared with its design before the tag, and that the maintainer decides on each difference. Claude compared the app at `5a63e89` with the maintainer's private canvas: https://claude.ai/artifact/9JC9K5AmBofPg2fpwNcDsb

The flows and the numbers match. These points differ:

| # | App | Design |
|---|---|---|
| 1 | When both changed the same rule, a save conflict says "Changes no violation". The number compares the file with its old version, not with the draft | "The file's version removes 7 violations", with the places |
| 2 | "What changed" shows the JSON, such as "strict", "Before: nothing", "Now: true" | The words of the rule form, such as "No dependency may skip a layer: no → yes" |
| 3 | After a rescan that skipped code the bar says "Scan: no violation appeared or went away." | "Scan: code was skipped." |
| 4 | An open change leaves all arcs of broken rules red | Only the arcs it breaks are red, and its group is highlighted |
| 5 | A row of the list says "changed" or "added" | It says what changed, such as "Pattern added" |
| 6 | Patterns show the whole list before and after | Only the added and removed lines |
| 7 | A new view is one entry | Its groups and rules are entries too |
| 8 | Places outside the project are types: 8 places | They are packages with all lines: 6 places |
| 9 | Choosing a violation hides the other arcs | It dims them. A removed violation has the label "Removed violation" |
| 10 | After an edit the entry does not show the edit | "If it is broken, in your draft: error → warning" |
| 11 | A missing Kotlin compiler is two causes with the same advice | (not drawn) |

Small differences: bar texts, the strip for a changed file, a description shown twice, a missing space in "cycleBreaks 3 rules", the look of disabled buttons, the divider before *Rescan*, red headings, the place of *Open…* and the text size on a phone.

## Answers to the agent's questions

1. Which of points 1 to 6 are fixed before the release? → All.
2. Is a new view one entry, or are its groups and rules entries too (7)? → One entry. The design and FR-158 change.
3. Which of points 8 to 11 are fixed now? → All four.
4. What happens with the small differences? → All are fixed in one pull request.
5. FR-135 says that a selection hides the other arcs. Where does the app dim them instead (9)? → Only for a violation chosen in an open change: in the list of changes, in a save conflict and in the baseline step. Every other selection hides them.
6. When are the causes of point 11 one? → When both have the code `toolchain-missing` and the same advice. Everything else keeps the rule that message and advice are the same.
7. Which entries of a save conflict count their violations against the draft (1)? → All of them. The list of changes since a commit keeps its numbers for the file.
8. How is this delivered? → The wiki first, in a pull request of its own. Then three for the code: the review of changes with the save conflict (1, 2, 4 to 6, 8 to 10), the rescan and the causes (3, 11), and the small differences.
