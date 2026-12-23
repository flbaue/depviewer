---
id: CON-015
type: constraint
title: A scan uses the project's toolchain but never runs its build
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[FR-147-use-the-project-s-toolchain-on-every-scan]]", "[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[CON-003-no-network-access-during-a-scan]]", "[[FR-148-say-how-to-complete-a-scan]]"]
tags: [constraint]
category: technical
---

# A scan uses the project's toolchain but never runs its build

**Constraint.** depviewer runs where the project can be built: a pipeline, a developer's machine or an agent environment with the project's toolchain. A scan uses that toolchain as the build does, including the annotation processors on the classpath and Go's own settings. It never starts the project's build: no Maven or Gradle, no package script and no `npm install` or `dart pub get` for the project.

**Rationale / origin.** Developers scan projects they work on and already run their code with every build ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]). The build is its own step, and starting it would make a scan slow and could change the project. For the same reason a scan never changes files of the project, such as `go.sum`, even where Go's settings allow it.

**Impact.** A scan is not safe on code nobody would build. The user docs say to scan only such code, and name `pull_request_target` workflows and freshly cloned foreign repositories as the cases to avoid. It replaces [[CON-014-a-scan-runs-no-code-of-the-scanned-project]] when [[FR-147-use-the-project-s-toolchain-on-every-scan]] is delivered. What a build already wrote is still read ([[FR-106-read-what-an-existing-build-wrote]], [[FR-070-read-dependencies-from-compiled-classes]]).
