---
id: DT-005
type: domain-term
title: Module
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-008-usage-reference]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-056-chat-go-support]]"]
related: ["[[ISS-019-architecture-and-term-pages-still-call-delivered-work-planne]]", "[[ISS-063-modules-with-the-same-name-lose-code]]"]
tags: [domain-term]
aliases: []
bounded-context: depviewer
agreed: false
stereotype:
---

# Module

**Definition.** A unit of code found by its build marker: `src/<set>/{java,kotlin}`, `package.json`, `pubspec.yaml` or `go.mod` ([[FR-110-find-go-modules-packages-and-files]]).

**In context.** Named after `artifactId`, the `name` in `package.json` or `pubspec.yaml`, the module path in `go.mod`, else its folder. Java and Kotlin files without a marker form modules of their own ([[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]). One scan can hold several modules in several languages.

**Distinguish from.** [[DT-021-ecosystem]], which groups languages, not code.
