# Part of scripts/check.sh: depviewer init
# (spec/wiki/functional-requirements/FR-085-propose-a-draft-architecture-file.md).

step_init() {
step "draft of an architecture file (spec/wiki/functional-requirements/FR-085-propose-a-draft-architecture-file.md)"
I="$OUT/init"; rm -rf "$I"; mkdir -p "$I"
# ix <exit code> <name> <arguments...>: runs init, keeps its output in $I/<name>.{txt,err} and checks the exit code.
ix() {
  want=$1 name=$2; shift 2
  set +e; dv init "$@" > "$I/$name.txt" 2> "$I/$name.err"; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$I/$name.txt" "$I/$name.err"; fail "init $*: exit $got, expected $want"; }
}
# drafted <folder>: the groups and rules of its architecture.json match what stands on stdin.
drafted() {
  dv describe "$1" | tail -n +2 > "$I/drafted.txt"
  diff - "$I/drafted.txt" || fail "the draft of $1"
}
# The fixture: the packages below com.example, users first. domain and service depend on each other.
cp -R test/fixture "$I/shop"
ix 0 shop "$I/shop"
drafted "$I/shop" <<'END'
Groups, with what puts code in them:
  app: package:com.example.app.**
  infra: package:com.example.infra.**
  notify: package:com.example.notify.**
  cycle (domain, service)
    domain: package:com.example.domain.**
    service: package:com.example.service.**
Rules:
  layers (layers): app > infra > notify > cycle, no layer may depend on a layer above it
  no-cycles (no-cycles): no cycle between packages
END
# check reads the draft (no exit 2). It finds the fixture's cycle, no broken layer and no overlap.
expect 1 'cycle com.example.domain, com.example.service' "$I/shop"
grep -q 'errors: 1, warnings: 0, .*overlaps: 0' "$OUT/check.log" || { cat "$OUT/check.log"; fail "check of the draft reports more than the cycle"; }
# An existing file stays as it is without --force, and nothing is scanned. --force keeps its exclude list.
printf '{"exclude": ["**/notify"], "views": []}' > "$I/shop/architecture.json"
cp "$I/shop/architecture.json" "$I/mine.json"
ix 2 exists "$I/shop"
cmp "$I/mine.json" "$I/shop/architecture.json" || fail "init changed an existing file"
[ "$(cat "$I/exists.err")" = "depviewer init: $I/shop/architecture.json exists (--force overwrites it)" ] || { cat "$I/exists.err"; fail "init on an existing file"; }
ix 0 force --force "$I/shop"
python3 -I -c 'import json, sys; a = json.load(open(sys.argv[1])); assert a["exclude"] == ["**/notify"], a["exclude"]; assert "notify" not in [g["id"] for g in a["views"][0]["groups"]]' "$I/shop/architecture.json" \
  || fail "init --force lost the exclude list"
# Several modules: a group each.
cp -R test/fixture-maven "$I/maven"
ix 0 maven "$I/maven"
drafted "$I/maven" <<'END'
Groups, with what puts code in them:
  app: module:app
  client: module:client
  impl: module:impl
Rules:
  layers (layers): app > client > impl, no layer may depend on a layer above it
  no-cycles (no-cycles): no cycle between packages
END
# Module names with "@", which no module: selector can hold.
if [ -n "$HAVE_TS" ]; then
  cp -R test/fixture-ts-mono "$I/mono"; mkdir -p "$I/mono/node_modules/@acme"
  for p in core app; do ln -s "../../packages/$p" "$I/mono/node_modules/@acme/$p"; done
  ix 0 mono "$I/mono"
  drafted "$I/mono" <<'END'
Groups, with what puts code in them:
  @acme/app: module:*acme/app
  @acme/core: module:*acme/core
Rules:
  layers (layers): @acme/app > @acme/core, no layer may depend on a layer above it
  no-cycles (no-cycles): no cycle between packages
END
  expect 0 'errors: 0, .*overlaps: 0' "$I/mono"
else
  echo "skipped the TypeScript monorepo: node not installed"
fi
# Nothing to scan: exit 1, and no file.
mkdir "$I/empty"
ix 1 empty "$I/empty"
[ -z "$(ls -A "$I/empty")" ] || fail "init wrote a file for an empty project"
echo ok
}
