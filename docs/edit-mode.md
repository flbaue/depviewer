# Edit mode

```sh
depviewer edit [--rules <file>] [--baseline <file>] [--since <commit> | --since-file <file>]
               [--port <n>] [--no-browser]
               [--cp <classpath>] [--classes] [--no-tests] [--exclude <glob>]...
               [--title <text>] [<project-dir>...]
```

`edit` scans your project and opens the [viewer](viewer.md) in the browser, with the groups, rules and
violations of the architecture file, as `check --out` shows them:

```
$ depviewer edit path/to/project
edit mode: http://127.0.0.1:41873/?key=GX3V…
press Ctrl+C to end it
```

You change views, groups, assignments and patterns in the picture, and rules with forms, on a draft. *Save* writes it
to the architecture file. *Accept current violations* writes the baseline. *Changes* lists what you and your agents
changed since the last commit.

- **Architecture file:** `--rules`, else `architecture.json` in the first folder. When it does not exist, choose
  a start in the page: the draft that [`depviewer init`](drafting.md) would write, or an empty view. You can also
  just make a group. None of these writes a file. An invalid file exits 2.
- **Baseline:** `--baseline` shows the violations listed in that file as accepted, and lets you
  [accept those of today](#accept-violations). It need not exist yet, but its folder must.
- **Skipped code:** a scan that skipped code opens too. *Scan incomplete* in the header leads to what is missing.
- **Browser:** `--no-browser` only prints the address. When no browser can be opened, a note says so.

## The first start

Without an architecture file the page offers two starts. On a phone they show before the tree.

- **Start with a draft:** the page says which groups and rules it would make and what breaks them today. Then *Check
  the draft* names three next steps: name the groups, correct the order, save. *Overview* leads to the rules, and *Next
  steps* back. They go with the first save.
- **Start with an empty view:** the page leads to your first group. You can add rules once there is a group.

Undo leads back to the two starts.

## The draft

After each step depviewer resolves the patterns and checks the rules, without a new scan. The bar above the tree says
how many violations the step added and removed. Violations the baseline accepts do not count.

- **Undo, Redo:** also with Ctrl+Z and Ctrl+Shift+Z (Cmd on a Mac), step by step back to the architecture as it was
  opened or last saved. *Discard changes* goes back at once, and *Redo* leads forth again. A start is a step too. Choosing another
  view is none. A change you make before the page shows the undo is not taken, and the page says so.
- **The effect of a step** also shows in the details, when the step changed the selected element or group: the rules,
  the new violations and *Undo*. The next step or selection takes it away.
- **A new group** is selected once it has its name, unless you make it in the details of an element. While it is empty,
  its details list the code in no group, each with *Add*. Adding a package takes along everything inside it.
- **Patterns** of a group count once you leave the field. A line that is no selector is named and stays out of the
  draft. The other lines count. For a wrong word, as in `pkg:com.example`, *Use it* takes the suggested line. *Save*
  names the lines it left out.
- **Reload and leave:** a reload shows the draft. The browser asks before you reload or leave with unsaved changes.
  Ending `depviewer edit` loses what is not saved.
- **Two tabs** share one draft. A step in a tab that shows an old state is not taken, and the tab then shows the draft.
- **Another model** opened with *⋯ › Open* only shows. Reload the page to get back.

## Groups

- **New group** creates an empty group, and a view if none is selected. **+ Sub** on a group row creates a nested
  group. You can also drag one group onto another, or pick a parent in the group's details.
- **Assign:** drag modules, packages, files or types onto a group row, or pick the group in the details of a selected
  element. The choice also has **Not in a group** and **New group…**, which creates a group with the element in it.
  A package takes everything inside it, and a more specific assignment wins. Copies of a type in several source sets
  move together. Members move with their type.
- **Take out:** drag an element or a group onto an ungrouped row. To move a whole module out, use **✕** in the
  group's details.
- **Patterns:** the details of a group have a field with one [selector](usage.md#selectors) per line. What a pattern
  places says **by pattern**. Dragging it elsewhere says **manual (overrides pattern)**, and the **✕** next to that
  brings the pattern back.
- **Views:** the menu **⋯** creates, duplicates, renames, deletes, imports and exports views. An export is an
  architecture file with everything in the draft.

## Rules

Without a selection the panel lists the rules of the view, with severity and number of violations. Open a number to see
the places. The number is the one of `depviewer check`. One place can stand for several violations.

- **Add a rule** with *Add rule*: pick one of the six [kinds](usage.md#rules) and fill in its form.
- **From the picture:** an arc between two groups offers *Forbid this dependency…*, and a group *May only depend on…*. A
  view without rules offers *Use this order as layers*, which takes the innermost groups from top to bottom.
- **Effect first:** while the form is open, depviewer checks this rule alone. The tree and the list *What it breaks* show
  the result, and the form says how many violations that is, and how many more or fewer than now.
- **Put into the draft** makes the rule one step, which you can undo. *Cancel* leaves the draft as it is.
- **A rule that changed meanwhile**, such as in another tab, is not replaced at once. The form says so first.
- **An invalid rule** never reaches the draft. The form shows the message `check` gives.
- **A new name** makes the violations that the baseline accepts for the rule count as new. The form says so.
- **What your code uses today** and an *Allowed dependencies* rule does not list has a button *Allow*.

**Deleting a group that rules name** first lists these rules, and you decide for each: take the group out of the rule, or
delete the rule. A rule that would be left without a side, a layer or a second group is deleted, and the page says so. A
rule against cycles in this group alone is deleted, unless you let it check the whole project. All of it is one step.

## Save

*Save* writes the whole architecture file or nothing. Fields depviewer does not know stay. The file gets an indent of two
spaces, as `depviewer init` writes it, so the first save of a file formatted by hand gives a large Git diff. A
file that has the draft's values already is not written. `depviewer check` with the same scan options then reports the violations
you saw.

**When the file changed meanwhile**, by an agent or an editor, *Save* writes nothing and lists the changes, as
[below](#review-changes). For each one you choose:

- ***Take into my draft*** or ***Leave out***. *Save* then undoes in the file what you leave out.
- ***Take the file's*** or ***Keep mine***, where you changed the same entry. The entry shows both versions and what gets
  lost. *Combine…* opens the form of the rule with yours, or the group.

The numbers of a change say what taking it does to your draft: `+` what it adds, `−` what it removes. A change you
answered keeps the numbers it had then. Each answer is a step, which you can undo, and the bar says what it does to the violations. Then *Save* again.

- **An answer that needs another one**, such as a rule with its new group, names it, and both are given together.
- **Another change of the file** before the second *Save* is listed again.
- **A group you agree to delete** also loses its assignments, and its subgroups move to the top level.
- **`exclude`:** a list other than the scan had shows no effect before a new scan. The bar says so: [rescan](#rescan).
- **A file that is gone** is written anew only after you choose *Write it anew*. **A file that is not valid any more** is never
  replaced.
- **When the file cannot be written**, for example because it is read-only, the page says why and keeps the draft.
- **Long numbers** in fields depviewer does not know are rounded beyond about 16 digits.

## Rescan

After you or an agent changed the code, *Rescan* scans the folders again with the same options and the `exclude` list of the
draft. The draft, its undo steps, the open rows and the selection stay. You can go on working while it scans. depviewer does
not watch your files.

The result stands at the top of the overview until you close it: the violations that appeared and went away, and the
assignments whose code is gone. Such an assignment stays in the draft until you remove it. When something else is open, the
bar gives the numbers, and *Show the result* leads there.

- **Skipped code** is named first, because violations in it can be missing. The page then gives numbers only when a
  violation appeared or went away.
- **In an open change** the violation you chose stays chosen while the new scan still has it.
- **A scan that fails** shows its message above the tree. You still see the last scan.
- **When the architecture file changed too**, the page says so with the number of changes, and your draft stays as it was.
  *See the changes* lists them, as [Save](#save) does.

## Review changes

The button *Changes* says how many changes of the architecture file you have not decided about. It lists what differs
between the saved file and the last commit, one entry per view, group and rule and per other field. So you see what an agent
changed, and what it means:

1. *Go through them* opens the first entry: what changed, the reason the agent gave in the `description` of a rule, and the
   violations the change adds and removes. Only the arcs of the violations it adds are red, and the row of a changed group
   is highlighted. Click a violation to see its arc: the others fade. An entry of another view switches the tree to it.
2. *Keep change* marks the entry, *Edit* opens the rule or the group, and *Put back* gives the draft what the commit has.
   Each of them but *Edit* leads to the next entry. *Keep the other n* keeps the rest.
3. *Save* writes what you put back or edited. Then commit the file: the commit settles the changes.

- **Numbers** are for the saved file, as in [`depviewer changes`](architecture-changes.md): `+` what the change adds, `−`
  what it removes. They do not add up to the total. When your other decisions already took some of them out of the draft, the
  entry says how many are left.
- **What belongs together:** a new group goes back only with the new rule that names it, and a deleted group only with the
  group it was in. The page asks first.
- **Violations** are listed by place, which is one file to another file or to an external package, with the lines. An arc
  with the label "Removed violation" broke the rule before the change.
- **After *Edit*** the entry also shows what your draft has instead.
- **Keeping a change** is no step, as it leaves the draft as it is. The marks last until you end edit mode.
- **Another commit:** `--since <commit>` or `--since <branch>` compares with an earlier state, for example after a pull, and
  `--since-file <file>` with another file ([what it compares with](architecture-changes.md#what-it-compares-with)).
- **Without Git** or a commit, the list compares with the file as you opened it.

## Accept violations

A new structure often breaks its own rules on the first day. A baseline accepts these violations, so that only new ones
fail `depviewer check --baseline <file>`. Start edit mode with its file:

```sh
depviewer edit --baseline baseline.json .
```

The section *Baseline* at the end of the rules says how many violations the file accepts and how many it does not.
It also lists the places the file accepts.

1. *Save* first. The baseline must fit the saved rules, so the button does nothing while the draft has unsaved changes.
2. *Accept current violations…* lists what the baseline would newly accept, by rule, and which of its entries it would drop.
   Click a place to see it in the tree, also one of another view: the other arcs fade. Nothing is written yet.
3. *Write baseline* writes the file, with the bytes of `check --update-baseline`. *Cancel* writes nothing.

- **Undo** does not take the baseline back. Keep the file in Git to see or revert what changed.
  After you revert it, reload the page.
- **Skipped code:** the step names what the scan skipped, and you confirm that too. The baseline drops its entries for this
  code, as with `--allow-incomplete`. Those violations are new again after the next full scan.
- **When the file cannot be written**, a message above the tree says why. *Write it again* tries once more.
- **When the baseline or the architecture file changed meanwhile**, nothing is written. You see the new numbers, or save
  first.
- **When the baseline cannot be read any more**, for example during a merge conflict, the section says why and keeps the
  numbers of before. Correct the file and choose the action again.
- **After a change of `exclude`** save and rescan first, as the scan had other code.
- **Views without rules** keep their entries.

## Who can open it

The server listens on `127.0.0.1` only and answers only requests with the key in the printed address, which is new
at each start. Do not share the address while edit mode runs. While the browser is being opened, other users of the
same machine may see it in the list of processes: use `--no-browser` on a machine you share.

On a remote machine choose a port and forward it, for example `ssh -L 8080:127.0.0.1:8080 <host>`:

```sh
depviewer edit --port 8080 --no-browser .
```

| Exit code | Meaning |
|---|---|
| 0 | You ended it with Ctrl+C. |
| 2 | Invalid arguments, architecture file or baseline, a `--since` that cannot be read, a port in use, or a failed scan. |
