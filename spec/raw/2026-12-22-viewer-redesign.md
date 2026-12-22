# Redesign of the viewer

Source: chat between the maintainer and Claude on 2026-12-22, with a clickable design:
https://claude.ai/artifact/PbrYk9mDExCrqeMBYke6Z3 (private to the maintainer).
Drafted by the agent at the maintainer's request, for the maintainer to approve.

## The request

The maintainer asked for a new design of the viewer, based on the screenshots in `docs/`. He then
added four points:

1. The design considers the guide for first-time users of PR #96 (FR-094).
2. In the dark mode of the first draft, grey and blue arcs were barely visible while another arc was
   selected. The current viewer fades them even more.
3. The viewer applies the accessibility requirements behind the BFSG, that is WCAG 2.1 AA. This is
   a voluntary quality goal. It does not say that depviewer falls under the law.
4. The viewer switches between two focus modes, rules and cycles.

## What the agent found

Seen on `main` at `f96bdbb`, with `test/fixture` and `test/fixture-architecture.json`:

1. The viewer hides the one dependency that matters. `check` reports `Order.java:25` calling
   `PriceCalculator`, which breaks `layering`, `domain-pure` and `no-pkg-cycles`. The viewer draws
   that arc in the same blue as an upward arc that breaks nothing.
2. The three red arcs lead from Service to Domain. The `layers` rule allows that direction.
   They are part of the cycle that breaks `no-pkg-cycles`, but `Order.java:25` is the only
   dependency in it that goes against the layers.
   Levelize puts Domain above Service, so the allowed direction points upward.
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
| Selecting an entry of the panel | shows the arc that breaks the rules | shows all arcs of the cycle, fades the others and lists them by direction |

The caption above the arcs says what red means. The switch changes only what is shown, never the
rules or what `check` reports.

### Arcs

- Downward arcs are grey on the left. Upward arcs are blue on the right.
- In the focus Rules, only an arc that breaks a rule of severity `error` is red. It is also
  thicker and labelled with the number of `error` rules it breaks. The details panel also lists the
  warnings.
- A broken `no-cycles` rule reports every dependency of the cycle. Of these, only the upward arcs, in
  the order shown, count as breaking it. The other arcs keep their colour and get no label.
- An arc that breaks only rules of severity `warning` keeps its grey or blue and gets a label such
  as "1 warning".
- In the focus Rules, a cycle that breaks no rule turns no arc red. The rows of every cycle say "in
  a cycle".
- In the focus Cycles, red marks the upward arcs that close a cycle, as today, with a label
  "Cycle". Arcs that break a rule get no mark there.
- Other arcs stay readable while one is selected. The selected arc is thicker.
- Captions above the arcs name the sides and colours. They replace the legend in the panel.

### Order

- A new order "As in the rules" sorts the groups of a view by its `layers` rule. The order menu
  offers it only in the focus Rules of a view with such a rule, which starts with it. Everything else
  starts with Levelize. Changing the focus resets the order.
- A parent group takes the place of its highest listed subgroup. Groups the rule does not list
  follow below the listed ones, levelized among themselves, above "Not in a group" and External.
- With several `layers` rules in a view, the first one counts.
- Inside a group, rows are levelized.

Levelize shows the actual order of the code, the `layers` rule the intended one (DT-007). In the
intended order, a dependency from a lower to a higher layer points upward. The exception is an order
the tree cannot show, such as one that places another layer between two subgroups of Core. A
dependency that skips a layer under `strict` points downward. In the focus Rules, all of these are
red if the rule has the severity `error`.

### Tree

- Rows are plain. A coloured rail at the left edge shows each group and its nesting, and a group's
  own row has a light tint of its colour.
- A dotted line leads from a name to its anchor.
- With one module, groups leave out its row. It stays once, for the code without a group and in
  views without groups, where a user assigns the whole module and reads the tool versions.
- Code without a group stands under a row "Not in a group".

### Header

- One row on a desktop: view, depth (Groups, Packages, Files, Types, Members), order, a menu "Show"
  with the toggles, search and "New group".
- The switch "Focus" stands below it, above the tree and next to the captions of the arcs.
- "Groups" is a new depth. It shows only the groups and the arcs between them.

### Details panel

- Without a selection, the focus Rules shows the broken rules, grouped by the dependency that breaks
  them, and then the code that is in no group. The focus Cycles shows the cycles. Both end with how
  complete the scan is per language.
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
- When a button changes the panel, the focus moves to the panel's heading.
- At 320 pixels nothing outside the tree scrolls sideways, also with the text spacing of WCAG
  1.4.12.
- The viewer works with the system's high contrast mode. The documentation describes the keyboard
  control and known limits.

## Criteria

On `test/fixture`, scanned with `test/fixture-architecture.json`, at Files, once step 3 is delivered:

- The view "Layers" opens in "As in the rules": Application, Infrastructure, Core with Service above
  Domain, "Not in a group", External.
- One arc is red: `Order.java` to `PriceCalculator.java`. It points upward and its label names 3
  rules.
- Service and Domain say "in a cycle", and the arcs from Service to Domain are grey.
- The panel shows this dependency first, with the 3 rules and `Order.java:25`.
- With the severity of all three rules set to `warning`, no arc is red and the same arc is labelled
  "3 warnings".
- No group contains a row `fixture`.
- After switching to the focus Cycles, Domain stands above Service, the three arcs from
  `OrderService.java` to Domain are red and `Order.java` to `PriceCalculator.java` is grey.
- There the panel shows one cycle of the groups Domain and Service with 3 arcs up and 1 down.
  Selecting it lists these four arcs.
- Switching back to Rules gives the first picture again.

Without `--views`, at Files:

- The three upward arcs from `OrderService.java` into `com.example.domain` are red.

For accessibility:

- axe-core reports no violation of WCAG 2.1 A and AA in light, in dark and at 320 pixels.
- While the arc from `Order.java` to `PriceCalculator.java` is selected, every other arc has a
  contrast of at least 3:1 to each row colour it crosses, in light and dark. axe-core does not check
  this, so the UI tests compute it.
- A user reaches the reference `Order.java:25` with the keyboard alone.
- A user assigns `com.example.notify` to a new group with the keyboard alone.
- A person has gone through these two with a screen reader before the last step is released.

## Steps

Each step is a PR of its own:

1. **Look and accessibility.** Colours, tree, header, folded help, keyboard and screen reader, axe
   checks. Red keeps the meaning it has today.
2. **Focus.** The switch, the meaning of red, labels for errors and warnings, violations or cycles
   first in the panel. The focus Rules still starts with Levelize, so other arcs of the example's
   cycle point upward and are red until step 3.
3. **Order.** "As in the rules" and its use as the default.

Before step 1, PR #96 is merged and ISS-058 is fixed.

## What stays

Not in the design, or only in part, and not to be dropped by accident:

- The order "Elements" and the lines between levels (FR-015).
- The menu to create, duplicate, rename, delete, export and import views, and nested groups with
  **+ Sub** (FR-022).
- *Open…* and drag and drop of a model (FR-020).
- The labels "by pattern" and "manual (overrides pattern)" (FR-041).
- Enter and Shift+Enter in the search (FR-018).
- One self-contained HTML file without external fonts or scripts (CON-002), the speed of QR-001 and
  the free label area of QR-002.

## What it touches in the wiki

| Page | Effect |
|---|---|
| FR-014, DT-004 | New depth "Groups", grey instead of green arcs |
| FR-015, DT-007 | New order "As in the rules", default with a `layers` rule |
| FR-016, DT-008 | Conflict, decided below: in the focus Rules, a cycle alone no longer turns arcs red. A text replaces the red bar |
| FR-013, FR-040 | New: the focus Rules or Cycles |
| FR-017, FR-040 | The panel starts with the violations or the cycles |
| FR-042 | Conflict: changes which arcs are drawn as violations, their colour and their label |
| FR-022 | **+ Group** becomes **New group**, also in `docs/viewer.md` and `docs/quick-start.md` |
| FR-094 | Text and colours of the guide change after PR #96 is merged. Its UI tests look for the legend in the panel and for "Click + Group" |
| QR-008 | Covers only text contrast and width. WCAG 2.1 AA goes in here or into a sibling |
| CON-009 | axe-core joins the approved test dependencies |
| Roadmap | New release after m6. The planned tags of the releases after it move up by one minor version |
| ISS-058 (PR #96) | Worth fixing first, because the guide leads new users to that button |

## Decisions in the clarification

The maintainer's answers of 2026-12-22. Decisions 1 to 10 are each the option the agent recommended:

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
11. The viewer has the focus modes Rules and Cycles. This refines decisions 1 and 2, which hold in the
    focus Rules. The agent proposed the details in the table under "Focus".

Decisions 9 and 10 followed an independent review of this text.

The clickable design shows the focus modes. It shows no warnings, and it hides the module row
everywhere. This text wins where they differ.
