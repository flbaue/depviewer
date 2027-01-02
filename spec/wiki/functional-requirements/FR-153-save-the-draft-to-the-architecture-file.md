---
id: FR-153
type: functional-requirement
title: Save the draft to the architecture file
status: draft
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-077-chat-design-review-of-m13]]", "[[SRC-079-chat-the-differences-between-m13-and-its-design]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-149-shape-the-architecture-in-edit-mode]]"]
building-blocks: ["[[BB-018-edit-server]]", "[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]", "[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery: implemented
delivery-checked: 2027-01-01T21:14:48+00:00
---

# Save the draft to the architecture file

## Rationale

CI and agents read the architecture file, so it must change only on purpose and never lose what someone else wrote.

## Requirement

Only *Save* writes the draft, to the file given with `--rules` or `architecture.json` in the first folder. It writes the whole file or nothing. The file stays a valid architecture file ([[CON-004-the-architecture-file-is-json-and-a-superset-of-the-views-format]]): fields the app does not know, such as those of a later version, and `exclude` are kept, and what the core resolved is left out.

When the file changed since it was opened or saved, by an agent or an editor, *Save* does not write. It lists what changed in the file, `exclude` and other fields included, as [[FR-158-review-changes-to-the-architecture-one-by-one]] shows changes, and the user takes or rejects each one. The user's own changes stay in the draft. Where both changed the same entry, the app shows both versions and the user picks one. Nothing is merged without the user's choice.

The maintainer decided on 2026-12-26, when the plan was approved:

- **Format.** The whole file is written with an indent of two spaces, as `depviewer init` does. A file that has the draft's values already is not written.
- **A deleted file** is written anew only after the user confirms.
- **A changed `exclude`** needs a new scan. The app says so and advises to rescan ([[FR-155-rescan-in-edit-mode]]).

The maintainer decided on 2026-12-31 how the user answers ([[SRC-077-chat-design-review-of-m13]]):

- **The list** is the one of [[FR-158-review-changes-to-the-architecture-one-by-one]], with the file as it was opened or last saved as the base. *Take into my draft* takes a change, *Leave out* does not, and the app says that *Save* then undoes it in the file. Where both changed the same entry, the choice is *Take the file's* or *Keep mine*.
- **Each answer is a step** of the draft, with undo and with its effect on the violations. A second *Save* writes the file.
- **The numbers** of each entry say what taking it adds to the draft and removes from it, with the places. Without this, a file that lacks an option of the draft seems to change nothing ([[SRC-079-chat-the-differences-between-m13-and-its-design]]).
- **An answer that needs another one** names it, and then both are given together, as putting back does in [[FR-158-review-changes-to-the-architecture-one-by-one]]. So no invalid mix can arise.

## Acceptance criteria

- [ ] After a save, `depviewer check` reports the violations the app showed.
- [ ] A copy of `test/fixture-architecture.json` with an `exclude` list and an unknown field in the root, a view, a group and a rule has the same JSON values after it is opened and saved.
- [ ] When the file changes outside after opening, *Save* leaves it byte-identical until the user has decided on every change.
- [ ] When an agent adds a rule while the draft holds a new group, taking the rule and saving gives a file with both.
- [ ] When an agent changes `exclude` meanwhile, *Save* lists that, and taking it keeps the agent's list.
- [ ] After two answers, one undo takes back only the second.
- [ ] When an agent adds a group and a rule that names it, taking only the rule names the group and takes both.
- [ ] When the file cannot be written, the app says so and keeps the draft.
- [ ] In the fixture, the draft sets `strict` on `layering` and the file changes the severity of the same rule meanwhile. The entry says that the file's version removes 7 violations, and lists their places.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
