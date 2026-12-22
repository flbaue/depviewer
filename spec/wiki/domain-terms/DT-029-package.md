---
id: DT-029
type: domain-term
title: Package
status: draft
created: 2026-12-22
updated: 2026-12-22
sources: ["[[SRC-004-guide-for-ai-coding-agents]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
tags: [domain-term]
aliases: [package folder]
translations: {}
bounded-context: depviewer
agreed: false
stereotype:
---

# Package

**Definition.** An element between a module and its files that groups files by the package they declare or the folder they are in.

**In context.** Java and Kotlin packages are named by the package clause and joined with dots. TypeScript, Dart and Go packages are folders, joined with `/`. The model has one package element per name segment. Its [[DT-012-persisted-view-key]] is `P:<module>:<package>`, and a `package:` [[DT-013-selector|selector]] selects it.

**Distinguish from.** An external package, which is an [[DT-006-external]], and a Dart or npm package, which is a [[DT-005-module]] here.
