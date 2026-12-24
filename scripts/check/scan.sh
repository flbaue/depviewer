# Part of scripts/check.sh, which sources it with the clone as working folder: Scans of the fixtures per language, the model checks and the toolchain choice.
# Each step is a function step_<name>; its body is not indented.

step_jvm() {
need_model
need_javas
step "model"
python3 -I test/checks/jvm.py "$OUT/fixture.json"
# One more broken import in a .java file is one more error of Java, none of Kotlin (FR-119).
rm -rf "$OUT/java-error" && mkdir "$OUT/java-error" && cp -R test/fixture "$OUT/java-error/fixture"
O=src/main/java/com/example/domain/Order.java
awk '{ print } /^package / { print "import no.such.Thing;" }' "test/fixture/$O" > "$OUT/java-error/fixture/$O"
dv -o "$OUT/java-error.json" "$OUT/java-error/fixture" > "$OUT/java-error.log" 2>&1 || { cat "$OUT/java-error.log"; fail "scan with a broken import failed"; }
python3 -I test/checks/errors.py "$OUT/java-error.json" --against "$OUT/fixture.json" java=1
# A class with the same name in two Maven modules: both copies stay in the model (FR-099).
dv -o "$OUT/fixture-maven.json" test/fixture-maven > "$OUT/fixture-maven.log" 2>&1 || { cat "$OUT/fixture-maven.log"; fail "scan of test/fixture-maven failed"; }
python3 -I test/checks/maven.py "$OUT/fixture-maven.json"
# The Android code of a Flutter app is the module "android (<app>)", without GeneratedPluginRegistrant.java (FR-069).
dv -o "$OUT/fixture-flutter.json" test/fixture-flutter > "$OUT/fixture-flutter.log" 2>&1 || { cat "$OUT/fixture-flutter.log"; fail "scan of test/fixture-flutter failed"; }
python3 -I test/checks/flutter.py "$OUT/fixture-flutter.json"
# A classpath file an existing build wrote, target/classpath.txt, counts like --cp (FR-106): a stub
# JUnit jar makes org.junit.jupiter.api.Test resolve in both scans, and the two models are the same.
rm -rf "$OUT/cplib" "$OUT/fixture-cpfile" && mkdir -p "$OUT/cplib/src/org/junit/jupiter/api"
printf 'package org.junit.jupiter.api;\npublic @interface Test {}\n' > "$OUT/cplib/src/org/junit/jupiter/api/Test.java"
javac -d "$OUT/cplib/classes" "$OUT/cplib/src/org/junit/jupiter/api/Test.java" && (cd "$OUT/cplib/classes" && jar cf ../junit.jar .)
JAR="$(pwd -P)/$OUT/cplib/junit.jar"
cp -R test/fixture "$OUT/fixture-cpfile"
dv -o "$OUT/fixture-cp.json" --cp "$JAR" "$OUT/fixture-cpfile" > "$OUT/fixture-cp.log" 2>&1 || { cat "$OUT/fixture-cp.log"; fail "scan with --cp failed"; }
# Entries split by the path separator and by lines; a relative one is taken from the module's folder.
mkdir -p "$OUT/fixture-cpfile/target" && printf 'no-such.jar:../cplib/none.jar\n../cplib/junit.jar\n' > "$OUT/fixture-cpfile/target/classpath.txt"
dv -o "$OUT/fixture-cpfile.json" "$OUT/fixture-cpfile" > "$OUT/fixture-cpfile.log" 2>&1 || { cat "$OUT/fixture-cpfile.log"; fail "scan with target/classpath.txt failed"; }
# A file that is not UTF-8 (Maven writes the platform's encoding) is read, not a failed scan.
cp -R "$OUT/fixture-cpfile" "$OUT/fixture-cpenc" && printf '/home/J\366rg/x.jar\n' > "$OUT/fixture-cpenc/target/classpath.txt"
dv -o "$OUT/fixture-cpenc.json" "$OUT/fixture-cpenc" > "$OUT/fixture-cpenc.log" 2>&1 || { cat "$OUT/fixture-cpenc.log"; fail "a classpath file that is not UTF-8 stops the scan"; }
python3 -I -c 'import json,sys; q={n.get("q") for n in json.load(open(sys.argv[1]))["nodes"]}; sys.exit(not ("org.junit.jupiter.api.Test" in q and "?Test" not in q))' "$OUT/fixture-cp.json" \
  || fail "--cp: org.junit.jupiter.api.Test does not resolve"
python3 -I test/checks/same_data.py json "$OUT/fixture-cp.json" "$OUT/fixture-cpfile.json" || fail "target/classpath.txt does not resolve as --cp does"
# Java and Kotlin run in the jvm extractor (spec/wiki/building-blocks/BB-011-jvm-extractor.md), whose JDK is chosen
# like any toolchain: a broken DEPVIEWER_JAVA is reported and the next candidate is used.
DEPVIEWER_JAVA="$OUT/no-such-java" dv -o "$OUT/fixture-java-next.json" test/fixture > "$OUT/fixture-java-next.log" 2>&1
grep -q "^Java/Kotlin: JDK (override: $OUT/no-such-java) could not be run: .*, trying the next one$" "$OUT/fixture-java-next.log" \
  || { cat "$OUT/fixture-java-next.log"; fail "a broken DEPVIEWER_JAVA is not reported"; }
python3 -I test/checks/jvm.py "$OUT/fixture-java-next.json" >/dev/null
# A working override is used and recorded as such.
DEPVIEWER_JAVA="$J" dv -o "$OUT/fixture-java-override.json" test/fixture > "$OUT/fixture-java-override.log" 2>&1
grep -q "^Java/Kotlin: java [0-9.]* (override: .*) for fixture$" "$OUT/fixture-java-override.log" \
  || { cat "$OUT/fixture-java-override.log"; fail "DEPVIEWER_JAVA was not used"; }
python3 -I -c 'import json,sys; a=json.load(open(sys.argv[1]))["analysis"]; sys.exit(not [x for x in a if x["language"] == "java" and x["source"] == "override"])' \
  "$OUT/fixture-java-override.json" || fail "DEPVIEWER_JAVA is not recorded as source override"
# A java on the PATH that cannot run the extractor (need_javas): reported with its reason, then the JDK in JAVA_HOME.
PATH="$(pwd -P)/$OUT/badjava:$PATH" dv -o "$OUT/fixture-badjava.json" test/fixture > "$OUT/fixture-badjava.log" 2>&1 \
  || { cat "$OUT/fixture-badjava.log"; fail "a broken java on the PATH stopped the scan"; }
grep -qF "could not be run: this java is broken, trying the next one" "$OUT/fixture-badjava.log" || { cat "$OUT/fixture-badjava.log"; fail "the broken java on the PATH is not reported"; }
python3 -I test/checks/jvm.py "$OUT/fixture-badjava.json" >/dev/null
# If the jvm extractor fails, there is no model and check does not pass: Java and Kotlin are not optional.
rm -rf "$OUT/fixture-badkt" && cp -R test/fixture "$OUT/fixture-badkt"
printf 'package com.example.notify\n\377\376 broken\n' > "$OUT/fixture-badkt/src/main/kotlin/com/example/notify/Broken.kt"
rm -f "$OUT/fixture-badkt.json"
if dv -o "$OUT/fixture-badkt.json" "$OUT/fixture-badkt" > "$OUT/fixture-badkt.log" 2>&1; then cat "$OUT/fixture-badkt.log"; fail "a failed jvm extractor still exits 0"; fi
grep -q "^depviewer: Java/Kotlin: extractor failed for fixture (exit code [0-9]*); no model written" "$OUT/fixture-badkt.log" || { cat "$OUT/fixture-badkt.log"; fail "a failed jvm extractor is not reported"; }
[ ! -e "$OUT/fixture-badkt.json" ] || fail "a model was written although the jvm extractor failed"
set +e; dv check --rules test/fixture-architecture.json "$OUT/fixture-badkt" > "$OUT/fixture-badkt-check.log" 2>&1; got=$?; set -e
[ "$got" = 2 ] || { cat "$OUT/fixture-badkt-check.log"; fail "check with a failed jvm extractor: exit $got, expected 2"; }
# Every other way the jvm extractor can fail stops the scan too: a stand-in as the jvm extractor.
javac -Xlint:all -Werror --release 17 -d "$OUT/fakejvm" test/checks/fakejvm/JvmExtractor.java
for c in "unsupported:no supported JDK found for fixture" "describe2:the extractor speaks another contract" \
         "contract2:the extractor printed contract 2, this depviewer reads contract 1; fixture" \
         "null:the extractor printed no fragment for fixture" "broken:the extractor printed a broken fragment for fixture (\"nodes\" is not a list)"; do
  mode=${c%%:*} text=${c#*:}
  rm -f "$OUT/fakejvm.json"
  set +e
  FAKE_JVM=$mode DV_JVM="$(pwd -P)/$OUT/fakejvm" dv -o "$OUT/fakejvm.json" test/fixture > "$OUT/fakejvm.log" 2>&1; scan=$?
  FAKE_JVM=$mode DV_JVM="$(pwd -P)/$OUT/fakejvm" dv check --rules test/fixture-architecture.json test/fixture > "$OUT/fakejvm-check.log" 2>&1; chk=$?
  set -e
  [ "$scan" = 1 ] && [ "$chk" = 2 ] && [ ! -e "$OUT/fakejvm.json" ] || { cat "$OUT/fakejvm.log" "$OUT/fakejvm-check.log"; fail "jvm $mode: scan exit $scan, check exit $chk, expected 1 and 2 with no model"; }
  grep -qF "Java/Kotlin: $text" "$OUT/fakejvm.log" && grep -qF "Java/Kotlin: $text" "$OUT/fakejvm-check.log" \
    || { cat "$OUT/fakejvm.log" "$OUT/fakejvm-check.log"; fail "jvm $mode: scan or check log lacks '$text'"; }
done
# A JRE cannot compile Java: it is reported as not supported and the next JDK is used.
if [ -x "$DV_JDK/bin/jlink" ] && [ -d "$DV_JDK/jmods" ]; then
  [ -x "$OUT/jre/bin/java" ] || { rm -rf "$OUT/jre"; "$DV_JDK/bin/jlink" --add-modules java.se --output "$OUT/jre" >/dev/null; }
  DEPVIEWER_JAVA="$(pwd -P)/$OUT/jre/bin/java" dv -o "$OUT/fixture-jre.json" test/fixture > "$OUT/fixture-jre.log" 2>&1 \
    || { cat "$OUT/fixture-jre.log"; fail "a JRE in DEPVIEWER_JAVA stopped the scan"; }
  grep -q "^Java/Kotlin: JDK [0-9.]* (override: .*) is not supported" "$OUT/fixture-jre.log" || { cat "$OUT/fixture-jre.log"; fail "the JRE is not reported"; }
  python3 -I test/checks/jvm.py "$OUT/fixture-jre.json" >/dev/null
else
  skip "JRE case skipped: no jlink or jmods"
fi
}

# The fixtures and the undeclared names with the oldest TypeScript of the supported range (QR-017, ISS-116).
ts_oldest() {
need_oldest_ts
[ -n "$OLDEST_TS" ] || return 0
for p in test/fixture-ts "$OUT/fixture-ts-mono" "$U"; do
  L="$OUT/ts-oldest-$(basename "$p")"; rm -f "$L.json"
  DEPVIEWER_TYPESCRIPT="$OLDEST_TS" dv -o "$L.json" "$p" 2> "$L.log" || { cat "$L.log"; fail "scan of $p with TypeScript $OLDEST_TS_VERSION failed"; }
  grep -qF "TypeScript/JavaScript: typescript $OLDEST_TS_VERSION (override: $OLDEST_TS)" "$L.log" && ! grep -q 'extractor failed' "$L.log" \
    || { cat "$L.log"; fail "$p was not scanned with TypeScript $OLDEST_TS_VERSION"; }
done
python3 -I test/checks/typescript.py "$OUT/ts-oldest-fixture-ts.json"
python3 -I test/checks/typescript_mono.py "$OUT/ts-oldest-fixture-ts-mono.json"
grep -q '^note: 3 TypeScript/JavaScript errors' "$L.log" || { cat "$L.log"; fail "TypeScript $OLDEST_TS_VERSION: three undeclared names must be three errors"; }
}

step_ts() {
step "TypeScript/JavaScript (spec/wiki/functional-requirements/FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler.md)"
if [ -n "$HAVE_TS" ]; then
  need_ts
  python3 -I test/checks/typescript.py "$OUT/fixture-ts.json"
else
  skip "skipped: node not installed (set DEPVIEWER_NODE)"
fi

step "TypeScript monorepo (spec/wiki/functional-requirements/FR-012-link-the-modules-of-a-monorepo.md)"
if [ -n "$HAVE_TS" ]; then
  # A copy with node_modules linking the workspace packages, as `npm install` would.
  rm -rf "$OUT/fixture-ts-mono" && cp -R test/fixture-ts-mono "$OUT/fixture-ts-mono"
  mkdir -p "$OUT/fixture-ts-mono/node_modules/@acme"
  for p in core app; do ln -s "../../packages/$p" "$OUT/fixture-ts-mono/node_modules/@acme/$p"; done
  dv -o "$OUT/fixture-ts-mono.json" "$OUT/fixture-ts-mono" 2> "$OUT/fixture-ts-mono.log" || { cat "$OUT/fixture-ts-mono.log"; fail "monorepo scan failed"; }
  python3 -I test/checks/typescript_mono.py "$OUT/fixture-ts-mono.json"
  [ "$(grep -c "^TypeScript/JavaScript: typescript .* for " "$OUT/fixture-ts-mono.log")" = 1 ] || { cat "$OUT/fixture-ts-mono.log"; fail "expected one extractor run for both packages"; }
  # FR-064: a name nobody declares is one error, in JavaScript the compiler checks and in JavaScript it does not.
  U="$OUT/ts-undeclared"; rm -rf "$U"; mkdir -p "$U/src"
  printf '{ "name": "undeclared" }\n' > "$U/package.json"
  printf '{ "compilerOptions": { "target": "ES2022", "allowJs": true, "jsx": "preserve" }, "include": ["src"] }\n' > "$U/tsconfig.json"
  cat > "$U/src/plain.jsx" <<'JS'
export function broken(o) {
  outer: for (const x of o.list) { if (x) continue outer; else break outer; }
  o.added = undefined;
  const { a, b: c } = o;
  console.log(new.target, typeof o, { key: a, c }, <div title="x"><span /><K></K></div>);
  return missingFunction(o.other, Math.max(1, 2), arguments.length);
}
class K { m() { return this.unknown; } }
export { K as Named };
JS
  cat > "$U/src/tags.jsx" <<'JS'
export const drawn = <svg xlink:href="#a"><a:b /><Foo:bar /><Ghost.Item.Part>t</Ghost.Item.Part></svg>;
JS
  printf '// @ts-check\nexport function brokenToo() { return missingInChecked(); }\n' > "$U/src/checked.js"
  dv -o "$U.json" "$U" 2> "$U.log" || { cat "$U.log"; fail "scan of undeclared names failed"; }
  grep -q '^note: 3 TypeScript/JavaScript errors' "$U.log" || { cat "$U.log"; fail "three undeclared names must be three errors"; }
  ts_oldest

  # pnpm links typescript into each package's own node_modules: still one run for both.
  M="$OUT/fixture-ts-pnpm"; rm -rf "$M" && cp -R "$OUT/fixture-ts-mono" "$M"
  mkdir -p "$M/node_modules/.pnpm/typescript@5.9.3/node_modules"
  ln -s "$(pwd -P)/extractors/typescript/node_modules/typescript" "$M/node_modules/.pnpm/typescript@5.9.3/node_modules/typescript"
  for p in core app; do
    mkdir -p "$M/packages/$p/node_modules"
    ln -s "../../../node_modules/.pnpm/typescript@5.9.3/node_modules/typescript" "$M/packages/$p/node_modules/typescript"
  done
  dv -o "$M.json" "$M" 2> "$M.log" || { cat "$M.log"; fail "pnpm monorepo scan failed"; }
  python3 -I test/checks/typescript_mono.py "$M.json"
  # One run: typescript_mono.py found the links between the packages and one analysis entry for both.
  for p in app core; do
    grep -qxF "TypeScript/JavaScript: typescript 5.9.3 (project: $(pwd -P)/$M/packages/$p/node_modules/typescript) for @acme/$p" "$M.log" \
      || { cat "$M.log"; fail "pnpm: the log does not name the TypeScript of @acme/$p"; }
  done
  # One package has its own TypeScript, the other finds the same one through the PATH: one run,
  # and each package's source is recorded (spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md).
  M="$OUT/fixture-ts-mixed"; rm -rf "$M" "$M-bin" && cp -R "$OUT/fixture-ts-mono" "$M" && mkdir -p "$M/packages/core/node_modules" "$M-bin"
  ln -s "$(pwd -P)/extractors/typescript/node_modules/typescript" "$M/packages/core/node_modules/typescript"
  ln -s "$(pwd -P)/extractors/typescript/node_modules/typescript/bin/tsc" "$M-bin/tsc"
  PATH="$(pwd -P)/$M-bin:$PATH" dv -o "$M.json" "$M" 2> "$M.log" || { cat "$M.log"; fail "mixed monorepo scan failed"; }
  python3 -I test/checks/typescript_mono.py "$M.json" @acme/app=path @acme/core=project
  for want in "typescript 5.9.3 (path: $(pwd -P)/extractors/typescript/node_modules/typescript) for @acme/app" \
              "typescript 5.9.3 (project: $(pwd -P)/$M/packages/core/node_modules/typescript) for @acme/core"; do
    grep -qxF "TypeScript/JavaScript: $want" "$M.log" || { cat "$M.log"; fail "mixed monorepo: log lacks '$want'"; }
  done
  [ "$(grep -c "^typescript\|^TypeScript/JavaScript: typescript" "$M.log")" = 2 ] || { cat "$M.log"; fail "mixed monorepo: expected two log lines"; }

  step "exclude folders from a scan (spec/wiki/functional-requirements/FR-116-exclude-folders-from-a-scan.md)"
  # --exclude leaves a module out of the model; the architecture file's "exclude" list does the same.
  X="$OUT/fixture-ts-mono"
  dv -o "$OUT/exclude-app.json" --exclude 'packages/app' "$X" 2> "$OUT/exclude-app.log" \
    || { cat "$OUT/exclude-app.log"; fail "scan with --exclude packages/app failed"; }
  python3 -I test/checks/exclude.py "$OUT/exclude-app.json" absent @acme/app
  python3 -I test/checks/exclude.py "$OUT/exclude-app.json" present @acme/core
  # A single file: --exclude 'packages/core/src/price.ts' leaves price.ts out, index.ts stays.
  dv -o "$OUT/exclude-file.json" --exclude 'packages/core/src/price.ts' "$X" 2> "$OUT/exclude-file.log" \
    || { cat "$OUT/exclude-file.log"; fail "scan with --exclude price.ts failed"; }
  python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); paths=[n.get("path","") for n in d["nodes"] if n.get("k")=="file"]; sys.exit(0 if not any("price.ts" in p for p in paths) and any("index.ts" in p for p in paths) else 1)' \
    "$OUT/exclude-file.json" || fail "price.ts should be excluded, index.ts should stay"
  # The architecture file's "exclude" list applies to the scan, check and query.
  rm -rf "$OUT/exclude-arch" && cp -R "$X" "$OUT/exclude-arch"
  printf '{"exclude": ["packages/app"]}' > "$OUT/exclude-arch/architecture.json"
  dv -o "$OUT/exclude-arch.json" "$OUT/exclude-arch" 2> "$OUT/exclude-arch.log" \
    || { cat "$OUT/exclude-arch.log"; fail "scan with architecture.json exclude failed"; }
  python3 -I test/checks/exclude.py "$OUT/exclude-arch.json" absent @acme/app
  # An unreadable auto-found architecture.json prints a warning and the scan goes on.
  printf 'not json' > "$OUT/exclude-arch/architecture.json"
  dv -o "$OUT/exclude-warn.json" "$OUT/exclude-arch" 2> "$OUT/exclude-warn.log" \
    || { cat "$OUT/exclude-warn.log"; fail "scan with unreadable architecture.json should exit 0"; }
  grep -q "warning" "$OUT/exclude-warn.log" || { cat "$OUT/exclude-warn.log"; fail "no warning for unreadable architecture.json"; }
  # check and query read the same list: @acme/app is not scanned, so it depends on nothing.
  XA="$OUT/exclude-arch"
  printf '{"exclude": ["packages/app"], "views": [{"id": "v", "groups": [{"id": "all", "match": ["module:**"]}], "rules": [{"id": "c", "kind": "no-cycles", "level": "package"}]}]}' > "$XA/architecture.json"
  set +e; dv check "$XA" > "$OUT/exclude-check.out" 2> "$OUT/exclude-check.log"; got=$?; set -e
  [ "$got" != 2 ] && grep -q "for @acme/core$" "$OUT/exclude-check.log" && ! grep -q "@acme/app" "$OUT/exclude-check.log" \
    || { cat "$OUT/exclude-check.log"; fail "check: architecture.json exclude (exit $got)"; }
  set +e; dv query cycles "$XA" > "$OUT/exclude-cycles.out" 2> "$OUT/exclude-cycles.log"; got=$?; set -e
  [ "$got" != 2 ] && grep -q "for @acme/core$" "$OUT/exclude-cycles.log" && ! grep -q "@acme/app" "$OUT/exclude-cycles.log" \
    || { cat "$OUT/exclude-cycles.log"; fail "query cycles: architecture.json exclude (exit $got)"; }
  dv query dependents 'module:@acme/core' --level module "$X" > "$OUT/exclude-dep-all.out" 2> /dev/null || true
  grep -q "@acme/app" "$OUT/exclude-dep-all.out" || { cat "$OUT/exclude-dep-all.out"; fail "query dependents: @acme/app should depend on @acme/core"; }
  set +e; dv query dependents 'module:@acme/core' --level module "$XA" > "$OUT/exclude-dep.out" 2> "$OUT/exclude-dep.log"; got=$?; set -e
  [ "$got" != 2 ] && ! grep -q "@acme/app" "$OUT/exclude-dep.out" \
    || { cat "$OUT/exclude-dep.out" "$OUT/exclude-dep.log"; fail "query dependents: @acme/app should be left out (exit $got)"; }
  set +e; dv query dependents 'module:@acme/core' --exclude packages/core "$X" > /dev/null 2> "$OUT/exclude-none.log"; got=$?; set -e
  [ "$got" = 2 ] && grep -q "selects nothing" "$OUT/exclude-none.log" \
    || { cat "$OUT/exclude-none.log"; fail "query dependents with @acme/core excluded: exit $got, expected 2 with 'selects nothing'"; }
  # An architecture.json that is not valid JSON: query cycles warns and goes on, check exits 2.
  printf 'not json' > "$XA/architecture.json"
  # Its usual exit code is that of the folder without the file: 1, since the fixture has no cycle.
  set +e; dv query cycles "$X" > /dev/null 2>&1; usual=$?
  dv query cycles "$XA" > /dev/null 2> "$OUT/exclude-cycles-warn.log"; got=$?; set -e
  [ "$got" = "$usual" ] && grep -q "^warning: " "$OUT/exclude-cycles-warn.log" \
    || { cat "$OUT/exclude-cycles-warn.log"; fail "query cycles next to invalid architecture.json: exit $got, expected $usual"; }
  set +e; dv check "$XA" > /dev/null 2> "$OUT/exclude-check-bad.log"; got=$?; set -e
  [ "$got" = 2 ] || { cat "$OUT/exclude-check-bad.log"; fail "check next to invalid architecture.json: exit $got, expected 2"; }
else
  skip "skipped: node not installed (set DEPVIEWER_NODE)"
fi

step "toolchain choice (spec/wiki/functional-requirements/FR-010-choose-the-toolchain-in-a-fixed-order.md)"
if [ -n "$HAVE_TS" ]; then
  T="$(pwd -P)/$OUT/toolchain"; rm -rf "$T"; mkdir -p "$T"
  PINNED="$(pwd -P)/extractors/typescript/node_modules/typescript"
  # tc <copy> <text in the log> [VAR=value...]: scan a copy of the TypeScript fixture, check its model and log.
  tc() {
    name=$1 want=$2; shift 2
    dvenv "$@" "$DV_GO" -o "$T/$name.json" "$T/$name" > "$T/$name.log" 2>&1 || { cat "$T/$name.log"; fail "scan of $name failed"; }
    grep -qF -- "$want" "$T/$name.log" || { cat "$T/$name.log"; fail "$name: log lacks '$want'"; }
    python3 -I test/checks/typescript.py "$T/$name.json" >/dev/null
  }
  for c in plain project old; do cp -R test/fixture-ts "$T/$c"; done
  ln -s "$PINNED" "$T/project/node_modules/typescript"
  mkdir -p "$T/old/node_modules/typescript"
  printf '{"name": "typescript", "version": "3.9.7"}' > "$T/old/node_modules/typescript/package.json"
  # The project's own supported TypeScript is used.
  tc project "typescript 5.9.3 (project: $T/project/node_modules/typescript) for shop-web"
  # ... and recorded in the model (spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md).
  python3 -I -c 'import json, sys; a = json.load(open(sys.argv[1]))["analysis"]; sys.exit(not (len(a) == 1 and a[0]["source"] == "project" and a[0]["version"] == "5.9.3" and "path" not in a[0]))' \
    "$T/project.json" || fail "the project's TypeScript is not recorded as source project"
  # The pinned TypeScript is installed only when it is reached: with no pinned copy at all, the
  # project's own TypeScript is used and npm ci never runs.
  H="$T/no-pinned"; mkdir -p "$H/extractors/typescript"
  cp extractors/typescript/extract.mjs extractors/typescript/package.json "$H/extractors/typescript/"
  DEPVIEWER_HOME="$H" dv -o "$H.json" "$T/project" > "$H.log" 2>&1 \
    || { cat "$H.log"; fail "scan without a pinned TypeScript failed"; }
  grep -q "npm ci" "$H.log" && { cat "$H.log"; fail "npm ci ran although the project has a supported TypeScript"; }
  grep -qF "typescript 5.9.3 (project: $T/project/node_modules/typescript) for shop-web" "$H.log" || { cat "$H.log"; fail "no-pinned: the project's TypeScript was not used"; }
  [ ! -e "$H/extractors/typescript/node_modules" ] || fail "the pinned TypeScript was installed"
  # An unsupported project version is reported and the next candidate is tried.
  tc old "TypeScript 3.9.7 (project: $T/old/node_modules/typescript) is not supported (needs >=5.0.0 <7.0.0), trying the next one"
  grep "for shop-web" "$T/old.log" | grep -q "(project:" && fail "the unsupported project TypeScript was used"
  # The override comes first; an unsupported override is reported and the project's own is used.
  tc project "typescript 5.9.3 (override: $PINNED) for shop-web" DEPVIEWER_TYPESCRIPT="$PINNED"
  tc project "TypeScript 3.9.7 (override: $T/old/node_modules/typescript) is not supported" DEPVIEWER_TYPESCRIPT="$T/old/node_modules/typescript"
  grep -qF "typescript 5.9.3 (project: $T/project/node_modules/typescript) for shop-web" "$T/project.log" || fail "no fallback to the project's TypeScript"
  # Then the tsc on the PATH, then the extractor's pinned copy.
  mkdir -p "$T/bin" "$T/nobin"
  ln -s "$PINNED/bin/tsc" "$T/bin/tsc"
  tc plain "typescript 5.9.3 (path: $PINNED) for shop-web" PATH="$T/bin:$PATH"
  for tool in java javac node; do ln -s "$(command -v "$tool")" "$T/nobin/$tool"; done
  if PATH="$T/nobin:/usr/bin:/bin" sh -c 'command -v tsc' >/dev/null; then
    skip "pinned case skipped: /usr/bin or /bin has a tsc"
  else
    tc plain "typescript 5.9.3 (pinned: $PINNED) for shop-web" PATH="$T/nobin:/usr/bin:/bin"
  fi
  echo ok
else
  skip "skipped: node not installed (set DEPVIEWER_NODE)"
fi
}

step_dart() {
step "Dart (spec/wiki/functional-requirements/FR-006-analyse-dart-with-the-dart-analyzer.md)"
if [ -n "$HAVE_DART" ]; then
  need_dart
  cat "$OUT/fixture-dart.log"
  python3 -I test/checks/dart.py "$OUT/fixture-dart.json"
  grep -q "^Dart: dart [0-9.]* (\(override\|path\): .*) for shop_app, shop_core" "$OUT/fixture-dart.log" || fail "the chosen Dart SDK is not reported"
  # FR-119: before dart pub get Dart has errors, after it none, and no field for them.
  need_dart_errors
  python3 -I test/checks/errors.py "$OUT/fixture-dart-bare.json" dart=+
  python3 -I test/checks/errors.py "$OUT/fixture-dart-got.json" dart=0
  python3 -I -c 'import json,sys; a,b=[[x for x in json.load(open(p))["analysis"] if x["language"]=="dart"] for p in sys.argv[1:]]; sys.exit(not (len(a)==len(b)==1 and a[0]["exact"] is True and "errors" not in b[0]))' \
    "$OUT/fixture-dart-bare.json" "$OUT/fixture-dart-got.json" || fail "Dart must stay exact, and have no errors field after dart pub get"
  # FR-010: a broken override is reported and the next candidate is tried.
  DEPVIEWER_DART="$OUT/no-such-dart" dv -o "$OUT/fixture-dart-next.json" test/fixture-dart > "$OUT/fixture-dart-next.log" 2>&1
  grep -qF "Dart: Dart SDK (override: $OUT/no-such-dart) could not be run, trying the next one" "$OUT/fixture-dart-next.log" \
    || { cat "$OUT/fixture-dart-next.log"; fail "a broken DEPVIEWER_DART is not reported"; }
  # An SDK below the analyzer's range, if one is given (CI has none): reported as not supported.
  if [ -n "${DEPVIEWER_OLD_DART:-}" ]; then
    DEPVIEWER_DART="$DEPVIEWER_OLD_DART" dv -o "$OUT/fixture-dart-old.json" test/fixture-dart > "$OUT/fixture-dart-old.log" 2>&1
    grep -q "^Dart: Dart SDK [0-9.]* (override: .*) is not supported (needs >=3.11.0 <4.0.0), trying the next one" "$OUT/fixture-dart-old.log" \
      || { cat "$OUT/fixture-dart-old.log"; fail "an unsupported DEPVIEWER_OLD_DART is not reported"; }
  fi
  # FR-067: one note per module for the files analysis_options.yaml excludes.
  for m in shop_app shop_core; do
    [ "$(grep -c "^dart: $m: 1 file(s) skipped - excluded" "$OUT/fixture-dart.log")" = 1 ] || fail "no exclude note for module $m"
  done
else
  skip "skipped: dart not installed (set DEPVIEWER_DART)"
fi
}
