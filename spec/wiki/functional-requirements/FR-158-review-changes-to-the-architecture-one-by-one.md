---
id: FR-158
type: functional-requirement
title: Review changes to the architecture one by one
status: draft
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-077-chat-design-review-of-m13]]", "[[SRC-079-chat-the-differences-between-m13-and-its-design]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-149-shape-the-architecture-in-edit-mode]]"]
building-blocks: ["[[BB-018-edit-server]]", "[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]", "[[BB-015-mcp-server]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]", "[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]"]
delivery: implemented
delivery-checked: 2027-01-01T21:14:48+00:00
---

# Review changes to the architecture one by one

## Rationale

An agent and a developer both change the architecture file. Each must see what the other changed and what it means, and be able to correct it.

## Requirement

The file is where they meet. depviewer lists the changes between the architecture file and its version in the last commit, one entry per view, group and rule that was added, changed or deleted, with what changed in it: name, parent, patterns, assignments, order or options. Every other changed field of the file, such as `exclude`, is an entry too. An added view is one entry with all its groups and rules ([[SRC-079-chat-the-differences-between-m13-and-its-design]]), and so is a deleted one.

Each entry says how many violations it adds and removes: the core checks the file as it is and with only this entry put back, and compares. Putting an entry back also puts back the entries without which the file would be invalid or the entry would lose the group it is in, after the app has named them, and the entry's numbers include them. For a new group and a new rule that names it, putting back the group puts back the rule too, while putting back the rule keeps the group. A change of `exclude` shows no numbers, because its effect needs a new scan.

- **In edit mode** the user goes through the list. *Keep change* keeps it, *Edit* opens it in its usual form, and *Put back* puts the committed state of that entry back into the [[DT-033-draft]]. *Save* writes the result ([[FR-153-save-the-draft-to-the-architecture-file]]). The mark of a kept change lasts until edit mode ends. *Accept* is only used for violations ([[FR-154-accept-violations-in-edit-mode]], [[SRC-077-chat-design-review-of-m13]]). The commit settles the changes.
- **What an entry shows** ([[SRC-079-chat-the-differences-between-m13-and-its-design]]):
  - A row of the list says what changed, such as "Pattern added". The entry says it in the words of the rule form, with the default of an option that the file leaves out. Of patterns it shows only the added and removed lines.
  - The violations are listed by [[DT-027-place]], with the lines. One that is no place, such as an element in no group or a cycle, is listed by its name. While the entry is open, of the arcs that break a rule only those of its violations are marked, as [[FR-141-label-the-arcs-and-rows-that-break-rules]] says for errors and warnings. The row of a changed group is highlighted.
  - Choosing a violation fades the other arcs. One that the change removes has the label "Removed violation".
  - After *Edit*, the entry also shows what the draft has instead.
- **On the command line** the new command `depviewer changes` prints the same list as text, or as JSON with `--format json`, so an agent sees what a developer changed. An MCP tool returns the JSON. The command scans, or takes `--model`, with the options of `check`. It exits 0 when it could compare, and 2 when the scan, a file or Git fails.
- **Another base:** `changes` and `edit` take `--since <commit>` or `--since-file <file>`. After a pull or in a pull request, the changes are committed already, so the user or agent names the commit last seen or the branch the work goes to. With a branch, the base is the commit where the work left it (`git merge-base`). Only this comparison needs Git. Without Git or a commit, edit mode compares with the file as it was opened, and the command asks for `--since-file`.
- **Reading the commit** runs no program the repository's Git configuration names, as in [[FR-129-evaluate-change-coupling-and-hotspots-from-the-git-history]].

> [!assumption] The names of the command and its options are the agent's proposal.

## Acceptance criteria

- [ ] In a copy of the fixture with `test/fixture-architecture.json` committed as its architecture file, an agent adds the pattern `package:com.example.notify` to Domain and a rule that forbids Domain to depend on Service. That gives two entries: the pattern with 17 added violations, and the rule with 1.
- [ ] With a new group and a new rule that names it, putting back the rule keeps the group. Putting back the group names the rule and removes both.
- [ ] With a deleted group and a deleted rule that named it, putting back the rule names the group and restores both.
- [ ] When the target branch changed the file after the work left it, `changes --since <target branch>` does not list that change.
- [ ] After the change of the first criterion is committed, `changes` lists nothing, and `changes --since HEAD~1` lists the same two entries.
- [ ] A changed `exclude` list is an entry without numbers.
- [ ] Putting back the rule and saving leaves the pattern in the file and removes the rule.
- [ ] After the developer changes a rule in edit mode and saves, `changes --format json` names that rule and the changed option.
- [ ] Text and JSON name the same changes as edit mode, and a file equal to the commit gives an empty list.
- [ ] The first entry of the first criterion shows only the added pattern and lists the 17 violations at 5 places, one for each pair of a file and an external package. Only their arcs are red while it is open.
- [ ] The list says "Pattern added" for it, and the row of Domain is highlighted while it is open.
- [ ] Choosing one of its violations fades the other arcs, and none is hidden.
- [ ] When the change takes `strict` from `layering`, choosing one of the 7 removed violations shows its arc with the label "Removed violation".
- [ ] A changed `strict` on `layering` shows as "No dependency may skip a layer: no → yes".
- [ ] When the user changes the severity of that rule with *Edit*, the entry shows the old and the new severity of the draft.
- [ ] A new view with groups and a rule is one entry.
- [ ] Without Git, edit mode opens and compares with the file as opened.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
