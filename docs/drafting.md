# Drafting an architecture file

```sh
depviewer init [--force] [--cp <classpath>] [--classes] [--trust-project] [--no-tests]
                 [--exclude <glob>]... [<project-dir>]
```

`init` scans a project folder, by default the current one, and writes a draft `architecture.json`
into it. The draft shows the order the code follows today. Edit it until it shows the order you want:

```
$ depviewer init test/fixture
wrote test/fixture/architecture.json: 5 groups, one per package below com.example, and the rules layers and no-cycles
note: domain, service depend on each other and share a layer
next: name the groups, correct their order, then run depviewer check
```

- **Groups:** one per module when the project has several, else one per package, one level below the
  package all code shares. Files directly in that package are in no group, and a note says so. Dependencies through them still count for the order. Test
  code and libraries get no group.
- **Order:** the `layers` rule lists the groups so that each one depends only on those after it. Groups
  that depend on each other share a layer: they become subgroups of one group, which the rule lists.
  Groups that do not depend on each other also get an order, so check it before you rely on it.
- **Rules:** `layers` over the groups, and `no-cycles` between packages. `check` finds nothing against the
  fresh draft's layers. It does report the cycles the code has, so fix them or accept them with a
  [baseline](usage.md#baseline).

An existing `architecture.json` stays as it is unless you pass `--force`. Then the draft replaces it, and only
its `"exclude"` list is kept. The globs of `--exclude` are added to that list, so that `check` leaves out the same code.
If the list cannot be read, for example because the file is no valid JSON, `init` changes nothing and exits 2.

| Exit code | Meaning |
|---|---|
| 0 | The file was written. |
| 1 | The scan failed or found no code outside tests, or the file cannot be written. |
| 2 | Invalid arguments, or the file exists and `--force` is not given or cannot keep its `"exclude"` list. |

The fields of the file, the selectors and the rules are described in [usage](usage.md#checking-the-architecture). A
[JSON Schema](schemas.md) checks the file in your editor.
