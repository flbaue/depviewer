# JSON Schemas

Four [JSON Schemas](https://json-schema.org) (draft-07) describe the files depviewer reads and
writes. With the first one an editor completes and checks `architecture.json` while you type.

| Schema | Describes |
|---|---|
| [architecture.schema.json](../schema/architecture.schema.json) | the architecture file ([usage](usage.md#checking-the-architecture)) |
| [check-report.schema.json](../schema/check-report.schema.json) | the output of `depviewer check --format json` ([reports](usage.md#reports)) |
| [query-report.schema.json](../schema/query-report.schema.json) | the output of `depviewer query --format json` |
| [changes-report.schema.json](../schema/changes-report.schema.json) | the output of `depviewer changes --format json` ([changes](architecture-changes.md)) |

## In the editor

Name the schema in the architecture file:

```json
{
  "$schema": "https://raw.githubusercontent.com/flbaue/depviewer/main/schema/architecture.schema.json",
  "version": 1,
  "views": []
}
```

The editor loads it from that address. depviewer ignores the field and never loads the schema. To
keep to one release, write its tag instead of `main`. Tags before the schemas were added do not
have them.

`init --force` writes a file without `$schema`. Add it again afterwards, or map the file name to
the schema in your editor's settings instead.

## What a schema cannot tell

- Run `depviewer check` as well: only it notices a rule that names an unknown group, or an id
  used twice.
- Fields the schemas do not name are allowed, so a misspelled optional field such as `severty` is
  no error, neither for the schema nor for `check`.
- The schema is stricter than `check`: every field it names must have the type it gives, also where
  `check` ignores a wrong value. For example a group needs an `id`, `parent` must be
  text and not empty, and an optional field must be left out instead of `null`.
- The reports can gain fields without a new `format`. Ignore those you do not know.
