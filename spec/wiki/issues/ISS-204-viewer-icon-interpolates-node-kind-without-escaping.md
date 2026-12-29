---
id: ISS-204
type: issue
title: Viewer icon() interpolates node kind k into HTML without escaping
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-013-viewer]]", "[[CC-004-names-from-scanned-code-are-untrusted]]", "[[CC-010-threat-model]]", "[[QR-007-names-from-scanned-code-cannot-inject-markup]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# Viewer icon() interpolates node kind k into HTML without escaping

**What's unresolved.** The `icon()` function in `viewer/32-rows.js` interpolates `n.k` (the node
kind) directly into a `class` attribute without passing it through `esc()`. The viewer loads model
JSON from drag-drop, the `Open…` menu, or a `?data=` URL, and `load()` in `viewer/20-data.js` does
not validate `d.k` against known kinds. A crafted model file with a kind like
`class" onmouseover="alert(1)" x="` breaks out of the attribute and executes script. Should `n.k`
be escaped or validated?

**Affects.** [[BB-013-viewer]], [[CC-004-names-from-scanned-code-are-untrusted]],
[[QR-007-names-from-scanned-code-cannot-inject-markup]], [[CC-010-threat-model]].

**Context / evidence.** Found on 2026-12-28 during a security review at commit `f620853`.

In [`viewer/32-rows.js:55-58`](https://github.com/flbaue/depviewer/blob/f620853948137252c2e8fd8532d06b908f80d900/viewer/32-rows.js#L55-L58):

```javascript
const icon = n => n.k === 'group'
    ? `<span class="ic k-group" style="--gc:${esc(n.color)}" aria-hidden="true"></span>`
    : hasIcon(n) ? `<span class="ic k-${n.k}${n.k === 'file' ? fileLang(n) : ''}" aria-hidden="true"></span>` : '';
```

`n.k` is used raw in `k-${n.k}`. `esc()` is applied to `n.color` and to names elsewhere, but not to
`n.k`. The `load()` function does no kind validation:

```javascript
const nodes = data.nodes.map((d, i) => ({ i, key: 'n' + i, n: d.n, k: d.k, /* ... */ }));
```

A model file with `{"n": "Evil", "k": "class\" onmouseover=\"alert(1)\" x=\"", "p": -1}` renders as:

```html
<span class="ic k-class" onmouseover="alert(1)" x="" aria-hidden="true"></span>
```

The existing UI test `test/ui/untrusted.spec.js` puts markup in names (`n`, `q`, `path`) and group
fields, but never in `k` — so the gap is not covered.

**Options.**
1. Escape `n.k` in `icon()`: `k-${esc(n.k)}`. (Minimal fix; consistent with how names are handled.)
2. Validate `d.k` against `Object.keys(LEVEL)` in `load()` and reject unknown kinds. (Stronger:
   fails fast on malformed models; also protects `KIND_LABEL[n.k] || n.k` fallbacks.)
3. Both: validate in `load()` and escape in `icon()` as defense in depth. (Recommended.)

**Resolution.** Option 3, applied on 2026-12-29: `icon()` escapes `n.k`, and `load()` refuses a model with an
unknown kind. A test with markup in every field of a model found a second way in: the count of an
edge went unescaped into the totals of the overview and the details, and ran script in the same way.
`load()` (`checkFields` in `viewer/20-data.js`) now also refuses a count, a line or lines of code
that is no whole number. A page whose own model is refused says why. Only a crafted model file reaches these fields. The scanner writes fixed
kinds and whole numbers, so scanned code does not. Tests in `test/ui/untrusted-files.spec.js`.
