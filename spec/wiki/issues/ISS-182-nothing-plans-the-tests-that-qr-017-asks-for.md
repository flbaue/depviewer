---
id: ISS-182
type: issue
title: Nothing plans the tests that QR-017 asks for
status: open
created: 2026-12-25
updated: 2026-12-25
sources: []
related: ["[[QR-017-every-supported-toolchain-version-is-tested]]"]
tags: [issue]
severity: minor
kind: gap
category: quality
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Nothing plans the tests that QR-017 asks for

**What's unresolved.** CI does not meet [[QR-017-every-supported-toolchain-version-is-tested]], and no requirement, roadmap entry or Issue says when it will. When are the missing tests built?

**Affects.** [[QR-017-every-supported-toolchain-version-is-tested]], [[CON-010-extractors-pin-their-dependencies]], [[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]].

**Context / evidence.** Read on 2026-12-25 at commit `053c293`. The measure asks that every PR that changes code scans with the oldest and the newest supported version of each toolchain, and that a job tries the newest stable releases at least once a week.

| Toolchain | Supported | Tested in `.github/workflows/check.yml` and `scripts/check.sh` | Missing |
|---|---|---|---|
| Go | 1.26 and later | 1.26.0 and the latest | nothing per PR |
| TypeScript | 5.0 to below 7.0 | 5.0.2 and the pinned version | the newest 6.x |
| JDK | 17 and later | scans with 17, JDK 25 only compiles the extractor | a scan with the newest |
| Dart | 3.11 to below 4.0 | 3.12.0 | 3.11 and the newest |
| Node.js | 18 and later | 22 | 18 and the newest |

No workflow has a `schedule`. [[CON-010-extractors-pin-their-dependencies]] and [[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]] name parts of this gap, but no page plans to close it. [PR 145](https://github.com/flbaue/depviewer/pull/145), open on 2026-12-25, tests the Kotlin versions and leaves the weekly job out.

**Options.**
1. Build both parts as maintenance before the tag `v0.7.0`: more versions in the matrix, and the weekly job. (Recommended: the maintainer asked for these tests on 2026-12-24, and an untested version in the range already failed once, [[ISS-116-typescript-5-0-is-declared-supported-but-crashes-the-extract]].)
2. Build only the versions per PR now, and the weekly job with [[RDM-003-m7-more-languages]].
3. Leave it, and say in [[QR-017-every-supported-toolchain-version-is-tested]] that it is not met yet.

**Resolution.** Open.
