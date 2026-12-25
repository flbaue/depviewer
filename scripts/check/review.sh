# Part of scripts/check.sh, which sources it with the clone as working folder: the check in code
# review (spec/wiki/functional-requirements/FR-048-review-only-what-a-change-touches.md).

# grow <project>: OrderService.place also saves to an InMemoryOrderRepository, at OrderService.java:21,
# a layering violation (svc -> infra) that also grows the package cycle.
grow() {
  python3 -I -c 'import sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace("        repository.save(order);\n", "        repository.save(order);\n        new com.example.infra.InMemoryOrderRepository().save(order);\n"))' \
    "$1/src/main/java/com/example/service/OrderService.java"
}

step_review() {
need_model
need_views
step "SARIF report (spec/wiki/functional-requirements/FR-049-report-violations-as-sarif.md)"
W="$OUT/review"; rm -rf "$W"; mkdir -p "$W"
# sarif <out> <exit code> <check arguments...>: the SARIF report on stdout, the messages in $W/sarif.log.
sarif() {
  o=$1 want=$2; shift 2
  set +e; dv check --format sarif "$@" > "$o" 2> "$W/sarif.log"; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$W/sarif.log"; fail "check --format sarif $*: exit $got, expected $want"; }
}
report() { o=$1; shift; set +e; dv check --format json "$@" > "$o" 2>/dev/null; set -e; }
sarif "$W/fixture.sarif" 1 --rules test/fixture-architecture.json test/fixture
grep -q '^Scanning ' "$W/sarif.log" || { cat "$W/sarif.log"; fail "SARIF: the scan messages are not on stderr"; }
report "$W/fixture.json" --rules test/fixture-architecture.json --model "$OUT/fixture.json"
# When check scans, a path is relative to the current folder; on a model it is the model's path.
python3 -I test/checks/sarif.py "$W/fixture.sarif" "$W/fixture.json" --prefix test/fixture/ --exists . --count 3
here=$(pwd -P)
(cd test && DEPVIEWER_HOME="$here" DV_JVM="${DV_JVM:-$here/$OUT/classes}" dv check --format sarif --rules fixture-architecture.json fixture > "$here/$W/sub.sarif" 2>/dev/null) || true
python3 -I test/checks/sarif.py "$W/sub.sarif" "$W/fixture.json" --prefix fixture/ --exists test
sarif "$W/model.sarif" 1 --rules test/fixture-architecture.json --model "$OUT/fixture.json"
python3 -I test/checks/sarif.py "$W/model.sarif" "$W/fixture.json" --exists test/fixture
# The criterion: a change that adds a layer violation gives an error result at the offending line.
cp -R test/fixture "$W/grown"
grow "$W/grown"
sarif "$W/grown.sarif" 1 --rules test/fixture-architecture.json "$W/grown"
python3 -I test/checks/sarif.py "$W/grown.sarif" --exists . --at "$W/grown/src/main/java/com/example/service/OrderService.java:21 layers/layering"
# With a baseline, each result says whether it is new.
dv check --rules test/fixture-architecture.json --baseline "$W/baseline.json" --update-baseline --model "$OUT/fixture.json" > /dev/null
sarif "$W/baselined.sarif" 0 --rules test/fixture-architecture.json --baseline "$W/baseline.json" --model "$OUT/fixture.json"
[ "$(grep -o '"baselineState":"unchanged"' "$W/baselined.sarif" | wc -l | tr -d ' ')" = 3 ] || fail "SARIF: the baselined results are not unchanged"
sarif "$W/grown-baselined.sarif" 1 --rules test/fixture-architecture.json --baseline "$W/baseline.json" "$W/grown"
python3 -I test/checks/sarif.py "$W/grown-baselined.sarif" --at "$W/grown/src/main/java/com/example/service/OrderService.java:21 layers/layering"
grep -q '"baselineState":"new"' "$W/grown-baselined.sarif" || fail "SARIF: no new result after the change"
# Overlap warnings go to stderr, as with --format json; a file without rules gives no results.
sed 's/@interface//' test/fixture-architecture.json > "$W/overlap.json"
sarif "$W/overlap.sarif" 1 --rules "$W/overlap.json" --model "$OUT/fixture.json"
grep -q 'warning  overlap' "$W/sarif.log" || { cat "$W/sarif.log"; fail "SARIF: the overlap warning is not on stderr"; }
python3 -I test/checks/sarif.py "$W/overlap.sarif"
printf '{"version": 1, "views": []}' > "$W/empty.json"
sarif "$W/empty.sarif" 0 --rules "$W/empty.json" --model "$OUT/fixture.json"
python3 -I test/checks/sarif.py "$W/empty.sarif" --count 0
expect 2 '--format must be text, json or sarif' --rules test/fixture-architecture.json --format xml test/fixture
# The module of a TypeScript or Dart project is its package.json or pubspec.yaml folder: paths and
# --changed there too.
printf '{"version": 1, "views": [{"id": "v", "name": "V", "groups": [], "rules": [{"id": "all", "kind": "no-ungrouped"}]}]}' > "$W/all.json"
if [ -n "$HAVE_TS" ]; then
  sarif "$W/ts.sarif" 1 --rules "$W/all.json" test/fixture-ts
  python3 -I test/checks/sarif.py "$W/ts.sarif" --exists .
  printf 'test/fixture-ts/src/model/cart.ts\n' > "$W/ts.txt"
  sarif "$W/ts-changed.sarif" 1 --rules "$W/all.json" --changed "$W/ts.txt" test/fixture-ts
  python3 -I test/checks/sarif.py "$W/ts-changed.sarif" --only test/fixture-ts/src/model/cart.ts --count 1
else
  skip "TypeScript cases skipped: no node"
fi
if [ -n "$HAVE_DART" ]; then
  need_pub
  sarif "$W/dart.sarif" 1 --rules "$W/all.json" test/fixture-dart
  python3 -I test/checks/sarif.py "$W/dart.sarif" --exists .
  # Only the module of the listed file, shop_app, reported at that file, not at its first one, bin/main.dart.
  printf 'test/fixture-dart/lib/src/models/cart.dart\n' > "$W/dart.txt"
  sarif "$W/dart-changed.sarif" 1 --rules "$W/all.json" --changed "$W/dart.txt" test/fixture-dart
  python3 -I test/checks/sarif.py "$W/dart-changed.sarif" --only test/fixture-dart/lib/src/models/cart.dart --count 1
else
  skip "Dart cases skipped: no dart"
fi
if [ -n "$HAVE_GO" ]; then
  # Paths relative to the repository, and --changed finds the violations in Go files (FR-049, FR-050).
  sarif "$W/go.sarif" 1 --allow-incomplete --rules "$W/all.json" test/fixture-go
  python3 -I test/checks/sarif.py "$W/go.sarif" --exists .
  printf 'test/fixture-go/shop/cart/cart.go\n' > "$W/go.txt"
  sarif "$W/go-changed.sarif" 1 --allow-incomplete --rules "$W/all.json" --changed "$W/go.txt" test/fixture-go
  python3 -I test/checks/sarif.py "$W/go-changed.sarif" --only test/fixture-go/shop/cart/cart.go --count 1
else
  skip "Go cases skipped: no go"
fi
# An ungrouped external has no file: it is at the first line of the architecture file, as GitHub shows
# a result only with a location and a line.
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); a["views"][0]["rules"].append({"id": "ext-grouped", "kind": "no-ungrouped", "scope": "ext:java.**"}); json.dump(a,open(sys.argv[1],"w"))' "$W/ext.json"
sarif "$W/ext.sarif" 1 --rules "$W/ext.json" test/fixture
python3 -I test/checks/sarif.py "$W/ext.sarif" --exists . --count 8
[ "$(grep -o "\"uri\":\"$W/ext.json\",\"uriBaseId\":\"%SRCROOT%\"},\"region\":{\"startLine\":1}" "$W/ext.sarif" | wc -l | tr -d ' ')" = 5 ] \
  || fail "SARIF: the ungrouped externals are not at the architecture file"
echo ok

step "check of the changed files (spec/wiki/functional-requirements/FR-050-check-only-the-files-a-change-touches.md)"
# The criterion: given only Order.java, the fixture reports layering and nothing from other files.
printf 'test/fixture/src/main/java/com/example/domain/Order.java\n' > "$W/order.txt"
expect 1 '^src/main/java/com/example/domain/Order.java:25  error  layering  dom -> svc$' --rules test/fixture-architecture.json --changed "$W/order.txt" test/fixture
if grep -E '  (error|warning)  ' "$OUT/check.log" | grep -v '^src/main/java/com/example/domain/Order.java:'; then
  cat "$OUT/check.log"; fail "FR-050: --changed with Order.java reports a violation from another file"
fi
# The same from stdin, on the model: a listed path that ends with the model's path matches.
printf 'test/fixture/src/main/java/com/example/domain/Order.java\n' | expect 1 'errors: 3, warnings: 0' --rules test/fixture-architecture.json --changed - --model "$OUT/fixture.json"
# OrderService.java has no violation of its own, but references of the package cycle: the cycle is
# reported at the first of them.
printf 'test/fixture/src/main/java/com/example/service/OrderService.java\n' > "$W/service.txt"
expect 1 '^src/main/java/com/example/service/OrderService.java:11  error  no-pkg-cycles  cycle com.example.domain, com.example.service$' \
  --rules test/fixture-architecture.json --changed "$W/service.txt" test/fixture
[ "$(grep -c '  error  ' "$OUT/check.log")" = 1 ] || { cat "$OUT/check.log"; fail "FR-050: --changed with OrderService.java reports more than the cycle"; }
sarif "$W/service.sarif" 1 --rules test/fixture-architecture.json --changed "$W/service.txt" test/fixture
python3 -I test/checks/sarif.py "$W/service.sarif" --only test/fixture/src/main/java/com/example/service/OrderService.java --count 1
printf 'test/fixture/src/main/java/com/example/app/Main.java\nREADME.md\n' > "$W/main.txt"
expect 0 'errors: 0, warnings: 0, baselined: 0, resolved: 0' --rules test/fixture-architecture.json --changed "$W/main.txt" --out "$W/changed.html" test/fixture
# The viewer still shows every violation.
[ "$(grep -o '{"rule":"' "$W/changed.html" | wc -l | tr -d ' ')" = 3 ] || fail "FR-050: --out with --changed does not embed every violation"
# A baselined violation in a file not listed is not resolved.
expect 0 'errors: 0, warnings: 0, baselined: 0, resolved: 0' --rules test/fixture-architecture.json --baseline "$W/baseline.json" --changed "$W/main.txt" --model "$OUT/fixture.json"
# When check scans, a listed path must name the file from the current folder; on a model, whose module
# folders the core does not know, it may also end with the model's path.
# From inside the module, sub/src/... is another module's file, not the module's own src/....
printf 'sub/src/main/java/com/example/domain/Order.java\n' > "$W/sub.txt"
(cd test/fixture && DEPVIEWER_HOME="$here" DV_JVM="${DV_JVM:-$here/$OUT/classes}" dv check --rules ../fixture-architecture.json \
  --changed "$here/$W/sub.txt" . > "$here/$W/sub.log" 2>&1) || true
grep -q '^errors: 0, warnings: 0' "$W/sub.log" || { cat "$W/sub.log"; fail "FR-050: a listed file of another module matched"; }
expect 1 'errors: 3, warnings: 0' --rules test/fixture-architecture.json --changed "$W/sub.txt" --model "$OUT/fixture.json"
# The model has one module per name: of two modules of one name, a file listed in the second folder
# keeps the violations the model has for that file.
mkdir -p "$W/same/a" "$W/same/b" && cp -R test/fixture "$W/same/a/fixture" && cp -R test/fixture "$W/same/b/fixture"
printf '%s/same/b/fixture/src/main/java/com/example/service/OrderService.java\n' "$W" > "$W/same.txt"
expect 1 '^src/main/java/com/example/service/OrderService.java:11  error  no-pkg-cycles' --rules test/fixture-architecture.json --changed "$W/same.txt" "$W/same"
# An ungrouped package is reported at its first listed file, not at its first file.
printf 'test/fixture/src/main/kotlin/com/example/notify/Notifications.kt\n' > "$W/notify.txt"
expect 1 '^src/main/kotlin/com/example/notify/Notifications.kt  error  all-grouped  package com.example.notify is in no group$' \
  --rules "$V/ungrouped.json" --changed "$W/notify.txt" test/fixture
expect 2 '--changed does not apply to --update-baseline' --rules test/fixture-architecture.json --baseline "$W/b.json" --update-baseline --changed "$W/main.txt" --model "$OUT/fixture.json"
expect 2 'none.txt: cannot read' --rules test/fixture-architecture.json --changed "$W/none.txt" --model "$OUT/fixture.json"
echo ok
}

# A scan that skipped code (FR-145): the log names the module, nothing is uploaded, and the step fails
# unless allow-incomplete is set.
action_gaps() {
if [ -z "$HAVE_GO" ]; then skip "case with a skipped module skipped: go not installed (set DEPVIEWER_GO)"; return 0; fi
gap_project "$A/two"
gap_rules fmt > "$A/clean.json"
two() { n=$1 c=$2; shift 2; act "$n" "$c" PATH="$NODART" DEPVIEWER_DART= GOPROXY=off GOTOOLCHAIN=local PROJECTS="$here/$P" BASELINE= UPLOAD=true "$@"; }
two skipped 1 RULES="$here/$A/clean.json"
[ "$CODE" = 2 ] && [ -f "$SARIF" ] && [ "$UNSEEN" = true ] || { cat "$A/skipped/log"; fail "action: exit-code $CODE, sarif $SARIF, skipped $UNSEEN"; }
grep -q '^  gap  skipped shop (dart): no supported Dart SDK found' "$A/skipped/log" && grep -q 'the report is not uploaded' "$A/skipped/log" \
  || { cat "$A/skipped/log"; fail "action: the log does not name the skipped module"; }
two allowed 0 RULES="$here/$A/clean.json" ALLOW_INCOMPLETE=true
[ "$CODE" = 0 ] && [ "$UNSEEN" = true ] || { cat "$A/allowed/log"; fail "action: allow-incomplete gave exit-code $CODE, skipped $UNSEEN"; }
# Without the upload, the step writes the annotations itself.
two allowed-broken 1 ALLOW_INCOMPLETE=true
grep -q '^::error .*title=r::' "$A/allowed-broken/log" || { cat "$A/allowed-broken/log"; fail "action: no annotation for a report that is not uploaded"; }
}

step_action() {
step "GitHub Action (spec/wiki/functional-requirements/FR-079-run-the-check-in-a-github-action.md)"
# The action lists and annotates with jq, which GitHub's hosted runners have.
if ! command -v jq > /dev/null; then
  [ -z "${CI:-}" ] || fail "jq is not installed, CI must run the action step"
  echo "jq not installed: the action step is not run"
  return 0
fi
A="$OUT/action"; rm -rf "$A"; mkdir -p "$A"
here=$(pwd -P)
# action.yml: a composite action whose steps run scripts/action.sh with the inputs.
if python3 -I -c 'import yaml' 2>/dev/null; then
  python3 -I -c '
import sys, yaml
a = yaml.safe_load(open("action.yml"))
assert a["runs"]["using"] == "composite", a["runs"]
ins = set(a["inputs"])
for i in ["version", "binary", "projects", "rules", "baseline", "fail-on", "allow-incomplete", "changed-only", "args", "upload", "category"]:
    assert i in ins and "description" in a["inputs"][i], "input " + i
assert set(a["outputs"]) == {"sarif", "exit-code"}, a["outputs"]
steps = a["runs"]["steps"]
runs = [s["run"] for s in steps if "run" in s]
assert [r.split()[-1] for r in runs] == ["install", "check", "result"], runs
assert all("$GITHUB_ACTION_PATH/scripts/action.sh" in r for r in runs), runs
up = [s for s in steps if "uses" in s]
assert len(up) == 1 and up[0]["uses"] == "github/codeql-action/upload-sarif@v4", up
assert up[0]["with"]["sarif_file"] == "${{ steps.check.outputs.sarif }}", up[0]
assert up[0]["if"] == "inputs.upload == \x27true\x27 && steps.check.outputs.skipped == \x27false\x27", up[0]
used = {v for s in steps for v in (s.get("env") or {}).values()}
for i in ins:
    assert "${{ inputs." + i + " }}" in used or any("inputs." + i in str(s) for s in steps), "input " + i + " is not used"
' || fail "action.yml"
else
  echo "action.yml not read: PyYAML missing"
fi
# $A/depviewer runs the core of this clone, as the binary the action installs would.
printf '#!/bin/sh\nexec env DEPVIEWER_HOME="%s" DEPVIEWER_JVM_EXTRACTOR="%s" DEPVIEWER_KOTLIN="%s" JAVA_HOME="%s" "%s" "$@"\n' "$here" "${DV_JVM:-$here/$OUT/classes}" \
  "$DV_KOTLIN" "$DV_JDK" "$DV_GO" > "$A/depviewer"
chmod +x "$A/depviewer"
# The criterion on a repository with a copy of the fixture, its architecture file and a committed baseline.
R="$A/repo"
cp -R test/fixture "$R" && cp test/fixture-architecture.json "$R/architecture.json"
git_in() {
  (cd "$R" && unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES &&
    GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -c user.name=t -c user.email=t@localhost "$@")
}
git_in init -q && git_in add -A && git_in commit -qm base
"$A/depviewer" check --baseline "$R/depviewer-baseline.json" --update-baseline "$R" > /dev/null 2>&1
git_in add -A && git_in commit -qm baseline
BASE=$(git_in rev-parse HEAD)
# act <name> <exit code of result> [VAR=value...]: the steps check and result of action.yml in the
# repository, with the defaults of its inputs; CODE, SARIF and UNSEEN (skipped) are what check wrote to $GITHUB_OUTPUT.
# The runner does not keep the order of stdout and stderr, so a check step that ran writes nothing to
# stderr: everything stays in the order of the stopped commands. $A/<name>/log holds both.
act() {
  n=$1 want=$2; shift 2
  mkdir -p "$A/$n" && : > "$A/$n/output"
  set +e
  (cd "$R" && env DEPVIEWER="$here/$A/depviewer" PROJECTS=. RULES= BASELINE=depviewer-baseline.json FAIL_ON=error CHANGED_ONLY=false \
    BASE_SHA= ARGS= RUNNER_TEMP="$here/$A/$n" GITHUB_OUTPUT="$here/$A/$n/output" "$@" sh "$here/scripts/action.sh" check) > "$A/$n/log" 2> "$A/$n/err"
  got=$?
  [ "$got" != 0 ] || [ ! -s "$A/$n/err" ] || { cat "$A/$n/log" "$A/$n/err"; fail "action $n: the check step wrote to stderr"; }
  cat "$A/$n/err" >> "$A/$n/log"
  CODE=$(sed -n 's/^exit-code=//p' "$A/$n/output") SARIF=$(sed -n 's/^sarif=//p' "$A/$n/output") UNSEEN=$(sed -n 's/^skipped=//p' "$A/$n/output")
  if [ -n "$CODE" ]; then # as in action.yml, also after a check step that failed
    env CODE="$CODE" SARIF="$SARIF" SKIPPED="$UNSEEN" UPLOAD=false "$@" sh scripts/action.sh result >> "$A/$n/log" 2>&1
    st=$?
    [ "$got" != 0 ] || got=$st
  fi
  set -e
  [ "$got" = "$want" ] || { cat "$A/$n/log"; fail "action $n: exit $got, expected $want"; }
}
act clean 0
[ "$CODE" = 0 ] && [ -f "$SARIF" ] && [ "$UNSEEN" = false ] || { cat "$A/clean/log"; fail "action: exit-code $CODE, sarif $SARIF"; }
[ "$(grep -o '"baselineState":"unchanged"' "$SARIF" | wc -l | tr -d ' ')" = 3 ] || fail "action: the baselined violations are not unchanged"
grow "$R" && git_in commit -qam grow
act grown 1
[ "$CODE" = 1 ] || { cat "$A/grown/log"; fail "action: exit-code $CODE after the change"; }
python3 -I test/checks/sarif.py "$SARIF" --exists "$R" --at 'src/main/java/com/example/service/OrderService.java:21 layers/layering'
# Without the upload, the step writes the annotations itself.
grep -q '^::error file=src/main/java/com/example/service/OrderService.java,line=21,title=layering::layering: svc -> infra' "$A/grown/log" \
  || { cat "$A/grown/log"; fail "action: no annotation at OrderService.java:21"; }
grep -Eq '^::error .*title=(layering|domain-pure)::[a-z-]*: dom -> svc' "$A/grown/log" && { cat "$A/grown/log"; fail "action: an annotation for a baselined violation"; }
# changed-only: the files between the pull request's base and HEAD.
act changed 1 CHANGED_ONLY=true BASE_SHA="$BASE"
grep -q '^::warning::changed-only with the upload' "$A/changed/log" || { cat "$A/changed/log"; fail "action: no warning for changed-only with the upload"; }
python3 -I test/checks/sarif.py "$SARIF" --only src/main/java/com/example/service/OrderService.java --at 'src/main/java/com/example/service/OrderService.java:21 layers/layering'
act no-base 1 CHANGED_ONLY=true
grep -q 'changed-only applies to pull requests' "$A/no-base/log" || { cat "$A/no-base/log"; fail "action: no note without a base"; }
# With the upload (the default), the step lists the violations but writes no annotations.
act uploaded 1 UPLOAD=true
grep -q '^  src/main/java/com/example/service/OrderService.java:21  error  layering' "$A/uploaded/log" || { cat "$A/uploaded/log"; fail "action: no list with the upload"; }
grep -q '^::error' "$A/uploaded/log" && { cat "$A/uploaded/log"; fail "action: annotations besides the upload"; }
# A base the checkout does not have is fetched from origin, as in a shallow checkout of a pull request.
git init -q --bare "$A/origin.git"
git_in remote add origin "$here/$A/origin.git"
BRANCH=$(git_in symbolic-ref --short HEAD)
git_in push -q origin "$BRANCH"
git_in checkout -q -b side "$BASE" && printf 'x\n' > "$R/README.md" && git_in add -A && git_in commit -qm side
SIDE=$(git_in rev-parse HEAD)
git_in push -q origin side
git_in checkout -q "$BRANCH" && git_in branch -q -D side && git_in update-ref -d refs/remotes/origin/side
git_in reflog expire --expire=now --all && git_in gc -q --prune=now
git_in cat-file -e "$SIDE^{commit}" 2>/dev/null && fail "action: the test's base is still in the checkout"
git --git-dir="$A/origin.git" config uploadpack.allowAnySHA1InWant true
act fetched 1 CHANGED_ONLY=true BASE_SHA="$SIDE"
git_in cat-file -e "$SIDE^{commit}" || { cat "$A/fetched/log"; fail "action: the base was not fetched"; }
grep -q 'files the pull request changes' "$A/fetched/log" || { cat "$A/fetched/log"; fail "action: no check of the changed files after the fetch"; }
# A git diff that fails stops the step instead of listing no file: here HEAD has no commit yet.
git_in checkout -q --orphan unborn
act unborn 128 CHANGED_ONLY=true BASE_SHA="$BASE"
git_in checkout -q -f "$BRANCH"
# The annotation's title is the rule's own id, not the escaped one of SARIF.
printf '{"runs":[{"tool":{"driver":{"name":"depviewer","rules":[{"id":"v/b%%2Fc","name":"b/c"}]}},"results":[{"ruleId":"v/b%%2Fc","ruleIndex":0,"level":"error","message":{"text":"m"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"A.java"},"region":{"startLine":2}}}]}]}]}' > "$A/title.sarif"
set +e; env CODE=1 SARIF="$A/title.sarif" UPLOAD=false sh scripts/action.sh result > "$A/title.log" 2>&1; set -e
grep -qx '::error file=A.java,line=2,title=b/c::m' "$A/title.log" || { cat "$A/title.log"; fail "action: the annotation's title is not the rule's id"; }
act never 0 FAIL_ON=never
[ "$CODE" = 0 ] || fail "action: fail-on never gave exit-code $CODE"
act noview 2 ARGS="--view nope"
grep -q 'no view "nope"' "$A/noview/log" || { cat "$A/noview/log"; fail "action: args not passed to check"; }
act norules 2 RULES=nope.json
[ -z "$SARIF" ] && [ -z "$UNSEEN" ] || fail "action: outputs for an invalid architecture file: sarif $SARIF, skipped $UNSEEN"
! grep -q 'incomplete' "$A/norules/log" || { cat "$A/norules/log"; fail "action: invalid input is reported as an incomplete scan"; }
action_gaps
# A report jq cannot read fails the step, and the commands are resumed all the same.
act helpargs 1 ARGS=--help
grep -q 'is no SARIF report jq can read' "$A/helpargs/log" || { cat "$A/helpargs/log"; fail "action: a report that is no SARIF passed"; }
act nobinary 1 DEPVIEWER="$here/$A/none"
grep -q 'no depviewer binary' "$A/nobinary/log" || { cat "$A/nobinary/log"; fail "action: a missing binary is not named"; }
# Names from the scanned code never become workflow commands: a folder and a file whose names hold
# a command, a newline and a non-ASCII letter, each with a layering violation.
evil="$R/src/main/java/com/example/domain/::warning title=spoofed::Ü"
mkdir -p "$evil"
printf 'package com.example.domain;\n\nclass Evil {\n    double x() {\n        return com.example.service.PriceCalculator.gross(1);\n    }\n}\n' > "$evil/Evil.java"
printf 'package com.example.domain;\n\nclass Pwn {\n    double y() {\n        return com.example.service.PriceCalculator.gross(2);\n    }\n}\n' \
  > "$R/src/main/java/com/example/domain/X
::warning title=pwn::injected.java"
# A name that is not UTF-8 in the change, where the file system allows one (Linux, not APFS).
mkdir -p "$R/docs" && { (printf 'x\n' > "$(printf '%s/docs/caf\351.txt' "$R")") 2>/dev/null || echo "no file name that is not UTF-8 on this file system"; }
NAMES_BASE=$(git_in rev-parse HEAD)
git_in add -A && git_in commit -qm names
act names 1
# changed-only lists the file with a newline in its name, which then keeps its violation.
act names-changed 1 CHANGED_ONLY=true BASE_SHA="$NAMES_BASE"
grep -qF '::error file=src/main/java/com/example/domain/X%0A%3A%3Awarning title=pwn%3A%3Ainjected.java,line=5,title=layering::' "$A/names-changed/log" \
  || { cat "$A/names-changed/log"; fail "action: changed-only lost the file with a newline in its name"; }
grep -q 'spoofed' "$A/names/log" && grep -q 'title=pwn' "$A/names/log" || { cat "$A/names/log"; fail "action: the names of the case are not in the log"; }
grep -qF '::error file=src/main/java/com/example/domain/%3A%3Awarning title=spoofed%3A%3AÜ/Evil.java,line=5,title=layering::layering: dom -> svc' "$A/names/log" \
  || { cat "$A/names/log"; fail "action: no annotation at the file with a command in its folder's name"; }
grep -qF '::error file=src/main/java/com/example/domain/X%0A%3A%3Awarning title=pwn%3A%3Ainjected.java,line=5,title=layering::' "$A/names/log" \
  || { cat "$A/names/log"; fail "action: no annotation at the file with a newline in its name"; }
python3 -I test/checks/workflow_commands.py "$A"/*/log
# install: the release binary for the runner, checked against SHA256SUMS; DEPVIEWER_RELEASES replaces
# https://github.com/flbaue/depviewer/releases.
REL="$A/releases"
for d in download/v9.9.9 latest/download; do
  mkdir -p "$REL/$d"
  for b in depviewer-linux-amd64 depviewer-darwin-arm64 depviewer-windows-amd64.exe; do
    printf '#!/bin/sh\necho %s\n' "$d" > "$REL/$d/$b"
  done
  (cd "$REL/$d" && if command -v sha256sum >/dev/null; then sha256sum depviewer-*; else shasum -a 256 depviewer-*; fi > SHA256SUMS)
done
# inst <name> <exit code> <version> <RUNNER_OS> <RUNNER_ARCH>: runs install into $A/<name>.
inst() {
  n=$1 want=$2; mkdir -p "$A/$n"
  set +e
  env VERSION="$3" RUNNER_OS="$4" RUNNER_ARCH="$5" RUNNER_TEMP="$A/$n" GITHUB_PATH="$A/$n/path" DEPVIEWER_RELEASES="file://$here/$REL" \
    sh scripts/action.sh install > "$A/$n/log" 2>&1
  got=$?; set -e
  [ "$got" = "$want" ] || { cat "$A/$n/log"; fail "action install $n: exit $got, expected $want"; }
}
inst linux 0 v9.9.9 Linux X64
[ "$("$(cat "$A/linux/path")/depviewer")" = download/v9.9.9 ] || fail "action install: not the binary of v9.9.9 for Linux X64"
inst mac 0 latest macOS ARM64
[ "$("$(cat "$A/mac/path")/depviewer")" = latest/download ] || fail "action install: not the latest binary for macOS ARM64"
inst windows 0 v9.9.9 Windows X64
[ -x "$(cat "$A/windows/path")/depviewer.exe" ] || fail "action install: no depviewer.exe for Windows X64"
# RUNNER_TEMP on Windows holds backslashes, which GNU sha256sum escapes in its output.
inst 'back\slash' 0 v9.9.9 Linux X64
printf 'x\n' >> "$REL/download/v9.9.9/depviewer-linux-amd64"
inst tampered 1 v9.9.9 Linux X64
inst badversion 1 9.9 Linux X64
inst badarch 1 v9.9.9 Linux X86
echo ok
}
