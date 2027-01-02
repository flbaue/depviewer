---
id: ISS-216
type: issue
title: Five delivered requirements marked outdated by related-only changes
status: resolved
created: 2026-12-28
updated: 2027-01-02
sources: []
related: ["[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[FR-070-read-dependencies-from-compiled-classes]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]", "[[FR-148-say-how-to-complete-a-scan]]", "[[FR-164-report-when-kotlin-is-read-with-another-version]]"]
tags: [issue]
severity: minor
kind: question
category: method
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Five delivered requirements marked outdated by related-only changes

**What's unresolved.** `delivery.py` marked five delivered requirements `delivery: outdated` because their `related:` field changed, not their requirement text. The only difference from each delivery baseline is back-links to issue pages added by the inspect run that linked [[ISS-191-fragment-silently-drops-nodes-with-unexpected-parents]] to [[ISS-198-kotlin-head-parser-may-miss-new-modifiers]]. No acceptance criterion, rationale or requirement sentence moved. Should `delivery.py` ignore `related:` the way it ignores `delivery` and `delivery-checked`, or should the maintainer confirm each of the five as non-functional and restore `delivery: implemented`?

**Affects.** [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], [[FR-070-read-dependencies-from-compiled-classes]], [[FR-147-use-the-project-s-toolchain-on-every-scan]], [[FR-148-say-how-to-complete-a-scan]], [[FR-164-report-when-kotlin-is-read-with-another-version]].

**Context / evidence.** Found on 2026-12-28 by `python3 _system/scripts/delivery.py`. Each diff below is the complete change against the delivery baseline; only the `related:` line differs.

| Page | Baseline | Added back-link |
|---|---|---|
| FR-052 | `3c1fdaecff87` | [[ISS-193-kotlin-compiler-version-range-regex-inconsistent-with-build]], [[ISS-196-kotlin-facade-name-reimplementation-may-diverge]], [[ISS-198-kotlin-head-parser-may-miss-new-modifiers]] |
| FR-070 | `bae009fcda86` | [[ISS-195-classmode-innermost-tie-breaking-drops-references]] |
| FR-147 | `464cdff0debd` | [[ISS-197-java-scanner-skips-children-of-generated-classes]] |
| FR-148 | `f76701e9450a` | [[ISS-194-jvm-extractor-catches-only-failed-exception]] |
| FR-164 | `ab8d1f066a08` | [[ISS-193-kotlin-compiler-version-range-regex-inconsistent-with-build]] |

The back-links were added by commit `5400fba` ("Inspect: add back-links from related pages to ISS-191..ISS-198"). The inspect skill rules that even a likely typo requires human review before the prior delivery value is restored, so the five pages stay `outdated` until the maintainer decides.

Checked again on 2027-01-02 at commit `60bcbe63`: [[FR-148-say-how-to-complete-a-scan]] and [[FR-164-report-when-kotlin-is-read-with-another-version]] are `implemented` again, confirmed with later deliveries. Three stay `outdated`: [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], [[FR-070-read-dependencies-from-compiled-classes]] and [[FR-147-use-the-project-s-toolchain-on-every-scan]]. Only links to Issues in `related:` were added to them.

**Options.**
1. Confirm all five as non-functional (the change is metadata, not requirement text) and restore `delivery: implemented` with a fresh `delivery-checked` timestamp on each. — Fast; sets the precedent that `related:` back-links never count as drift.
2. Change `delivery.py` to ignore `related:` like it ignores `delivery` and `delivery-checked`, then re-run it to restore the five automatically. — Fixes the root cause in the method; needs a decision record because it changes what "content drift" means.
3. Leave all five `outdated` and review each diff individually. — Safest but slowest; treats a metadata change the same as a requirement-text change.

**Resolution.** The maintainer decided on 2027-01-02 to keep `delivery.py` as it is, because the rule is a concept of systems42. Option 2 is ruled out. The maintainer then confirmed that the links leave the delivered behaviour of [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], [[FR-070-read-dependencies-from-compiled-classes]] and [[FR-147-use-the-project-s-toolchain-on-every-scan]] as it was (option 1), and their delivery is `implemented` again.
