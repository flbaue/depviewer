# Part of scripts/check.sh, which sources it with the clone as working folder: Template markers, contrast, wiki IDs, file sizes and the model comparison.
# Each step is a function step_<name>; its body is not indented.

step_go() {
step "vet, test and lint the Go core (spec/wiki/building-blocks/BB-016-go-scanner-core.md)"
go vet ./...
go test ./...
# The Go extractor is a module of its own, which ./... leaves out (vet, unit tests); describe.go is vetted on its own,
# as it is a program of its own (go:build ignore).
[ -z "$(gofmt -l extractors/go/*.go)" ] || fail "gofmt: $(gofmt -l extractors/go/*.go)"
(cd extractors/go && GOWORK=off GOFLAGS=-mod=vendor go vet . && GOWORK=off go vet describe.go &&
  GOWORK=off GOFLAGS=-mod=vendor go test .)
# The linter reads the export data of the Go that runs the build, so it must be built with a Go of
# the same minor version or a newer one: install it with
# `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v$GOLANGCI_VERSION`.
# Its release binaries are built with an older Go than go.mod names.
minor() { sed -n 's/^go\([0-9]*\.[0-9]*\).*/\1/p'; }
built=$(golangci-lint version 2>/dev/null | sed -n "s/.*version $GOLANGCI_VERSION built with \(go[0-9.]*\).*/\1/p" | minor)
need=$(go env GOVERSION | minor)
if [ -n "$built" ] && [ "$(printf '%s\n%s\n' "$need" "$built" | sort -V | head -1)" = "$need" ]; then
  golangci-lint run ./...
else
  skip "lint skipped: golangci-lint $GOLANGCI_VERSION built with $(go env GOVERSION) or newer not installed (spec/wiki/quality-requirements/QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10.md)"
fi
}

step_template() {
step "template markers"
for m in '/\*DEPS_DATA\*/null' '/\*DEPS_VIEWS\*/null' '/\*DEPS_EDIT\*/null'; do
  n=$(grep -c "$m" "$VIEWER" || true)
  [ "$n" = 1 ] || fail "the viewer in viewer/ must contain $m exactly once (found $n)"
done
echo ok

step "viewer contrast (spec/wiki/quality-requirements/QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen.md)"
python3 -I test/checks/viewer_contrast.py "$VIEWER"

step "viewer script syntax"
if command -v node >/dev/null 2>&1; then
  python3 -I -c 'import sys; s=open(sys.argv[1]).read(); a=s.index("<script>")+8; print(s[a:s.index("</script>")])' "$VIEWER" > "$OUT/viewer.js"
  node --check "$OUT/viewer.js"
  echo ok
else
  skip "skipped: node not installed"
fi
}


step_wiki() {
step "wiki IDs (spec/custom/conventions.md)"
python3 -I test/checks/wiki_ids.py --self-test
python3 -I test/checks/wiki_ids.py spec
# The deterministic steps of the sys42-inspect skill: links, related, source drift
# and the metamodel. Delivery drift stays with the manual inspect run.
python3 -I test/checks/wiki_links.py --self-test
python3 -I test/checks/wiki_links.py spec
if python3 -I -c 'import yaml' 2>/dev/null; then
  # Every test_ function of the script tests, not only those their __main__ calls.
  (cd spec && env -u GIT_DIR -u GIT_WORK_TREE -u GIT_INDEX_FILE -u GIT_OBJECT_DIRECTORY python3 -I -c '
import importlib.util, sys
from pathlib import Path
sys.path.insert(0, "_system/scripts")
ran = 0
for path in sorted(Path("_system/scripts/tests").glob("test_*.py")):
    spec = importlib.util.spec_from_file_location(path.stem, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    for name in sorted(n for n in vars(module) if n.startswith("test_")):
        getattr(module, name)()
        ran += 1
if ran == 0:
    sys.exit("no test_ function found in _system/scripts/tests")
print(f"ok ({ran} tests)")
' >"../$OUT/wiki-tests.log" 2>&1) || { cat "$OUT/wiki-tests.log"; fail "the tests of spec/_system/scripts"; }
  tail -n 1 "$OUT/wiki-tests.log"
  (cd spec && python3 _system/scripts/metamodel-lint.py) || fail "metamodel-lint.py"
else
  skip "wiki scripts skipped: PyYAML not installed"
fi
# The rules of CI's change classifier (.github/workflows/check.yml).
scripts/ci-changes.sh --self-test
python3 -I scripts/check-workflow.py
python3 -I test/checks/release_workflow.py   # the token of the Homebrew tap (ISS-214)
}

step_sizes() {
step "file sizes (spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md)"
python3 -I test/checks/file_sizes.py --self-test
python3 -I test/checks/file_sizes.py .
}

step_same_data() {
step "comparison of two models (spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md)"
# Rule 3 of AGENTS.md and the CI job on Windows compare models through test/checks/same_data.py: it
# must pass the same data in another format or order and catch a change.
S="$OUT/same-data"; rm -rf "$S"; mkdir -p "$S"
samedata() { python3 -I test/checks/same_data.py "$@" > "$S/out" 2>&1; }
printf '{"generated": "a", "n": [1.0, true, "x"], "o": {"a": 1, "b": null}}' > "$S/first.json"
printf '{"o":{"b":null,"a":1E0},"n":[1,true,"x"],"generated":"b"}' > "$S/second.json"
samedata json "$S/first.json" "$S/second.json" || fail "same_data.py: the same data in another format differs: $(cat "$S/out")"
printf '{"format": 1, "model": {"title": "t", "generated": "a"}}' > "$S/first.json"
printf '{"format": 1, "model": {"title": "t", "generated": "b"}}' > "$S/second.json"
samedata json "$S/first.json" "$S/second.json" || fail "same_data.py: a report differs in model.generated: $(cat "$S/out")"
printf '{"format": 1, "model": {"title": "u", "generated": "b"}}' > "$S/second.json"
! samedata json "$S/first.json" "$S/second.json" || fail "same_data.py missed a change in a report's model"
printf '{"generated": "a", "n": [1.0, true, "x"], "o": {"a": 1, "b": null}}' > "$S/first.json"
for changed in '{"n": [1, 1, "x"], "o": {"a": 1, "b": null}}' '{"n": [2, true, "x"], "o": {"a": 1, "b": null}}' \
  '{"n": [1, true, "y"], "o": {"a": 1, "b": null}}' '{"n": [1, true], "o": {"a": 1, "b": null}}' '{"n": [1, true, "x"], "o": {"a": 1}}'; do
  printf '%s' "$changed" > "$S/second.json"
  ! samedata json "$S/first.json" "$S/second.json" || fail "same_data.py missed a change: $changed"
done
m() { printf '{"generated": "%s", "edgeKinds": ["uses", "call"], "nodes": [%s], "edges": [%s]}' "$1" "$2" "$3"; }
N='{"n": "m", "k": "module"}, {"n": "A", "k": "class", "p": 0, "q": "A"}, {"n": "B", "k": "class", "p": 0, "q": "B"}, {"n": "C", "k": "class", "p": 0, "q": "C"}'
m a "$N" '[1, 2, 0, 1, [3]], [2, 3, 1, 2, [4, 5]]' > "$S/linux.json"
m b '{"n": "m", "k": "module"}, {"n": "C", "k": "class", "p": 0, "q": "C"}, {"n": "B", "k": "class", "p": 0, "q": "B"}, {"n": "A", "k": "class", "p": 0, "q": "A"}' \
  '[2, 1, 1, 2, [4, 5]], [3, 2, 0, 1, [3]]' > "$S/windows.json"
samedata json-unordered "$S/linux.json" "$S/windows.json" || fail "same_data.py json-unordered: the same model in another order differs: $(cat "$S/out")"
! samedata json "$S/linux.json" "$S/windows.json" || fail "same_data.py json: another order is the same"
for changed in "$N|[1, 3, 0, 1, [3]], [2, 3, 1, 2, [4, 5]]" "$N|[1, 2, 1, 1, [3]], [2, 3, 1, 2, [4, 5]]" \
  "$N|[1, 2, 0, 1, [3]], [2, 3, 1, 2, [4, 6]]" "$N|[1, 2, 0, 1, [3]]" "${N%, \{\"n\": \"C\"*}, {\"n\": \"C\", \"k\": \"class\", \"p\": 2, \"q\": \"C\"}|[1, 2, 0, 1, [3]], [2, 3, 1, 2, [4, 5]]" \
  "$N, {\"n\": \"C\", \"k\": \"class\", \"p\": 0, \"q\": \"C\"}|[1, 2, 0, 1, [3]], [2, 3, 1, 2, [4, 5]]"; do
  m b "${changed%%|*}" "${changed#*|}" > "$S/windows.json"
  ! samedata json-unordered "$S/linux.json" "$S/windows.json" || fail "same_data.py json-unordered missed a change: $changed"
done
m b "$N, {\"n\": \"C\", \"k\": \"class\", \"p\": 0, \"q\": \"C\"}" '[1, 2, 0, 1, [3]]' > "$S/windows.json"
! samedata json-unordered "$S/windows.json" "$S/windows.json" && grep -q "two nodes have the key" "$S/out" || fail "same_data.py json-unordered: no error on two nodes with one key"
echo ok
}
