---
id: ISS-191
type: issue
title: Fragment silently drops nodes with unexpected parents
status: open
created: 2026-12-28
updated: 2027-01-02
sources: []
related: ["[[BB-011-jvm-extractor]]", "[[BB-004-model-and-json-writer]]", "[[QR-006-internal-refactors-do-not-change-the-output]]", "[[CC-009-fragment-format]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Fragment silently drops nodes with unexpected parents

**What's unresolved.** The fragment writer in `JvmExtractor.fragment()` skips nodes whose parent does not match an expected kind, logging only a warning. The error count is not incremented, so the core cannot tell that model data is missing. Should skipped nodes count as errors?

**Affects.** [[BB-011-jvm-extractor]], [[BB-004-model-and-json-writer]], [[QR-006-internal-refactors-do-not-change-the-output]], [[CC-009-fragment-format]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `06a6834`.

In [`extractors/jvm/src/depviewer/JvmExtractor.java:235-278`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/src/depviewer/JvmExtractor.java#L235-L278):

```java
if (kind.equals("file")) {
    if (parent == null || !parent.kind.equals("package")) { skipped++; continue; }
    ...
} else {
    if (parent == null || parent.kind.equals("module") || parent.kind.equals("package")) { skipped++; continue; }
    ...
}
```

Nodes whose parent is not a package (for files) or is a module/package (for other nodes) are silently dropped from the fragment. A warning is logged:

```java
if (skipped > 0) Log.line("java: %d nodes or dependencies have no place in a fragment and were left out".formatted(skipped));
```

But `errors.count` is not incremented, so the fragment still reports `exact: true` and the core has no signal that data is missing. If the core relies on the error count to detect incomplete scans ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]), it will not know.

Read again on 2027-01-02 at commit `60bcbe6`: no input is known that leads to such a node, so the severity is minor.

**Options.**
1. Increment the error count when nodes are skipped, so the core knows the model is incomplete. (Recommended: the data is lost either way, and the core should know.)
2. Investigate why nodes with unexpected parents exist and fix the root cause, so no nodes are ever skipped.
3. Keep the warning-only behaviour and document that the fragment may be incomplete without an error count.

**Resolution.** Open.
