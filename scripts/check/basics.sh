# Part of scripts/check.sh, which sources it with the clone as working folder: Template markers, contrast, wiki IDs, file sizes and the model comparison.

step "template markers"
for m in '/\*DEPS_DATA\*/null' '/\*DEPS_VIEWS\*/null'; do
  n=$(grep -c "$m" "$VIEWER" || true)
  [ "$n" = 1 ] || fail "the viewer in viewer/ must contain $m exactly once (found $n)"
done
echo ok

step "viewer contrast (spec/wiki/quality-requirements/QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen.md)"
python3 -I test/checks/viewer_contrast.py "$VIEWER"

step "wiki IDs (spec/AGENTS.md, Commit policy)"
python3 -I test/checks/wiki_ids.py --self-test
python3 -I test/checks/wiki_ids.py spec

step "file sizes (spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md)"
python3 -I test/checks/file_sizes.py --self-test
python3 -I test/checks/file_sizes.py .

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
