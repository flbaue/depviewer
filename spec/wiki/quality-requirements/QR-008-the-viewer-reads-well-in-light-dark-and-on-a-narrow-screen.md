---
id: QR-008
type: quality-requirement
title: "The viewer reads well in light, dark and on a narrow screen"
status: review
created: 2026-11-27
updated: 2026-12-30
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: ["[[ISS-012-what-makes-the-viewer-readable-on-a-narrow-screen]]", "[[ISS-017-which-delivered-viewer-requirements-still-lack-a-ui-scenario]]", "[[ISS-218-qr-008-says-red-arcs-lack-a-second-sign]]"]
tags: [quality-requirement]
dimensions: [usable]
priority: should
testable: true
---

# The viewer reads well in light, dark and on a narrow screen

**Q42 dimensions.** Usable.

Changes to layout or CSS are checked in light mode, dark mode and at phone width.

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** A reader.
- **Stimulus.** Opens the viewer.
- **Environment.** Light or dark system theme, desktop or phone width.
- **Response.** Colours and layout adapt.
- **Measure.** At 320 CSS pixels wide the page needs no sideways scrolling outside the tree, and text reaches a contrast of at least 4.5:1 in light and dark (WCAG AA) ([[ISS-012-what-makes-the-viewer-readable-on-a-narrow-screen]]).
  WCAG 2.1 AA, as a voluntary goal, adds:
  - axe-core reports no violation of WCAG 2.1 A and AA in light, in dark and at 320 pixels.
  - Nothing outside the tree scrolls sideways at 320 pixels, also with the text spacing of WCAG 1.4.12.
  - Text has a contrast of 4.5:1 on every row colour. Arcs and control borders have 3:1. While any row is hovered, every arc that does not belong to it keeps 3:1 to each row colour it crosses, in light and dark. The UI tests compute this, because axe-core does not.
  - Colour is never the only sign: side, thickness or a text label says the same.
  - With forced colours, the active values of depth and [[DT-028-focus|focus]] and the selected row differ from the others in more than bold text, and the rails, anchors and arcs are visible.

**Applies to.** [[BB-013-viewer]].
**Coverage.** `test/ui/accessibility.spec.js` checks axe-core, text spacing and forced colours, `test/ui/narrow.spec.js` the width and the text on screen, and `test/checks/viewer_contrast.py` text and arcs on every row colour and control borders ([[FR-133-show-a-plain-tree-with-captioned-arcs]]). `test/ui/selection.spec.js` checks the arcs while a row is hovered ([[FR-135-isolate-the-arcs-of-a-selection]]). Not met yet: a second sign for red arcs. It comes with [[FR-141-label-the-arcs-and-rows-that-break-rules]].

**Tensions.** None known.
