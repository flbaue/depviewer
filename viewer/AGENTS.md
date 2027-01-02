# The viewer

This file is for AI agents and extends the [AGENTS.md](../AGENTS.md) at the root, whose workflow,
rules and invariants still apply. Paths in code spans are relative to the repository root unless a list names the files of one folder; links are relative to this file.

Viewer template in parts ([QR-013](../spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md)): `10-page.html` (license notice, CSS, HTML, `<script>`), `20-data.js`, `22-rescan.js` (the strip above the tree and scanning again, [FR-155](../spec/wiki/functional-requirements/FR-155-rescan-in-edit-mode.md)), `23-ruleforms.js` (the forms for rules) and `28-rules.js` (the list of rules, [FR-152](../spec/wiki/functional-requirements/FR-152-edit-rules-with-forms.md)), `24-accept.js` (accepting violations, [FR-154](../spec/wiki/functional-requirements/FR-154-accept-violations-in-edit-mode.md)), `24-scan.js` (what the scan missed, [FR-148](../spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md)), `25-edit.js` (edit mode, [FR-150](../spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md)), `26-draft.js` (its draft, undo and redo, [FR-151](../spec/wiki/functional-requirements/FR-151-group-code-on-a-draft.md)), `26-groups.js` (what a step did to the selection, and the code an empty group can take, [FR-151](../spec/wiki/functional-requirements/FR-151-group-code-on-a-draft.md)), `27-changes.js` (the lists of changes, [FR-158](../spec/wiki/functional-requirements/FR-158-review-changes-to-the-architecture-one-by-one.md)) and `27-changewords.js` (what they say, in the words of the rule form), `27-save.js` (what a save answers, [FR-153](../spec/wiki/functional-requirements/FR-153-save-the-draft-to-the-architecture-file.md)), `29-patterns.js` (the patterns of a group), `30-analysis.js`, `31-draw.js`, `32-rows.js`, `33-selection.js`, `34-focus.js`, `36-rules.js`, `39-overview.js` (the broken rules in the panel), `35-keyboard.js`, `37-header.js`, `38-search.js` and `40-panel.js` (one IIFE across them, whose last lines load the data, so every `const` comes before them) and `50-end.html`. The core joins the parts (`NN-name.html` and `NN-name.js`; other files such as `.DS_Store` are skipped) in name order into one self-contained HTML file with inline CSS and vanilla JS and replaces `/*DEPS_DATA*/null` with the model and `/*DEPS_VIEWS*/null` with exported views. `depviewer edit` also replaces `/*DEPS_EDIT*/null`, which a viewer file keeps. `check.sh` joins them the same way into `build/viewer.html` for the checks that read the viewer's source.

## Invariants

- **Persisted view keys.** Views (the architecture file, exported JSON) assign elements by
  key: `R:<module>`, `P:<module>:<package>`, `F:<module>:<path>`, `X`, `XP:<package>`,
  `XT:<qualified type>`, `T:<module>:<qualified name>`. Changing how these are built breaks saved views.
  During the beta a better design may do that without a migration, but the PR and the
  release notes must say so ([CON-006](../spec/wiki/constraints/CON-006-persisted-view-keys-keep-their-meaning.md)).
- Exported view format: `{ "version"?: 1, "current"?: id, "views": [ { id, name, groups: [{id, name, color, parent?: groupId, match?: [selector]}], assign: { key: groupId | "" }, rules?: [rule] } ] }`;
  other fields of the file, a view or a group are the architecture file's, and an export
  keeps them (FR-026). `current` is exported only from an embedded file, never the view selected now.
  `""` means "explicitly ungrouped" (overrides an assigned ancestor), so a group id must not be `""`
  (the core rejects it in an architecture file). `parent` nests a group; a
  missing parent or a parent loop (hand-edited files) must degrade to a top-level group, never hang
  or crash — `inGroup()` guards the walks.
- Embedded views may also carry what the scanner resolved: `matched` (`{ key: groupId }`, the first
  group whose pattern selects the element itself), `excluded` (`{ key: [groupId] }`, groups a `!` selector keeps the element out
  of, which it then never inherits) and `violations` (`[{ rule, severity, exact, kind, edges: [[from, to]] }]`,
  node indices of this model; `no-ungrouped` has `keys` instead of `edges`). They never go into an export, and a manual `assign`
  entry wins over a `matched` entry on the same element (`decide()`, which mirrors
  `arch.Resolve` in `internal/arch`).
- The viewer file only shows ([FR-156](../spec/wiki/functional-requirements/FR-156-make-the-viewer-read-only.md)). Whatever changes `V` tests
  `drafting()` first, a control for it is not drawn otherwise, and `viewer.spec.js` looks for such controls. Browser storage holds no views.
- In edit mode (`EDIT`) the server has the views. Change `V` and call `saveDraft()`: once the action is done, `26-draft.js` sends the views as one step.
  The answer replaces `fileViews` and `V`, so keep no view or group object between actions. `settle()` waits while the
  user writes or drags (`occupied()`): what ends such a state must call `saveDraft()`, or `settle()` if it cannot have changed `V`.
  A change of views that an undo or a refusal has already replaced is dropped and the page says so (`replaced()`).
  Test `drafting()`, not `EDIT`: it is false for another model opened in the page.
  A step that leaves the views as they are, such as a save, belongs in `keeps()`. Else a change made meanwhile is dropped.
  An open form (`formOn()`) takes the place of the panel, and `form.rule` is a copy that reaches `V` only when it is put into the
  draft. Read violations with `foundOf(v)`: while `previewing()` they are those of the form's rule alone, and `inRules()` is true.
  Draw a form anew with `paintForm()`, but never while the user writes in it: `paintEffect()` then changes only the effect.
  Its requests carry the key of the page's address in a header ([QR-015](../spec/wiki/quality-requirements/QR-015-edit-mode-answers-only-its-own-browser-tab.md)).
- The lists of changes (`reviewing()`) are forms too, about all views: they stay open when the view changes. How an entry stands comes from
  `EDIT.changes` and `EDIT.outside` with each answer, never from the page. When their id is not the one of `form.list`, the page asks for the list again.
- After a rescan `showModel()` replaces `D`. What holds a row by its key (`st.expanded`, `st.part`, `st.pick`, `form.back`, `form.stays`) is moved
  to the new numbers there: add a new such state to it. A message above the tree goes through `showStrip()`.
- The three template markers must stay in `viewer/` exactly once each (`check.sh` enforces it).
- The license notice at the top of `viewer/10-page.html` must stay in the first lines: the license, the
  copyright holder, the repository and that the license does not cover the embedded data
  ([CON-008](../spec/wiki/constraints/CON-008-depviewer-is-open-source-under-the-agpl.md); `check.sh` enforces it).
- Everything inserted with `innerHTML` goes through `esc()`. Names come from scanned code and
  user input — never interpolate them raw. The core's JSON writer (`internal/jsonv`) escapes `<`,
  `>` and `&` so the data cannot close the `<script>` element. A `jsonv.RawID` it writes as it is,
  unescaped: keep that for the MCP server's request ids and never put one in the viewer.
- A colour in a `style` attribute goes through `safeColor()`, as `esc()` does not stop CSS. A new number or kind
  of the model goes into `checkFields()`, which refuses a file with anything else there.
- `document.body.dataset.rows/arcs/view/labels` (and `bench` with `?bench`) are read by the smoke
  test; keep them. `rows`/`arcs` count the whole tree, not what is in the DOM.
- Rows and arcs are virtualised ([CC-007](../spec/wiki/crosscutting-concepts/CC-007-virtualised-rendering-of-rows-and-arcs.md)): only rows `win.lo..win.hi`
  are in `#rows`. Never map DOM children to `rows` by index; use `data-r` / `rowEl(r)`, and expect
  `rowEl` to return `null` for rows outside the window.
- The row "Not in a group" (`M.free`, key `U`) is only a row, never part of the structure: `analyze()` treats what
  stands under it as siblings of the groups. Use `M.top` for the siblings at the top level, not `M.sorted`
  ([FR-133](../spec/wiki/functional-requirements/FR-133-show-a-plain-tree-with-captioned-arcs.md)). With one module a
  group has no row for it: `findDisplay()` returns the group.
- The depth Groups ([FR-134](../spec/wiki/functional-requirements/FR-134-choose-view-depth-and-order-in-one-header.md)) is on while `st.bare`. Then
  External has no row. `st.part` names the rows that show only their subgroups (at Groups) or subpackages (at Packages). Open what a row is in with
  `openTo(n)`, and rebuild after a change to the groups with `rebuild()`: both know the depth.
- What the user selected is `st.pick`. `st.sel` and `st.selArc` are the visible row or arc that stand for it, found anew by
  `isolate()` at every drawing: set `st.pick` with `setPick()`, never those two
  ([FR-135](../spec/wiki/functional-requirements/FR-135-isolate-the-arcs-of-a-selection.md)). `allArcs` are the arcs of the visible
  rows, `arcs` those that show with the selection. `data-a` counts in `arcs`. With `st.pick.fade`, a violation chosen in an
  open change or the baseline step, `arcs` are all and the others fade.
- A type in another group than its file is not below its file row (`n.apart`). `n.file` is the file row above, `fileOf(n)` the file
  in the project. Copies of a type share a key ([FR-132](../spec/wiki/functional-requirements/FR-132-group-types-independently-in-the-viewer.md)).
  In `matched` and `excluded` each copy is `#` and its index instead, which is never stored.
- `inRules()` tells the focus Rules from Cycles. `colourArcs()` decides which arcs are red in it, `findLabels()` and
  `drawLabels()` name them. `e.viol` (part of a violation) and `e.hits` (breaks the rule, see `36-rules.js`) are set in
  the focus Rules only. `n.start` is the order the focus starts with, whatever the user sorts by.
- A row is `H` pixels high: 24, or 44 below 700 pixels (`phone()`). `draw()` sets it and `--h`. Never write 24.
  Text is 15 pixels on a phone and 13 otherwise, and the widths of names in `32-rows.js` follow it.
- Short texts after a name come from `notes(n)`: `extraWidth(n)` keeps room for them, so that no arc covers them.
- A row shows `shortName(n)`. The full name must stay reachable: `#full` on hover and focus, the details and the `.sr` text.
  Measure text with `textWidth(s, n)`, which knows the font of the row.
- `#pins` holds copies of the group and the file of the topmost row. They are no `.row` and not in the tree. Whatever scrolls
  to a row leaves room for them with `pinsAbove(n)`.
- The tree keeps the keyboard focus itself (`#rows`, one tab stop) and names the active row in
  `aria-activedescendant` ([FR-139](../spec/wiki/functional-requirements/FR-139-use-the-viewer-with-the-keyboard-and-a-screen-reader.md)). Never focus a row. Move with `goTo(n)` or `setActive(n)`. Buttons in a
  row have `tabindex="-1"` and are hidden from screen readers, so the details must offer the same action.
- Render the panel with `showPanel()`, not `renderPanel()`: it keeps the focus in the panel and
  announces the change. What a user can click in the panel is a `button`.

## Conventions

- Viewer: vanilla JS in one IIFE, no external scripts, fonts or CDNs (it must work offline from
  `file://`). Colours are CSS variables on `:root` with light and dark variants — add new colours
  to all three blocks. Browser storage access stays wrapped in `try/catch` (it throws in some
  contexts, e.g. sandboxed previews).

## Trying a change

The UI scenarios in `test/ui/` click through the viewer, but they cannot judge how it looks. **For any change to the viewer's behaviour or looks,
also open `build/fixture.html` in a browser and try the feature yourself** — if you can drive a
browser, do it; otherwise say plainly in your summary that the UI was not tried. Check both light
and dark mode and a narrow (phone) width if you touched layout or CSS.
After visible UI changes run `scripts/screenshots.sh` and look at `docs/screenshot-{light,dark}.png`.
