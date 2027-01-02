---
id: CTX-001
type: context
title: depviewer context
status: accepted
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-051-chat-dependencies-between-maven-modules]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]", "[[SRC-056-chat-go-support]]"]
related: ["[[EIF-001-scanned-code-base]]", "[[EIF-002-jdk]]", "[[EIF-003-node-js-with-the-typescript-compiler]]", "[[EIF-004-dart-sdk-with-the-dart-analyzer]]", "[[EIF-007-go-toolchain-with-go-packages]]", "[[EIF-005-ci-pipeline]]", "[[EIF-006-package-registries]]", "[[STK-001-software-architects]]", "[[STK-002-developers]]", "[[STK-003-ai-coding-agents]]", "[[FR-104-follow-calls-on-interfaces-to-their-implementations]]", "[[FR-105-run-the-projects-build-only-when-trusted]]", "[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]", "[[ISS-187-the-context-has-no-external-interface-for-the-kotlin-compiler]]", "[[EIF-008-kotlin-compiler]]", "[[EIF-009-git]]"]
tags: [context]
kind: business
diagram: generated
---

# depviewer context

**Diagram.** _Projected_ from the external interfaces (`EIF.flows`) and the stakeholders'
`provides:`/`receives:`.

**In scope.** depviewer scans the source code of a project in Java, Kotlin, TypeScript/JavaScript,
Dart or Go into one model of modules, packages, files, types, members and their dependencies. It shows
the model in a viewer that is one self-contained HTML file, holds the intended architecture in a
committed file next to the code and checks the code against it from the command line, in CI and for
AI agents.

**Out of scope.**
- Code quality, style or bug finding (SonarQube, linters). depviewer is only about structure and
  dependencies.
- Runtime or service-level dependencies, such as HTTP calls between services or message topics.
  Only language-level references count in the model and in `check`. The viewer and `query` may
  derive calls from an interface to its implementations on request
  ([[FR-104-follow-calls-on-interfaces-to-their-implementations]]).
- Guessing references between ecosystems, such as Flutter to native code or a TypeScript frontend to
  a Java backend ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]).
- A hosted service or a multi-user server.

**External interfaces.**
- [[EIF-001-scanned-code-base]]: the project being scanned. depviewer reads its sources, its architecture file and its baseline, and writes the last two when the user asks for it.
- [[EIF-002-jdk]], [[EIF-008-kotlin-compiler]], [[EIF-003-node-js-with-the-typescript-compiler]], [[EIF-004-dart-sdk-with-the-dart-analyzer]], [[EIF-007-go-toolchain-with-go-packages]]: the language toolchains that resolve references.
- [[EIF-009-git]]: gives the architecture file of an earlier commit. Optional.
- [[EIF-005-ci-pipeline]]: runs the check and reads its result.
- [[EIF-006-package-registries]]: one-time install of extractor dependencies and Go modules and toolchains.

**User roles.**
- [[STK-001-software-architects]]: explores the structure and defines the intended architecture.
- [[STK-002-developers]]: scans and checks locally.
- [[STK-003-ai-coding-agents]]: queries and checks through the CLI or through MCP.

**Explanation.** All analysis runs on the user's machine. The toolchains are the only neighbours
that analyse code, and depviewer uses the user's own versions first ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]). As its own settings say ([[FR-109-load-go-modules-as-the-user-s-environment-says]]), Go may also fetch project modules and toolchains through the configured module proxy ([[CON-003-no-network-access-during-a-scan]]).
