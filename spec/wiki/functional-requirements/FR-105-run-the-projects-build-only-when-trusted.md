---
id: FR-105
type: functional-requirement
title: "Run the project's build only when trusted"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[CON-003-no-network-access-during-a-scan]]", "[[FR-101-read-declared-module-dependencies-from-build-files]]"]
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-011-jvm-extractor]]"]
priority: Could
release: unscheduled
lane: backbone
order: 16
goal: []
delivery:
delivery-checked:
---

# Run the project's build only when trusted

## Rationale

Some precision needs code of the project to run: Gradle's module dependencies, the classpath, and members that annotation processors such as Lombok generate. By default a scan runs none of it ([[CON-014-a-scan-runs-no-code-of-the-scanned-project]]).

## Requirement

With `--trust-project`, the scan, `check` and `query` may run the project's build tools, which may use the network ([[CON-003-no-network-access-during-a-scan]]), and javac runs the annotation processors on the classpath. The scan says so on stderr, and the provenance of each language records whether the opt-in was used ([[FR-011-record-the-provenance-of-every-language-and-module]]).

## Acceptance criteria

- [ ] On the fixture, a scan without `--trust-project` starts no process but the extractors and records the static mode in `analysis`.
- [ ] In a fixture class that uses a getter Lombok generates, the call links to that getter with `--trust-project` and is unresolved without it.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
