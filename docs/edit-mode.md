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

Edit mode is being built. Saving to the architecture file comes next (see the [roadmap](roadmap.md)). Until then
you can try groups in the page, but a reload loses them. *⋯ › Export views* keeps them.

- **Architecture file:** `--rules`, else `architecture.json` in the first folder. When it does not exist, choose
  a start in the page: the draft that [`depviewer init`](drafting.md) would write, or an empty view.
  Neither writes a file. An invalid file exits 2.
- **Baseline:** `--baseline` shows the violations listed in that file as accepted. The file must exist.
- **Skipped code:** a scan that skipped code opens too. The section Scan of the overview says what is missing.
- **Views in the browser storage** do not count here. The architecture file does.
- **Browser:** `--no-browser` only prints the address. When no browser can be opened, a note says so.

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
