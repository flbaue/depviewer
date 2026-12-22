---
id: FR-077
type: functional-requirement
title: Explain each command in its help
status: review
created: 2026-12-06
updated: 2026-12-22
sources: ["[[SRC-048-chat-the-cli-help-and-misuse-for-agents]]", "[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-046-document-depviewer-for-ai-agents]]", "[[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]", "[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order: 3
goal: []
delivery: implemented
delivery-checked: "2026-12-22T19:30:00Z"
---

# Explain each command in its help

## Rationale

An agent learns a CLI from its help, usually right after an error ([[STK-003-ai-coding-agents]]). Today `--help` leaves out the options of `check`, prints the same page for every command and points to docs only a clone has.

## Requirement

`depviewer --help` prints a short overview: the commands, the scan options, the scan's exit codes ([[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]) and links to the docs, [[FR-046-document-depviewer-for-ai-agents|docs/agents.md]] included. `depviewer check --help` prints every option of `check` and its exit codes. `depviewer query --help`, and `--help` after a query command, print every query command and option, the exit codes, the selector kinds, `*` and `**`, and how a view key from a report becomes a selector. The JSON fields stay in the docs, which the help links. A release build links the docs at its own tag. A build from a clone, and a release build without a version (`dev`), name the local files.

## Acceptance criteria

- [ ] `check --help` names `--rules`, `--view`, `--model`, `--format`, `--out`, `--baseline`, `--update-baseline`, `--fail-on`, `--cp`, `--no-tests` and `--title`, and exits 0.
- [ ] `query --help` and `query path --help` print the same page, which names the five query commands, `--model`, `--level`, `--format`, `--no-tests`, `--cp`, `--title`, `*`, `**` and the selector for a `T:` key.
- [ ] `--help` of a release build `v1.2.3` links `https://github.com/flbaue/depviewer/blob/v1.2.3/docs/usage.md` and `…/docs/agents.md`, and names no path of a clone.
- [ ] `--help` of a build from a clone, and of a release build without a version, names `docs/usage.md` and `docs/agents.md`.
- [ ] `--help` names the scan's exit codes 0, 1 and 2.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
