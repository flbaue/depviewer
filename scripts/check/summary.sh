# skip <message>: says that a check did not run, and why; the run ends with the list of them, so a
# missing toolchain (e.g. Node from a version manager that is not on the PATH) is not mistaken for a pass.
SKIPPED= STEP=
skip() {
  if [ -n "${DEPVIEWER_SKIP_LOG:-}" ]; then printf '%s: %s\n' "$STEP" "$*" >> "$DEPVIEWER_SKIP_LOG"; fi
  echo "$*"; SKIPPED="$SKIPPED
  - $STEP: $*"; }

finish_checks() {
  if [ -n "$SKIPPED" ]; then
    if [ "${DEPVIEWER_CHECK_STRICT:-0}" = 1 ]; then
      fail "required checks did not run:$SKIPPED"
    fi
    printf '\nAll checks passed, but these did not run (CI runs them all):%s\n' "$SKIPPED"
  else
    printf '\nAll checks passed.\n'
  fi
}
