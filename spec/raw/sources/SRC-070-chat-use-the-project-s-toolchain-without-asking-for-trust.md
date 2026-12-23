---
id: SRC-070
type: source
title: "Chat: Use the project's toolchain without asking for trust"
status: ingested
created: 2026-12-23
updated: 2026-12-23
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-23-use-the-projects-toolchain.md"
captured: "2026-12-23"
sha256: 94afa9db98c16f01d5a6a8fa87c309c76761b5a1c8484f6139ac7271be1b7b95
ingested-pages: ["[[FR-147-use-the-project-s-toolchain-on-every-scan]]", "[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]"]
---

# Chat: Use the project's toolchain without asking for trust

The maintainer's decision to drop `--trust-project` and use the project's toolchain on every scan.

## Closing round
Open: the maintainer has not answered yet.

## Decisions in the opening round
- May a scan start the project's build itself? → Never. It just uses the project's toolchain (recommended option).
- What happens when an annotation processor crashes? → javac runs again without processors, and the result is marked incomplete (recommended option).
