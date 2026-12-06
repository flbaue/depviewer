---
id: CON-014
type: constraint
title: A scan runs no code of the scanned project
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[FR-105-run-the-projects-build-only-when-trusted]]", "[[CON-003-no-network-access-during-a-scan]]", "[[FR-106-read-what-an-existing-build-wrote]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]"]
tags: [constraint]
category: technical
---

# A scan runs no code of the scanned project

**Constraint.** Without `--trust-project`, a scan runs no code of the scanned project: no build tool, no build script or plugin, no package lifecycle script, no annotation processor and no toolchain from the project folder, such as `node_modules/typescript` or `.fvm/flutter_sdk`.

**Rationale / origin.** Agents and CI jobs scan foreign code, such as a pull request from a fork. Running its build would run that code.

**Impact.** Today javac runs with `-proc:none`, but [[FR-010-choose-the-toolchain-in-a-fixed-order]] prefers the project's own toolchain, which runs code from the project folder. This constraint holds once [[FR-105-run-the-projects-build-only-when-trusted]] is built. Precision that needs a build comes from what an existing build wrote ([[FR-106-read-what-an-existing-build-wrote]]) or from the opt-in ([[FR-105-run-the-projects-build-only-when-trusted]]).
