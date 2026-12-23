---
id: FR-129
type: functional-requirement
title: Evaluate change coupling and hotspots from the Git history
status: draft
created: 2026-12-14
updated: 2026-12-23
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 11
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate change coupling and hotspots from the Git history

## Rationale

Adam Tornhill shows that the history of a code base reveals coupling and risk that the code alone does not: files that always change together, and large files that change often. The maintainer wants the Git history used where it fits ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer evaluate history` reads the Git history of the project folder and gives:

- **Change coupling:** pairs of files that change in the same commits, with the number of shared commits and their share of each file's commits. A pair in different groups without a dependency between them shows coupling the scan cannot see.
- **Hotspots:** files ranked by their number of commits times their lines.

It runs `git log` and needs Git on the `PATH` for this evaluation model: without it, `evaluate history` exits 2 with a message. Apart from the comparison with a commit in [[FR-158-review-changes-to-the-architecture-one-by-one]], no other command needs Git. It must run no code of the project ([[CON-014-a-scan-runs-no-code-of-the-scanned-project]]). Programs in a repository's Git configuration are not part of the build's toolchain, so this holds after [[FR-147-use-the-project-s-toolchain-on-every-scan]] too ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]). So it turns off every setting of the scanned repository that can run a program: `core.fsmonitor`, hooks, diff drivers and text conversion, external diff and the pager, and signature checks (`log.showSignature`, `gpg.program`, `gpg.ssh.program` and `gpg.x509.program`). A partial clone could fetch missing objects and so run `core.sshCommand` or a remote helper, so `evaluate history` exits 2 with a message on a repository with `extensions.partialClone` or a `remote.<name>.promisor` set, and also when `git log` fails on a missing object. It ignores the system and global Git configuration except their `safe.directory` entries, so a repository that Git trusts stays readable. It follows renamed files with Git's own rename detection. How far back it reads is an option.

It gives one block for the whole project. It is an evaluation model of [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] and takes its options, output and exit codes. It gives values only, no score.

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement, with fixture numbers as [[FR-122-evaluate-with-the-modularity-maturity-index]] has them.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
