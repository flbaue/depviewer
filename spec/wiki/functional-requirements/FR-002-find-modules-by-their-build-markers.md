---
id: FR-002
type: functional-requirement
title: Find modules by their build markers
status: review
created: 2026-11-27
updated: 2026-12-21
sources: ["[[SRC-008-usage-reference]]", "[[SRC-011-spec-multi-language-architecture]]"]
related: ["[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Must
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Find modules by their build markers

## Rationale

Mixed repositories and monorepos hold several modules in several languages, and the user should not have to list them.

## Requirement

Each input directory is searched, skipping `node_modules`, `.dart_tool`, build output and VCS folders, for `src/<set>/{java,kotlin}`, `package.json`, `pubspec.yaml` and `go.mod`. Each marker gives a [[DT-005-module]] named after `artifactId` from `pom.xml`, the `name` in `package.json` or `pubspec.yaml`, the module path in `go.mod` ([[FR-110-find-go-modules-packages-and-files]]), else the folder. Java and Kotlin files outside every `src/<set>/{java,kotlin}` folder are scanned as plain source roots ([[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]), whose modules [[FR-118-name-a-plain-source-roots-module-after-its-project-folder]] names.

## Acceptance criteria

- [ ] A Flutter app next to a Maven backend in one tree gives one Dart and one Java module in one model.
- [ ] A folder of `.java` files without `src/main/java` is still scanned.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
