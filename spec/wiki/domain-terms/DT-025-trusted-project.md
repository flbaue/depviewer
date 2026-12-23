---
id: DT-025
type: domain-term
title: Trusted project
status: deprecated
created: 2026-12-09
updated: 2026-12-23
sources: ["[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[FR-105-run-the-projects-build-only-when-trusted]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]"]
tags: [domain-term]
aliases: [--trust-project, trusted scan]
bounded-context: depviewer
agreed: false
stereotype:
---

# Trusted project

**Deprecated** on 2026-12-23: every scan uses the project's toolchain ([[FR-147-use-the-project-s-toolchain-on-every-scan]]), so no project is marked as trusted.

**Definition.** A project scanned with `--trust-project`, whose code depviewer may run: its own toolchains, its build tools and the annotation processors on its classpath.

**In context.** Without the opt-in a scan runs no code of the project ([[CON-014-a-scan-runs-no-code-of-the-scanned-project]]). The opt-in applies to the scan, `check` and `query` ([[FR-105-run-the-projects-build-only-when-trusted]]), and each entry of the [[DT-023-provenance]] records it as `"trusted": true`.

**Distinguish from.** [[DT-024-exact]]: a trusted scan can be as exact as one without the opt-in; it can see more, such as members Lombok generates.
