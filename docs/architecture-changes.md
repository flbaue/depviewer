# Changes to the architecture

You and your agents change the same architecture file. `depviewer changes` lists what changed in it and what each change
does to the violations:

```
$ depviewer changes
changed  group  dom         +17  -0  Domain (view layers)
    match        added    package:com.example.notify
added    rule   dom-no-svc  +1  -0   (view layers)
    forbid       dom -> svc
changes: 2 since 3f2c91a, violations: 21, before: 3
```

There is one entry per view, group and rule, and per other field of the file, such as `exclude`. A group's entry has its
assignments too. In [edit mode](edit-mode.md#review-changes) you go through the same list and put back what you do not want.

- **Numbers:** depviewer checks the file as it is and with only this entry put back. `+` are the violations the change adds,
  `-` those it removes. One violation can need two changes, so the numbers do not add up to the total.
- **`counted with`:** a rule needs each group it names, and a group the group it is in. So putting back a new group also
  puts back the new rule that names it, and the numbers include both.
- **`exclude`** has no numbers, because its effect needs a new scan.
- **Why:** a rule's `description` shows below it. Ask your agents to write the reason there.

## What it compares with

| Option | Compares with |
|---|---|
| none | the last commit |
| `--since <commit>` | this commit, for example the one you last saw before a pull |
| `--since <branch>` | the commit where your work left the branch, as in a pull request. What the branch changed since does not count |
| `--since-file <file>` | another file, also without Git |

Reading the commit needs `git` on the `PATH`. It runs no hook, filter or other program that the repository's Git
configuration names.

## Options

`changes` scans the project as `check` does, or takes `--model <file>` with `--rules`. It also takes `--baseline`, whose
violations it does not count, and the scan options `--cp`, `--classes`, `--no-tests`, `--exclude` and `--title`.

`--format json` prints the list for scripts and agents, as the [schema](schemas.md) describes it. The MCP tool `changes`
returns the same ([agents](agents.md)).

| Exit code | Meaning |
|---|---|
| 0 | It could compare, whatever it found. |
| 2 | Invalid arguments or input, a failed scan, or nothing to compare with. |
