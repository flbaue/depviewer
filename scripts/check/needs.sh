# Part of scripts/check.sh, which sources it with the clone as working folder: what several steps
# need, built once per run by the first step that asks for it, so that every step also runs alone.

# need_model: build/fixture.json and build/fixture.html, the Java/Kotlin fixture with its "Layers" view.
need_model() {
  [ -z "${HAVE_MODEL:-}" ] || return 0
  step "scan fixture"
  need_build
  dvb -o "$OUT/fixture.json" test/fixture
  dv -o "$OUT/fixture.html" --views test/fixture-views.json test/fixture 2>/dev/null
  HAVE_MODEL=1
}

# need_ts: build/fixture-ts.json and build/fixture-ts.html, if node is installed.
need_ts() {
  [ -n "$HAVE_TS" ] && [ -z "${HAVE_TS_MODEL:-}" ] || return 0
  dv -o "$OUT/fixture-ts.json" test/fixture-ts
  dv -o "$OUT/fixture-ts.html" test/fixture-ts 2>/dev/null
  HAVE_TS_MODEL=1
}

# need_pub: dart pub get in test/fixture-dart, if dart is installed. Without it the extractor cannot
# resolve the imports between the fixture's packages, so every scan of test/fixture-dart needs it.
need_pub() {
  [ -n "$HAVE_DART" ] && [ -z "${HAVE_PUB:-}" ] || return 0
  (cd test/fixture-dart && "$DART_BIN" pub get --offline >/dev/null)   # no dependencies: works offline
  HAVE_PUB=1
}

# need_dart: build/fixture-dart.json, its log build/fixture-dart.log and build/fixture-dart.html, if dart is installed.
need_dart() {
  [ -n "$HAVE_DART" ] && [ -z "${HAVE_DART_MODEL:-}" ] || return 0
  need_pub
  dv -o "$OUT/fixture-dart.json" test/fixture-dart 2> "$OUT/fixture-dart.log" || { cat "$OUT/fixture-dart.log"; fail "Dart scan failed"; }
  dv -o "$OUT/fixture-dart.html" test/fixture-dart 2>/dev/null
  HAVE_DART_MODEL=1
}

# need_dart_errors: build/fixture-dart-bare.{json,html}, a copy of the Dart fixture before dart pub
# get, and build/fixture-dart-got.{json,html}, the same copy after it (FR-119), if dart is installed.
need_dart_errors() {
  [ -n "$HAVE_DART" ] && [ -z "${HAVE_DART_ERRORS:-}" ] || return 0
  D="$OUT/dart-errors"; rm -rf "$D" && cp -R test/fixture-dart "$D"
  find "$D" -name .dart_tool -prune -exec rm -rf {} +
  find "$D" -name pubspec.lock -exec rm -f {} +
  for state in bare got; do
    [ $state = bare ] || (cd "$D" && "$DART_BIN" pub get --offline >/dev/null)
    for f in json html; do
      dv -o "$OUT/fixture-dart-$state.$f" "$D" 2> "$OUT/fixture-dart-$state.log" || { cat "$OUT/fixture-dart-$state.log"; fail "Dart scan failed ($state)"; }
    done
  done
  HAVE_DART_ERRORS=1
}

# need_go: build/fixture-go.json, its log build/fixture-go.log and build/fixture-go.html, if go is installed.
need_go() {
  [ -n "$HAVE_GO" ] && [ -z "${HAVE_GO_MODEL:-}" ] || return 0
  dv -o "$OUT/fixture-go.json" test/fixture-go 2> "$OUT/fixture-go.log" || { cat "$OUT/fixture-go.log"; fail "Go scan failed"; }
  dv -o "$OUT/fixture-go.html" test/fixture-go 2>/dev/null
  HAVE_GO_MODEL=1
}

# need_javas: build/badjava/java, a java that cannot run, and build/logjava, the real java logging
# its arguments to build/java-args.log; J is the real java.
need_javas() {
  J=$DV_JAVA
  mkdir -p "$OUT/badjava" && printf '#!/bin/sh\necho "this java is broken" >&2\nexit 1\n' > "$OUT/badjava/java" && chmod +x "$OUT/badjava/java"
  printf '#!/bin/sh\necho "$@" >> "%s"\nexec "%s" "$@"\n' "$(pwd -P)/$OUT/java-args.log" "$J" > "$OUT/logjava" && chmod +x "$OUT/logjava"
}

# rules <file> <rules JSON>: test/fixture-architecture.json with its rules replaced.
rules() { python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); a["views"][0]["rules"]=json.loads(sys.argv[2]); json.dump(a,open(sys.argv[1],"w"),indent=1)' "$1" "$2"; }

# need_views: the architecture files in V=build/views that the rules step checks and the UI scenarios open.
need_views() {
  V="$OUT/views"
  [ -z "${HAVE_VIEWS:-}" ] || return 0
  rm -rf "$V"; mkdir -p "$V"
  rules "$V/forbid.json" '[{"id": "no-app-infra", "kind": "forbid", "from": "app", "to": "infra"}, {"id": "split", "kind": "independent", "groups": ["app", "infra"]}]'
  rules "$V/ungrouped.json" '[{"id": "all-grouped", "kind": "no-ungrouped"}]'
  # exclude.json: dom excludes Status.java with "!", and its package is assigned to dom by hand.
  python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); v=a["views"][0]; d=[g for g in v["groups"] if g["id"]=="dom"][0]; d["match"]=["!path:**/Status.java"]; v["assign"]["P:fixture:com.example.domain"]="dom"; v["rules"]=[{"id": "svc-dom", "kind": "forbid", "from": "svc", "to": "dom"}]; json.dump(a,open(sys.argv[1],"w"))' "$V/exclude.json"
  # levels.json: com.example.domain assigned to svc by hand. Its subpackage event is still selected by
  # dom's pattern, and Status.java, which dom excludes, inherits svc (FR-028).
  python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); v=a["views"][0]; d=[g for g in v["groups"] if g["id"]=="dom"][0]; d["match"]=["package:com.example.domain.**", "!path:**/Status.java"]; v["assign"]["P:fixture:com.example.domain"]="svc"; v["rules"].append({"id": "app-svc", "kind": "forbid", "from": "app", "to": "svc"}); json.dump(a,open(sys.argv[1],"w"))' "$V/levels.json"
  # fields.json: $schema, exclude and fields depviewer does not know, in the file, a view and a group (FR-026).
  python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); a={"$schema": "https://example.com/architecture.schema.json", "exclude": ["generated/**"], **a, "x-owner": {"team": "shop"}}; v=a["views"][0]; v["x-note"]="view"; v["groups"][0]["x-note"]="group"; json.dump(a,open(sys.argv[1],"w"))' "$V/fields.json"
  HAVE_VIEWS=1
}

# dvb <arguments...>: build/depviewer, which scripts/build.sh built, run like dv, with its jar (FR-108).
dvb() { DV_JVM="$(pwd -P)/$OUT/depviewer.jar" dvenv "$(pwd -P)/$OUT/depviewer" "$@"; }

# need_build: build/depviewer.jar and build/depviewer, as scripts/build.sh builds them in a clone (FR-108).
need_build() {
  [ -z "${HAVE_BUILD:-}" ] || return 0
  scripts/build.sh > "$OUT/build.log" 2>&1 || { cat "$OUT/build.log"; fail "scripts/build.sh failed"; }
  HAVE_BUILD=1
}
