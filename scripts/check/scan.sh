# Part of scripts/check.sh, which sources it with the clone as working folder: Scans of the fixtures per language, the model checks and the toolchain choice.
# Each step is a function step_<name>; its body is not indented.

step_jvm() {
need_model
need_javas
step "model"
python3 -I test/checks/jvm.py "$OUT/fixture.json"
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
if command -v jlink >/dev/null 2>&1 && [ -d "$(dirname "$(dirname "$(readlink -f "$J")")")/jmods" ]; then
  [ -x "$OUT/jre/bin/java" ] || { rm -rf "$OUT/jre"; jlink --add-modules java.se --output "$OUT/jre" >/dev/null; }
  DEPVIEWER_JAVA="$(pwd -P)/$OUT/jre/bin/java" dv -o "$OUT/fixture-jre.json" test/fixture > "$OUT/fixture-jre.log" 2>&1 \
    || { cat "$OUT/fixture-jre.log"; fail "a JRE in DEPVIEWER_JAVA stopped the scan"; }
  grep -q "^Java/Kotlin: JDK [0-9.]* (override: .*) is not supported" "$OUT/fixture-jre.log" || { cat "$OUT/fixture-jre.log"; fail "the JRE is not reported"; }
  python3 -I test/checks/jvm.py "$OUT/fixture-jre.json" >/dev/null
else
  skip "JRE case skipped: no jlink or jmods"
fi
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
  # pnpm links typescript into each package's own node_modules: still one run for both.
  M="$OUT/fixture-ts-pnpm"; rm -rf "$M" && cp -R "$OUT/fixture-ts-mono" "$M"
  mkdir -p "$M/node_modules/.pnpm/typescript@5.9.3/node_modules"
  ln -s "$(pwd -P)/extractors/typescript/node_modules/typescript" "$M/node_modules/.pnpm/typescript@5.9.3/node_modules/typescript"
  for p in core app; do
    mkdir -p "$M/packages/$p/node_modules"
    ln -s "../../../node_modules/.pnpm/typescript@5.9.3/node_modules/typescript" "$M/packages/$p/node_modules/typescript"
  done
  # The packages' own TypeScript runs only with --trust-project (FR-105).
  dv -o "$M.json" --trust-project "$M" 2> "$M.log" || { cat "$M.log"; fail "pnpm monorepo scan failed"; }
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
  PATH="$(pwd -P)/$M-bin:$PATH" dv -o "$M.json" --trust-project "$M" 2> "$M.log" || { cat "$M.log"; fail "mixed monorepo scan failed"; }
  python3 -I test/checks/typescript_mono.py "$M.json" @acme/app=path @acme/core=project
  for want in "typescript 5.9.3 (path: $(pwd -P)/extractors/typescript/node_modules/typescript) for @acme/app" \
              "typescript 5.9.3 (project: $(pwd -P)/$M/packages/core/node_modules/typescript) for @acme/core"; do
    grep -qxF "TypeScript/JavaScript: $want" "$M.log" || { cat "$M.log"; fail "mixed monorepo: log lacks '$want'"; }
  done
  [ "$(grep -c "^typescript\|^TypeScript/JavaScript: typescript" "$M.log")" = 2 ] || { cat "$M.log"; fail "mixed monorepo: expected two log lines"; }
else
  skip "skipped: node not installed (set DEPVIEWER_NODE)"
fi

step "toolchain choice (spec/wiki/functional-requirements/FR-010-choose-the-toolchain-in-a-fixed-order.md)"
if [ -n "$HAVE_TS" ]; then
  T="$(pwd -P)/$OUT/toolchain"; rm -rf "$T"; mkdir -p "$T"
  PINNED="$(pwd -P)/extractors/typescript/node_modules/typescript"
  # tc <copy> <text in the log> [VAR=value...]: scan a copy of the TypeScript fixture, check its model and log.
  # With --trust-project, as the project's own TypeScript runs only then (FR-105; step trust checks without).
  tc() {
    name=$1 want=$2; shift 2
    dvenv "$@" "$DV_GO" --trust-project -o "$T/$name.json" "$T/$name" > "$T/$name.log" 2>&1 || { cat "$T/$name.log"; fail "scan of $name failed"; }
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
  DEPVIEWER_HOME="$H" dv --trust-project -o "$H.json" "$T/project" > "$H.log" 2>&1 \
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

step_golang() {
step "Go (spec/wiki/functional-requirements/FR-053-analyse-go.md)"
if [ -n "$HAVE_GO" ]; then
  need_go
  cat "$OUT/fixture-go.log"
  python3 -I test/checks/go.py "$OUT/fixture-go.json"
  grep -q "^Go: go [0-9.]* (\(override\|path\): .*) for .*$" "$OUT/fixture-go.log" \
    || { cat "$OUT/fixture-go.log"; fail "the chosen go is not reported"; }
  for m in example.com/util example.com/shop example.com/shop/nested example.com/toolkit; do  # in discovery order
    grep -q "^Go: go .* for .*$m\(,\|$\)" "$OUT/fixture-go.log" \
      || { cat "$OUT/fixture-go.log"; fail "the chosen go is not reported for $m"; }
  done
  # FR-109: the module whose go line needs a newer Go is skipped with a note naming that version.
  grep -q "^go: example.com/toonew: needs go >= 1.99.0, skipped$" "$OUT/fixture-go.log" \
    || { cat "$OUT/fixture-go.log"; fail "the too-new module is not skipped with a note naming the version"; }
  # FR-109: the missing module gives one hint, the vendored module none, cgo and build constraints one note each.
  grep -q "^go: example.com/shop: 3 hint(s): run 'go mod download' for example.com/missing/thing, example.com/missing/other/v2, example.com/missing/api/v1$" "$OUT/fixture-go.log" \
    || { cat "$OUT/fixture-go.log"; fail "no hint for the missing module"; }
  grep -q "hint.*strings" "$OUT/fixture-go.log" && { cat "$OUT/fixture-go.log"; fail "a typo in a package that resolved gave a hint"; }
  grep -q "example.com/toolkit.*hint" "$OUT/fixture-go.log" && { cat "$OUT/fixture-go.log"; fail "the vendored module gave a hint"; }
  grep -q "^go: example.com/shop: 1 file(s) skipped - excluded by build constraints$" "$OUT/fixture-go.log" \
    || { cat "$OUT/fixture-go.log"; fail "no exclusion note for windows.go"; }
  grep -q "^go: example.com/shop: 1 file(s) skipped - cgo" "$OUT/fixture-go.log" \
    || { cat "$OUT/fixture-go.log"; fail "no cgo note for cgo.go"; }
  grep -q "^go: example.com/shop: 1 file(s) skipped - does not parse$" "$OUT/fixture-go.log" \
    || { cat "$OUT/fixture-go.log"; fail "no note for the file that does not parse"; }
  # FR-110: with GOOS=windows the windows file is in the model.
  GOOS=windows dv -o "$OUT/fixture-go-win.json" test/fixture-go > "$OUT/fixture-go-win.log" 2>&1
  python3 -I -c 'import json,sys; q={n.get("path", n["n"]) for n in json.load(open(sys.argv[1]))["nodes"]}; sys.exit(not ("cart/windows.go" in q))' "$OUT/fixture-go-win.json" \
    || { cat "$OUT/fixture-go-win.log"; fail "GOOS=windows: cart/windows.go is not in the model"; }
  # FR-053: a broken override is reported and the next candidate is tried.
  DEPVIEWER_GO="$OUT/no-such-go" dv -o "$OUT/fixture-go-next.json" test/fixture-go > "$OUT/fixture-go-next.log" 2>&1
  grep -qE "^Go: Go \(override: $OUT/no-such-go\) could not be run.*trying the next one$" "$OUT/fixture-go-next.log" \
    || { cat "$OUT/fixture-go-next.log"; fail "a broken DEPVIEWER_GO is not reported"; }
  # A fragment without nodes or externals is still a fragment: here every module is skipped.
  dv -o "$OUT/fixture-go-none.json" test/fixture-go/toonew > "$OUT/fixture-go-none.log" 2>&1
  grep -q "broken fragment" "$OUT/fixture-go-none.log" && { cat "$OUT/fixture-go-none.log"; fail "an empty Go fragment is broken"; }
  python3 -I -c 'import json,sys; sys.exit(any(a["language"] == "go" for a in json.load(open(sys.argv[1]))["analysis"]))' "$OUT/fixture-go-none.json" \
    || { cat "$OUT/fixture-go-none.log"; fail "provenance names a Go module that was skipped"; }
  # FR-109: with --trust-project the go may switch toolchains; one that cannot be had skips the module
  # with a note (GOPROXY=off: nothing is downloaded here).
  GOPROXY=off dv --trust-project -o "$OUT/fixture-go-switch.json" test/fixture-go/toonew > "$OUT/fixture-go-switch.log" 2>&1
  grep -q "^go: example.com/toonew: the Go it needs could not be started, skipped: " "$OUT/fixture-go-switch.log" \
    || { cat "$OUT/fixture-go-switch.log"; fail "--trust-project: a toolchain switch that fails is not reported"; }
  # FR-110: build tags the user set with go env -w apply.
  printf 'GOFLAGS=-tags=depviewer\nGOOS=windows\n' > "$OUT/goenv"
  GOENV="$OUT/goenv" dv -o "$OUT/fixture-go-tags.json" test/fixture-go > "$OUT/fixture-go-tags.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit(not any(n.get("q") == "example.com/util.Tagged" for n in json.load(open(sys.argv[1]))["nodes"]))' "$OUT/fixture-go-tags.json" \
    || { cat "$OUT/fixture-go-tags.log"; fail "GOFLAGS from the go env file do not apply"; }
  python3 -I -c 'import json,sys; sys.exit(not any(n.get("path") == "cart/windows.go" for n in json.load(open(sys.argv[1]))["nodes"]))' "$OUT/fixture-go-tags.json" \
    || { cat "$OUT/fixture-go-tags.log"; fail "GOOS from the go env file does not apply"; }
  # FR-110: with --no-tests a type error in a test file does not count.
  dv --no-tests -o "$OUT/fixture-go-notests.json" test/fixture-go > "$OUT/fixture-go-notests.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit(json.load(open(sys.argv[1]))["errors"] != 4)' "$OUT/fixture-go-notests.json" \
    || { cat "$OUT/fixture-go-notests.log"; fail "--no-tests: errors of test files must not count"; }
  # FR-109: the toolchain line of the nested module names go1.99.0 and is not followed.
  grep -q "go1\.99" "$OUT/fixture-go.log" && { cat "$OUT/fixture-go.log"; fail "the toolchain line was followed"; }
  # FR-053: a go older than the supported range is reported and Go is skipped; Java still scans. The
  # fake go says it is 1.25.0 and, like a real one with GOTOOLCHAIN=local, refuses a go.mod that needs
  # a newer Go in its working folder.
  rm -rf "$OUT/oldgo"; mkdir -p "$OUT/oldgo"; OLDGO=$(cd "$OUT/oldgo" && pwd -P); REALGO=$(command -v "$GO_BIN")
  cat > "$OLDGO/go" <<OLD
#!/bin/sh
[ "\$1" = version ] && { echo "go version go1.25.0 linux/amd64"; exit 0; }
if [ -f go.mod ] && grep -q '^go 1\.2[6-9]' go.mod; then
  echo "go: go.mod requires go >= 1.26.0 (running go 1.25.0; GOTOOLCHAIN=local)" >&2; exit 1
fi
exec "$REALGO" "\$@"
OLD
  chmod +x "$OLDGO/go"
  PATH="$OLDGO:$PATH" DEPVIEWER_GO= dv -o "$OUT/fixture-go-old.json" test/fixture test/fixture-go > "$OUT/fixture-go-old.log" 2>&1 \
    || { cat "$OUT/fixture-go-old.log"; fail "the scan with an old go failed"; }
  grep -q "^Go: Go 1.25.0 (path: $OLDGO/go) is not supported (needs >=1.26.0)" "$OUT/fixture-go-old.log" \
    || { cat "$OUT/fixture-go-old.log"; fail "an old go is not reported as not supported"; }
  python3 -I -c 'import json,sys; a=[x["language"] for x in json.load(open(sys.argv[1]))["analysis"]]; sys.exit(not ("go" not in a and "java" in a))' "$OUT/fixture-go-old.json" \
    || { cat "$OUT/fixture-go-old.log"; fail "with an old go, Go must be skipped and Java kept"; }
  # FR-110: GOOS from the go env file applies also when it sets no GOFLAGS.
  printf 'GOOS=windows\n' > "$OUT/goenv-goos"
  GOENV="$OUT/goenv-goos" dv -o "$OUT/fixture-go-goos.json" test/fixture-go > "$OUT/fixture-go-goos.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit(not any(n.get("path") == "cart/windows.go" for n in json.load(open(sys.argv[1]))["nodes"]))' "$OUT/fixture-go-goos.json" \
    || { cat "$OUT/fixture-go-goos.log"; fail "GOOS from a go env file without GOFLAGS does not apply"; }
  # FR-109: with --trust-project on linux/amd64 with a C compiler, the cgo file is in the model.
  if [ "$("$GO_BIN" env GOHOSTOS GOHOSTARCH | tr '\n' ' ')" = "linux amd64 " ] && command -v cc > /dev/null 2>&1; then
    dv --trust-project -o "$OUT/fixture-go-trust.json" test/fixture-go > "$OUT/fixture-go-trust.log" 2>&1
    python3 -I -c 'import json,sys; sys.exit(not any(n.get("path") == "cart/cgo.go" for n in json.load(open(sys.argv[1]))["nodes"]))' "$OUT/fixture-go-trust.json" \
      || { cat "$OUT/fixture-go-trust.log"; fail "--trust-project: cart/cgo.go is not in the model"; }
  else
    skip "skipped: cgo with --trust-project needs a linux/amd64 host with a C compiler"
  fi
  # FR-053: with DEPVIEWER_GO set, it is chosen over the go on the PATH, and provenance records its
  # version and exact: true. The override says it is go1.26.7; other commands go to the real go.
  fakego() { # fakego <folder> <version>: a go that says it is <version>
    rm -rf "$1"; mkdir -p "$1"
    printf '#!/bin/sh\n[ "$1" = version ] && { echo "go version go%s linux/amd64"; exit 0; }\nexec "%s" "$@"\n' "$2" "$REALGO" > "$1/go"
    chmod +x "$1/go"
  }
  fakego "$OUT/fakego" 1.26.7; FAKEGO=$(cd "$OUT/fakego" && pwd -P)/go
  DEPVIEWER_GO="$FAKEGO" dv -o "$OUT/fixture-go-override.json" test/fixture-go > "$OUT/fixture-go-override.log" 2>&1
  python3 -I -c 'import json,sys; a=[x for x in json.load(open(sys.argv[1]))["analysis"] if x["language"]=="go"]; sys.exit(not (len(a)==1 and a[0]["source"]=="override" and a[0]["exact"] is True and a[0]["version"]=="1.26.7"))' "$OUT/fixture-go-override.json" \
    || { cat "$OUT/fixture-go-override.log"; fail "DEPVIEWER_GO is not recorded as override 1.26.7 with exact true"; }
  # A release candidate of the oldest supported Go comes before it, and the next candidate is used.
  fakego "$OUT/rcgo" 1.26rc2; RCGO=$(cd "$OUT/rcgo" && pwd -P)/go
  DEPVIEWER_GO="$RCGO" dv -o "$OUT/fixture-go-rc.json" test/fixture-go > "$OUT/fixture-go-rc.log" 2>&1
  grep -q "^Go: Go 1.26rc2 (override: $RCGO) is not supported (needs >=1.26.0)" "$OUT/fixture-go-rc.log" \
    || { cat "$OUT/fixture-go-rc.log"; fail "go1.26rc2 is not reported as not supported"; }
  grep -q "^Go: go [0-9.]* (path: " "$OUT/fixture-go-rc.log" || { cat "$OUT/fixture-go-rc.log"; fail "after go1.26rc2 the go on the PATH is not used"; }
  # A release candidate newer than the oldest supported Go is used, and the modules are not too new for it.
  fakego "$OUT/rcnew" 1.27rc1; RCNEW=$(cd "$OUT/rcnew" && pwd -P)/go
  DEPVIEWER_GO="$RCNEW" dv -o "$OUT/fixture-go-rcnew.json" test/fixture-go > "$OUT/fixture-go-rcnew.log" 2>&1
  python3 -I -c 'import json,sys; a=[x for x in json.load(open(sys.argv[1]))["analysis"] if x["language"]=="go"]; sys.exit(not (len(a)==1 and a[0]["version"]=="1.27rc1" and "example.com/shop" in a[0]["modules"]))' "$OUT/fixture-go-rcnew.json" \
    || { cat "$OUT/fixture-go-rcnew.log"; fail "with go1.27rc1 the fixture modules must be scanned"; }
  # FR-109: a scan downloads nothing, also for the toolchain line of the nested module: the module
  # cache stays empty.
  EMPTY="$OUT/gomodcache-empty"; [ ! -d "$EMPTY" ] || { chmod -R u+w "$EMPTY"; rm -rf "$EMPTY"; }; mkdir -p "$EMPTY"
  GOMODCACHE="$(cd "$EMPTY" && pwd -P)" dv -o "$OUT/fixture-go-nodl.json" test/fixture-go > "$OUT/fixture-go-nodl.log" 2>&1
  [ -z "$(ls -A "$EMPTY")" ] || { ls -R "$EMPTY" | head; fail "the scan wrote to the module cache"; }
  # Modules that only odd repositories have: one module path in two folders, an import of a scanned
  # module no go.work or replace joins (an external with a hint, as when scanned alone), a go.work
  # with bare use lines, a go.work whose load fails (its modules load alone), a go.work with a module
  # that needs a newer Go, and a module whose load fails.
  G="$OUT/go-odd"; rm -rf "$G"
  mod() { mkdir -p "$G/$1"; printf 'module %s\n\ngo 1.26.0\n' "$2" > "$G/$1/go.mod"; }
  mod dup/a example.com/a; printf 'package a\n\ntype MyInt int\n\nfunc Sum() MyInt { return 0 }\n' > "$G/dup/a/a.go"
  mod dup/b example.com/a; printf 'package a\n\nfunc Helper() {}\n' > "$G/dup/b/helper.go"
  mod alone/x example.com/x; printf 'package x\n\nimport "example.com/y"\n\nfunc X() { y.Y() }\n' > "$G/alone/x/x.go"
  mod alone/y example.com/y; printf 'package y\n\nfunc Y() {}\n' > "$G/alone/y/y.go"
  mkdir -p "$G/work"; printf 'go 1.26.0\n\nuse x2\nuse (\n\ty2 // a comment\n)\n' > "$G/work/go.work"
  mod work/x2 example.com/x2; printf 'package x2\n\nimport "example.com/y2"\n\nfunc X() { y2.Y() }\n' > "$G/work/x2/x2.go"
  mod work/y2 example.com/y2; printf 'package y2\n\nfunc Y() {}\n' > "$G/work/y2/y2.go"
  mkdir -p "$G/broken"; printf 'go 1.26.0\n\nuse ./ok\nuse ./gone\n' > "$G/broken/go.work"
  mod broken/ok example.com/ok; printf 'package ok\n\nfunc OK() {}\n' > "$G/broken/ok/ok.go"
  mkdir -p "$G/newer"; printf 'go 1.26.0\n\nuse (\n\t./cur\n\t./next\n)\n' > "$G/newer/go.work"
  mod newer/cur example.com/cur; printf 'package cur\n\nfunc C() {}\n' > "$G/newer/cur/cur.go"
  mkdir -p "$G/newer/next"; printf 'module example.com/next\n\ngo 1.99.0\n' > "$G/newer/next/go.mod"; printf 'package next\n' > "$G/newer/next/next.go"
  mod badmod example.com/badmod; printf 'require bogus\n' >> "$G/badmod/go.mod"; printf 'package badmod\n\nfunc B() {}\n' > "$G/badmod/b.go"
  # A go.work with an absolute use path, as go work use /abs/path writes it, joins the module.
  mkdir -p "$G/absw"; printf 'go 1.26.0\n\nuse (\n\t%s\n\t./b5\n)\n' "$(cd "$G/absw" && pwd -P)/a5" > "$G/absw/go.work"
  mod absw/a5 example.com/a5; printf 'package a5\n\nimport "example.com/b5"\n\nfunc A() { b5.B() }\n' > "$G/absw/a5/a5.go"
  mod absw/b5 example.com/b5; printf 'package b5\n\nfunc B() {}\n' > "$G/absw/b5/b5.go"
  # A module whose path ends in .test and a folder e2e.test are packages, not test binaries; var _ = ...
  # gives uses edges only; a nested module the go.mod requires gets a download hint.
  mod dottest example.test; printf 'package main\n\nfunc main() { helper() }\n\nfunc helper() {}\n' > "$G/dottest/main.go"
  mkdir -p "$G/dottest/e2e.test"; printf 'package e2e\n\nfunc Run() {}\n' > "$G/dottest/e2e.test/run.go"
  mod blank example.com/blank
  printf 'package blank\n\ntype I interface{ M() }\n\ntype T struct{}\n\nfunc (T) M() {}\n\nfunc f() int { return 1 }\n\nvar V = 1\n\nvar _ I = T{}\nvar _ = f()\nvar _ = V\n' > "$G/blank/blank.go"
  mod req example.com/req; printf 'require example.com/req/api v1.0.0\n' >> "$G/req/go.mod"
  printf 'package req\n\nimport "example.com/req/api"\n\nfunc R() { api.Call() }\n' > "$G/req/req.go"
  # A field of an anonymous struct in another module is no top-level name of it; two inits on one line
  # are two nodes.
  mod anon/lib4 example.com/lib4; printf 'package lib4\n\nvar Config struct{ Port int }\n' > "$G/anon/lib4/lib4.go"
  mod anon/app4 example.com/app4; printf 'require example.com/lib4 v0.0.0\n\nreplace example.com/lib4 => ../lib4\n' >> "$G/anon/app4/go.mod"
  printf 'package app4\n\nimport "example.com/lib4"\n\nfunc init() {}; func init() {}\n\nfunc Port() int { return lib4.Config.Port }\n' > "$G/anon/app4/app4.go"
  # A go.work that uses a module outside its folder joins it; a go.mod ignore directive keeps a
  # folder out, with a module in it.
  mkdir -p "$G/ws/w"; printf 'go 1.26.0\n\nuse (\n\t./x3\n\t../lib3\n)\n' > "$G/ws/w/go.work"
  mod ws/w/x3 example.com/x3; printf 'package x3\n\nimport "example.com/lib3"\n\nfunc X() { lib3.L() }\n' > "$G/ws/w/x3/x3.go"
  mod ws/lib3 example.com/lib3; printf 'package lib3\n\nfunc L() {}\n' > "$G/ws/lib3/lib3.go"
  mod ign example.com/ign; printf 'ignore ./web\n' >> "$G/ign/go.mod"; printf 'package ign\n\nfunc I() {}\n' > "$G/ign/ign.go"
  mkdir -p "$G/ign/web/node_modules/pkg/go"; printf 'package g\n' > "$G/ign/web/node_modules/pkg/go/g.go"
  mod ign/web/node_modules/other example.com/other; printf 'package other\n' > "$G/ign/web/node_modules/other/o.go"
  # A file whose package clause differs from its folder's: a type error, never a failed module.
  mod mixed example.com/mixed; mkdir -p "$G/mixed/p"
  printf 'package x\n\nfunc X() {}\n' > "$G/mixed/p/x.go"; printf 'package y\n\nimport "fmt"\n\nfunc Y() { fmt.Println() }\n' > "$G/mixed/p/y.go"
  # A method of a variable whose type comes from a missing module is no member of that module, and
  # an import of a package of the module itself that has no files gives no download hint.
  mod miss example.com/miss
  printf 'package miss\n\nimport (\n\t"example.com/miss/empty"\n\t"example.com/missing/client"\n)\n\nfunc Missing() {\n\tclient := client.New()\n\tclient.Do()\n\tempty.E()\n}\n' > "$G/miss/miss.go"
  dv -o "$OUT/go-odd.json" "$G" > "$OUT/go-odd.log" 2>&1
  grep -q "does not parse" "$OUT/go-odd.log" && { cat "$OUT/go-odd.log"; fail "two modules with one path report each other's files"; }
  grep -q "^go: example.com/x: 1 hint(s): run 'go mod download' for example.com/y$" "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "an unresolved import of a scanned module gives no hint"; }
  grep -q "example.com/ign: .*excluded" "$OUT/go-odd.log" && { cat "$OUT/go-odd.log"; fail "files of an ignored folder must not be in the request"; }
  grep -q "extractor failed" "$OUT/go-odd.log" && { cat "$OUT/go-odd.log"; fail "the Go extractor failed on the odd modules"; }
  grep -q "^go: example.com/miss: 1 hint(s): run 'go mod download' for example.com/missing/client$" "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "the hint must name the missing module and not the module's own package"; }
  grep -q "^go: example.com/badmod: go/packages failed, skipped: " "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "a failed load is not reported"; }
  grep -q "^go: example.com/req: 1 hint(s): run 'go mod download' for example.com/req/api$" "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "a nested module the go.mod requires gets no download hint"; }
  grep -q "hint.*for fmt" "$OUT/go-odd.log" && { cat "$OUT/go-odd.log"; fail "a standard-library package gave a download hint"; }
  grep -q "^go: example.com/ok: its go.work does not load, so it loads alone: .*gone" "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "a go.work whose load fails is not reported"; }
  python3 -I - "$OUT/go-odd.json" <<'PY' || { cat "$OUT/go-odd.log"; fail "the odd Go modules give a wrong model"; }
import json, sys
d = json.load(open(sys.argv[1]))
n = d["nodes"]
q = {x.get("q"): i for i, x in enumerate(n) if x.get("q")}
e = {(f, t) for f, t, *_ in d["edges"]}
bad = []
if (q.get("example.com/a.Sum"), q.get("example.com/a.MyInt")) not in e or n[q["example.com/a.MyInt"]]["k"] != "class":
    bad.append("example.com/a.Sum must use its own MyInt")
if "example.com/a.Helper" not in q:
    bad.append("the second example.com/a lost its file")
if n[q.get("example.com/y.Y", 0)]["k"] != "ext-type":
    bad.append("example.com/x must see example.com/y.Y as an external")
if (q.get("example.com/x2.X"), q.get("example.com/y2.Y")) not in e or n[q["example.com/y2.Y"]]["k"] != "method":
    bad.append("bare use lines must join x2 and y2 in one workspace")
if any("example.com/badmod" in a["modules"] for a in d["analysis"]) or "example.com/badmod.B" in q or d["errors"] < 1:
    bad.append("a module whose load failed must give no provenance, no nodes and an error")
if "example.com/ok.OK" not in q:
    bad.append("a module of a go.work whose load fails must load alone")
if "example.com/cur.C" not in q:
    bad.append("a module of a go.work that lists a module needing a newer Go must still scan")
if sorted(n[t].get("q") for f, t in e if f == q.get("example.com/app4.Port")) != ["example.com/lib4.Config"]:
    bad.append("a field of an anonymous struct must give the edge to its variable only")
if (q.get("example.com/a5.A"), q.get("example.com/b5.B")) not in e or n[q["example.com/b5.B"]]["k"] != "method":
    bad.append("a go.work with an absolute use path must join its module")
if (q.get("example.test.main"), q.get("example.test.helper")) not in e or "example.test/e2e.test.Run" not in q:
    bad.append("a module example.test and a folder e2e.test must be in the model")
kinds = d["edgeKinds"]
blank = [i for i, x in enumerate(n) if x.get("path") == "blank.go"]
if not blank or sorted({kinds[k] for f, t, k, *_ in d["edges"] if f == blank[0]}) != ["uses"]:
    bad.append("var _ = ... must give uses edges from its file only")
if sum(1 for x in n if x["n"] == "init()" and n[x["p"]].get("path") == "app4.go") != 2:
    bad.append("two inits on one line must be two nodes")
if (q.get("example.com/x3.X"), q.get("example.com/lib3.L")) not in e or n[q["example.com/lib3.L"]]["k"] != "method":
    bad.append("a go.work that uses ../lib3 must join it")
if any(x["n"] == "example.com/other" for x in n) or any("example.com/other" in a["modules"] for a in d["analysis"]):
    bad.append("a module in a folder that go.mod ignores must not be scanned")
if "example.com/mixed/p.X" not in q:
    bad.append("a file with another package clause must not lose its module")
if "example.com/missing/client.Do" in q or "example.com/missing/client.New" not in q:
    bad.append("a method of a variable must not become a member of the missing module")
print("\n".join(bad))
sys.exit(1 if bad else 0)
PY
  # FR-110, FR-112: each error counts once: a redeclaration (go/types adds "\tother declaration of F"),
  # an import cycle (the load and the type checker report it), a missing .../v2 used three times (and
  # three "undefined: other"); a file that does not parse is a note, its package clause no error.
  E="$OUT/go-errs"; rm -rf "$E"; mkdir -p "$E/p" "$E/c1" "$E/c2"
  printf 'module example.com/errs\n\ngo 1.26.0\n' > "$E/go.mod"
  printf 'package p\n\nimport "example.com/missing/other/v2"\n\nfunc F() {}\nfunc F() {}\n\nfunc G() { other.A(); other.B(); other.C() }\n' > "$E/p/p.go"
  # redeclarations: each is one error, and the fragment still has each id once (CC-002)
  printf 'package p\n\ntype T struct{ A int }\ntype T struct{ B int }\n\nfunc (T) M() {}\nfunc (T) M() {}\n\nvar V = 1\nvar V = 2\n' > "$E/p/dup.go"
  printf 'packge p\n' > "$E/p/bad.go"
  printf 'package c1\n\nimport "example.com/errs/c2"\n\nvar X = c2.Y\n' > "$E/c1/c1.go"
  printf 'package c2\n\nimport "example.com/errs/c1"\n\nvar Y = c1.X\n' > "$E/c2/c2.go"
  rm -rf "$OUT/go-errs-frag"; mkdir -p "$OUT/go-errs-frag"
  DEPVIEWER_FRAGMENTS="$OUT/go-errs-frag" dv -o "$OUT/go-errs.json" "$E" > "$OUT/go-errs.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit(json.load(open(sys.argv[1]))["errors"] != 6)' "$OUT/go-errs.json" \
    || { cat "$OUT/go-errs.log"; fail "each Go error must count once: errors should be 6"; }
  for r in "$OUT"/go-errs-frag/*.request.json; do
    python3 -I test/checks/contract.py "$r" "${r%.request.json}.fragment.json" > "$OUT/go-errs-contract.log" 2>&1 \
      || { cat "$OUT/go-errs-contract.log"; fail "redeclarations break the extractor contract"; }
  done
  # FR-110: in a file with //line directives (goyacc) a type error counts and a file that does not
  # parse is skipped with a note; a folder whose name is no import path is named as the reason; a
  # pre-release go line is named as it is.
  L="$OUT/go-line"; rm -rf "$L"; mkdir -p "$L/a" "$L/my dir" "$L/rc"
  printf 'module example.com/line\n\ngo 1.26.0\n' > "$L/go.mod"
  printf 'package a\n\n//line parser.y:100\nfunc Gen() int { return undefinedThing }\n' > "$L/a/gen.go"
  printf 'package a\n\n//line other.y:10\nfunc Broken( {\n' > "$L/a/gen2.go"
  printf 'package a\n\nfunc OK() {}\n' > "$L/a/ok.go"
  printf 'package dir\n\nfunc D() {}\n' > "$L/my dir/d.go"
  printf 'module example.com/rc\n\ngo 1.99rc1\n' > "$L/rc/go.mod"; printf 'package rc\n' > "$L/rc/rc.go"
  dv -o "$OUT/go-line.json" "$L" > "$OUT/go-line.log" 2>&1
  python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); sys.exit(not (d["errors"] == 1 and not any(n.get("path") == "a/gen2.go" for n in d["nodes"])))' "$OUT/go-line.json" \
    || { cat "$OUT/go-line.log"; fail "//line files: one type error counts, the file that does not parse is skipped"; }
  grep -q "^go: example.com/line: 1 file(s) skipped - does not parse$" "$OUT/go-line.log" || { cat "$OUT/go-line.log"; fail "//line files: no note for the file that does not parse"; }
  grep -q "^go: example.com/line: 1 file(s) skipped - folder name is no valid import path$" "$OUT/go-line.log" || { cat "$OUT/go-line.log"; fail "a folder that is no import path is not named as the reason"; }
  grep -q "^go: example.com/rc: needs go >= 1.99rc1, skipped$" "$OUT/go-line.log" || { cat "$OUT/go-line.log"; fail "a pre-release go line is not named as it is"; }
  # FR-109: GO111MODULE=off does not change the model.
  GO111MODULE=off dv -o "$OUT/fixture-go-gopath.json" test/fixture-go > "$OUT/fixture-go-gopath.log" 2>&1
  python3 -I test/checks/same_data.py json "$OUT/fixture-go.json" "$OUT/fixture-go-gopath.json" \
    || { cat "$OUT/fixture-go-gopath.log"; fail "GO111MODULE=off changes the Go model"; }
  # FR-109: a devel Go under --trust-project loads the modules (it reports devel go1.28-abc123). The
  # fake is its own GOROOT, so the extractor, which runs the go in GOROOT/bin, asks it too.
  rm -rf "$OUT/develgo"; mkdir -p "$OUT/develgo/bin"; DEVROOT=$(cd "$OUT/develgo" && pwd -P)
  printf '#!/bin/sh\n[ "$1" = version ] && { echo "go version devel go1.28-abc123 Mon Jan 1 linux/amd64"; exit 0; }\n[ "$1 $2" = "env GOVERSION" ] && { echo "devel go1.28-abc123 Mon Jan 1"; exit 0; }\n[ "$1 $2 $3" = "env GOROOT " ] && { echo "%s"; exit 0; }\nexec "%s" "$@"\n' "$DEVROOT" "$REALGO" > "$DEVROOT/bin/go"
  chmod +x "$DEVROOT/bin/go"; DEVELGO="$DEVROOT/bin/go"
  DEPVIEWER_GO="$DEVELGO" dv --trust-project -o "$OUT/fixture-go-devel.json" test/fixture-go/util > "$OUT/fixture-go-devel.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit(not any(n.get("q") == "example.com/util.Sum" for n in json.load(open(sys.argv[1]))["nodes"]))' "$OUT/fixture-go-devel.json" \
    || { cat "$OUT/fixture-go-devel.log"; fail "--trust-project: a devel Go must load the modules"; }
  # FR-109: under --trust-project the go switches toolchains as GOTOOLCHAIN says, and provenance names
  # the Go that loaded each module. This downloads go1.26.1 into an empty module cache, so it runs
  # only with DEPVIEWER_CHECK_NETWORK=1 (CI sets it).
  if [ "${DEPVIEWER_CHECK_NETWORK:-}" = 1 ]; then
    NC="$OUT/gomodcache-network"; [ ! -d "$NC" ] || { chmod -R u+w "$NC"; rm -rf "$NC"; }
    GOMODCACHE="$(pwd -P)/$NC" GOTOOLCHAIN=go1.26.1 GOPROXY=https://proxy.golang.org GOFLAGS=-modcacherw \
      dv --trust-project -o "$OUT/fixture-go-network.json" test/fixture-go > "$OUT/fixture-go-network.log" 2>&1
    python3 -I -c 'import json,sys; a=[x for x in json.load(open(sys.argv[1]))["analysis"] if x["language"]=="go"]; sys.exit(not (len(a)==1 and a[0]["version"]=="1.26.1" and "example.com/shop" in a[0]["modules"]))' "$OUT/fixture-go-network.json" \
      || { cat "$OUT/fixture-go-network.log"; fail "--trust-project: provenance does not name go1.26.1, the Go that loaded the modules"; }
  else
    skip "skipped: the toolchain switch under --trust-project downloads Go (set DEPVIEWER_CHECK_NETWORK=1)"
  fi
else
  skip "skipped: go not installed (set DEPVIEWER_GO)"
fi
}
