# The viewer

Reference for the viewer's features. For a guided first tour see the
[quick start](quick-start.md#4-read-the-picture). `depviewer edit` serves the same viewer in
[edit mode](edit-mode.md).

## First steps

While a project has no view, the details panel starts with a short guide: how to read the arcs, how to
look closer and how to draw the first group. **✕** closes it, and the browser remembers that for the
viewers of all projects. Its button **New group** does the
same as the one in the header. The overview and the folded **Help** below it stay.

## Header

- **View** and its menu **⋯**, which also opens a `deps.json` with **Open…**.
- The depth, **Groups · Packages · Files · Types · Members**, expands the whole tree to that level.
  **Groups** shows only the groups and the arcs between them, without **External**. **Packages** shows
  a package with subpackages without its files: open it with `+`. Opening a single
  row leaves the depth. Without groups it is off.
- **Show** holds the [order](#sorting-and-levels) and the toggles **Tests**, **External** (JDK and
  library types; external types nothing visible uses are hidden), **Parent deps** (members using
  their own class) and **Only groups**.
- **Find…** and **New group**.

Below a width of 1200 pixels the details stand under the tree and **New group** is a **+**. The numbers
of files, types, members, dependencies and cycles are in the overview.

On a phone (below 700 pixels) a view with groups opens at **Groups**, anything else at **Packages**. Rows and
controls are large enough for a finger. Rename, delete and assign in the details.

## Tree and arcs

- The tree shows module › package › file › type › method/field. Package chains with a single
  child are merged (`com.example.domain`).
- Arcs connect the **visible** rows. A collapsed node rolls up the dependencies of everything
  inside it, so you can look at the same code at package, file, type or member level.
- Downward dependencies arc on the left (grey), upward ones on the right (blue). Thicker arcs stand for
  more references. What is red depends on the [focus](#rules-or-cycles). The captions above the arcs say
  the same.
- Arcs never cover the labels: long arcs become tall, narrow ellipses instead. A dotted line leads
  from a name to its anchor.
- Packages have a folder, files a page with the letters of their language and types a circle with a
  letter. Members have no icon: the brackets after a name mark a method.
- Long names are shortened, so that the tree never scrolls sideways: a signature becomes `name(…)`,
  any other name loses its middle. Point at the row, or go to it with the keyboard, to see the full
  name. The details show it too.
- While you scroll, the group and the file of the topmost row stay visible at the top. Click one to
  scroll to its row.

## Rules or cycles

A view with [rules](usage.md#checking-the-architecture) has the switch **Rules** and **Cycles** above the tree. It opens in
**Rules**. Every other view shows its cycles and has no switch.

- **Rules**: red arcs break a rule of severity `error`, and a label names the rule, or how many. An arc that
  only breaks rules of severity `warning` keeps its colour and gets an outlined label such as "1 warning".
  A group says how many places that start in it break rules ("3 broken"), or only have warnings
  ("1 to check"). A place is all references from one file to another. If both ends are in one closed file,
  the file's row has the label. Of a forbidden cycle only the arcs that point upward are marked, or all if none does. Rows of a
  cycle say "in a cycle" in grey.
- **Cycles**: red arcs point upward and close a cycle. They have the label "Cycle", and every row that is
  part of a cycle gets a red bar. The details list the cycles. Select one to see only its arcs, those up
  and those down. Broken rules have no mark here.

In **Rules**, the details start with the broken rules:

- They count places and group them by rule. The first rule is open. A single place shows at once, with its
  line and its rules.
- Select a place to see its arc. **Previous** and **Next** lead through all places: errors before warnings,
  then those that break more rules. **Overview** or **Esc** brings the list back as you left it.
- Violations a [baseline](usage.md#baseline) accepts come last, in grey. Their arcs keep the normal colour and
  have no label. They have a round of their own for **Previous** and **Next**.
- Code that a `no-ungrouped` rule finds in no group is listed under its rule.
- "No rule is broken" lists the rules checked. After you change groups, the details say that the rules were
  checked with the old groups, until you scan again or undo the change.
- The lists of a selected row show first what breaks a rule.

The switch changes only what you see, not the rules or the result of `check`. It sets the
[order](#sorting-and-levels) back to the first one. In both, the details end with how complete the scan is per language.

## Sorting and levels

- **Levelize** orders siblings so that each one only depends on rows below it.
  Separator lines mark the levels. Siblings in a cycle share a level.
- **As in the rules** puts the groups in the order of the view's first rule of the kind `layers`, and
  levelizes the rows inside each group. A view with such a rule starts with it. A dependency from a lower
  to a higher layer then points upward. Groups the rule does not list stand below the others. The focus
  **Cycles** does not offer it.
- **A–Z**, **Lines** (lines of code) and **Elements** (number of types and members) are the
  other orders.
- `+`/`−` or a double-click opens or closes a single row.

## Details and navigation

- Hover a row or an arc to make its arcs thicker and fade the others. Red arcs do not fade. To an open
  row, such as a group, belong the arcs that enter or leave it, not those inside it.
- Select a row or an arc to hide all other arcs. The details say how many are hidden. **Overview** or
  **Esc** shows them again.
- A selection survives a change of depth: the nearest visible row or arc stands in for it.
- If the two ends of a selected arc do not fit on the screen, a button at the edge leads to the other end.
- Click a row for its details: kind, location, size, level, and everything it depends on and is
  used by, grouped by the visible row on the other side. Click an arc for the individual
  references (kind and `file:line`). Click a reference to open both of its ends in the tree and select the
  arc between them. The list stays.
- A selected group lists the groups it depends on and the groups that use it, with their rows inside.
- The header lists the scanned languages; Kotlin in a model of v0.6 or older, which
  resolved it by name, is marked *approximate*.
  One whose toolchain reported errors is marked *incomplete* with their number: references can be
  missing or unresolved, for example before `dart pub get` or without the jars. Its tooltip names the
  [causes and what to try](incomplete-results.md#how-to-complete-a-scan). The section *Scan* of the overview
  has them as text, and lists the modules that the scan skipped.
  It also says when [another Kotlin version](incomplete-results.md#kotlin-read-with-another-version) read the code than
  the project declares, and so does the section *Scan* of the overview. That adds no mark, because all code was read.
  A module's details show, per language, the tool and version, where it came from (override,
  the project, the `PATH` or pinned), the extractor and its version.
- **Find…** highlights the rows whose name matches, at the depth shown. A closed row says how many
  matches are inside it, and the field how many there are.
- **Enter** / **Shift+Enter** in the field open the next/previous match, mark it and scroll to it. They do
  not select it, so a selection stays. **Tab** then enters the tree at the match. Clearing the field, also
  with **Esc**, closes what the search opened.

## Keyboard and screen reader

The **Tab** key goes through the header, the tree and the details. The tree is one stop:

| Key | In the tree |
|---|---|
| **↑** **↓**, **Home**, **End** | Go to the previous, next, first or last row |
| **→** | Open the row, then go to its first child |
| **←** | Close the row, or go to its parent |
| **Enter** or **Space** | Show the details of the row |
| **Esc** | Hide the full name of a shortened row. Close the open menu, else clear the selection. From the details it leads back to the tree |

- To reach a single reference, press **Enter** on a row and **Tab** to the details. **Enter** opens a
  row of *Depends on* or *Used by*, and **Tab** goes through its references. **Enter** on one selects its
  arc in the tree.
- The details of a group have **+ Sub**, **Rename** and **Delete**. Its **Parent** and the **Group** of
  other elements replace dragging.
- A screen reader hears the kind, level, position and open state of a row, how many references leave
  and enter it, and whether it is part of a cycle or a rule violation. It also hears the number of
  search matches, the match you jump to and what the details show.
- With the system's high contrast mode, the viewer uses its colours. Red arcs are dashed.

Known limits:

- Arcs cannot be focused. Their references are in the details of the rows they connect.
- With more than three red arcs, only those of the row or arc under the mouse, or of the selection, have a
  label. The others differ from blue ones by colour only, outside the high contrast mode.
- Wider letter spacing set in the browser can cut off the end of long names in the tree.

## Views and groups

A view regroups the code into your own structure — layers, bounded contexts, features — without
changing it. Each view is an independent set of groups; keep as many as you like.

- **New group** creates an empty group, and a view if none is selected. **+ Sub** on a group row
  creates a nested group; you can also drag one group onto another, or pick a parent in the
  group's details.
- Drag modules, packages, files or types onto a group row, or pick the group in the details panel of a
  selected element. The choice also has **Not in a group** and **New group…**, which creates a group with
  the element in it. A package takes everything inside it; a more specific assignment wins. A type
  in another group than its file stands below its package there, and copies of a type in several source
  sets move together. Members move with their type. Dragging an element (or a group) onto an ungrouped row moves
  it back out.
- A coloured rail at the left edge shows the group of each row, with one more rail for each nested
  group. Code without a group stands under the row **Not in a group**. With a single module, only
  that part shows the module's row. To move a whole module back out of a group, use **✕** in the
  group's details.
- Collapse groups to see, and levelize, the dependencies between them: every blue or red arc
  between groups goes against the order you defined. **Only groups** hides what is not assigned.
- The **⋯** menu creates, duplicates, renames, deletes, exports and imports views.

Views are stored in the browser (localStorage, per project title). *⋯ › Export views* saves them as
JSON, which can be imported again or embedded when scanning with `depviewer --rules views.json …`,
so a team can share one agreed architecture next to the code. An export also keeps the
other fields of the file imported last, such as `exclude`, but not `current`. A view saved for the module `app`
of a Flutter app's Android code moves to its new name `android (<app>)` when the viewer loads or
imports it, unless the model still has a module `app` or several `android (…)` modules
([spec](../spec/wiki/functional-requirements/FR-107-carry-saved-views-over-to-the-renamed-android-module.md)).

## Architecture files

A scan shows the `architecture.json` in the first folder, or the file given with `--rules`. A view with `match` patterns and
`rules` shows what `depviewer check` sees ([usage](usage.md#checking-the-architecture)):

- An element placed by a pattern says **by pattern** next to its group in the details. Dragging it
  elsewhere, also onto an ungrouped row, is a manual assignment and says **manual (overrides
  pattern)**. Its **✕** removes the manual assignment, and the pattern applies again.
- The details of a group have a field with its **Patterns**, one [selector](usage.md#selectors) per line.
  A line that is no selector is named and not stored. The tree does not change at once: use *Export
  views* and scan with the exported file. Rules are edited in the file only.
- Patterns you edited stay in this browser, also when the file changed since, until the file has the same.
  The group's details then say so and offer **Take the file's patterns**. Without a selection, the details
  list every group that is not as in the file, and **Take the file's version** replaces the whole view.
- In **Rules**, an arc's details list the rule violations on it, with rule, severity and **exact** or
  **by name** (Kotlin in a model of v0.6 or older). An arc with an error is red on either side, so also on the left when it points
  downward. An element that `no-ungrouped` reports lists the rule in its own details.
- *Export views* writes `version`, `rules`, `match` and every other field of the file, such as
  `exclude` and `$schema`, back unchanged, with your edited patterns and manual assignments and without what the
  scanner resolved. Rules, violations and those other fields always come from the embedded file, and
  groups or views new in it are added. Groups, manual assignments and edited patterns already stored in
  this browser win over the file's.

## Large projects

Only the rows around the visible part of the tree, and the arcs that touch them, are drawn, so
expanding, sorting and scrolling stay fast with tens of thousands of dependencies
([spec](../spec/wiki/quality-requirements/QR-001-the-viewer-stays-responsive-on-large-projects.md)).
