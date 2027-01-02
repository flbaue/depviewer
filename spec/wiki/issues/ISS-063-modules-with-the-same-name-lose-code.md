---
id: ISS-063
type: issue
title: Modules with the same name lose code
status: open
created: 2026-12-22
updated: 2027-01-02
sources: []
related: ["[[DT-005-module]]", "[[QR-004-no-dependency-is-invented]]", "[[CON-006-persisted-view-keys-keep-their-meaning]]", "[[ISS-064-the-order-of-folders-on-disk-decides-the-order-of-the-model]]"]
tags: [issue]
severity: major
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Modules with the same name lose code

**What's unresolved.** Two source modules with one name become one module. When they also share a class name or a file path, code of one of them is lost or mixed into the other. How does the scan keep it apart?

**Affects.** [[DT-005-module]], [[QR-004-no-dependency-is-invented]], [[CON-006-persisted-view-keys-keep-their-meaning]], [[FR-099-keep-classes-with-the-same-name-in-different-modules]], [[FR-118-name-a-plain-source-roots-module-after-its-project-folder]].

**Context / evidence.**
- One side. [[FR-118-name-a-plain-source-roots-module-after-its-project-folder]] says that "modules with one name do in every language" merge.
- The other side. [[FR-099-keep-classes-with-the-same-name-in-different-modules]] says of a class that two modules declare: "both stay in the model, each in its module with its own dependencies".
- Java, tested on 2026-12-22 at commit `787e015`: `a/app` and `b/app` are Maven projects without an `artifactId`, and both declare `app.S`. The model holds one copy. The scan prints `duplicate class: app.S` and suggests missing libraries, but does not say that code is left out. `check` exits 0 with the violation in the lost copy. With the contents of the two folders swapped it exits 1.
- TypeScript, tested the same way: two packages named `web`, each with `src/index.ts`, share one file node that holds the classes of both.
- A module's key is `R:<name>` (`internal/model/model.go:66`), and every key below it holds that name.
- [[FR-118-name-a-plain-source-roots-module-after-its-project-folder]] drops one of two plain-root files with one path and prints a note. [[FR-131-keep-classes-with-the-same-name-in-different-source-sets]] keeps copies apart between source sets only.
- The review of the extractors on 2026-12-24 found the same in more places. Two Go modules with one module path share the node of `m.go`, which holds the functions of both. Two Dart packages named `example`, a common name in plugin repositories, share one `App` node. Two Kotlin modules whose `App.kt` declares `main()` in one package share the function, so the second file is empty and its dependencies count for the first.

**Options.**
1. Give each module an identity apart from its displayed name. A unique name keeps its keys. Modules that share a name get their folder in the key, and `module:<name>` still selects all of them. (Recommended: no code is lost, and only projects with such names change.) Their saved views, baselines and `assign` entries change. [[CON-006-persisted-view-keys-keep-their-meaning]] allows that for saved views only, so the maintainer has to extend it to baselines and architecture files.
2. Keep one module per name, and keep its copies apart by source folder with shared keys, as [[FR-131-keep-classes-with-the-same-name-in-different-source-sets]] does for source sets. No key changes, but unrelated modules stay merged, and accepting a violation in one accepts it in the other.
3. Keep the first copy by sorted path and name the other in a note, as [[FR-118-name-a-plain-source-roots-module-after-its-project-folder]] does. Least work, but the code stays out of the check.

**Resolution.** Decided by the maintainer on 2027-01-02, not built yet: option 1. The Issue stays open until it is.

Saved views, baselines and `assign` entries of projects with such names change. The change for this still goes through a capture and extends [[CON-006-persisted-view-keys-keep-their-meaning]], which does not cover baselines and architecture files yet.
