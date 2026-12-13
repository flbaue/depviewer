---
id: RDM-006
type: roadmap-entry
title: "shipped: scanning"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: []
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "shipped-scanning"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-002-find-modules-by-their-build-markers]]"}, {"to": "[[FR-007-skip-a-language-whose-toolchain-is-missing]]"}, {"to": "[[FR-008-resolve-library-types-from-the-classpath]]"}, {"to": "[[FR-009-write-the-viewer-or-the-model]]"}, {"to": "[[FR-010-choose-the-toolchain-in-a-fixed-order]]"}, {"to": "[[FR-011-record-the-provenance-of-every-language-and-module]]"}, {"to": "[[FR-012-link-the-modules-of-a-monorepo]]"}, {"to": "[[FR-069-give-native-platform-modules-of-flutter-apps-useful-names]]"}, {"to": "[[FR-070-read-dependencies-from-compiled-classes]]"}, {"to": "[[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]"}, {"to": "[[FR-099-keep-classes-with-the-same-name-in-different-modules]]"}, {"to": "[[FR-105-run-the-projects-build-only-when-trusted]]"}, {"to": "[[FR-106-read-what-an-existing-build-wrote]]"}]
uses: []
---

# shipped: scanning

**Deliverable.** A scan finds the modules of a mixed repository, chooses each language's toolchain, skips a language whose toolchain is missing and writes the viewer or the model with the provenance of every language and module. It links the modules of a monorepo, resolves library types from the classpath or the compiled classes, keeps classes with the same name in different modules apart, names the native modules of a Flutter app usefully and runs the project's build only when trusted. Misuse of the command line exits with code 2.

> [!assumption] The grouping by topic comes from the maintainer's request of 2026-12-13 in chat to put every requirement on a release grouped by topic. No source record holds it yet, see [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]].
