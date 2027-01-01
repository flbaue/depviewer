# Part of scripts/check.sh: depviewer edit
# (spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md).

step_edit() {
step "edit mode (spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md, spec/wiki/quality-requirements/QR-015-edit-mode-answers-only-its-own-browser-tab.md)"
E="$OUT/edit"; rm -rf "$E"; mkdir -p "$E/bin"
cp -R test/fixture "$E/shop"
dv -o "$E/plain.html" "$E/shop" 2>/dev/null
cp -R test/fixture "$E/ruled"; cp test/fixture-architecture.json "$E/ruled/architecture.json"
printf '["layers|gone|x"]' > "$E/ruled/baseline.json"
expect 1 'errors: ' --out "$E/ruled.html" "$E/ruled"
printf '{"views": [' > "$E/broken.json"
dvenv python3 -I test/checks/edit.py "$E" "$DV_GO"
echo ok
}
