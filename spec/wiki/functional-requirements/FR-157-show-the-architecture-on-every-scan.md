---
id: FR-157
type: functional-requirement
title: Show the architecture on every scan
status: draft
created: 2026-12-23
updated: 2026-12-26
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-040-show-rule-violations-in-the-viewer]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-004-one-answer-in-every-interface]]"]
delivery: implemented
delivery-checked: "2026-12-26T16:04:57+00:00"
---

# Show the architecture on every scan

## Rationale

`check`, `query allowed` and `describe` find `architecture.json`, but a plain scan shows none of its groups and rules. Without editing in the viewer ([[FR-156-make-the-viewer-read-only]]) it would show no architecture at all.

## Requirement

A scan that writes the viewer reads `architecture.json` in the first scanned folder and shows its views, rules and violations, as `check --out` does. `--rules <file>` names another file. `--views` is gone: it exits 2 with a message that names `--rules`.

- **Without the file** the viewer shows the plain tree, and the scan prints one hint that names `depviewer edit`.
- **An invalid file** ends the scan with exit code 2, as `check` does, whatever the output.
- **Broken rules** do not change the exit code of a scan. Failing stays the task of `check`.
- **Accepted violations** show only in the viewer that `check --baseline … --out …` writes. The scan has no `--baseline`.
- **A `.json` output** holds the model only, as before. The file's `exclude` list still applies.
- **The MCP tool `scan`** takes `rules` in place of `views`.

The PR that builds this updates [[FR-009-write-the-viewer-or-the-model]], [[FR-116-exclude-folders-from-a-scan]], [[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]] and the other pages and docs that name `--views`.

## Acceptance criteria

- [ ] `depviewer test/fixture` with an `architecture.json` in that folder shows the groups and violations that `check --out` shows, and exits 0.
- [ ] Without the file, the scan exits 0 and its hint names `depviewer edit`.
- [ ] With a malformed `architecture.json`, the scan exits 2 and names the file.
- [ ] `depviewer --views x.json test/fixture` exits 2 and names `--rules`.

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
