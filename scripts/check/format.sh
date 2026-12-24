# Part of scripts/check.sh, which sources it with the clone as working folder: the versioned format of
# the model and the models from before it (FR-160). finish() in test/checks/common.py checks the
# fields of every fixture's model.

step_format() {
step "the model's format (spec/wiki/functional-requirements/FR-160-write-the-model-in-one-versioned-format.md)"
F="$OUT/format-step"; rm -rf "$F"; mkdir -p "$F"
format_versions
format_skipped
format_ecosystems
echo ok
}

# A model from before format 1 gives the same report, but does not say what was skipped (FR-145). A newer one is refused, and a changed key counts.
format_versions() {
need_model
M="$OUT/fixture.json"
python3 -I test/checks/format.py old "$M" "$F/old.json"
for m in "$M" "$F/old.json"; do
  expect 1 'layering' --allow-incomplete --format json --rules test/fixture-architecture.json --model "$m"
  cp "$OUT/check.log" "$F/$(basename "$m" .json).report"
done
sed 's/"gaps":{"skipped":null/"gaps":{"skipped":[]/' "$F/old.report" | cmp - "$F/fixture.report" || fail "a model without format gives another report"
python3 -I test/checks/format.py set "$M" "$F/newer.json" 2
expect 2 'format 2, this depviewer reads up to format 1' --rules test/fixture-architecture.json --model "$F/newer.json"
expect 2 'format 2, this depviewer reads up to format 1' --rules test/fixture-architecture.json --model "$M" --before "$F/newer.json"
K=F:fixture:src/main/java/com/example/domain/Order.java
python3 -I test/checks/format.py key "$M" "$F/key.json" "$K" F:fixture:changed
rule='"groups": [{"id": "a", "name": "A"}, {"id": "b", "name": "B"}], "rules": [{"id": "r", "kind": "forbid", "from": "a", "to": "b"}]'
printf '{"views": [{"id": "v", %s, "assign": {"F:fixture:changed": "a", "P:fixture:com.example.service": "b"}}]}' "$rule" > "$F/key-rules.json"
expect 1 'a -> b' --rules "$F/key-rules.json" --model "$F/key.json"
expect 0 'errors: 0' --rules "$F/key-rules.json" --model "$M"
}

# The Go module is in the model, and the Dart module is listed with the reason.
format_skipped() {
if [ -z "$HAVE_GO" ]; then skip "case without a Dart SDK skipped: go not installed (set DEPVIEWER_GO)"; return 0; fi
P="$F/two"; mkdir -p "$P/srv" "$P/app/lib" "$F/bin"
printf 'module example.com/srv\n\ngo 1.21\n' > "$P/srv/go.mod"
printf 'package srv\n\nimport "os"\n\nfunc Home() string { return os.Getenv("HOME") }\n' > "$P/srv/srv.go"
printf 'name: shop\nenvironment:\n  sdk: ">=3.0.0 <4.0.0"\n' > "$P/app/pubspec.yaml"
printf 'int one() => 1;\n' > "$P/app/lib/one.dart"
ln -sf "$(command -v "$GO_BIN")" "$F/bin/go"
PATH="$(pwd -P)/$F/bin:/usr/bin:/bin" DEPVIEWER_DART= dv -o "$P.json" "$P" > "$P.log" 2>&1 || { cat "$P.log"; fail "scan without a Dart SDK failed"; }
python3 -I test/checks/format.py skipped "$P.json" "shop=dart=no supported Dart SDK found" || { cat "$P.log"; exit 1; }
}

# Go and Node both have a package os: one element that names both.
format_ecosystems() {
if [ -z "$HAVE_GO" ] || [ -z "$HAVE_TS" ]; then skip "case with two ecosystems skipped: go or node not installed (set DEPVIEWER_GO, DEPVIEWER_NODE)"; return 0; fi
need_ts
P="$F/os"; mkdir -p "$P/srv" "$P/web/src" "$P/web/node_modules/@types/node"
printf '{"name": "@types/node", "version": "24.0.0", "types": "index.d.ts"}\n' > "$P/web/node_modules/@types/node/package.json"
printf 'declare module "os" { export function homedir(): string; }\n' > "$P/web/node_modules/@types/node/index.d.ts"
cp "$F/two/srv/go.mod" "$F/two/srv/srv.go" "$P/srv"
printf '{"name": "web"}\n' > "$P/web/package.json"
printf '/// <reference types="node" />\nimport * as os from "os";\nexport const home = () => os.homedir();\n' > "$P/web/src/home.ts"
dv -o "$P.json" "$P" > "$P.log" 2>&1 || { cat "$P.log"; fail "scan of a Go and a Node module failed"; }
python3 -I test/checks/format.py eco "$P.json" os npm,go
}
