---
id: FR-099
type: functional-requirement
title: "Keep classes with the same name in different modules"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-051-chat-dependencies-between-maven-modules]]"]
related: ["[[FR-101-read-declared-module-dependencies-from-build-files]]"]
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-011-jvm-extractor]]"]
priority: Should
release: unscheduled
lane: backbone
order: 15
goal: []
delivery:
delivery-checked:
---

# Keep classes with the same name in different modules

## Rationale

The jvm extractor compiles all modules in one javac run. A class with the same qualified name in two modules is a `duplicate class` error, and one of the two loses its dependencies without notice.

## Requirement

Both classes stay in the model, each in its module with its own dependencies. A reference links to the copy its module can see: its own, else one in a module it declares as a dependency ([[FR-101-read-declared-module-dependencies-from-build-files]]). Until this is delivered, `docs/languages.md` names the limit.

## Acceptance criteria

- [ ] In a Maven fixture with `ex.util.Helper` in the modules `impl` and `app`, both types are in the model with their dependencies, and a call from `app` links to the copy in `app`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
