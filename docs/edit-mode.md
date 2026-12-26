# Edit mode

```sh
depviewer edit [--rules <file>] [--baseline <file>] [--port <n>] [--no-browser]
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

You change views, groups, assignments and patterns as in the viewer, on a draft. Edit mode is being built: saving to
the architecture file comes next (see the [roadmap](roadmap.md)). Until then *⋯ › Export views* keeps your work.

- **Architecture file:** `--rules`, else `architecture.json` in the first folder. When it does not exist, choose
  a start in the page: the draft that [`depviewer init`](drafting.md) would write, or an empty view. You can also
  just make a group. None of these writes a file. An invalid file exits 2.
- **Baseline:** `--baseline` shows the violations listed in that file as accepted. The file must exist.
- **Skipped code:** a scan that skipped code opens too. The section Scan of the overview says what is missing.
- **Views in the browser storage** do not count here. The architecture file does.
- **Browser:** `--no-browser` only prints the address. When no browser can be opened, a note says so.

## The draft

After each step depviewer resolves the patterns and checks the rules, without a new scan. The bar above the tree says
how many violations the step added and removed. Violations the baseline accepts do not count.

- **Undo, Redo:** also with Ctrl+Z and Ctrl+Shift+Z (Cmd on a Mac), step by step back to the architecture as it was
  opened. *Discard changes* goes back at once, and *Redo* leads forth again. A start is a step too. Choosing another
  view is none. A change you make before the page shows the undo is not taken, and the page says so.
- **Patterns** of a group count once you leave the field. A line that is no selector is named and stays out of the
  draft. The other lines count.
- **Reload and leave:** a reload shows the draft. The browser asks before you reload or leave with unsaved changes.
  Ending `depviewer edit` loses the draft.
- **Groups that rules name** cannot be deleted. The page names the rules: change them in the architecture file first.
- **Two tabs** share one draft. A step in a tab that shows an old state is not taken, and the tab then shows the draft.
- **Another model** opened with *⋯ › Open* only shows. Groups you make on it are no part of the draft. Reload the page to
  get back.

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
| 2 | Invalid arguments, architecture file or baseline, a port in use, or a failed scan. |
