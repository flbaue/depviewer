---
id: EIF-009
type: external-interface
title: Git
status: draft
created: 2027-01-02
updated: 2027-01-02
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[CTX-001-depviewer-context]]"]
tags: [external-interface]
partner: "The git program on the PATH (optional)"
tier:
short-title: Git
flows:
  - {data: commit or branch to compare with, direction: outbound, format: command line, trigger: "depviewer changes, depviewer edit", label: commit}
  - {data: architecture file of that commit, direction: inbound, format: JSON on stdout, label: committed rules}
---

# Git

**Purpose.** Gives the architecture file of an earlier commit, so that depviewer can list what changed in it ([[FR-158-review-changes-to-the-architecture-one-by-one]]).

**Flows.** Only `depviewer changes` and `depviewer edit` run Git, and only to read objects of the scanned repository. It starts no program that the repository's configuration names and fetches nothing ([[CC-010-threat-model]]). Git is optional: without it, edit mode compares with the file as it was opened, and `changes` takes `--since-file`.

**Belongs to.** [[CTX-001-depviewer-context]]
