# Part of scripts/check.sh, which sources it with the clone as working folder: The headless browser smoke test and the UI scenarios.
# Each step is a function step_<name>; its body is not indented.

step_browser() {
need_model
need_ts
need_dart
need_go
step "viewer smoke test (headless browser)"
CHROME=""
for c in "${CHROME_BIN:-}" google-chrome google-chrome-stable chromium chromium-browser \
         "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
         "/Applications/Chromium.app/Contents/MacOS/Chromium"; do
  [ -n "$c" ] || continue
  if command -v "$c" >/dev/null 2>&1 || [ -x "$c" ]; then CHROME=$c; break; fi
done
if [ -n "$CHROME" ]; then
  url="file://$(pwd)/$OUT/fixture.html"
  "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
    --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "$url" > "$OUT/fixture.dom.html" 2>/dev/null
  body=$(grep -o '<body[^>]*>' "$OUT/fixture.dom.html" | head -1)
  rows=$(echo "$body" | sed -n 's/.*data-rows="\([0-9]*\)".*/\1/p')
  arcs=$(echo "$body" | sed -n 's/.*data-arcs="\([0-9]*\)".*/\1/p')
  view=$(echo "$body" | sed -n 's/.*data-view="\([^"]*\)".*/\1/p')
  [ -n "$rows" ] || fail "viewer did not render (script error?) - open $OUT/fixture.html and check the console"
  [ "$rows" -gt 5 ] || fail "viewer rendered only $rows rows"
  [ "$arcs" -gt 0 ] || fail "viewer drew no arcs"
  [ "$view" = "Layers" ] || fail "embedded view not active (got '$view')"
  for g in Application Core Service Domain Infrastructure; do
    grep -q "<span class=\"nm\">$g</span>" "$OUT/fixture.dom.html" || fail "group row '$g' missing"
  done
  # Service and Domain are subgroups of Core: one indentation level (16px) deeper than top-level groups.
  for g in Service:2a9d8f Domain:8e5cd9; do
    grep -q "padding-left:28px;--gc:#${g#*:}\"" "$OUT/fixture.dom.html" || fail "group '${g%%:*}' is not nested under Core"
  done
  # Kotlin in the viewer (spec/wiki/functional-requirements/FR-060-map-kotlin-declarations-to-model-elements.md): "K" file icon, object kind; ?level=4 expands to members.
  "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
    --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "$url?level=4" > "$OUT/fixture-members.dom.html" 2>/dev/null
  grep -q 'class="ic k-file kt"' "$OUT/fixture-members.dom.html" || fail "Kotlin file icon missing"
  grep -q 'class="ic k-object"' "$OUT/fixture-members.dom.html" || fail "Kotlin object row missing (or ?level=4 not applied)"
  grep -Eq '<span class="nm[^"]*">Companion</span>' "$OUT/fixture-members.dom.html" || fail "companion object row missing"
  # Arcs stay out of the label area (spec/wiki/quality-requirements/QR-002-arcs-never-cover-the-labels.md); members give the longest arcs.
  python3 -I test/checks/viewer_arcs.py "$OUT/fixture-members.dom.html"
  echo "ok ($rows rows, $arcs arcs, view '$view'; Kotlin rows render)"
  # Performance on a large synthetic model (spec/wiki/crosscutting-concepts/CC-007-virtualised-rendering-of-rows-and-arcs.md); real time, no virtual time.
  python3 -I test/gen_large.py "$VIEWER" "$OUT/large.html"
  "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
    --window-size=1400,1000 --dump-dom "file://$(pwd)/$OUT/large.html?bench" > "$OUT/large.dom.html" 2>/dev/null
  python3 -I test/checks/viewer_perf.py "$OUT/large.dom.html"
  if [ -n "$HAVE_TS" ]; then
    "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
      --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "file://$(pwd)/$OUT/fixture-ts.html?level=3" > "$OUT/fixture-ts.dom.html" 2>/dev/null
    grep -q '<span class="nm">features/payments</span>' "$OUT/fixture-ts.dom.html" || fail "folder packages must merge with '/' (features/payments)"
    grep -q 'class="ic k-file ts"' "$OUT/fixture-ts.dom.html" || fail "TypeScript file icon missing"
    grep -q 'class="ic k-file js"' "$OUT/fixture-ts.dom.html" || fail "JavaScript file icon missing"
    grep -q 'class="ic k-namespace"' "$OUT/fixture-ts.dom.html" || fail "namespace row missing"
    echo "ok (TypeScript fixture renders)"
  fi
  if [ -n "$HAVE_DART" ]; then
    "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
      --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "file://$(pwd)/$OUT/fixture-dart.html?level=3" > "$OUT/fixture-dart.dom.html" 2>/dev/null
    grep -q 'class="ic k-file dart"' "$OUT/fixture-dart.dom.html" || fail "Dart file icon missing"
    grep -q 'class="ic k-mixin"' "$OUT/fixture-dart.dom.html" || fail "mixin row missing"
    grep -q 'class="ic k-extension"' "$OUT/fixture-dart.dom.html" || fail "extension row missing"
    echo "ok (Dart fixture renders)"
  fi
  if [ -n "$HAVE_GO" ]; then
    "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
      --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "file://$(pwd)/$OUT/fixture-go.html?level=4" > "$OUT/fixture-go.dom.html" 2>/dev/null
    grep -q '<span class="nm">cart</span>' "$OUT/fixture-go.dom.html" || fail "Go folder package cart missing"
    grep -q 'class="ic k-file go"' "$OUT/fixture-go.dom.html" || fail "Go file icon missing"
    grep -Eq '<span id="langs"[^>]*><span class="incomplete">Go \(incomplete: 6 errors\)</span></span>' "$OUT/fixture-go.dom.html" || fail "the header must name the language Go and its errors (FR-119)"
    grep -Eq '<span class="nm[^"]*">Cart</span>' "$OUT/fixture-go.dom.html" || fail "Go type Cart missing"
    grep -Eq 'data-arcs="[1-9]' "$OUT/fixture-go.dom.html" || fail "the Go fixture has no arcs"
    echo "ok (Go fixture renders)"
  fi
else
  skip "skipped: no Chrome/Chromium found (set CHROME_BIN)"
fi
}

step_ui() {
need_model
need_ts
need_dart_errors
need_views
step "UI scenarios (spec/wiki/quality-requirements/QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario.md)"
dv -o "$OUT/fixture-bare.html" test/fixture 2>/dev/null   # no views (FR-094)
python3 -I test/gen_large.py "$VIEWER" "$OUT/large.html"   # the active row in a large tree (FR-139)
dv -o "$OUT/fixture-arch.html" --rules test/fixture-architecture.json test/fixture 2>/dev/null
# FR-157: a scan without options finds the architecture file.
rm -rf "$OUT/found"; cp -R test/fixture "$OUT/found"; cp test/fixture-architecture.json "$OUT/found/architecture.json"
dv -o "$OUT/fixture-found.html" --title found "$OUT/found" 2>/dev/null
# FR-133: a copy with a file name of 77 characters and a method signature of 90.
L="$OUT/long-names"; rm -rf "$L"; mkdir -p "$L"; cp -R test/fixture "$L/fixture"
python3 -I test/gen_long_names.py "$L/fixture"
dv -o "$OUT/fixture-long.html" --rules test/fixture-views.json "$L/fixture" 2>/dev/null
dv -o "$OUT/fixture-forbid.html" --rules "$V/forbid.json" test/fixture 2>/dev/null
dv -o "$OUT/fixture-exclude.html" --rules "$V/exclude.json" test/fixture 2>/dev/null
dv -o "$OUT/fixture-fields.html" --rules "$V/fields.json" test/fixture 2>/dev/null
dv -o "$OUT/fixture-ungrouped.html" --rules "$V/ungrouped.json" test/fixture 2>/dev/null
# levels.json (need_views): Status.java, which dom excludes, inherits svc from its package, and the
# subpackage event stays in dom (FR-028), in check and in the viewer.
dv -o "$OUT/fixture-levels.html" --rules "$V/levels.json" test/fixture 2>/dev/null
# FR-107: a Flutter app alone; with a module named app beside it; two Flutter apps in one scan.
F="$OUT/flutter-pages"; rm -rf "$F" && mkdir -p "$F/with-app/app/src/main/java/a" "$F/two"
cp -R test/fixture-flutter "$F/with-app/my_app" && printf 'package a;\nclass A {}\n' > "$F/with-app/app/src/main/java/a/A.java"
cp -R test/fixture-flutter "$F/two/my_app" && cp -R test/fixture-flutter "$F/two/other_app" && sed -i.bak 's/^name: my_app/name: other_app/' "$F/two/other_app/pubspec.yaml"
dv -o "$OUT/fixture-flutter.html" --title flutter test/fixture-flutter 2>/dev/null
dv -o "$OUT/fixture-flutter-app.html" --title flutter-app "$F/with-app" 2>/dev/null
dv -o "$OUT/fixture-flutter-two.html" --title flutter-two "$F/two" 2>/dev/null
dv check --rules "$V/levels.json" --format json test/fixture > "$V/levels-report.json" 2>/dev/null || true
python3 -I -c '
import json,sys
r=json.load(open(sys.argv[1])); g={}
for v in r["violations"]:
    for e in (v.get("from"),v.get("to")):
        if e and "path" in e: g.setdefault(e["path"].rsplit("/",1)[-1], e.get("group"))
want={"OrderPlaced.java":"dom","Status.java":"svc"}
bad={k:(g.get(k),w) for k,w in want.items() if g.get(k)!=w}
sys.exit("check groups differ: %s" % bad if bad else 0)' "$V/levels-report.json"
grep -q '"matched":{' "$OUT/fixture-arch.html" || fail "scan --rules: pattern assignments not embedded"
grep -q '"violations":\[{"rule":"layering"' "$OUT/fixture-arch.html" || fail "scan --rules: violations not embedded"
if command -v node >/dev/null 2>&1 && [ -d test/ui/node_modules/@playwright/test ]; then
  [ -n "$HAVE_DART" ] || skip "FR-119 scenario of the Dart fixture skipped: dart not installed"
  B="$(pwd)/$OUT"
  (cd test/ui && DEPVIEWER_BUILD="$B" npx playwright test --output "$B/ui-results")
else
  skip "skipped: Playwright Test not installed (run 'npm ci' in test/ui)"
fi
}
