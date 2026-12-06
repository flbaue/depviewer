---
id: CON-014
type: constraint
title: A scan runs no code of the scanned project
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[FR-105-run-the-projects-build-only-when-trusted]]", "[[CON-003-no-network-access-during-a-scan]]"]
tags: [constraint]
category: technical
---

# A scan runs no code of the scanned project

**Constraint.** Without `--trust-project`, a scan runs no code of the scanned project: no build tool, no build script or plugin, no package lifecycle script and no annotation processor (javac runs with `-proc:none`).

**Rationale / origin.** Agents and CI jobs scan foreign code, such as a pull request from a fork. Running its build would run that code.

**Impact.** Precision that needs a build comes from what an existing build wrote ([[FR-106-read-what-an-existing-build-wrote]]) or from the opt-in ([[FR-105-run-the-projects-build-only-when-trusted]]).
