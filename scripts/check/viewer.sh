# Part of scripts/check.sh, which sources it with the clone as working folder: The viewer script, the headless browser smoke test and the UI scenarios.

step "viewer script syntax"
if command -v node >/dev/null 2>&1; then
  python3 -I -c 'import sys; s=open(sys.argv[1]).read(); a=s.index("<script>")+8; print(s[a:s.index("</script>")])' viewer.html > "$OUT/viewer.js"
  node --check "$OUT/viewer.js"
  echo ok
else
  echo "skipped: node not installed"
fi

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
    grep -q "padding-left:22px;--gc:#${g#*:}\"" "$OUT/fixture.dom.html" || fail "group '${g%%:*}' is not nested under Core"
  done
  # Kotlin in the viewer (spec/wiki/functional-requirements/FR-004-analyse-kotlin-by-name.md): "K" file icon, object kind; ?level=4 expands to members.
  "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
    --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "$url?level=4" > "$OUT/fixture-members.dom.html" 2>/dev/null
  grep -q 'class="ic k-file kt"' "$OUT/fixture-members.dom.html" || fail "Kotlin file icon missing"
  grep -q 'class="ic k-object"' "$OUT/fixture-members.dom.html" || fail "Kotlin object row missing (or ?level=4 not applied)"
  grep -Eq '<span class="nm[^"]*">Companion</span>' "$OUT/fixture-members.dom.html" || fail "companion object row missing"
  # Arcs stay out of the label area (spec/wiki/quality-requirements/QR-002-arcs-never-cover-the-labels.md); members give the longest arcs.
  python3 -I test/checks/viewer_arcs.py "$OUT/fixture-members.dom.html"
  echo "ok ($rows rows, $arcs arcs, view '$view'; Kotlin rows render)"
  # Performance on a large synthetic model (spec/wiki/crosscutting-concepts/CC-007-virtualised-rendering-of-rows-and-arcs.md); real time, no virtual time.
  python3 -I test/gen_large.py viewer.html "$OUT/large.html"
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
else
  echo "skipped: no Chrome/Chromium found (set CHROME_BIN)"
fi

# An element a group excludes with "!" does not inherit that group from a manually assigned ancestor,
# in check and in the viewer (the scanner embeds the exclusion).
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); v=a["views"][0]; d=[g for g in v["groups"] if g["id"]=="dom"][0]; d["match"]=["!path:**/Status.java"]; v["assign"]["P:fixture:com.example.domain"]="dom"; v["rules"]=[{"id": "svc-dom", "kind": "forbid", "from": "svc", "to": "dom"}]; json.dump(a,open(sys.argv[1],"w"))' "$R/exclude.json"
expect 1 'svc-dom' --rules "$R/exclude.json" test/fixture
grep -q 'com.example.domain.Status\b' "$OUT/check.log" && { cat "$OUT/check.log"; fail "an excluded Status.java was checked as part of dom"; }

step "UI scenarios (spec/wiki/quality-requirements/QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario.md)"
dv -o "$OUT/fixture-arch.html" --views test/fixture-architecture.json test/fixture 2>/dev/null
dv -o "$OUT/fixture-forbid.html" --views "$R/forbid.json" test/fixture 2>/dev/null
dv -o "$OUT/fixture-exclude.html" --views "$R/exclude.json" test/fixture 2>/dev/null
dv -o "$OUT/fixture-ungrouped.html" --views "$R/ungrouped.json" test/fixture 2>/dev/null
# levels.html: com.example.domain assigned to svc by hand. Its subpackage event is still selected by dom's
# pattern, and Status.java, which dom excludes, inherits svc (FR-028), in check and in the viewer.
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); v=a["views"][0]; d=[g for g in v["groups"] if g["id"]=="dom"][0]; d["match"]=["package:com.example.domain.**", "!path:**/Status.java"]; v["assign"]["P:fixture:com.example.domain"]="svc"; v["rules"].append({"id": "app-svc", "kind": "forbid", "from": "app", "to": "svc"}); json.dump(a,open(sys.argv[1],"w"))' "$R/levels.json"
dv -o "$OUT/fixture-levels.html" --views "$R/levels.json" test/fixture 2>/dev/null
dv check --rules "$R/levels.json" --format json test/fixture > "$R/levels-report.json" 2>/dev/null || true
python3 -I -c '
import json,sys
r=json.load(open(sys.argv[1])); g={}
for v in r["violations"]:
    for e in (v.get("from"),v.get("to")):
        if e and "path" in e: g.setdefault(e["path"].rsplit("/",1)[-1], e.get("group"))
want={"OrderPlaced.java":"dom","Status.java":"svc"}
bad={k:(g.get(k),w) for k,w in want.items() if g.get(k)!=w}
sys.exit("check groups differ: %s" % bad if bad else 0)' "$R/levels-report.json"
grep -q '"matched":{' "$OUT/fixture-arch.html" || fail "--views: pattern assignments not embedded"
grep -q '"violations":\[{"rule":"layering"' "$OUT/fixture-arch.html" || fail "--views: violations not embedded"
if command -v node >/dev/null 2>&1 && [ -d test/ui/node_modules/@playwright/test ]; then
  B="$(pwd)/$OUT"
  (cd test/ui && DEPVIEWER_BUILD="$B" npx playwright test --output "$B/ui-results")
else
  echo "skipped: Playwright Test not installed (run 'npm ci' in test/ui)"
fi
