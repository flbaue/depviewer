# Part of scripts/check.sh, which sources it with the clone as working folder: The generated HTML, the architecture file, selectors, precedence, rules and the check command.
# Each step is a function step_<name>; its body is not indented.

step_html() {
need_model
step "generated html"
grep -q '/\*DEPS_DATA\*/null' "$OUT/fixture.html" && fail "data was not embedded"
grep -q '/\*DEPS_VIEWS\*/null' "$OUT/fixture.html" && fail "views were not embedded"
grep -q '"name": "Layers"' "$OUT/fixture.html" || fail "views file content missing"
# CON-008: the first lines of every generated file name the license, the copyright holder and the
# repository, and say that the license does not cover the data.
for want in 'AGPL-3.0-or-later' 'Copyright (C) 2026 Florian Bauer' 'https://github.com/flbaue/depviewer' 'the AGPL does not apply to them'; do
  head -15 "$OUT/fixture.html" | grep -qF "$want" || fail "license notice: \"$want\" missing from the first lines"
done
echo ok
}

step_arch() {
need_model
need_ts
step "architecture file (spec/wiki/functional-requirements/FR-026-read-the-architecture-file.md)"
A="$OUT/arch"; rm -rf "$A"; mkdir -p "$A/project"
expect 0 'no rules' --rules test/fixture-views.json test/fixture
cp test/fixture-views.json "$A/project/architecture.json"
expect 0 'no rules' "$A/project"
expect 2 'architecture.json' "$A"
expect 2 'needs --rules' --model "$OUT/fixture.json"
printf '{"version": 2, "views": []}' > "$A/v2.json"
expect 2 'version 2 is not supported' --rules "$A/v2.json" test/fixture
printf '{"version": 1, "future": {"x": 1}, "views": [{"id": "a", "name": "A", "groups": [], "assign": {}, "match": [], "rules": [], "later": true}]}' > "$A/unknown.json"
expect 0 'no rules' --rules "$A/unknown.json" test/fixture
printf '{"views": [{"id": "a", "rules": [{"kind": "layers"}]}]}' > "$A/rules.json"
expect 2 'view "a": rule 1: "id" is required' --rules "$A/rules.json" test/fixture
# A group with the empty id is invalid: "" in assign means "explicitly ungrouped" (ISS-016).
printf '{"views": [{"id": "v", "groups": [{"id": "", "match": ["package:com.example.domain.**"]}, {"id": "s"}], "rules": [{"id": "r", "kind": "forbid", "from": "s", "to": ""}]}]}' > "$A/empty-group.json"
expect 2 'a group id must not be empty' --rules "$A/empty-group.json" --model "$OUT/fixture.json"
printf '{"views": ' > "$A/broken.json"
expect 2 'invalid JSON' --rules "$A/broken.json" test/fixture
set +e; dv -o "$A/v2.html" --rules "$A/v2.json" test/fixture > "$OUT/check.log" 2>&1; got=$?; set -e
[ "$got" = 2 ] && grep -q 'version 2 is not supported' "$OUT/check.log" || { cat "$OUT/check.log"; fail "the scan accepted version 2"; }
# The scan rejects an invalid architecture file as check does: exit 2 and no viewer (FR-157).
printf '{"views": [{"id": "v", "rules": [{"id": "r", "kind": "layer", "severity": "high"}]}]}' > "$A/rule-kind.json"
# A missing kind or level and a null in edgeKinds are reported like any wrong value.
printf '{"views": [{"id": "v", "rules": [{"id": "r"}]}]}' > "$A/no-kind.json"
printf '{"views": [{"id": "v", "rules": [{"id": "r", "kind": "no-cycles"}]}]}' > "$A/no-level.json"
printf '{"views": [{"id": "v", "rules": [{"id": "r", "kind": "no-cycles", "level": "package", "edgeKinds": [null]}]}]}' > "$A/null-kind.json"
expect 2 'rule "r": unknown kind "null"' --rules "$A/no-kind.json" test/fixture
expect 2 'rule "r": "level" must be package, file or type' --rules "$A/no-level.json" test/fixture
expect 2 'rule "r": unknown dependency kind "null" in "edgeKinds"' --rules "$A/null-kind.json" test/fixture
printf '{"views": [{"id": "L\366sung", "groups": []}]}' > "$A/latin1.json"
mkdir -p "$A/folder.json"
printf '{"views": [{"id": "v", "groups": [{"id": "one", "match": ["path:src/*/com/**", "path:*.java"]}, {"id": "main", "match": ["path:**/Main.java"]}]}]}' > "$A/globs.json"
# An unreadable file, unless run as root, which reads it anyway.
locked=; if [ "$(id -u)" != 0 ]; then printf '{"views": []}' > "$A/locked.json" && chmod 000 "$A/locked.json" && locked=locked; fi
for f in rule-kind no-kind no-level null-kind latin1 folder missing broken empty-group $locked; do
  rm -f "$A/$f.html"
  set +e; dv -o "$A/$f.html" --rules "$A/$f.json" test/fixture > "$OUT/check.log" 2>&1; got=$?; set -e
  [ "$f" != locked ] || chmod 644 "$A/locked.json"   # an unreadable file in build/ stops tools that copy the tree, such as gremlins
  [ "$got" = 2 ] && grep -qF "$A/$f.json" "$OUT/check.log" && [ ! -e "$A/$f.html" ] || { cat "$OUT/check.log"; fail "scan --rules $f.json: exit $got, expected 2, the file's name and no viewer"; }
done
[ -n "$locked" ] || skip "unreadable --rules file skipped: root reads it anyway"
dv -o "$A/globs.html" --rules "$A/globs.json" test/fixture > "$OUT/check.log" 2>&1 || { cat "$OUT/check.log"; fail "scan --rules globs.json failed"; }
grep -q '"matched":{[^}]*Main.java":"main"' "$A/globs.html" || fail "scan --rules: path:**/Main.java selected nothing"
echo ok

step "selectors (spec/wiki/functional-requirements/FR-027-select-code-by-patterns.md)"
# The selectors on the scanned fixture models (TestSelectorCheckFixture). go test runs in
# internal/arch, so the paths it gets are absolute.
if [ -n "$HAVE_TS" ]; then
  goport TestSelectorCheckFixture DEPVIEWER_MODEL="$(pwd -P)/$OUT/fixture.json" DEPVIEWER_MODEL_TS="$(pwd -P)/$OUT/fixture-ts.json" \
    || fail "the selectors on the fixture models failed"
else
  goport TestSelectorCheckFixture DEPVIEWER_MODEL="$(pwd -P)/$OUT/fixture.json" || fail "the selectors on the fixture model failed"
  skip "folder-based packages skipped: node not installed"
fi
if [ -n "$HAVE_GO" ]; then
  need_go
  goport TestSelectorCheckFixture DEPVIEWER_MODEL_GO="$(pwd -P)/$OUT/fixture-go.json" || fail "the selectors on the Go fixture model failed"
else
  skip "Go selectors skipped: no go"
fi
printf '{"views": [{"id": "a", "groups": [{"id": "g", "match": ["package:com.**", "klass:Foo"]}]}]}' > "$A/badsel.json"
expect 2 'group "g": unknown selector kind "klass"' --rules "$A/badsel.json" test/fixture
printf '{"views": [{"id": "a", "groups": [{"id": "g", "match": "package:com.**"}]}]}' > "$A/badmatch.json"
expect 2 '"match" must be an array of strings' --rules "$A/badmatch.json" test/fixture
printf '{"views": [{"id": "a", "groups": [{"id": "g", "match": ["package:com.**", "!type:**Test"]}]}]}' > "$A/goodsel.json"
expect 0 'no rules' --rules "$A/goodsel.json" test/fixture
echo ok

step "assignment precedence (spec/wiki/functional-requirements/FR-028-decide-each-elements-group-by-precedence.md)"
# Precedence and overlaps on the scanned fixture with its architecture file (TestAssignCheckFixture).
goport TestAssignCheckFixture DEPVIEWER_MODEL="$(pwd -P)/$OUT/fixture.json" DEPVIEWER_ARCH="$(pwd -P)/test/fixture-architecture.json" \
  || fail "the assignment precedence on the fixture failed"
expect 1 'layering' --rules test/fixture-architecture.json test/fixture
grep -q "warning  overlap" "$OUT/check.log" && { cat "$OUT/check.log"; fail "overlap reported for test/fixture-architecture.json"; }
# The viewer places every element where check does (FR-041): TestDecideCases writes 300 random views
# with the groups the core gives each element, and the viewer's decide() must agree.
goport TestDecideCases DEPVIEWER_DECIDE_MODEL="$(pwd -P)/$OUT/fixture.json" DEPVIEWER_DECIDE_OUT="$(pwd -P)/$OUT/decide-cases.json" \
  || fail "TestDecideCases failed"
if command -v node >/dev/null 2>&1; then
  node test/checks/viewer_decide.mjs "$VIEWER" "$OUT/fixture.json" "$OUT/decide-cases.json"
else
  skip "viewer comparison skipped: node not installed"
fi
sed 's/@interface//' test/fixture-architecture.json > "$A/overlap.json"
expect 1 'warning  overlap  T:fixture:com.example.infra.InMemoryOrderRepository  selected by dom and by infra through F:fixture:src/main/java/com/example/infra/InMemoryOrderRepository.java, goes to dom (view layers)' --rules "$A/overlap.json" test/fixture
[ "$(grep -c "warning  overlap" "$OUT/check.log")" = 1 ] || { cat "$OUT/check.log"; fail "expected exactly one overlap warning"; }
expect 1 'goes to dom' --rules "$A/overlap.json" --model "$OUT/fixture.json"
echo ok
}

step_rules() {
need_model
need_views
step "architecture rules (spec/wiki/functional-requirements/FR-029-check-the-code-against-architecture-rules.md)"
# variant <name>: a fresh copy of the fixture in $R/<name>, to add or change code for one case.
R="$OUT/rules"; rm -rf "$R"; mkdir -p "$R"
variant() { cp -R test/fixture "$R/$1"; }
count() { grep -c -- "$1" "$OUT/check.log" || true; }
# A case that is only about the architecture file checks the model of the fixture, which gives the same report as a
# scan ($R/dir.json and $R/model.json below) without the 3 seconds that the Kotlin compiler takes.
LAYER_LINE='src/main/java/com/example/domain/Order.java:25  error  layering  dom -> svc'

# FR-030: the only layering violation is Order.total() -> PriceCalculator.gross; ungrouped notify code
# (Notifications.kt -> Order, Main -> NotificationService) gives none in either direction.
expect 1 "$LAYER_LINE" --rules test/fixture-architecture.json test/fixture
[ "$(count '  layering  ')" = 1 ] || { cat "$OUT/check.log"; fail "FR-030: expected exactly one layering violation"; }
grep -A1 -- "$LAYER_LINE" "$OUT/check.log" | grep -q '^    com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double) (call)$' \
  || { cat "$OUT/check.log"; fail "FR-037: reference line missing under the layering violation"; }
rules "$R/strict.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "strict": true}]'
expect 1 'InMemoryOrderRepository.java:[0-9]*  error  layering  infra -> dom' --rules "$R/strict.json" --model "$OUT/fixture.json"
# Fields that a rule's kind does not use are ignored (FR-026), also when they hold no strings.
rules "$R/unused.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "from": [true], "groups": [1]}]'
expect 1 "$LAYER_LINE" --rules "$R/unused.json" --model "$OUT/fixture.json"

# FR-031: domain-pure reports no JDK type; a non-java.* external from the domain gives one violation.
grep -q '  domain-pure  dom -> (external)' "$OUT/check.log" && { cat "$OUT/check.log"; fail "FR-031: domain-pure reported a JDK type"; }
variant ext
printf 'package com.example.domain;\n\nclass Xml {\n    String ns() {\n        return javax.xml.XMLConstants.XML_NS_URI;\n    }\n}\n' > "$R/ext/src/main/java/com/example/domain/Xml.java"
expect 1 'Xml.java:5  error  domain-pure  dom -> (external)' --rules test/fixture-architecture.json "$R/ext"
[ "$(count '  domain-pure  dom -> (external)')" = 1 ] || { cat "$OUT/check.log"; fail "FR-031: expected one domain-pure violation for javax.xml"; }
expect 1 'Main.java:14  error  no-app-infra  app -> infra' --rules "$V/forbid.json" --model "$OUT/fixture.json"
grep -q 'Main.java:14  error  split  app -> infra' "$OUT/check.log" || { cat "$OUT/check.log"; fail "FR-031: independent missed app -> infra"; }

# FR-032: exactly one package cycle, domain and service.
expect 1 'no-pkg-cycles' --rules test/fixture-architecture.json test/fixture
[ "$(count '  no-pkg-cycles  ')" = 1 ] || { cat "$OUT/check.log"; fail "FR-032: expected exactly one package cycle"; }
grep -q '  error  no-pkg-cycles  cycle com.example.domain, com.example.service$' "$OUT/check.log" || { cat "$OUT/check.log"; fail "FR-032: cycle members"; }

# FR-033: a new package without a group is reported.
variant misc
mkdir -p "$R/misc/src/main/java/com/example/misc"
printf 'package com.example.misc;\n\npublic class Util {\n}\n' > "$R/misc/src/main/java/com/example/misc/Util.java"
expect 1 'error  all-grouped  package com.example.misc is in no group' --rules "$V/ungrouped.json" "$R/misc"
rules "$R/ungrouped-scope.json" '[{"id": "all-grouped", "kind": "no-ungrouped", "scope": "package:com.example.notify.**"}]'
expect 1 'all-grouped  package com.example.notify is in no group' --rules "$R/ungrouped-scope.json" "$R/misc"
grep -q 'com.example.misc' "$OUT/check.log" && { cat "$OUT/check.log"; fail "FR-033: scope ignored"; }

# FR-034: a violating reference in src/test/ is reported only with "tests": true.
variant tests
printf 'package com.example.domain;\n\nclass PriceTest {\n    double gross() {\n        return com.example.service.PriceCalculator.gross(1);\n    }\n}\n' > "$R/tests/src/test/java/com/example/domain/PriceTest.java"
expect 1 "$LAYER_LINE" --rules test/fixture-architecture.json "$R/tests"
grep -q 'PriceTest' "$OUT/check.log" && { cat "$OUT/check.log"; fail "FR-034: a test source was checked"; }
rules "$R/tests.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "tests": true}]'
expect 1 'src/test/java/com/example/domain/PriceTest.java:5  error  layering  dom -> svc' --rules "$R/tests.json" "$R/tests"

# FR-029: edgeKinds, severity and --fail-on.
rules "$R/kinds.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "edgeKinds": ["extends", "implements"]}]'
expect 0 'errors: 0,' --rules "$R/kinds.json" --model "$OUT/fixture.json"
rules "$R/warn.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "severity": "warning"}]'
expect 0 'Order.java:25  warning  layering  dom -> svc' --rules "$R/warn.json" --model "$OUT/fixture.json"
expect 1 'warning  layering' --rules "$R/warn.json" --fail-on warning --model "$OUT/fixture.json"
expect 0 'error  layering' --rules test/fixture-architecture.json --fail-on never test/fixture
rules "$R/badrule.json" '[{"id": "x", "kind": "layers", "order": ["app", "nope"]}]'
expect 2 'rule "x": unknown group "nope"' --rules "$R/badrule.json" --model "$OUT/fixture.json"
rules "$R/badkind.json" '[{"id": "x", "kind": "sideways"}]'
expect 2 'rule "x": unknown kind "sideways"' --rules "$R/badkind.json" --model "$OUT/fixture.json"
rules "$R/nokinds.json" '[{"id": "x", "kind": "forbid", "from": "app", "to": "dom", "edgeKinds": []}]'
expect 2 'rule "x": "edgeKinds" needs at least 1 entry' --rules "$R/nokinds.json" --model "$OUT/fixture.json"
rules "$R/pipe.json" '[{"id": "a|b", "kind": "forbid", "from": "app", "to": "dom"}]'
expect 2 'must not contain "|"' --rules "$R/pipe.json" --model "$OUT/fixture.json"
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); a["views"].append(a["views"][0]); json.dump(a,open(sys.argv[1],"w"))' "$R/dupview.json"
expect 2 'view id "layers" is used twice' --rules "$R/dupview.json" --model "$OUT/fixture.json"

# The scan embeds the violations check reports, for every rule option (FR-073): strict, tests (on
# the variant with a violating test), edgeKinds, severity, a no-ungrouped scope, and no-cycles at
# each level and within a group. The fixture has no file or type cycle, so the variant cycles adds
# one in domain.
variant cycles
printf 'package com.example.domain;\n\nclass CycA {\n    CycB b;\n}\n' > "$R/cycles/src/main/java/com/example/domain/CycA.java"
printf 'package com.example.domain;\n\nclass CycB {\n    CycA a;\n}\n' > "$R/cycles/src/main/java/com/example/domain/CycB.java"
rules "$R/options.json" '[{"id": "files", "kind": "no-cycles", "level": "file"}, {"id": "types", "kind": "no-cycles", "level": "type", "tests": true}, {"id": "in-dom", "kind": "no-cycles", "level": "type", "within": "dom"}, {"id": "calls", "kind": "forbid", "from": "dom", "to": "svc", "edgeKinds": ["call"], "severity": "warning"}]'
for c in strict:test/fixture unused:test/fixture tests:"$R/tests" kinds:test/fixture warn:test/fixture ungrouped-scope:test/fixture options:"$R/cycles"; do
  f=${c%%:*}; p=${c#*:}
  dv -o "$R/$f.html" --rules "$R/$f.json" "$p" 2>/dev/null
  set +e; dv check --format json --rules "$R/$f.json" "$p" > "$R/$f-report.json" 2>/dev/null; set -e
  python3 -I test/checks/embedded_violations.py "$R/$f.html" "$R/$f-report.json" || fail "scan --rules $f.json embeds other violations than check reports"
done
for r in files types in-dom calls; do
  grep -q "\"rule\":\"$r\"" "$R/options.html" || fail "scan --rules: no violation of $r embedded"
done
grep -q 'PriceTest' "$R/tests-report.json" || fail "scan --rules tests.json: the case has no violation in a test"

# FR-157: a scan finds architecture.json, shows what check --out shows and exits 0 although rules are broken.
rm -rf "$R/found"; cp -R test/fixture "$R/found"; cp test/fixture-architecture.json "$R/found/architecture.json"
dv -o "$R/found.html" "$R/found" 2> "$R/found.log" || { cat "$R/found.log"; fail "a scan next to broken rules must exit 0"; }
set +e; dv check --out "$R/found-check.html" "$R/found" > /dev/null 2>&1; got=$?; set -e
[ "$got" = 1 ] || fail "check of the same folder: exit $got, expected 1"
grep '^const EMBEDDED_VIEWS = ' "$R/found.html" > "$R/found.views"; grep '^const EMBEDDED_VIEWS = ' "$R/found-check.html" > "$R/found-check.views"
grep -q '"rule":"layering"' "$R/found.views" && cmp "$R/found.views" "$R/found-check.views" || fail "the scan shows other groups or violations than check --out"
! grep -q 'depviewer edit' "$R/found.log" || fail "the hint shows next to an architecture.json"
dv -o "$R/none.html" test/fixture 2> "$R/none.log" || { cat "$R/none.log"; fail "a scan without architecture.json must exit 0"; }
[ "$(grep -c 'depviewer edit' "$R/none.log")" = 1 ] && grep -q '^const EMBEDDED_VIEWS = /\*DEPS_VIEWS\*/null' "$R/none.html" || { cat "$R/none.log"; fail "without architecture.json: one hint and no views"; }
echo ok

step "check command (spec/wiki/functional-requirements/FR-035-run-the-check-from-the-command-line-and-in-ci.md)"
# FR-036: exit 1 on the fixture; architecture.json found in the project root; --view; invalid arguments.
expect 1 'layering' --rules test/fixture-architecture.json test/fixture
variant root
cp test/fixture-architecture.json "$R/root/architecture.json"
expect 1 "$LAYER_LINE" "$R/root"
expect 2 'needs --rules' --model "$OUT/fixture.json"
expect 1 'layering' --rules test/fixture-architecture.json --view layers --model "$OUT/fixture.json"
expect 2 'no view "nope"' --rules test/fixture-architecture.json --view nope --model "$OUT/fixture.json"
expect 2 'unknown option --nope' --rules test/fixture-architecture.json --nope test/fixture
expect 2 '--format must be text, json or sarif' --rules test/fixture-architecture.json --format xml test/fixture
expect 2 '--fail-on must be error, warning or never' --rules test/fixture-architecture.json --fail-on all test/fixture
# FR-036: an error violation from Kotlin code fails the check; FR-038: exact is true for it.
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); v=a["views"][0]; v["groups"].append({"id": "notify", "name": "Notify", "color": "#3a86ff", "match": ["package:com.example.notify.**"]}); v["rules"]=[{"id": "notify-no-domain", "kind": "forbid", "from": "notify", "to": "dom"}]; json.dump(a,open(sys.argv[1],"w"))' "$R/kotlin.json"
expect 1 'Notifications.kt:[0-9]*  error  notify-no-domain  notify -> dom' --rules "$R/kotlin.json" --model "$OUT/fixture.json"
# json <out> <check arguments...>: the JSON report, which must exit 1 like the text one.
json() { o=$1; shift; set +e; dv check --format json "$@" > "$o" 2>/dev/null; got=$?; set -e; [ "$got" = 1 ] || fail "check --format json $*: exit $got, expected 1"; }
json "$R/kotlin-report.json" --rules "$R/kotlin.json" test/fixture
json "$R/dir.json" --rules test/fixture-architecture.json test/fixture
json "$R/model.json" --rules test/fixture-architecture.json --model "$OUT/fixture.json"
# FR-038: fingerprints ignore line numbers.
variant moved
python3 -I -c 'import sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace("    // Deliberate upward", "\n    // Deliberate upward"))' "$R/moved/src/main/java/com/example/domain/Order.java"
json "$R/moved.json" --rules test/fixture-architecture.json "$R/moved"
# FR-011: exact follows the model's provenance, here a Kotlin entry of an older version, which resolved by name.
python3 -I -c 'import json,sys; m=json.load(open(sys.argv[1])); [a.update(exact=False) for a in m["analysis"] if a["language"] == "kotlin"]; json.dump(m,open(sys.argv[2],"w"))' "$OUT/fixture.json" "$R/kotlin-by-name-model.json"
json "$R/kotlin-by-name.json" --rules "$R/kotlin.json" --model "$R/kotlin-by-name-model.json"
python3 -I test/checks/rules.py "$R/dir.json" "$R/model.json" "$R/moved.json" "$R/kotlin-report.json" "$R/kotlin-by-name.json"
# FR-039: --update-baseline, then everything is baselined; a removed reference shows as resolved.
expect 0 'wrote 3 fingerprints' --rules test/fixture-architecture.json --baseline "$R/baseline.json" --update-baseline test/fixture
expect 0 'errors: 0, warnings: 0, baselined: 3, resolved: 0' --rules test/fixture-architecture.json --baseline "$R/baseline.json" test/fixture
grep -q '  error  layering  dom -> svc  baselined$' "$OUT/check.log" || { cat "$OUT/check.log"; fail "FR-039: layering violation not baselined"; }
variant fixed
python3 -I -c 'import sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace("return PriceCalculator.gross(net);", "return net;"))' "$R/fixed/src/main/java/com/example/domain/Order.java"
expect 0 'resolved  layers|layering|T:fixture:com.example.domain.Order#total()|T:fixture:com.example.service.PriceCalculator#gross(double)' --rules test/fixture-architecture.json --baseline "$R/baseline.json" "$R/fixed"
expect 2 '--update-baseline needs --baseline' --rules test/fixture-architecture.json --update-baseline test/fixture
# A baseline holds all views: checking one view leaves the others' entries alone.
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); w=json.loads(json.dumps(a["views"][0])); w["id"]="second"; a["views"].append(w); json.dump(a,open(sys.argv[1],"w"))' "$R/two.json"
expect 0 'wrote 6 fingerprints' --rules "$R/two.json" --baseline "$R/two-baseline.json" --update-baseline --model "$OUT/fixture.json"
expect 0 'resolved: 0' --rules "$R/two.json" --view layers --baseline "$R/two-baseline.json" --model "$OUT/fixture.json"
expect 0 'wrote 3 fingerprints' --rules "$R/two.json" --view layers --baseline "$R/two-baseline.json" --update-baseline --model "$OUT/fixture.json"
[ "$(grep -c '"second|' "$R/two-baseline.json")" = 3 ] || { cat "$R/two-baseline.json"; fail "--update-baseline --view dropped another view's entries"; }
# FR-037: a violation with several lines lists them all.
rules "$R/lines.json" '[{"id": "svc-dom", "kind": "forbid", "from": "svc", "to": "dom"}]'
expect 1 'OrderService.java:17,18  error  svc-dom  svc -> dom' --rules "$R/lines.json" --model "$OUT/fixture.json"
# A broken model is invalid input, not a failing check.
for m in '{"nodes":[{"n":"x"}],"edges":[]}' '{"nodes":["a"],"edges":[]}' '{"nodes":[{"n":"x","k":"module"}],"edges":[[0,5,0,1]]}' \
         '{"nodes":[{"n":"x","k":"module"},{"n":"f","k":"file","p":0,"path":""}],"edges":[]}' \
         '{"nodes":[{"n":"x","k":"module"},{"n":"f","k":"file","p":0,"path":5}],"edges":[]}' \
         '{"nodes":[{"n":"x","k":"module","q":5}],"edges":[]}' '{"nodes":[{"n":"x","k":"module"}],"edges":[],"edgeKinds":[1]}' \
         '{"nodes":[{"n":"x","k":"module"}],"edges":[],"edgeKinds":["uses","uses"]}'; do
  printf '%s' "$m" > "$R/bad-model.json"
  expect 2 'not a depviewer model' --rules test/fixture-architecture.json --model "$R/bad-model.json"
done
# --out writes the viewer with the resolved view and its violations.
expect 1 'layering' --rules test/fixture-architecture.json --out "$R/check.html" test/fixture
grep -q '"violations":\[{"rule":"layering"' "$R/check.html" || fail "--out: violations not embedded"
grep -q '"matched":{' "$R/check.html" || fail "--out: pattern assignments not embedded"
# FR-080 (spec/wiki/functional-requirements/FR-080-mark-the-new-dependencies-of-a-grown-cycle.md): with the
# model from before the change, only the dependencies a grown cycle did not have are marked new.
variant grown
python3 -I -c 'import sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace("        repository.save(order);\n", "        repository.save(order);\n        new com.example.infra.InMemoryOrderRepository().save(order);\n"))' "$R/grown/src/main/java/com/example/service/OrderService.java"
json "$R/grown.json" --rules test/fixture-architecture.json --before "$OUT/fixture.json" "$R/grown"
json "$R/grown-plain.json" --rules test/fixture-architecture.json "$R/grown"
python3 -I -c '
import json, sys
r = json.load(open(sys.argv[1]))
cycles = [v for v in r["violations"] if v["kind"] == "no-cycles"]
assert len(cycles) == 1 and [m["q"] for m in cycles[0]["members"]] == ["com.example.domain", "com.example.infra", "com.example.service"], cycles
refs = cycles[0]["refs"]
assert all(isinstance(x.get("new"), bool) for x in refs), refs
at21 = lambda x: x["path"].endswith("/OrderService.java") and x["lines"] == [21]
new = [x for x in refs if x["new"]]
assert new and all(at21(x) for x in new) and all(x["new"] for x in refs if at21(x)), new
assert any(not x["new"] and x["from"].startswith("com.example.infra.") for x in refs), "the old infra refs must not be new"
assert not any("new" in x for v in r["violations"] if v["kind"] != "no-cycles" for x in v.get("refs", [])), "only no-cycles refs are marked"
plain = json.load(open(sys.argv[2]))
assert not any("new" in x for v in plain["violations"] for x in v.get("refs", [])), "without --before nothing is marked"
' "$R/grown.json" "$R/grown-plain.json" || fail "FR-080: check --before marks the wrong dependencies as new"
expect 1 '^    com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository.save(Order) (call)  src/main/java/com/example/service/OrderService.java:21  new$' \
  --rules test/fixture-architecture.json --before "$OUT/fixture.json" "$R/grown"
grep -q 'InMemoryOrderRepository -> com.example.domain.OrderRepository (implements)  .*:9$' "$OUT/check.log" || { cat "$OUT/check.log"; fail "FR-080: an old dependency of the grown cycle is marked new"; }
expect 2 'cannot read' --rules test/fixture-architecture.json --before "$R/none.json" --model "$OUT/fixture.json"
expect 2 'not a depviewer model' --rules test/fixture-architecture.json --before test/fixture-architecture.json --model "$OUT/fixture.json"

# An element a group excludes with "!" does not inherit that group from a manually assigned ancestor,
# in check and in the viewer (the scanner embeds the exclusion; exclude.json in need_views).
expect 1 'svc-dom' --rules "$V/exclude.json" --model "$OUT/fixture.json"
grep -q 'com.example.domain.Status\b' "$OUT/check.log" && { cat "$OUT/check.log"; fail "an excluded Status.java was checked as part of dom"; }
echo ok
}
