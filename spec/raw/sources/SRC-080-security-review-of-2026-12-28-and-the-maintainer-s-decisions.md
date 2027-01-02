---
id: SRC-080
type: source
title: "Security review of 2026-12-28 and the maintainer's decisions"
status: ingested
created: 2027-01-02
updated: 2027-01-02
tags: [source]
source-type: document
origin: "https://github.com/flbaue/depviewer/pull/170"
captured: "2027-01-02"
sha256: n/a
ingested-pages: ["[[CC-010-threat-model]]"]
---

# Security review of 2026-12-28 and the maintainer's decisions

An agent reviewed the viewer, the scanner core, the edit server, the MCP server, the GitHub Action, the CI workflows and the release. [Pull request 170](https://github.com/flbaue/depviewer/pull/170), merged on 2026-12-28, holds the review. It raised ISS-204 to ISS-215, closed [[ISS-212-example-hook-script-processes-untrusted-output-with-awk]] as invalid and wrote [[CC-010-threat-model]]. [Pull request 172](https://github.com/flbaue/depviewer/pull/172), merged on 2026-12-30, resolved the others but [[ISS-214-homebrew-tap-token-compromise-supply-chain]]. It says: "Decisions on severity, approach and disclosure are the maintainer's." This record was written afterwards from the two pull requests and the Issues.

## Decisions after the review

The maintainer accepted three risks on 2026-12-29:

1. The session key of the edit server is in the URL ([[ISS-209-edit-server-session-key-travels-in-the-url]]).
2. CI runs the code of a pull request, with a read-only token and no secrets ([[ISS-213-check-workflow-executes-pr-controlled-code]]).
3. The hashes of the Kotlin compilers are in the repository they protect ([[ISS-215-release-build-downloads-kotlin-compilers-supply-chain]]).
