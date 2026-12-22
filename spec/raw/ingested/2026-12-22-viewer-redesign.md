# Redesign of the viewer

Source: chat between the maintainer and Claude on 2026-12-22, with a clickable design:
https://claude.ai/artifact/PbrYk9mDExCrqeMBYke6Z3 (private to the maintainer).
Drafted by the agent at the maintainer's request, for the maintainer to approve.

## The request

The maintainer asked for a new design of the viewer, based on the screenshots in `docs/`. He then
added eight points:

1. The design considers the guide for first-time users of PR #96 (FR-094).
2. In the dark mode of the first draft, grey and blue arcs were barely visible while another arc was
   selected. The current viewer fades them even more.
3. The viewer applies the accessibility requirements behind the BFSG, that is WCAG 2.1 AA. This is
   a voluntary quality goal. It does not say that depviewer falls under the law.
4. The viewer switches between two focus modes, rules and cycles.
5. After a design critique: a selection isolates its arcs, the states without, with many and with
   accepted violations are designed, and nothing else competes with red.
6. After a second critique: open groups isolate too, narrow windows work, violations are marked in
   every list, search keeps the tree, and the panel counts places.
7. The points the critiques left open are decided, see decisions 16 to 23.
8. After a review by a fresh agent: long names, a list of violations to work through, keyboard,
   contrast and high contrast mode, see decisions 24 to 30.

## What the agent found

Seen on `main` at `f96bdbb`, with `test/fixture` and `test/fixture-architecture.json`:

1. The viewer hides the one dependency that matters. `check` reports `Order.java:25` calling
   `PriceCalculator`, which breaks `layering`, `domain-pure` and `no-pkg-cycles`. The viewer draws
   that arc in the same blue as an upward arc that breaks nothing.
2. The three red arcs lead from Service to Domain. The `layers` rule allows that direction. They are
   part of the cycle that breaks `no-pkg-cycles`, but `Order.java:25` is the only dependency in it
   that goes against the layers. Levelize puts Domain above Service, so the allowed direction points
   upward.
3. The details panel starts with the legend and help. It does not say that rules are broken.
4. Depth is shown by blue bands behind all rows. They compete with the arcs.
5. The module row `fixture` repeats inside every group, although the project has one module.
6. While a row or arc is selected, the other arcs fade to 7 % opacity.
7. The viewer has no ARIA roles or names, and its rows cannot be reached with the keyboard.
   QR-008 covers only text contrast and the width of 320 pixels.

## Proposal

### Focus

A view with rules has a switch "Focus" with the values "Rules" and "Cycles". It opens in "Rules". A
view without rules always has the focus "Cycles" and shows no switch.

| | Rules | Cycles |
|---|---|---|
| Question it answers | Where does the code break our rules? | What depends on each other in a circle? |
| Groups | as in the view | as in the view |
| Order it starts with | "As in the rules" with a `layers` rule, otherwise Levelize | Levelize |
| Red | broken rules | upward arcs of a cycle |
| Panel | starts with the broken rules | starts with the cycles, each with its members and its number of arcs up and down |
| Selecting an entry of the panel | shows the arc that breaks the rules | shows only the arcs of the cycle and lists them by direction |

The caption above the arcs says what red means. The switch changes only what is shown, never the
rules or what `check` reports.

### Arcs

- Downward arcs are grey on the left. Upward arcs are blue on the right.
- In the focus Rules, only an arc that breaks a rule of severity `error` is red. It is also thicker
  and labelled with the name of the `error` rule it breaks, or with their number if there are
  several. The details panel also lists the warnings.
- A broken `no-cycles` rule reports every dependency of the cycle. Of these, only the upward arcs,
  in the order shown, count as breaking it. The other arcs keep their colour and get no label.
- An arc that breaks only rules of severity `warning` keeps its grey or blue and gets an
  outlined label such as "1 warning".
- In the focus Rules, a cycle that breaks no rule turns no arc red. The rows of every cycle say "in
  a cycle", in grey, because red means a broken rule there.
- In the focus Cycles, red marks the upward arcs that close a cycle, as today, with a label
  "Cycle". Arcs that break a rule get no mark there.
- One label stands for all red arcs of the same place (see the states below). With more than three
  such labels, only the hovered or selected arcs show theirs. Labels do not overlap.
- In the focus Rules, a group's row says how many places inside it break rules, for example "3
  broken". A place counts where its dependency starts. With nested groups the innermost visible
  group counts it. "Not in a group" counts too. Accepted violations do not count, and next to errors
  neither do warnings. A group with warnings only says "1 to check". So a violation outside the
  visible area still shows.
- Captions above the arcs name the sides and colours. They replace the legend in the panel.

### Hover and selection

- Hovering a row or an arc makes its arcs thicker and fades the others. They stay readable, and
  red arcs do not fade. Only the hovered row gets a tint.
- To an open row, such as a group, belong the arcs that enter or leave it. Arcs between two rows
  inside it do not.
- Selecting a row, an arc or a cycle hides the arcs that do not belong to it. The panel says how
  many are hidden. "Overview" shows all again, and so does Esc, wherever the
  keyboard focus is. Esc first closes an open menu.
- A selection survives a change of depth. For a row that is closed away, the nearest visible parent
  stands in. For an arc it is the arc that holds the same place, and of an arc with several places
  the first one. If both ends fall into one row, the overview shows until a finer depth shows the
  arc again. A cycle stays selected.
- Selecting an arc or a cycle scrolls the tree so that both ends are visible. If they do not fit, it
  shows the row the dependency starts at, and a button at the edge names the other end and leads to
  it.

### States of the focus Rules

The panel counts places. A place is a pair of files, at every depth: all references from one file to
another are one place. For a target outside the project, its external package takes the place of the
second file. The word "dependency" stays for a single reference (DT-003), as in the header. `check`
counts violations, so its number can be higher. With `strict` in the fixture, 6 entries under
`layering` stand for 8 violations.

- **No violation.** The panel says "No rule is broken" and lists the rules that were checked. If the
  scan is incomplete, it says that a violation could still be missing.
- **One place.** The panel names it, its line and the rules it breaks.
- **Several places.** The panel gives their number and groups them by rule, each rule with its
  number. The first rule is open. A rule with more than 20 entries shows 20 and a button for all.
  The list keeps its open rules, its scroll position and its keyboard focus when a user comes back
  from an entry. The details of a violation have buttons for the previous and the next place and say
  "2 of 6". They step through all new places, each once, whatever rule the user came from. Errors
  come before warnings, then places that break more rules, then the order of the tree. Accepted
  places have a round of their own.
- **Only warnings.** The panel says so in its title, for example "One place has three warnings". Its
  card is not red.
- **Code in no group.** A violation of `no-ungrouped` names an element and has no arc. The panel
  lists the element under the rule, and selecting it selects its row. It is not a place. The title
  counts it separately, for example "Two places break rules, one package is in no group".
- **Accepted in the baseline.** Accepted violations keep the normal colour of their arc and get no
  label. The panel lists them after the new ones, with their number. Red means new. An arc
  that holds a new and an accepted violation is drawn by the new one.

The viewer does not know today which violations the baseline accepts: `check --baseline … --out …`
writes them without that mark. The core has to add it.

### Order

- A new order "As in the rules" sorts the groups of a view by its `layers` rule. The menu
  "Show" offers it only in the focus Rules of a view with such a rule, which starts with it.
  Everything else starts with Levelize. Changing the focus resets the order.
- A parent group takes the place of its highest listed subgroup. Groups the rule does not list
  follow below the listed ones, levelized among themselves, above "Not in a group" and External.
- With several `layers` rules in a view, the first one counts.
- Inside a group, rows are levelized.

Levelize shows the actual order of the code, the `layers` rule the intended one (DT-007). In the
intended order, a dependency from a lower to a higher layer points upward. The exception is an order
the tree cannot show, such as one that places another layer between two subgroups of Core. A
dependency that skips a layer under `strict` points downward. In the focus Rules, all of these are
red if the rule has the severity `error` and the baseline does not accept them.

### Tree

- Rows are plain. A coloured rail at the left edge shows each group and its nesting, and a group's
  own row has a light tint of its colour.
- A dotted line leads from a name to its anchor.
- Names take at most 45 % of the width of the tree. Below 700 pixels they take what the arcs and
  their labels leave. So the arcs always stay in view. A longer signature becomes `name(…)`, any
  other long name loses its middle. The full name shows on hover, on keyboard focus, in the details
  and to a screen reader.
- With one module, groups leave out its row. It stays once, for the code without a group and in
  views without groups, where a user assigns the whole module and reads the tool versions.
- Code without a group stands under a row "Not in a group".
- While scrolling, the group and the file of the topmost row stay visible at the top, at most two
  rows. Of nested groups it is the innermost. Clicking one scrolls to its row. A screen reader and
  the Tab key skip them, because the rows themselves stay in the tree.
- Icons differ by shape. Packages have a folder, files a page with the letters of their language
  (FR-068), and types a circle with their letter.
- Members have no icon. The brackets after a name mark a method. The marks for constructors, fields,
  enum constants and private members go away. A screen reader still hears the kind.

### Header

- One row on a desktop: view, depth (Groups, Packages, Files, Types, Members), a menu "Show" with
  the order and the toggles, search and "New group".
- The switch "Focus" stands below it, above the tree and next to the captions of the arcs. Depth and
  focus look the same: a switch whose active value is filled.
- "New group" is a quiet button. It stands out only while the guide for first-time users shows.
- "Groups" is a new depth. It shows only the groups and the arcs between them.
- Search highlights matches at the depth shown. A closed row says how many matches are inside it.
  The field shows their number, or "2 of 7" while stepping through them. Enter and Shift+Enter open
  the next and the previous match. Clearing the search closes what it opened.
- Stepping marks the match and scrolls to it. Unlike today, it does not select it, so no arcs are
  hidden. A selection made before stays. The Tab key then enters the tree at the match.
- Below a width of 1200 pixels, the details panel stands under the tree and "New group" shrinks to a
  "+" that keeps its name for screen readers. No other label, caption or menu is cut off. A window
  of 1440 pixels at 150 % zoom is that narrow.

### Phone

Below a width of 700 pixels the viewer is made for reading. The "+" for a new group stays in the
header. The buttons on a group's row move to the details panel, and code is assigned to a group
there, without dragging.

- A view with groups opens at the depth Groups. Without groups it opens at Packages.
- Rows and controls are 44 pixels high.
- The captions explain red too: "Broken rule" in the focus Rules and "Cycle" in the focus Cycles.
  Below a width of 360 pixels they stand in a row of their own.

### Details panel

- Without a selection, the focus Rules shows the broken rules (see the states above) and then the
  code that is in no group. The focus Cycles shows the cycles. Both end with how complete the scan
  is per language.
- The lists of a selected row mark the dependencies that break a rule, name the rule and show them
  first. Accepted violations are marked too, in grey.
- An entry under "References" opens both ends in the tree and selects the arc between them. The
  panel keeps the list of the place, marks the entry in it and keeps the focus there.
- The details of a module, package or file always offer its group, with every group of the view,
  "Not in a group" and "New group…". Types get it with FR-132. A member follows its type and has no
  choice (FR-023).
- A selected group lists the groups it depends on and the groups that use it, each with its rows
  inside.
- The help is folded.
- Without a view it starts with the guide of FR-094. Its text names the new colours. **New group**
  is also a button in the guide.

### Accessibility

- Text has a contrast of 4.5:1 on every row colour. Arcs and control borders have 3:1, also while
  faded, in light and dark.
- Colour is never the only sign: side, thickness or a text label says the same.
- The tree is one tab stop, with arrow keys, Home, End, Enter and Esc. The references of an arc are
  reachable from the details of its row.
- Everything that can be dragged can also be assigned in the details panel.
- Rows tell a screen reader their kind, level, open state, number of references and whether they
  are part of a cycle or a violation. Search results and changes of the panel are announced.
- When an entry of the panel leads to details, the focus moves to their heading. "Overview" and Esc
  bring it back to the entry of the place shown, or to the heading of the list if no open rule lists
  that place. "Previous" and "Next" keep it on their button, and a screen reader hears the new
  title. After naming a new group it moves to the group's row.
- A row with the focus is never covered by the rows that stay visible.
- At 320 pixels nothing outside the tree scrolls sideways, also with the text spacing of WCAG
  1.4.12.
- The goal extends QR-008. It gets no quality requirement of its own.
- In the system's high contrast mode the active values of depth and focus, the rails in the colours
  of the groups, the selected row, the anchors and the arcs are visible. The documentation describes
  the keyboard control and known limits.

## Criteria

On `test/fixture`, scanned with `test/fixture-architecture.json`, at Files, once step 3 is
delivered:

- The view "Layers" opens in "As in the rules": Application, Infrastructure, Core with Service above
  Domain, "Not in a group", External.
- One arc is red: `Order.java` to `PriceCalculator.java`. It points upward and its label names 3
  rules.
- Service and Domain say "in a cycle", and the arcs from Service to Domain are grey.
- The panel shows this place first, with the 3 rules and `Order.java:25`.
- With the severity of all three rules set to `warning`, no arc is red and the same arc is labelled
  "3 warnings".
- No group contains a row `fixture`.
- The page icon of `Order.java` shows "J" and that of `Channel.kt` "K". At Members, no member has an
  icon.
- The active values of depth and focus have the same fill and text colour.
- After switching to the focus Cycles, Domain stands above Service, the three arcs from
  `OrderService.java` to Domain are red and `Order.java` to `PriceCalculator.java` is grey.
- There the panel shows one cycle of the groups Domain and Service with 3 arcs up and 1 down.
  Selecting it lists these four arcs.
- Switching back to Rules gives the first picture again.
- The menu "Show" offers "As in the rules" and Levelize in the focus Rules, but not "As in the
  rules" in the focus Cycles.
- Selecting the row `Order.java` shows 10 arcs, and the panel says that 18 are hidden.
- Selecting the open group Domain shows 12 arcs, and the panel says that 16 are hidden. It lists
  Service with `PriceCalculator.java` first, marked "Breaks 3 rules".
- Searching "total" finds 2 matches and opens no row. Enter opens `totals(List<Order>)`. After
  clearing the search, the tree is as before. No row is selected and no arc hidden meanwhile.
- At Members, with a row inside `Order.java` at the top of the tree, the rows Domain and
  `Order.java` stay visible above it, and no other row. Core does not.
- At widths of 700, 860 and 1024 pixels, the page and the tree do not scroll sideways, and the label
  "Breaks 3 rules", the captions and the menu "Show" are fully visible.
- In a copy with a file name of 77 characters and a method signature of 90, at Files and at Members,
  the tree does not scroll sideways at 1440, 1200, 1024, 700, 390 and 320 pixels, and the label of
  the red arc is fully inside it. From 700 pixels on, no name reaches beyond 45 % of the tree.
  Hovering that file or moving the keyboard focus to it shows its full name.
- Selecting `Order.java`, then the depths Types, Packages and Files, shows the details of
  `Order.java`, `com.example.domain` and `Order.java`.
- Selecting the reference `Order.java:25` in the details opens `total()` and `gross(double)` and
  selects the arc between them. The list and the focus stay.
- At a width of 390 pixels, the view opens at Groups, its rows and header controls are at least 44
  pixels high, and a caption says "Broken rule". `com.example.notify` can be put into a group there.
- At Members, selecting `Order.java:25` in the panel scrolls the tree to `total()` and
  `gross(double)`.
- With `strict` on the rule `layering`, 6 arcs are red, and the panel lists 6 pairs of files under
  `layering`, 1 under `domain-pure` and 1 under `no-pkg-cycles`.
- There, selecting `Main.java` shows 3 red arcs with the label "layering" that do not overlap, and
  the panel lists `OrderService.java`, `Order.java` and `Status.java` first, each with "Breaks
  layering".
- There, the rows Application, Infrastructure and Domain say "3 broken", "2 broken" and "1 broken".
- There, closing `layering`, opening `no-pkg-cycles`, selecting its entry and pressing "Overview"
  shows the list as it was left, with the focus on that entry. From the first place, "Next" leads to
  `Main.java` to `OrderService.java` and says "2 of 6".
- With `strict` and a baseline that accepts all violations but those of `Order.java:25`, one arc is
  red and the panel names 5 accepted pairs of files.
- In a copy without the call in `Order.java:25`, no arc is red and the panel says "No rule is
  broken".

Without `--views`, at Files:

- The three upward arcs from `OrderService.java` into `com.example.domain` are red.

For accessibility:

- axe-core reports no violation of WCAG 2.1 A and AA in light, in dark and at 320 pixels.
- While any row is hovered, every arc that does not belong to it has a contrast of at least 3:1 to
  each row colour it crosses, in light and dark. axe-core does not check this, so the UI tests
  compute it.
- With forced colours, the active values of depth and focus and the selected row differ from the
  others in more than bold text, and the rails, anchors and arcs are visible.
- After selecting a violation in the panel, Esc shows all arcs again. After opening "Show", Esc
  closes it and the focus is on its button.
- A user reaches the reference `Order.java:25` with the keyboard alone.
- A user assigns `com.example.notify` to a new group and then to Service with the keyboard alone.
  After naming the group, the focus is on its row.
- The maintainer has done these two with VoiceOver before the last step is released.

## Steps

Each step is a PR of its own:

1. **Look and accessibility.** Colours, tree, icons, header, phone, folded help, keyboard and screen
   reader, axe checks, long names, references that lead to their members. Red keeps the meaning it
   has today.
2. **Focus.** The switch, the meaning of red, labels for errors and warnings, violations or cycles
   first in the panel, stepping through the list, the counts on the groups' rows, the states and the
   mark for accepted violations from the core. The focus Rules still starts with Levelize, so other
   arcs of the example's cycle point upward and are red until step 3. Isolating a selection belongs
   to step 1.
3. **Order.** "As in the rules" and its use as the default.

Before step 1, ISS-058 is fixed. The guide of FR-094 is on `main` since PR #96.

## What stays

Not in the design, or only in part, and not to be dropped by accident:

- The order "Elements" and the lines between levels (FR-015).
- The menu to create, duplicate, rename, delete, export and import views, and nested groups with
  **+ Sub** (FR-022).
- *Open…* and drag and drop of a model (FR-020).
- The labels "by pattern" and "manual (overrides pattern)" (FR-041).
- The search finds names at every depth, as today (FR-018).
- One self-contained HTML file without external fonts or scripts (CON-002), the speed of QR-001 and
  the free label area of QR-002.

## What it touches in the wiki

| Page | Effect |
|---|---|
| FR-014, DT-004 | New depth "Groups", grey instead of green arcs. The depths lose the caption "Show", which now names a menu. A phone opens at another depth |
| FR-015, DT-007 | New order "As in the rules", default with a `layers` rule. The order moves into the menu "Show" |
| FR-016, DT-008 | Conflict, decided below: in the focus Rules, a cycle alone no longer turns arcs red. A text replaces the red bar |
| FR-013, FR-040 | New: the focus Rules or Cycles |
| FR-017, FR-040 | The panel starts with the violations or the cycles |
| FR-013 | The group and the file stay visible while scrolling. Long names are shortened |
| FR-068 | Members lose their icon. File rows keep the letters of their language |
| FR-017 | Hovering and selecting change what the tree shows. References lead to their members, and a selection survives a change of depth |
| FR-023 | "New group…" in the details, and "Not in a group" instead of "(none)" |
| FR-040 | The groups' rows count the places that break rules. The list keeps its state, and the details step through it |
| FR-018 | Enter no longer selects the match. Adds the number of matches, the matches inside closed rows, and closing what the search opened. Esc clears the selection from everywhere |
| FR-039 | The core marks accepted violations in the viewer file |
| FR-042 | Conflict: changes which arcs are drawn as violations, their colour and their label |
| FR-022 | **+ Group** becomes **New group**, also in `docs/viewer.md` and `docs/quick-start.md` |
| FR-094 | The text and colours of the guide change. Its UI tests look for the legend in the panel and for "Click + Group" |
| QR-008 | Extended from text contrast and width to WCAG 2.1 AA |
| CON-009 | axe-core joins the approved test dependencies |
| Roadmap | New release after m6. The planned tags of the releases after it move up by one minor version |
| ISS-058 | Worth fixing first, because the guide leads new users to that button |

## Decisions in the clarification

The maintainer's answers of 2026-12-22. Decisions 1 to 10 and 12 to 30 are
what the agent recommended:

1. In a view with rules, red marks only broken rules. In views without rules it still marks cycles.
2. A view with a `layers` rule opens in "As in the rules".
3. The redesign is delivered in steps.
4. axe-core may be used in `test/ui/`, pinned to an exact version. It never ships with the viewer.
5. The redesign gets its own release after m6.
6. Groups the `layers` rule does not list go below the listed ones.
7. An arc that breaks only a `warning` keeps its colour and gets a label.
8. With one module, its row is hidden inside groups only.
9. Of the arcs in a cycle that breaks `no-cycles`, only the upward ones are red.
10. The label of an arc that breaks errors and warnings counts only the errors.
11. The viewer has the focus modes Rules and Cycles. This refines decisions 1 and 2, which hold in
    the focus Rules. The agent proposed the details in the table under "Focus".
12. A selection isolates its arcs, and the tree scrolls to a selected violation.
13. The viewer shows accepted violations in the normal colour of their arc, grey or blue when it
    points upward, and gives their number, so that red means new.
14. Only broken rules use red in the focus Rules, "New group" is quiet, and one label stands for one
    place.
15. The fixes of the second critique are applied: isolating open rows, narrow windows, marked
    violations in lists, rule names on labels, group lists, search, hovering and the word "place".
16. While scrolling, the group and the file of the topmost row stay visible.
17. The order moves into the menu "Show", because the focus already sets it.
18. Icons differ by shape. Types keep a letter in a circle, members have no icon.
19. On a phone the viewer is made for reading, with controls 44 pixels high.
20. Depth and focus use the same filled switch.
21. Enter in the search marks a match and does not select it.
22. WCAG 2.1 AA extends QR-008.
23. The maintainer tests two tasks with VoiceOver before the last step is released.
24. Names take at most 45 % of the tree, except on a phone. Long ones are shortened and shown in
    full on demand.
25. The list of violations keeps its state, and the details step to the previous and next one.
26. References lead to their members, and a selection survives a change of depth.
27. The details always offer every group.
28. The groups' rows count the places that break rules.
29. Red arcs do not fade, Esc works everywhere, and the keyboard focus never gets lost.
30. High contrast mode keeps switches, group colours, the selected row, anchors and arcs visible.

Decisions 9 and 10 followed an independent review of this text. Decisions 12 to 15 followed two
design critiques by the agent, which proposed them. Decisions 16 to 23 answer the questions the
critiques left open. Decisions 24 to 30 followed a review by a fresh agent. The reviewer also
suggested a side panel down to a width of 1000 pixels. That stays as in the header section, because
the arcs need the width. The agent proposed the details: the widths of 700 and 1200 pixels, the "+"
for "New group", Packages as the phone's depth without groups, how the pinned rows behave, how names
are shortened and what they get on a phone, the row for the captions below 360 pixels, what the
groups' rows count and "to check", the order of the places and the round for accepted ones, where
the focus goes after each button, what a reference keeps in the panel, and that red arcs do not fade
at all.

The clickable design shows decisions 7, 9, 11 to 21 and 24 to 30. It hides the module row
everywhere, and it assigns only packages to groups, not files or modules. This text wins where they
differ.
