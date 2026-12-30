---
id: ISS-217
type: issue
title: The threat model names the wrong ways to run project code
status: open
created: 2026-12-30
updated: 2026-12-30
sources: []
related: ["[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]"]
tags: [issue]
severity: minor
kind: contradiction
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The threat model names the wrong ways to run project code

**What's unresolved.** [[CC-010-threat-model]] and [`.github/SECURITY.md`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/.github/SECURITY.md) list how a malicious project can influence which programs a scan runs. The list has two ways that do not exist and leaves out the easiest ones. Should both be corrected?

**Affects.** [[CC-010-threat-model]], [`.github/SECURITY.md`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/.github/SECURITY.md), [[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]].

**Context / evidence.** Read and tried on 2026-12-30 at commit `5d5e9f1`. Both files name `node_modules/.bin/`, project-local TypeScript, `go.mod` toolchain directives and `DEPVIEWER_*` variables.

- **Not a way in: `node_modules/.bin/`.** No code looks there. The scan takes the package `node_modules/typescript`, or a `tsc` on the `PATH` ([`internal/toolchain/choose.go`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/internal/toolchain/choose.go#L188)).
- **Not a way in: `DEPVIEWER_*`.** The user or the CI job sets these variables. A scanned project cannot.
- **Missing: annotation processors.** javac runs those on the classpath, and the scan adds the jars in `lib/`, `libs/` and `target/dependency/` and the entries of `target/classpath.txt` by itself ([`Classpath.java`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/extractors/jvm/src/depviewer/Classpath.java#L22)). In a trial, a processor in a jar in `lib/` of a small Java project ran during a plain scan, without any option.
- **Missing: the Flutter SDK the project names.** The scan runs `.fvm/flutter_sdk/bin/dart`, or the `dart` below `flutterRoot` in `.dart_tool/package_config.json` ([`internal/toolchain/dart.go`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/internal/toolchain/dart.go#L11)).
- **CI permissions.** [`.github/SECURITY.md`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/.github/SECURITY.md) says that the CI workflows use `contents: read`. [`release.yml`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/.github/workflows/release.yml#L10) has `contents: write`, which it needs for the GitHub Release.

The behaviour itself is intended: [[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]] says that a scan is not safe on code nobody would build, and [`docs/usage.md`, section "What a scan runs"](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/docs/usage.md#what-a-scan-runs), names the annotation processors and the Flutter SDK. The advice to scan only trusted projects is right. Only the reasons given for it are wrong.

[PR 172](https://github.com/flbaue/depviewer/pull/172), open on 2026-12-30, edits both files but not these lines. [[CC-010-threat-model]] is linked from this text only, so that this Issue does not conflict with it.

**Options.**
1. Correct the list in both files, link [[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]] from [[CC-010-threat-model]] and name the exception of `release.yml`. Do it after [PR 172](https://github.com/flbaue/depviewer/pull/172) is merged. (Recommended: who decides whether to scan a foreign project reads these files.)
2. Remove the list from both files and link to ["What a scan runs" in `docs/usage.md`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/docs/usage.md#what-a-scan-runs), so that one place names the ways.

**Resolution.** Open.
