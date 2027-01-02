---
id: EIF-001
type: external-interface
title: Scanned code base
status: review
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-008-usage-reference]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[CTX-001-depviewer-context]]", "[[ISS-024-small-contradictions-between-pages]]", "[[ISS-190-the-context-does-not-show-who-reads-and-writes-the-architect]]"]
tags: [external-interface]
partner: "The project being scanned, on the local disk"
tier:
short-title: Code base
flows:
  - {data: source files and build markers, direction: inbound, format: files on disk, trigger: every scan, label: sources}
  - {data: architecture file, direction: inbound, format: JSON, trigger: "every scan, check, query, describe, changes, edit, init --force", label: rules}
  - {data: baseline, direction: inbound, format: JSON, trigger: "check, changes and edit with --baseline", label: baseline}
  - {data: architecture file, direction: outbound, format: JSON, trigger: "init, Save in edit mode", label: rules}
  - {data: baseline, direction: outbound, format: JSON, trigger: "check --update-baseline, edit mode", label: baseline}
---

# Scanned code base

**Purpose.** The project the user points depviewer at. It supplies the code to analyse and, once
the architecture file exists, the intended architecture and the baseline.

**Flows.** Each scan reads source files below the given directories, and the build markers
`src/<set>/{java,kotlin}`, `package.json`, `pubspec.yaml` and `go.mod` that give the modules. A `pom.xml` only names one ([[FR-002-find-modules-by-their-build-markers]]). A scan, `check`,
`query`, `describe`, `changes` and `edit` read `architecture.json`, if there is one. `init --force` takes over its `exclude` list. `check`, `changes` and `edit` also read the baseline given with `--baseline`.

Of the project's own files depviewer writes only two, and only when the user asks for it. `depviewer init` and *Save* in edit mode write the architecture
file ([[FR-085-propose-a-draft-architecture-file]], [[FR-153-save-the-draft-to-the-architecture-file]]). `check --update-baseline`
and edit mode write the baseline ([[FR-039-accept-existing-violations-in-a-baseline]],
[[FR-154-accept-violations-in-edit-mode]]). Nothing is ever written into the sources.

**Belongs to.** [[CTX-001-depviewer-context]]
