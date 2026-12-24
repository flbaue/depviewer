---
id: CON-009
type: constraint
title: No new tooling or dependencies without the maintainer
status: accepted
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-006-contributing-guide]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]"]
related: []
tags: [constraint]
category: organizational
---

# No new tooling or dependencies without the maintainer

**Constraint.** New build tooling or dependencies are added only after the [[STK-004-maintainer|maintainer]] agreed.

**Rationale / origin.** Keeps the project small and inspectable (AGENTS.md, CONTRIBUTING.md).

**Impact.** Extractors may use their language's official tooling with pinned versions ([[CON-010-extractors-pin-their-dependencies]]). Everything else is discussed first. Approved: Playwright Test for the viewer's UI scenarios, pinned in `test/ui/` ([[CC-005-spec-first-then-test-driven]]), and golangci-lint and gremlins for the Go core, each at an exact pinned version and never part of the binary ([[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]], [[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]). Approved on 2026-12-09 for the tests of m5 only, each downloaded at an exact version with its SHA-256 by `scripts/check.sh`: the Kotlin compiler, which builds the fixture for [[FR-070-read-dependencies-from-compiled-classes]], and Lombok, the annotation processor of [[FR-105-run-the-projects-build-only-when-trusted]]. Approved on 2026-12-22: axe-core for the UI scenarios in `test/ui/`, pinned to an exact version and never part of the viewer. Approved on 2026-12-22 with the plan of [[FR-086-validate-the-architecture-file-with-a-json-schema]]: ajv for the JSON Schema checks, pinned to an exact version in `test/ui/` and never part of the binary. Approved on 2026-12-24 with the resolution of [[ISS-116-typescript-5-0-is-declared-supported-but-crashes-the-extract]]: TypeScript 5.0.2, the oldest supported version, for the tests only, downloaded with its SHA-256 by `scripts/check.sh`. Approved on 2026-12-24 for [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]: the Kotlin compiler as a build dependency of the `jvm` extractor, pinned to an exact version. depviewer neither ships it nor downloads it for a scan, which runs the project's own compiler ([[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]]).
