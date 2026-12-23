---
id: FR-105
type: functional-requirement
title: "Run the project's build only when trusted"
status: deprecated
created: 2026-12-06
updated: 2026-12-23
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]", "[[SRC-054-chat-the-open-gaps-of-m5]]"]
related: ["[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[CON-003-no-network-access-during-a-scan]]", "[[FR-101-read-declared-module-dependencies-from-build-files]]", "[[FR-106-read-what-an-existing-build-wrote]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[CTX-001-depviewer-context]]", "[[EIF-006-package-registries]]", "[[DT-025-trusted-project]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-011-jvm-extractor]]"]
priority: Could
lane: backbone
order: 16
goal: []
delivery: removed
delivery-checked: "2026-12-09T14:47:37Z"
---

# Run the project's build only when trusted

**Deprecated** on 2026-12-23: [[FR-147-use-the-project-s-toolchain-on-every-scan]] does on every scan what the option allowed, and the option is gone.

## Rationale

Some precision needs code of the project to run: Gradle's module dependencies, the classpath, and members that annotation processors such as Lombok generate. By default a scan runs none of it ([[CON-014-a-scan-runs-no-code-of-the-scanned-project]]).

## Requirement

With `--trust-project`, the scan, `check` and `query` may use a toolchain from the project folder ([[FR-010-choose-the-toolchain-in-a-fixed-order]]) and run the project's build tools, which may use the network ([[CON-003-no-network-access-during-a-scan]]), and javac runs the annotation processors on the classpath. The scan says so on stderr, and the provenance of each language records whether the opt-in was used ([[FR-011-record-the-provenance-of-every-language-and-module]]): `"trusted": true` with it, and without it the field is left out, as every default is. Members and types an annotation processor generates stay out of the model, and a reference to a type a processor wrote as a new source file is left out, not shown as an external.

With `--trust-project`, Go loads modules in the user's environment, which can allow module downloads, toolchain switching and cgo. Without it the extractor disables all three ([[FR-109-load-go-modules-as-the-user-s-environment-says]]).

## Acceptance criteria

- [x] A copy of the TypeScript fixture holds a `node_modules/typescript` whose `main` script writes a marker file. A scan without `--trust-project` leaves no marker, uses another TypeScript and records the static mode in `analysis`. With the opt-in it writes the marker.
- [x] In a fixture class that calls a getter Lombok generates, the call links to the class with `--trust-project` and is unresolved without it. Generated members stay out of the model.
- [x] With the opt-in, a reference to a class an annotation processor writes as a new source file is left out: the class is neither a node nor an external.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> Decided on 2026-12-09: the field in `analysis` is `trusted`, written only with the opt-in (by the agent, as the data model leaves defaults out), and the test uses Lombok, downloaded at a pinned version with its SHA-256 (by the [[STK-004-maintainer]], [[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]).
