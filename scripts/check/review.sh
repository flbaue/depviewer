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
expect 0 'errors: 0, warnings: 0, baselined: 0, resolved: 0' --rules test/fixture-architecture.json --changed "$W/main.txt" test/fixture
# A baselined violation in a file not listed is not resolved.
expect 0 'errors: 0, warnings: 0, baselined: 0, resolved: 0' --rules test/fixture-architecture.json --baseline "$W/baseline.json" --changed "$W/main.txt" --model "$OUT/fixture.json"
expect 2 '--changed does not apply to --update-baseline' --rules test/fixture-architecture.json --baseline "$W/b.json" --update-baseline --changed "$W/main.txt" --model "$OUT/fixture.json"
expect 2 'none.txt: cannot read' --rules test/fixture-architecture.json --changed "$W/none.txt" --model "$OUT/fixture.json"
echo ok
}

