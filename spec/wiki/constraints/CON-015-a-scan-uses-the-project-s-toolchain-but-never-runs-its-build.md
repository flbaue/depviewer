---
id: CON-015
type: constraint
title: A scan uses the project's toolchain but never runs its build
status: accepted
created: 2026-12-23
updated: 2026-12-30
sources: ["[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]", "[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]"]
related: ["[[FR-147-use-the-project-s-toolchain-on-every-scan]]", "[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[CON-003-no-network-access-during-a-scan]]", "[[FR-148-say-how-to-complete-a-scan]]", "[[ISS-217-the-threat-model-names-the-wrong-ways-to-run-project-code]]"]
tags: [constraint]
category: technical
---

# A scan uses the project's toolchain but never runs its build

**Constraint.** depviewer runs where the project can be built: a pipeline, a developer's machine or an agent environment with the project's toolchain. A scan uses that toolchain as the build does, including the annotation processors on the classpath and Go's own settings. It never starts the project's build: no Maven or Gradle, no package script and no `npm install` or `dart pub get` for the project.

This holds for every language. Each extractor names the range of toolchain versions it supports, and the maintainers keep the ranges up to date as new versions come out ([[QR-017-every-supported-toolchain-version-is-tested]]). For Java, the JDK of the environment counts as the project's: a scan does not read which one the project declares.

**Rationale / origin.** Developers scan projects they work on and already run their code with every build ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]). The build is its own step, and starting it would make a scan slow and could change the project. For the same reason a scan never changes files of the project, such as `go.sum`, even where Go's settings allow it.

**Impact.** A scan is not safe on code nobody would build. The user docs say to scan only such code, and name `pull_request_target` workflows and freshly cloned foreign repositories as the cases to avoid. It replaced [[CON-014-a-scan-runs-no-code-of-the-scanned-project]] when [[FR-147-use-the-project-s-toolchain-on-every-scan]] was built. The ranges are lasting work: where a range has an upper end, as for TypeScript and Dart, a newer version is not used until the extractor supports it. Java and Go have none, so a new version can break a scan. Today CI tests the oldest supported and the latest version only for Go, and for TypeScript the oldest one ([[CON-010-extractors-pin-their-dependencies]]). Without such a test a declared version can fail, as TypeScript 5.0 did ([[ISS-116-typescript-5-0-is-declared-supported-but-crashes-the-extract]]). TypeScript still falls back to a pinned download when neither the project nor the `PATH` has a supported one ([[FR-010-choose-the-toolchain-in-a-fixed-order]]), until [[FR-161-use-only-the-project-s-typescript]] removes that. What a build already wrote is still read ([[FR-106-read-what-an-existing-build-wrote]], [[FR-070-read-dependencies-from-compiled-classes]]).
