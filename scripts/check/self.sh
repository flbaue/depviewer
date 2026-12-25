# Part of scripts/check.sh, which sources it with the clone as working folder: the step self.

# The options of check.sh, its list of steps, the parts CI runs, and how it finds the JDK.
step_self() {
  step "check.sh itself"
  [ "$(scripts/check.sh --list | cut -f1)" = "$names" ] || fail "check.sh --list does not show the steps"
  # A step function that STEPS does not list would never run.
  defined=$(sed -n 's/^step_\([a-z0-9_]*\)() {$/\1/p' scripts/check/*.sh | sort)
  [ "$defined" = "$(printf '%s\n' "$names" | tr - _ | sort)" ] || fail "the step functions in scripts/check/ and STEPS in check.sh differ: $(echo $defined)"
  # CI runs the parts instead of the whole script: together they hold each step once.
  [ "$(for part in kotlin output rest; do scripts/check.sh --steps "$part"; done | sort)" = "$(printf '%s\n' "$names" | sort)" ] \
    || fail "the parts of check.sh --steps do not hold each step exactly once"
  parts=$(sed -n 's/^ *part: \[\(.*\)\]$/\1/p' .github/workflows/check.yml)
  [ "$parts" = "kotlin, output, rest" ] || fail "the check job of check.yml runs the parts '$parts', expected 'kotlin, output, rest'"
  set +e; scripts/check.sh --steps no-such-part > "$OUT/steps.log" 2>&1; got=$?; set -e
  [ "$got" = 2 ] || { cat "$OUT/steps.log"; fail "check.sh --steps with an unknown part: exit $got, expected 2"; }
  for bad in 'j.m' '.*'; do   # a name is a name, not a pattern
    set +e; scripts/check.sh "$bad" > "$OUT/steps.log" 2>&1; got=$?; set -e
    [ "$got" = 2 ] || { cat "$OUT/steps.log"; fail "check.sh '$bad': exit $got, expected 2"; }
  done
  set +e; scripts/check.sh no-such-step > "$OUT/steps.log" 2>&1; got=$?; set -e
  [ "$got" = 2 ] && grep -q "unknown step 'no-such-step'" "$OUT/steps.log" || { cat "$OUT/steps.log"; fail "check.sh with an unknown step: exit $got, expected 2"; }
  # A version manager's shim (jenv, asdf) first on the PATH, a script that runs the JDK's java: the JDK is found.
  mkdir -p "$OUT/shim" && printf '#!/bin/sh\nexec "%s" "$@"\n' "$DV_JAVA" > "$OUT/shim/java" && chmod +x "$OUT/shim/java"
  [ "$(PATH="$(pwd -P)/$OUT/shim:$PATH"; jdk_home)" = "$DV_JDK" ] || fail "check.sh: the JDK behind a shim java on the PATH is not found"
  # No step looks up java, javac, jlink or jar on the PATH (command -v, which, type -p, tools, readlink -f):
  # one there may be a shim that picks another JDK, or that does not run from the narrow PATH a step sets
  # (scripts/check/build.sh). A step takes them from DV_JDK, or calls javac or jar by name with the full PATH.
  git grep -nE "(command -v|which|type -p)( --)? [\"']?(java|javac|jlink|jar)([^a-z]|\$)|readlink -f|^[[:space:]]*tools .* (java|javac|jlink|jar)([^a-z]|\$)" \
    -- scripts/check ':!scripts/check/self.sh' > "$OUT/java-path.log" \
    && { cat "$OUT/java-path.log"; fail "check.sh: a step looks up java, javac, jlink or jar on the PATH instead of using DV_JDK"; }
  echo ok
}
