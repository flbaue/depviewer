---
id: ISS-062
type: issue
title: The mutation tests never fail below their thresholds
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# The mutation tests never fail below their thresholds

**What's unresolved.** `scripts/mutation.sh` and the CI job `mutation` pass however low the test efficacy or the mutant coverage is, so nothing checks [[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]. How should the thresholds take effect, and which code should they count?

**Affects.** [[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]].

**Context / evidence.**
- The job `mutation` of the [CI run on main of 2026-12-22](https://github.com/flbaue/depviewer/actions/runs/51124491145) passed with 92.87 % efficacy and 39.73 % mutant coverage. The threshold is 80 % for both.
- The cause is in gremlins 0.6.0: it ignores `--threshold-efficacy` and `--threshold-mcover` on the command line. In a small test module below both limits it exited 0 with the options, and 10 (efficacy) and 11 (coverage) with the same limits in `.gremlins.yaml`.
- The coverage is low because gremlins also mutates `extractors/go` with its vendored libraries. The tests of the core do not run that code. In a local run, 2,751 of the 2,886 mutants without coverage were there. The core alone had 93.4 % coverage and 93.1 % efficacy, so it meets the requirement.

**Options.**
1. Set both thresholds in `.gremlins.yaml` and leave out `extractors/go` and `test/` with `exclude-files` there. Check once that the script fails below a limit. (Recommended: it fits the requirement, which is about the Go core, and the core passes today.)
2. Set the thresholds in `.gremlins.yaml` and count all code. The job then fails until the Go extractor has far more unit tests, and the vendored libraries count too.
3. Keep the options and let `scripts/mutation.sh` read the two numbers from the output. It needs no configuration file, but breaks when gremlins changes its text.

**Resolution.** The maintainer chose option 1 on 2026-12-22. `.gremlins.yaml` sets both limits and leaves out `extractors/` and `test/`, and `scripts/mutation.sh` no longer passes them as options. The script also turns off Go's test cache: with a cached first run, gremlins set so short a time limit that 1,108 of 1,916 mutants timed out uncounted. [[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]] says where the limits stand and which code counts.
