---
id: ISS-046
type: issue
title: How should extractor tests compare equivalent source forms?
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[CC-002-extractor-contract]]", "[[ISS-038-java-omits-the-types-named-in-a-permits-clause]]", "[[ISS-039-java-and-typescript-treat-type-arguments-as-base-types]]", "[[ISS-040-kotlin-resolves-calls-against-a-local-after-its-block-ends]]", "[[ISS-041-bracket-calls-and-destructuring-lose-method-dependencies]]", "[[ISS-042-parentheses-turn-javascript-and-typescript-calls-into-access]]", "[[ISS-043-javascript-can-report-zero-errors-for-an-unresolved-call]]", "[[ISS-044-dart-omits-calls-to-overloaded-operators]]", "[[ISS-045-dart-assigns-a-shared-field-type-only-to-the-first-field]]", "[[ISS-047-kotlin-drops-the-declaration-after-a-property-without-an-ini]]", "[[ISS-048-kotlin-loses-calls-to-an-extension-on-a-type-alias]]"]
tags: [issue]
severity: minor
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# How should extractor tests compare equivalent source forms?

**What's unresolved.** How can tests catch lost targets and wrong edge kinds even when a source scan reports zero errors?

**Affects.** [[CC-002-extractor-contract]], [[ISS-038-java-omits-the-types-named-in-a-permits-clause]], [[ISS-039-java-and-typescript-treat-type-arguments-as-base-types]], [[ISS-040-kotlin-resolves-calls-against-a-local-after-its-block-ends]], [[ISS-041-bracket-calls-and-destructuring-lose-method-dependencies]], [[ISS-042-parentheses-turn-javascript-and-typescript-calls-into-access]], [[ISS-043-javascript-can-report-zero-errors-for-an-unresolved-call]], [[ISS-044-dart-omits-calls-to-overloaded-operators]], [[ISS-045-dart-assigns-a-shared-field-type-only-to-the-first-field]].

**Context / evidence.** [Reviewed test](https://github.com/flbaue/depviewer/tree/b5063298a0e98c45abd997dee37e7f7e7e9110e5/test). The eight linked cases ran against source extractors at b506329. Every fragment reported zero errors. Compare direct and parenthesised calls, dot and literal access, and shared and separate declarations. Use explicit expected edges for permits, type arguments, shadowing and operators. Include an unresolved JavaScript name as a diagnostic control.

**Options.**
1. Build a shared fixture runner that compares source, target, kind and count after mapping names across variants. Check locations separately. Restrict each comparison to languages where it holds.
2. Add the same checks to each language fixture independently. This costs less initially but can leave gaps when another language gains a feature.

**Resolution.** The maintainer chose option 2 on 2026-12-22, when they accepted the recommendations on all open Issues. Every form of the eight cases has a check in the fixture or step of its language. `test/AGENTS.md` asks for the same with each new form.
