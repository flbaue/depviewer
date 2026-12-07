# Using depviewer from an AI agent

This page is for AI coding agents, and for the people who set them up. It shows how to check your
own change against the project's architecture and how to explain a violation, with the command line
alone. The full reference is [usage](usage.md). The examples run on a copy of the project in
`test/fixture/` with `test/fixture-architecture.json` as its `architecture.json`.

## What you need

- `depviewer` on the `PATH` (a [release binary](usage.md#the-release-binary)), or the `depviewer`
  script of a clone, called by its path. Both take the same arguments.
- The toolchain of the scanned language: a JDK 17+ for Java and Kotlin, Node.js for TypeScript, the
  Dart SDK for Dart ([languages](languages.md)). Commands that read a saved model with `--model`
  need none.
- An architecture file with rules, usually `architecture.json` in the project root
  ([checking the architecture](usage.md#checking-the-architecture)). Without rules, `check` prints
  `no rules` and exits 0.
- `jq` to filter the JSON report, or any other JSON tool.

Each command explains itself: `depviewer --help`, `depviewer check --help`,
`depviewer query --help` and `depviewer describe --help` print its options, exit codes and links to
these docs.

Progress and compiler notes go to stderr. Reports and answers go to stdout, so redirect only stdout
into a file you parse. A Java scan often prints compile errors, for example for missing libraries or
for Java code that uses Kotlin code. They do not stop the scan: what cannot be resolved ends up as
an external `(unresolved)` reference.

The commands below write `before.json`, `deps.json`, `deps-before.json` and `report.json` into the
project folder.
Do not commit any of them.

## The loop

Start with the architecture. `describe` prints its groups and rules in a few lines, so you know
them before you plan the change:

```sh
depviewer describe
```

```
./architecture.json, view layers (Layers)
Groups, with what puts code in them:
  app (Application): package:com.example.app.**, 1 element by hand
  ...
Rules:
  layering (layers): app > infra > svc > dom, no layer may depend on a layer above it
  ...
```

### 1. Before you change anything: record a baseline

Existing violations are not yours. Record them first, so the check later reports only what your
change adds:

```sh
depviewer check --baseline before.json --update-baseline .
```

Without `--rules` and `--model`, `check` scans the project and reads `architecture.json` from its
root. It exits 0 and writes the fingerprints of all current violations to `before.json`. Record
your own file even when the project commits a baseline: a committed baseline can miss violations
that are already on your branch, and they would then look like yours. Never overwrite a committed
baseline.

### 2. Scan once into a model

```sh
depviewer -o deps.json .
```

`check` (with `--rules`) and `query` both take `--model deps.json` and then answer without scanning
again or needing the toolchain. Scan again after every code change, or the answers describe old code. Before you
change code, keep this model for comparison:

```sh
cp deps.json deps-before.json
```

### 3. Before you write the dependency: ask whether it is allowed

```sh
depviewer query allowed package:com.example.service package:com.example.infra --model deps.json --rules architecture.json
```

```
not allowed: package:com.example.service -> package:com.example.infra
  layering (layers, view layers): svc -> infra
  no-pkg-cycles (no-cycles, view layers): closes a cycle of com.example.domain, com.example.infra, com.example.service
```

Both answers exit 0. `not allowed` names each rule the dependency would break, with its view: for a
rule between groups, the groups it would join, and for `no-cycles`, the elements of the cycle it
would close or grow. Here the service would use a layer above it, and infra already depends on the
domain, which depends on the service. A dependency that is not written yet has no kind, so a rule
that looks only at some kinds (`edgeKinds`, shown as `only call, ...`) counts too. Without
`--model`, `--rules` defaults to `architecture.json` in the project folder. Add `--format json` for
`allowed` (true or false) and `rules`, each with `view`, `rule`, `kind`, `severity` and `groups`
or `members`.

To see what exists today, ask for the path:

```sh
depviewer query path package:com.example.service package:com.example.infra --model deps.json
```

Exit 1 with `no path from … to …` means the service does not depend on infra yet, directly or
through other packages. `query dependencies <selector>` lists what an element uses today,
`query dependents <selector>` who uses it.

### 4. After the change: check against the baseline

Scan again, then check:

```sh
depviewer -o deps.json .
depviewer check --model deps.json --rules architecture.json --baseline before.json --format json > report.json
```

Exit 0 means your change added no failing violation, 1 that it did. 2 means the command itself
failed (unreadable file, bad arguments). The violations you added have `"baselined": false`:

```sh
jq '.violations[] | select(.baselined | not) | {rule, from: .from.q, to: .to.q, members: [.members[]?.q], path: .from.path, lines}' report.json
```

It prints one object per new violation. On the example, after `OrderService.place` started to call
`InMemoryOrderRepository.save`, it prints the grown cycle (below) and then:

```json
{
  "rule": "layering",
  "from": "com.example.service.OrderService.place(String)",
  "to": "com.example.infra.InMemoryOrderRepository.save(Order)",
  "members": [],
  "path": "src/main/java/com/example/service/OrderService.java",
  "lines": [21]
}
```

The fields you need:

| Field | Meaning |
|---|---|
| `rule`, `kind` | The rule's id in `architecture.json` and its kind (`layers`, `forbid`, `allow-only`, `independent`, `no-cycles`, `no-ungrouped`). |
| `from`, `to` | The two elements: `q` the qualified name (a member where there is one), `path` the file, `group` the group, `key` the element's view key. |
| `lines`, `refs`, `count` | Where in `from.path` the dependency is, each reference with its kind (`call`, `new`, `uses`, …), and the number of references. |
| `members` | Only for `no-cycles`, instead of `from` and `to`: the elements of the cycle. Its `refs` name `from`, `to` and `path` each. |
| `exact` | `false` for Kotlin code, which is resolved by name: the violation can be wrong. |
| `resolved` | Fingerprints of baselined violations that are gone. |
| `summary` | Counts: `error` and `warning` count the violations that are not baselined, then `baselined`, `resolved` and `overlaps` ([reports](usage.md#reports)). |

A change can also grow an existing cycle. The cycle then has other members, so it gets a new
fingerprint: it shows as one new `no-cycles` violation and the old one as `resolved`. Its `refs`
hold every dependency of the cycle, old and new, and nothing marks which are new. Here yours is
`OrderService.java:21`, the line of the `layering` violation. Without such a violation, compare
with the model from before the change (step 5). In the example, the new
dependency adds `com.example.infra` to the cycle of `com.example.domain` and `com.example.service`.
One dependency can pull in several packages at once.

### 5. Explain the violation: ask for the path

Turn the violation's elements into [selectors](usage.md#selectors) and ask for the path:

```sh
depviewer query path type:com.example.service.OrderService type:com.example.infra.InMemoryOrderRepository --model deps.json
```

```
com.example.service.OrderService -> com.example.infra.InMemoryOrderRepository
  com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository.save(Order)  call  src/main/java/com/example/service/OrderService.java:21
  com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository  new  src/main/java/com/example/service/OrderService.java:21
  com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository  uses  src/main/java/com/example/service/OrderService.java:21
```

Each hop line names two elements, and the indented lines below it are the references that make the
dependency, with kind, file and line. For a cycle, ask for the path between two of its members. The
shortest path need not pass your dependency. Here it does, from the domain through the service to
infra:

```sh
depviewer query path package:com.example.domain package:com.example.infra --model deps.json
```

```
com.example.domain -> com.example.service
  com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double)  call  src/main/java/com/example/domain/Order.java:25
  ...
com.example.service -> com.example.infra
  com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository.save(Order)  call  src/main/java/com/example/service/OrderService.java:21
  ...
```

To see a whole cycle with all its dependencies, ask for the cycles:

```sh
depviewer query cycles --no-tests --model deps.json
```

`check` leaves test code out by default, `query` does not. Add `--no-tests` to a query to see what
`check` sees. The same query on the model from before the change shows the cycle as it was:

```sh
depviewer query cycles --no-tests --model deps-before.json
```

Compare the two answers without line numbers, since an inserted line moves the lines below it. A
dependency that is only in the new answer is yours, or old code of an element that joined the cycle
with your change. Ask the old model what such an element depended on before:

```sh
depviewer query dependencies type:com.example.infra.InMemoryOrderRepository --model deps-before.json
```

```
com.example.domain.Order  class
  com.example.infra.InMemoryOrderRepository.orders -> com.example.domain.Order  uses  src/main/java/com/example/infra/InMemoryOrderRepository.java:10
  ...
com.example.domain.OrderRepository  interface
  com.example.infra.InMemoryOrderRepository -> com.example.domain.OrderRepository  implements  src/main/java/com/example/infra/InMemoryOrderRepository.java:9
  ...
```

So the infra references of the new cycle are old. Only `OrderService.java:21` is new.

Add `--format json` for the same answer as JSON: `path` holds the hops, each with `from`, `to` and
`dependencies`. For `cycles`, `cycles` holds each cycle with `members` and `dependencies`
([querying dependencies](usage.md#querying-dependencies)).

A `key` from the report becomes a selector like this:

| Key | Selector |
|---|---|
| `R:<module>` | `module:<module>` |
| `P:<module>:<package>` | `package:<package>` |
| `F:<module>:<path>` | `path:<path>` |
| `T:<module>:<qualified name>` | `type:<qualified name>` |
| `XP:<package>`, `XT:<type>` | `ext:<package>`, `ext:<type>` |

For TypeScript and Dart types, see [selectors](usage.md#selectors).

### 6. Fix or report

Remove the dependency and run step 4 again until no violation has `"baselined": false`. Exit 0 is
not enough: a violation of a rule with `"severity": "warning"` does not fail the check.

The check cannot see everything you add. A fingerprint names the rule and the two elements, without
lines or kinds, so another reference between two elements that already have a baselined violation is
not new to it, and neither is a new dependency inside a cycle that keeps its members. Look at your
diff for those.
If the dependency is intended, say so to the human with the rule and the path from step 5. Changing
the rules or the baseline is the human's decision, not yours.

## When a query fails

`query` exits 1 for an empty answer and 2 for an error
([exit codes](usage.md#querying-dependencies)). A selector that selects nothing is exit 2 with
`"<selector>" selects nothing` on stderr: check the spelling and the level (a `package:` selector
takes the package's own files, `package:a.b.**` its subpackages too).
