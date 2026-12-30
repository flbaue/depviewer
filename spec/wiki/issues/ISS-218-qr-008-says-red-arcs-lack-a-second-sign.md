---
id: ISS-218
type: issue
title: QR-008 says red arcs lack a second sign
status: open
created: 2026-12-30
updated: 2026-12-30
sources: []
related: ["[[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# QR-008 says red arcs lack a second sign

**What's unresolved.** [[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]] says "Not met yet: a second sign for red arcs. It comes with [[FR-141-label-the-arcs-and-rows-that-break-rules]]". That requirement is built and shipped in `v0.6.0`. Is the measure met now?

**Affects.** [[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]], [[FR-141-label-the-arcs-and-rows-that-break-rules]], [[FR-140-switch-the-viewer-between-rules-and-cycles]].

**Context / evidence.** Read and tried on 2026-12-30 at commit `5d5e9f1`. The measure says: "Colour is never the only sign: side, thickness or a text label says the same."

- **Focus Rules: met.** An arc that breaks a rule of severity `error` is one pixel thicker than the others and has a label ([`viewer/10-page.html`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/viewer/10-page.html#L202)).
- **Focus Cycles: met only with up to three labels.** A red arc is on the same side as a blue one and has the same thickness. Its label "Cycle" is the second sign. With more than three labels, only hovered or selected arcs show theirs ([`viewer/34-focus.js`](https://github.com/flbaue/depviewer/blob/5d5e9f1b0def1c8842b2f2243174cbb223b23e43/viewer/34-focus.js#L108)). In a trial with five cycles of two files each, the five red arcs had no label, and their thickness and line style were those of the other arcs.
- [[FR-141-label-the-arcs-and-rows-that-break-rules]] holds only in the focus Rules, so no planned requirement closes the rest.
- The red bar on the rows of a cycle does not tell a red arc from a blue one. With forced colours, red arcs are dashed.

The two delivered requirements are linked from this text only, because a back-link would set off a drift check.

**Options.**
1. Make red arcs in the focus Cycles thicker too, as in the focus Rules, and replace the sentence in [[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]] with the test that checks it. (Recommended: one line of CSS, and the measure then holds everywhere.) It changes how the viewer looks, so it needs a capture first.
2. Replace the sentence: met in the focus Rules, and in the focus Cycles only with up to three labels. The gap stays, but the page is right.

**Resolution.** Open.
