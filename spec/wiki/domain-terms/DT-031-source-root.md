---
id: DT-031
type: domain-term
title: Source root
status: draft
created: 2026-12-22
updated: 2026-12-22
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]", "[[SRC-004-guide-for-ai-coding-agents]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
tags: [domain-term]
aliases: [plain source root]
translations: {}
bounded-context: depviewer
agreed: false
stereotype:
---

# Source root

**Definition.** A folder that the package folders of Java and Kotlin files start in.

**In context.** Each `src/<set>/{java,kotlin}` folder is one ([[FR-002-find-modules-by-their-build-markers]]). A **plain source root** is one outside every such folder. depviewer finds it from the package clauses of the files ([[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]) and names its module after the folder ([[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]), so it decides persisted keys.

**Distinguish from.** A [[DT-005-module]], which can have several source roots.
