---
id: ISS-224
type: issue
title: The architecture pages do not know that depviewer runs Git
status: resolved
created: 2027-01-02
updated: 2027-01-02
sources: []
related: ["[[BB-016-go-scanner-core]]", "[[CC-010-threat-model]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# The architecture pages do not know that depviewer runs Git

**What's unresolved.** Since [[FR-158-review-changes-to-the-architecture-one-by-one]], `depviewer changes` and `depviewer edit` run `git` on the scanned repository. The context, the building blocks, the deployment view and the threat model do not name it. Should they?

**Affects.** [[CTX-001-depviewer-context]], [[BB-016-go-scanner-core]], [[DN-001-developer-machine]], [[DN-007-depviewer-process]], [[CC-010-threat-model]].

**Context / evidence.** Read and tried on 2027-01-02 at commit `60bcbe63`.

- **The code.** [`internal/cli/since.go`](https://github.com/flbaue/depviewer/blob/60bcbe63/internal/cli/since.go#L143-L180) takes `git` from the `PATH` and reads the architecture file from a commit. It is the only place in the core that runs Git.
- **Trial** with a `git` that logs its calls, on a copy of `test/fixture-go` with a commit. `depviewer changes` ran Git 6 times. `depviewer edit` without `--since` ran it too, as soon as the page loaded. `depviewer check` did not run it.
- **The context.** [[CTX-001-depviewer-context]] says "The toolchains are the only neighbours that do real work". No external interface names Git.
- **The building block and the deployment.** [[BB-016-go-scanner-core]] needs "the extractors, started as child processes". [[DN-007-depviewer-process]] connects to the JVM, Node.js, Dart and Go processes only, and the `technology:` of [[DN-001-developer-machine]] names no Git.
- **The threat model.** [[CC-010-threat-model]] lists "Toolchain executables (JDK, Node, Dart, Go)" as an asset. It names neither the configuration of the scanned repository, which can make Git start programs, nor the control against it: `since.go` turns off hooks, the file system monitor, the pager and every transfer. [[FR-158-review-changes-to-the-architecture-one-by-one]] requires this, but a reader of the threat model does not see it.

The user docs are right: `docs/architecture-changes.md` says that Git is needed and what it does not run. The requirement is linked from this text only, because a back-link would set off a drift check.

**Options.**
1. Add Git as an optional external interface, name it in the context, [[BB-016-go-scanner-core]] and the two deployment nodes, and add the repository's configuration and its control to [[CC-010-threat-model]]. (Recommended: do it in the same run as [[ISS-188-architecture-pages-do-not-know-edit-mode]], which changes some of the same pages. [[FR-129-evaluate-change-coupling-and-hotspots-from-the-git-history]] will need Git too.) The pages that are `accepted` go back to `review`.
2. Complete only [[CC-010-threat-model]] and [[BB-016-go-scanner-core]], because Git is optional. The context diagram then still lacks a program that depviewer runs.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: [[EIF-009-git]] is the external interface. [[CTX-001-depviewer-context]], [[BB-016-go-scanner-core]], [[DN-001-developer-machine]] and [[DN-007-depviewer-process]] name it, and [[CC-010-threat-model]] has the risk and its control.
