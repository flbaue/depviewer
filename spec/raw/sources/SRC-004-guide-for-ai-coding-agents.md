---
id: SRC-004
type: source
title: Guide for AI coding agents
status: ingested
created: 2026-11-27
updated: 2026-12-06
tags: [source]
source-type: document
origin: "../AGENTS.md"
captured: "2026-11-27"
sha256: 13de80fb254405d1a0084e93cea6b619e07ce508099ba403f645fb0cb0504526
ingested-pages: ["[[BB-001-depviewer-wrapper-script]]", "[[BB-002-scanner-core]]", "[[BB-003-cli-and-orchestration]]", "[[BB-004-model-and-json-writer]]", "[[BB-005-json-reader]]", "[[BB-006-toolchain-runner]]", "[[BB-007-java-scanner]]", "[[BB-008-kotlin-scanner]]", "[[BB-013-viewer]]", "[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]", "[[CC-003-persisted-view-keys]]", "[[CC-004-names-from-scanned-code-are-untrusted]]", "[[CC-005-spec-first-then-test-driven]]", "[[CC-007-virtualised-rendering-of-rows-and-arcs]]", "[[CC-008-themes-and-browser-storage-in-the-viewer]]", "[[CON-001-the-scanner-core-needs-only-a-jdk-17]]", "[[CON-002-the-viewer-is-one-self-contained-html-file]]", "[[CON-006-persisted-view-keys-keep-their-meaning]]", "[[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]", "[[CON-011-scanned-data-of-other-projects-is-never-committed]]", "[[DN-002-jvm-process]]", "[[DN-006-ci-runner]]", "[[DT-001-model]]", "[[DT-002-element]]", "[[DT-003-dependency]]", "[[DT-010-group]]", "[[DT-012-persisted-view-key]]", "[[EIF-002-jdk]]", "[[FR-003-analyse-java-with-the-jdk-compiler]]", "[[FR-022-create-views-and-nested-groups]]", "[[ISS-012-what-makes-the-viewer-readable-on-a-narrow-screen]]", "[[ISS-014-does-this-wiki-replace-docs-specs-and-docs-adr]]", "[[QR-006-internal-refactors-do-not-change-the-output]]", "[[QR-007-names-from-scanned-code-cannot-inject-markup]]", "[[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]]", "[[RS-001-scan-a-mixed-repository-into-one-viewer-file]]", "[[SOL-003-zero-setup-and-small-enough-to-inspect]]", "[[STK-003-ai-coding-agents]]", "[[STK-004-maintainer]]", "[[CON-012-the-readme-is-a-short-overview-and-the-details-live-in-docs]]", "[[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]", "[[DT-029-package]]", "[[DT-031-source-root]]"]
---

# Guide for AI coding agents

Code layout, spec-first workflow, data model, invariants and conventions of the repository.
