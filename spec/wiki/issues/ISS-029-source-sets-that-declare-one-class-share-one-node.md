---
id: ISS-029
type: issue
title: Source sets that declare one class share one node
status: resolved
created: 2026-12-21
updated: 2026-12-22
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]", "[[FR-131-keep-classes-with-the-same-name-in-different-source-sets]]", "[[FR-004-analyse-kotlin-by-name]]", "[[FR-060-map-kotlin-declarations-to-model-elements]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Source sets that declare one class share one node

**What's unresolved.** [[FR-117-scan-java-and-kotlin-files-outside-every-source-root]] makes every `src/<set>/{java,kotlin}` folder a source root of one module. It does not say what the model shows when two sets of a module declare the same class: the `expect` and `actual` classes of Kotlin Multiplatform, or the `debug` and `release` variants of Android.

**Affects.** FR-117, and two delivered requirements whose text FR-117 overtook: [[FR-004-analyse-kotlin-by-name]] ("Multiplatform source sets are not scanned") and [[FR-060-map-kotlin-declarations-to-model-elements]] ("Kotlin sources come from `src/{main,test}/kotlin`"). [[FR-099-keep-classes-with-the-same-name-in-different-modules]] keeps such copies apart only between modules. [[QR-004-no-dependency-is-invented]] is at stake for Kotlin.

**Context / evidence.** Found by the fresh-session review of FR-117.
- Kotlin: with `expect class Platform` in `src/commonMain` and `actual class Platform` in `src/jvmMain` and `src/jsMain`, the class has one node, in the file scanned first. It holds the members and dependencies of all three files, so the common file shows a dependency only the `jvmMain` file has.
- Java: with `Config` in `src/debug/java` and `src/release/java`, the first file holds the class, the other is an empty file node, and the scan counts one `duplicate class` error. Before FR-117 neither was scanned, and references to `Config` from `src/main` were unresolved.
- `docs/languages.md` documents the behaviour and `--exclude` as the way around it.

**Options.**
1. Keep every source set, and capture a requirement that keeps the copies of one module apart by source set, as FR-099 does by module. Correct FR-004 and FR-060 — recommended: the code of all sets stays visible.
2. When two sets of a module declare the same class, scan only the first and name the other file in a note, as [[FR-118-name-a-plain-source-roots-module-after-its-project-folder]] does for files with one path — less work, but it hides code.
3. Keep the documented limitation, and only correct FR-004 and FR-060.

**Resolution.** The maintainer chose option 1 on 2026-12-22. [[FR-131-keep-classes-with-the-same-name-in-different-source-sets]] keeps the copies apart and is planned for [[RDM-014-m6-mixed-repositories]]. FR-004 and FR-060 now name every source set and go back to `review`. Until FR-131 is built, `docs/languages.md` keeps the limitation and the way around it.
