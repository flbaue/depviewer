# Part of scripts/check.sh, which sources it with the clone as working folder: the JSON Schemas in schema/.
# Each step is a function step_<name>; its body is not indented.

step_schema() {
need_model
need_views
step "JSON Schemas (spec/wiki/functional-requirements/FR-086-validate-the-architecture-file-with-a-json-schema.md)"
if ! command -v node >/dev/null 2>&1 || [ ! -d test/ui/node_modules/ajv ]; then
  skip "skipped: ajv not installed (run 'npm ci' in test/ui)"
  return 0
fi
S="$OUT/schema"; rm -rf "$S"; mkdir -p "$S/arch" "$S/check" "$S/query" "$S/changes"
FM="$OUT/fixture.json" AF=test/fixture-architecture.json
# report <exit code> <file> <command> <arguments...>: a JSON report in $S/<command>/<file>.
report() {
  want=$1 name=$2 cmd=$3; shift 3
  set +e; dv "$cmd" --format json "$@" > "$S/$cmd/$name" 2> "$S/err.log"; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$S/err.log"; fail "$cmd --format json $*: exit $got, expected $want"; }
}
# Architecture files: those of other steps, and the draft of init.
cp "$V/forbid.json" "$V/ungrouped.json" "$V/exclude.json" "$V/levels.json" "$S/arch/"
cp -R test/fixture "$S/project"
dv init --exclude 'gen/**' "$S/project" > "$S/err.log" 2>&1 || { cat "$S/err.log"; fail "init failed"; }
cp "$S/project/architecture.json" "$S/arch/draft.json"
# check: a violation between two elements, a cycle, an ungrouped element, a baseline, --before, and no rules.
report 1 fixture.json check --rules "$AF" --model "$FM"
report 1 scan.json check --rules "$AF" test/fixture
report 1 forbid.json check --rules "$V/forbid.json" --model "$FM"
report 1 before.json check --rules "$AF" --before "$FM" --model "$FM"
report 0 no-rules.json check --rules test/fixture-views.json --model "$FM"
rules "$S/group.json" '[{"id": "g", "kind": "no-ungrouped", "severity": "warning"}, {"id": "t", "kind": "no-cycles", "level": "type"}]'
report 1 ungrouped.json check --rules "$S/group.json" --fail-on warning --model "$FM"
dv check --rules "$AF" --model "$FM" --baseline "$S/baseline.json" --update-baseline > /dev/null
report 0 baselined.json check --rules "$AF" --model "$FM" --baseline "$S/baseline.json"
printf '["layers|gone|a|b"]\n' > "$S/baseline.json"
report 1 resolved.json check --rules "$AF" --model "$FM" --baseline "$S/baseline.json"
grep -q '"resolved":\["layers|gone' "$S/check/resolved.json" && grep -q '"new":false' "$S/check/before.json" \
  && grep -q '"kind":"no-ungrouped"' "$S/check/ungrouped.json" || fail "the reports lack a case the schema must cover"
# Gaps: unknown and skipped inputs, errors and a module without files (FR-145).
python3 -I -c '
import json, sys
m = json.load(open(sys.argv[1]))
m["skipped"] = [{"module": "app", "language": "dart", "reason": "no Dart SDK"}]
m["analysis"][0]["errors"] = 2
m["analysis"][0]["modules"].append("empty")
json.dump(m, open(sys.argv[2], "w"))
del m["format"]
json.dump(m, open(sys.argv[3], "w"))
' "$FM" "$S/gaps-model.json" "$S/unknown-model.json"
report 2 gaps.json check --rules "$AF" --model "$S/gaps-model.json"
report 2 unknown.json check --rules "$AF" --model "$S/unknown-model.json"
grep -q '"reason":"no Dart SDK"' "$S/check/gaps.json" && grep -q '"empty":\[{' "$S/check/gaps.json" && grep -q '"skipped":null' "$S/check/unknown.json" \
  || fail "the reports lack a gap the schema must cover"
# query: each command, with externals, and empty answers.
D=package:com.example.domain
report 0 dependents.json query dependents ext:java.util.Collection --model "$FM"
report 0 dependencies.json query dependencies "$D" --level type --model "$FM"
report 0 modules.json query dependencies "$D" --level module --model "$FM"
report 0 path.json query path "$D" package:com.example.service --model "$FM"
report 1 no-path.json query path package:com.example.service package:com.example.app --model "$FM"
report 0 cycles.json query cycles --model "$FM"
report 0 allowed.json query allowed package:com.example.app "$D" --rules "$AF" --model "$FM"
report 0 breach.json query allowed "$D" package:com.example.infra --rules "$AF" --model "$FM"
rules "$S/kinds.json" '[{"id": "k", "kind": "forbid", "from": "dom", "to": "infra", "edgeKinds": ["call"]}]'
report 0 breach-kinds.json query allowed "$D" package:com.example.infra --rules "$S/kinds.json" --model "$FM"
grep -q '"groups":' "$S/query/breach.json" && grep -q '"members":' "$S/query/breach.json" && grep -q '"edgeKinds":' "$S/query/breach-kinds.json" \
  || fail "the answers of query allowed lack a case the schema must cover"
# A TypeScript model, with other kinds of elements.
if [ -n "$HAVE_TS" ]; then
  need_ts
  report 0 typescript.json query dependencies "module:**" --level type --model "$OUT/fixture-ts.json"
fi
# changes: each kind of entry, a commit, a branch and no change.
report 0 file.json changes --rules "$V/levels.json" --since-file "$AF" --model "$FM"
report 0 none.json changes --rules "$AF" --since-file "$AF" --model "$S/gaps-model.json"
report 0 fields.json changes --rules "$V/fields.json" --since-file "$AF" --model "$FM"
if command -v git >/dev/null 2>&1; then
  G="$S/repo"; mkdir "$G"; cp "$AF" "$G/architecture.json"
  commit() { git -C "$G" add architecture.json && git -C "$G" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false commit -q --allow-empty -m x; }
  git init -q -b main "$G"; commit; git -C "$G" checkout -q -b work
  rules "$G/architecture.json" '[{"id": "g", "kind": "no-ungrouped"}]'; commit
  report 0 commit.json changes --rules "$G/architecture.json" --since HEAD~1 --model "$FM"
  report 0 branch.json changes --rules "$G/architecture.json" --since main --model "$FM"
  grep -q '"branch":"main"' "$S/changes/branch.json" && grep -q '"what":"deleted"' "$S/changes/commit.json" || fail "the reports of changes lack a case the schema must cover"
fi
grep -q '"noNumbers":' "$S/changes/fields.json" || fail "the reports of changes lack an entry without numbers"
node test/checks/schema.mjs "$DV_GO" "$FM" "$S" || fail "the JSON Schemas"
}
