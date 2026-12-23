---
id: SRC-068
type: source
title: "Chat: External packages by ecosystem"
status: ingested
created: 2026-12-22
updated: 2026-12-22
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-22-external-packages-by-ecosystem.md"
captured: "2026-12-22"
sha256: 96f2da264ca1eaf8f61e19683dd16aeb0168d1b1f82e78d9ccf212d6479ce22e
ingested-pages: ["[[FR-146-tell-external-packages-of-different-ecosystems-apart]]", "[[DT-006-external]]", "[[ISS-035-should-external-packages-have-distinct-identities-by-ecosyst]]", "[[RDM-003-m7-more-languages]]"]
---

# Chat: External packages by ecosystem

The maintainer's decisions on external packages that share a name across ecosystems ([[ISS-035-should-external-packages-have-distinct-identities-by-ecosyst]]).

## Closing round
1. How are keys without an ecosystem read, which architecture files, baselines and saved views already contain? → As every ecosystem. Fingerprints leave the ecosystem out (recommended option).
2. Which release? → None yet. The maintainer plans it later (recommended option). On 2026-12-23 the maintainer asked for all new requirements on the roadmap, and it joined [[RDM-003-m7-more-languages]] as the agent proposed.

## Decisions in the opening round
- How does a rule name the ecosystem? → With a suffix, `ext:os@go`. Only a known ecosystem at the end counts (recommended option).
- Which ecosystems? → `jvm`, `npm`, `go` and `dart` (recommended option).
- How does the viewer show one name from two ecosystems? → As two rows with the ecosystem in brackets, only in that case (recommended option).
- Priority? → `Could` (recommended option).
