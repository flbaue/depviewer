---
id: CON-014
type: constraint
title: A scan runs no code of the scanned project
status: deprecated
created: 2026-12-06
updated: 2026-12-23
sources: ["[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]", "[[SRC-056-chat-go-support]]"]
related: ["[[FR-105-run-the-projects-build-only-when-trusted]]", "[[CON-003-no-network-access-during-a-scan]]", "[[FR-106-read-what-an-existing-build-wrote]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[DT-025-trusted-project]]", "[[FR-109-load-go-modules-as-the-user-s-environment-says]]", "[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]"]
tags: [constraint]
category: technical
---

# A scan runs no code of the scanned project

**Deprecated** on 2026-12-23, when [[FR-147-use-the-project-s-toolchain-on-every-scan]] was built: [[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]] replaces it.

**Constraint.** Without `--trust-project`, a scan runs no code of the scanned project: no build tool, no build script or plugin, no package lifecycle script, no annotation processor and no toolchain from the project folder, such as `node_modules/typescript` or `.fvm/flutter_sdk`.

**Rationale / origin.** Agents and CI jobs scan foreign code, such as a pull request from a fork. Running its build would run that code.

**Impact.** javac runs with `-proc:none`, Go loads with `GOTOOLCHAIN=local`, `CGO_ENABLED=0` and `GOPROXY=off` ([[FR-109-load-go-modules-as-the-user-s-environment-says]]), and [[FR-010-choose-the-toolchain-in-a-fixed-order]] uses the project's own toolchain only with the opt-in. The constraint holds since [[FR-105-run-the-projects-build-only-when-trusted]] was built. Precision that needs a build comes from what an existing build wrote ([[FR-106-read-what-an-existing-build-wrote]]) or from the opt-in ([[FR-105-run-the-projects-build-only-when-trusted]]).
