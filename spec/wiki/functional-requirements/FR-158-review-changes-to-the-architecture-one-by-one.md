---
id: FR-158
type: functional-requirement
title: Review changes to the architecture one by one
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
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
delivery:
delivery-checked:
---

# Review changes to the architecture one by one

## Rationale

An agent and a developer both change the architecture file. Each must see what the other changed and what it means, and be able to correct it.

## Requirement

The file is where they meet. depviewer lists the changes between the architecture file and its version in the last commit, one entry per view, group and rule that was added, changed or deleted, with what changed in it: name, parent, patterns, assignments, order or options. Each entry says how many violations it adds and removes, by the core's own check.

- **In edit mode** the user goes through the list. *Accept* keeps a change, *Edit* opens it in its usual form, and *Reject* puts the committed state of that entry back into the [[DT-033-draft]]. *Save* writes the result ([[FR-153-save-the-draft-to-the-architecture-file]]). An accepted mark lasts until edit mode ends. The commit settles the changes.
- **On the command line** `depviewer describe --changes` prints the same list as text, or as JSON with `--format json`, so an agent sees what a developer changed. An MCP tool returns the JSON.
- **Another base:** `--since <commit>` or `--since-file <file>`. This is the only part of edit mode that needs Git. Without Git or a commit, edit mode compares with the file as it was opened, and the command asks for `--since-file`.
- **Reading the commit** runs no program the repository's Git configuration names, as in [[FR-129-evaluate-change-coupling-and-hotspots-from-the-git-history]].

> [!assumption] The option names are the agent's proposal.

## Acceptance criteria

- [ ] In a copy of the fixture under Git, an agent's edit of the file that adds a pattern to Domain and a `forbid` rule gives two entries, each with its number of violations.
- [ ] Rejecting the rule and saving leaves the pattern in the file and removes the rule.
- [ ] After the developer changes a rule in edit mode and saves, `describe --changes --format json` names that rule and the changed option.
- [ ] Text and JSON name the same changes as edit mode, and a file equal to the commit gives an empty list.
- [ ] Without Git, edit mode opens and compares with the file as opened.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
