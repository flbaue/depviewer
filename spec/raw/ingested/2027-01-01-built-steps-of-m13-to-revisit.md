# The built steps of m13 to revisit

Source: chat between the maintainer and Claude on 2027-01-01, in the design review of m13. Drafted by the agent.

## Background

RDM-020 says that every screen of edit mode and the viewer is compared with its design before the tag, and that the maintainer decides on each difference. The steps built before they had a design come first. Their designs are on the page "Revisit: built steps" of the maintainer's private canvas: https://claude.ai/artifact/9JC9K5AmBofPg2fpwNcDsb

Claude compared that page with the app. The four screens of a save (FR-153) are built as designed with FR-158. Eight screens differ:

| Screen | Today | Design |
|---|---|---|
| Start (FR-150) | Two equal buttons. Nothing says what the draft would hold | Says which groups and rules the draft has and what it breaks today. The draft is the main button |
| After "Start with a draft" (FR-150) | The panel shows the rules | "Check the draft" with three steps: name the groups, correct the order, save. "Overview" leads to the rules and "Next steps" back |
| After "Start with an empty view" (FR-150) | Offers "Add rule", although there is no group a rule could name | Leads to the first group. Rules come after it |
| Start on a phone (FR-150) | The start stands below the tree | The start shows first and in full. The tree follows after the choice |
| A package was put into a group (FR-151) | The bar says "added 17 violations". The open packages close, and the panel does not say which rule breaks | The rows stay open. The effect, the rule and Undo stand next to the choice |
| A new group (FR-151) | The panel still shows what was selected before | The new group is selected and offers the code that is in no group |
| Saved with a wrong pattern line (FR-151, FR-153) | Save does not mention the line that is only in the field | Save names the line it left out. The field suggests the right word |
| The causes of an incomplete scan (FR-148, FR-164) | A cause is written out for each language. The line in the header leads nowhere | Each cause once, with what to try. The header leads to the list. The Kotlin version has a section of its own, because it is no cause |

## Answers to the agent's questions

1. What should happen with the eight screens? → All eight, wiki first: the wiki changes in a pull request of their own, then the code.
2. How long do the next steps after the draft stay available? → Until the first save. Undoing back to the two starts takes them away too.
3. When does the box with the effect of a step show in the details? → For the selected element: when the last step changed the element or group that is selected, by the list or by dragging. It goes with the next step or selection. No box when nothing changed. The bar always has the numbers.
4. For which wrong lines does the app suggest another one? → For a wrong word before the colon: an abbreviation or a typo of module, package, path, type or ext. Other wrong lines only say what is wrong.
5. May the user see the code on a phone before choosing a start? → No, the choice comes first. Undo leads back to it.
6. When does a group offer the code that is in no group? → While it is empty, 20 entries at a time. After the first one is added the list stays until the user selects something else.
7. Does an empty view offer the rule "no cycles", which needs no group? → No rules before a group. A rule that is already in the file still shows and can be edited.
8. How is the code delivered? → In three pull requests: the start (FR-150), groups and patterns (FR-151), the causes of a scan (FR-148 and FR-164).
9. ISS-223 asks which step of m13 rebuilds the save conflict. PR 184 does it together with FR-158. Does that answer close the Issue? → Yes.
10. Does the line "Scan incomplete: 1 cause" in the header replace the languages with their errors (FR-119)? → No. The languages stay, and the line comes next to them and leads to the list.
11. When are two entries the same cause in the list and in the number? → When message and advice are the same, whatever the code. A skipped module counts the same way, with its reason.

## Details from the design page

- The steps after the draft have the buttons *Rename* and *Edit layers*. The first step says, for the fixture, that "domain, service" holds two packages that depend on each other, so they share a layer.
- The suggestion for a wrong line reads "Did you mean package:com.example.notify?" with the button *Use it*.
- The header says "Scan incomplete: 1 cause".
