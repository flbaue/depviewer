# Part of scripts/check.sh, which sources it with the clone as working folder: query, misuse of the command line and the agent docs.
# Each step is a function step_<name>; its body is not indented.

step_query() {
need_model
step "query (spec/wiki/functional-requirements/FR-045-query-dependents-dependencies-paths-and-cycles.md)"
Q="$OUT/query"; rm -rf "$Q"; mkdir -p "$Q"
# qx <exit code> <file> <query arguments...>: runs a query, keeps its output in $Q/<file> and checks the exit code.
qx() {
  want=$1 name=$2; shift 2
  set +e; dv query "$@" > "$Q/$name" 2> "$Q/$name.err"; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$Q/$name" "$Q/$name.err"; fail "query $*: exit $got, expected $want"; }
}
FM="$OUT/fixture.json"
D=package:com.example.domain
qx 0 path.json path $D package:com.example.service --model "$FM" --format json
qx 0 dependents.json dependents $D --model "$FM" --format json
qx 0 deps-notests.json dependencies $D --no-tests --model "$FM" --format json
qx 0 deps-scan-notests.json dependencies $D --no-tests --format json test/fixture
qx 0 deps.json dependencies $D --model "$FM" --format json
qx 0 deps-file.json dependencies $D --no-tests --level file --model "$FM" --format json
qx 0 collection.json dependents ext:java.util.Collection --model "$FM" --format json
qx 0 cycles.json cycles --level package --model "$FM" --format json
qx 1 nopath.json path package:com.example.service package:com.example.app --model "$FM" --format json
python3 -I test/checks/query.py "$Q"
qx 0 path.txt path $D package:com.example.service --model "$FM"
grep -qx 'com.example.domain -> com.example.service' "$Q/path.txt" \
  && grep -qx '  com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double)  call  src/main/java/com/example/domain/Order.java:[0-9]*' "$Q/path.txt" \
  || { cat "$Q/path.txt"; fail "query path: text output"; }
qx 1 nopath.txt path package:com.example.service package:com.example.app --model "$FM"
grep -qx 'no path from package:com.example.service to package:com.example.app' "$Q/nopath.txt" || { cat "$Q/nopath.txt"; fail "query path: no path text"; }
qx 2 nothing.txt dependents package:com.example.nothing --model "$FM"
grep -q 'selects nothing' "$Q/nothing.txt.err" || { cat "$Q/nothing.txt.err"; fail "query: a selector that selects nothing"; }
qx 2 cp.txt dependents $D --cp x.jar --model "$FM"
grep -q -- '--cp only applies when query scans project directories' "$Q/cp.txt.err" || { cat "$Q/cp.txt.err"; fail "query: --cp with --model"; }
# --no-tests on a model drops what only test code makes, as a scan with --no-tests does.
qx 0 junit.txt dependents ext:org.junit.jupiter.api --model "$FM"
for w in model scan; do
  if [ $w = model ]; then qx 2 junit-$w.txt dependents ext:org.junit.jupiter.api --no-tests --model "$FM"
  else qx 2 junit-$w.txt dependents ext:org.junit.jupiter.api --no-tests test/fixture; fi
  grep -q '"ext:org.junit.jupiter.api" selects nothing' "$Q/junit-$w.txt.err" || { cat "$Q/junit-$w.txt.err"; fail "query --no-tests on a $w: JUnit still selectable"; }
done
qx 2 broken.txt cycles --model "$Q/nothing.txt.err"
grep -q 'not a depviewer model\|cannot read\|invalid' "$Q/broken.txt.err" || { cat "$Q/broken.txt.err"; fail "query: a broken model"; }
# query allowed (spec/wiki/functional-requirements/FR-081-ask-whether-a-dependency-is-allowed.md): either answer exits 0.
R="--rules test/fixture-architecture.json"
qx 0 allowed-svc-infra.json allowed package:com.example.service package:com.example.infra $R --model "$FM" --format json
qx 0 allowed-svc-infra-scan.json allowed package:com.example.service package:com.example.infra $R --format json test/fixture
qx 0 allowed-dom-svc.json allowed $D package:com.example.service $R --model "$FM" --format json
qx 0 allowed-app-svc.json allowed package:com.example.app package:com.example.service $R --model "$FM" --format json
qx 0 allowed-dom-java.json allowed $D ext:java.util $R --model "$FM" --format json
qx 0 allowed-dom-junit.json allowed $D ext:org.junit.jupiter.api $R --model "$FM" --format json
python3 -I test/checks/allowed.py "$Q"
qx 0 allowed.txt allowed package:com.example.service package:com.example.infra $R --model "$FM"
grep -qx 'not allowed: package:com.example.service -> package:com.example.infra' "$Q/allowed.txt" \
  && grep -qx '  layering (layers, view layers): svc -> infra' "$Q/allowed.txt" \
  && grep -qx '  no-pkg-cycles (no-cycles, view layers): closes a cycle of com.example.domain, com.example.infra, com.example.service' "$Q/allowed.txt" \
  || { cat "$Q/allowed.txt"; fail "query allowed: text output"; }
qx 0 allowed-yes.txt allowed package:com.example.app package:com.example.service $R --model "$FM"
grep -qx 'allowed: package:com.example.app -> package:com.example.service breaks no rule' "$Q/allowed-yes.txt" || { cat "$Q/allowed-yes.txt"; fail "query allowed: the allowed text"; }
qx 2 allowed-norules.txt allowed $D package:com.example.service --model "$FM"
grep -q 'query allowed --model needs --rules' "$Q/allowed-norules.txt.err" || { cat "$Q/allowed-norules.txt.err"; fail "query allowed --model without --rules"; }
qx 2 allowed-noarch.txt allowed $D package:com.example.service test/fixture
grep -q 'no architecture.json in test/fixture (pass --rules <file>)' "$Q/allowed-noarch.txt.err" || { cat "$Q/allowed-noarch.txt.err"; fail "query allowed without an architecture file"; }
# Every query takes --rules, for its "exclude" list (FR-116); with --model nothing is scanned.
qx 0 rules-dependents.txt dependents $D $R --model "$FM"
qx 0 plain-dependents.txt dependents $D --model "$FM"
cmp -s "$Q/rules-dependents.txt" "$Q/plain-dependents.txt" || fail "query dependents --rules --model: another answer than without --rules"
qx 2 allowed-view.txt allowed $D package:com.example.service $R --view nope --model "$FM"
grep -q 'no view "nope" with rules in test/fixture-architecture.json' "$Q/allowed-view.txt.err" || { cat "$Q/allowed-view.txt.err"; fail "query allowed --view nope"; }
qx 2 allowed-one.txt allowed $D --model "$FM"
grep -q 'allowed needs two selectors' "$Q/allowed-one.txt.err" || { cat "$Q/allowed-one.txt.err"; fail "query allowed with one selector"; }
echo ok
}

step_describe() {
step "describe (spec/wiki/functional-requirements/FR-082-describe-the-architecture-in-a-few-lines.md)"
DS="$OUT/describe"; rm -rf "$DS"; mkdir -p "$DS"
# dx <exit code> <file> <describe arguments...>: runs describe, keeps its output in $DS/<file> and checks the exit code.
dx() {
  want=$1 name=$2; shift 2
  set +e; dv describe "$@" > "$DS/$name" 2> "$DS/$name.err"; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$DS/$name" "$DS/$name.err"; fail "describe $*: exit $got, expected $want"; }
}
dx 0 fixture.txt --rules test/fixture-architecture.json
python3 -I test/checks/describe.py test/fixture-architecture.json "$DS/fixture.txt"
# Without --rules, architecture.json in the project folder, as check finds it, by default the current one.
cp -R test/fixture "$DS/shop"; cp test/fixture-architecture.json "$DS/shop/architecture.json"
dx 0 shop.txt "$DS/shop"
set +e; (cd "$DS/shop" && dv describe) > "$DS/here.txt" 2>&1; got=$?; set -e
[ "$got" = 0 ] || { cat "$DS/here.txt"; fail "describe in the project folder: exit $got"; }
# The same text, apart from the first line, which names the file.
for f in shop here; do
  [ "$(tail -n +2 "$DS/$f.txt")" = "$(tail -n +2 "$DS/fixture.txt")" ] && head -1 "$DS/$f.txt" | grep -q 'architecture.json' \
    || { diff "$DS/fixture.txt" "$DS/$f.txt"; fail "describe of architecture.json in the project folder ($f)"; }
done
dx 0 view.txt --rules test/fixture-architecture.json --view layers
cmp -s "$DS/view.txt" "$DS/fixture.txt" || { diff "$DS/fixture.txt" "$DS/view.txt"; fail "describe --view layers"; }
# Invalid input exits 2 with its reason.
dx 2 noarch.txt test/fixture
grep -q 'no architecture.json in test/fixture (pass --rules <file>)' "$DS/noarch.txt.err" || { cat "$DS/noarch.txt.err"; fail "describe without an architecture file"; }
dx 2 noview.txt --rules test/fixture-architecture.json --view nope
grep -q 'no view "nope" in test/fixture-architecture.json' "$DS/noview.txt.err" || { cat "$DS/noview.txt.err"; fail "describe --view nope"; }
printf '{"version": 2, "views": []}' > "$DS/v2.json"
dx 2 v2.txt --rules "$DS/v2.json"
grep -q 'version 2 is not supported' "$DS/v2.txt.err" || { cat "$DS/v2.txt.err"; fail "describe of a version 2 file"; }
dx 2 option.txt --nope
grep -q 'unknown option --nope' "$DS/option.txt.err" || { cat "$DS/option.txt.err"; fail "describe --nope"; }
dx 0 help.txt --help
grep -q '^Usage: depviewer describe' "$DS/help.txt" || { cat "$DS/help.txt"; fail "describe --help"; }
echo ok
}

step_misuse() {
step "misuse of the command line (spec/wiki/functional-requirements/FR-078-reject-misuse-of-the-command-line-with-exit-code-2.md)"
M="$(pwd -P)/$OUT/misuse"; rm -rf "$M"; mkdir -p "$M/run" "$M/empty"; touch "$M/empty/README.md"
fx="$(pwd -P)/test/fixture"
# mx <exit code> <text> <arguments...>: runs the core in $M/run, which must stay empty unless it exits 0.
mx() {
  want=$1 text=$2; shift 2
  set +e; (DEPVIEWER_HOME="$(pwd -P)" DV_JVM="$(pwd -P)/$OUT/classes"; cd "$M/run" && dv "$@") > "$M/out.log" 2>&1; got=$?; set -e
  [ "$got" = "$want" ] && grep -qF -- "$text" "$M/out.log" || { cat "$M/out.log"; fail "depviewer $*: exit $got, expected $want and '$text'"; }
  [ "$want" = 0 ] || [ -z "$(ls -A "$M/run")" ] || { ls -A "$M/run"; fail "depviewer $*: wrote a file"; }
}
mx 2 'unknown option --bogus' --bogus "$fx"
mx 2 '-o needs a value' -o
# FR-147: scripts written for an earlier version learn that the option is gone.
mx 2 '--trust-project is no longer needed' --trust-project .
mx 2 'unknown command "helpp" (check, query, describe, init, changes, edit, mcp, or a folder to scan)' helpp
mx 2 'the output file must end in .html, .htm or .json' -o x.txt --no-tests "$fx"
mx 2 'not a directory: /nonexistent' "$fx" /nonexistent
mx 2 '--rules /nonexistent.json: no such file' --rules /nonexistent.json "$fx"
# FR-157: so do those written for --views.
mx 2 '--views is gone: use --rules <file>' --views x.json "$fx"
mx 2 '--template /nonexistent.html: no such file' --template /nonexistent.html "$fx"
mx 2 'the viewer file must end in .html or .htm' check --out report.json --rules "$(pwd -P)/test/fixture-architecture.json" "$fx"
mx 1 'no source files found' "$M/empty"
mx 1 'cannot write /nonexistent/x.html: ' -o /nonexistent/x.html --no-tests "$fx"
mx 0 '-> ' -o deps.JSON --no-tests "$fx"
head -c1 "$M/run/deps.JSON" | grep -q '{' || fail "-o deps.JSON did not write the model"
mx 0 '-> ' -o deps.htm --no-tests "$fx"
grep -q '<html' "$M/run/deps.htm" || fail "-o deps.htm did not write the viewer"
mx 0 '-> ' -o out.html --no-tests "$fx"
dv query dependents package:com.example.domain test/fixture > "$M/query.log" 2>&1 || { cat "$M/query.log"; fail "query on a scan failed"; }
grep -q '^[0-9]* types, [0-9]* members' "$M/query.log" || { cat "$M/query.log"; fail "query printed no summary of its scan"; }
grep -q 'depviewer-check\| -> /' "$M/query.log" && { cat "$M/query.log"; fail "query names its temporary model"; }
echo ok
}

# as_command <folder>: the core under test as a command named depviewer that runs in any folder.
as_command() {
  mkdir -p "$1"
  printf '#!/bin/sh\nexec env DEPVIEWER_HOME="%s" DEPVIEWER_JVM_EXTRACTOR="%s" DEPVIEWER_KOTLIN="%s" JAVA_HOME="%s" "%s" "$@"\n' "$(pwd -P)" \
    "${DV_JVM:-$(pwd -P)/$OUT/classes}" "$DV_KOTLIN" "$DV_JDK" "$DV_GO" > "$1/depviewer"
  chmod +x "$1/depviewer"
}

step_agents() {
step "agent docs (spec/wiki/functional-requirements/FR-046-document-depviewer-for-ai-agents.md)"
# The workflow of docs/agents.md on a copy of the fixture: a baseline before the change, a change
# that adds a dependency from service to infra, then check and query as the page shows them. Each
# command runs word for word as the page has it, with `depviewer` replaced by the core under test, and
# the output the page shows for it must match (test/checks/agent_doc.py).
AG="$OUT/agents"; rm -rf "$AG"; mkdir -p "$AG"
cp -R test/fixture "$AG/shop"; cp test/fixture-architecture.json "$AG/shop/architecture.json"
# page <want exit> <command>: fails unless docs/agents.md has the command on a line of its own, then
# runs it in the copy and checks its exit code and the page's sample of its output.
page() {
  want=$1 cmd=$2
  grep -qxF "$cmd" docs/agents.md || fail "docs/agents.md does not show: $cmd"
  case $cmd in depviewer\ *) run="dv ${cmd#depviewer }" ;; *) run=$cmd ;; esac
  # dvenv finds the clone from the current folder, so fix its paths before the cd.
  set +e; (DEPVIEWER_HOME="$(pwd -P)" DV_JVM="${DV_JVM:-$(pwd -P)/$OUT/classes}"; cd "$AG/shop" && eval "$run") > "$AG/out.txt" 2> "$AG/err.txt"; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$AG/out.txt" "$AG/err.txt"; fail "docs/agents.md: $cmd: exit $got, expected $want"; }
  python3 -I test/checks/agent_doc.py docs/agents.md "$cmd" "$AG/out.txt" || fail "docs/agents.md: the output of $cmd"
  printf '%s\n' "$cmd" >> "$AG/ran.txt"
}
# FR-159 (spec/wiki/functional-requirements/FR-159-let-agents-edit-the-architecture-as-developers-do.md): what a
# developer does in edit mode has a row for agents, and the check notices when one is missing.
FR159=spec/wiki/functional-requirements/FR-159-let-agents-edit-the-architecture-as-developers-do.md
python3 -I test/checks/agent_doc.py docs/agents.md --functions "$FR159" || fail "docs/agents.md: a function of edit mode has no row"
grep -v '^| Rescan' docs/agents.md > "$AG/without.md"
! python3 -I test/checks/agent_doc.py "$AG/without.md" --functions "$FR159" > /dev/null 2>&1 || fail "agent_doc.py misses a function without a row"
page 0 'depviewer describe'
page 0 'depviewer check --baseline before.json --update-baseline .'
page 0 'depviewer -o deps.json .'
page 0 'cp deps.json deps-before.json'
# FR-083 (spec/wiki/functional-requirements/FR-083-document-agent-hooks-and-a-skill.md): the hooks and the
# skill of the page, written into the copy as the page names them, with the core under test as depviewer.
AGB="$(pwd -P)/$AG/bin"; as_command "$AGB"
for f in .claude/hooks/depviewer-check.sh .claude/settings.json .git/hooks/pre-commit .claude/skills/depviewer/SKILL.md; do
  mkdir -p "$AG/shop/${f%/*}"
  python3 -I test/checks/agent_doc.py docs/agents.md --file "$f" "$AG/shop/$f" || fail "docs/agents.md: the file $f"
done
python3 -I -c '
import json, sys
h = json.load(open(sys.argv[1]))["hooks"]["PostToolUse"][0]
assert "Edit" in h["matcher"].split("|") and "Write" in h["matcher"].split("|") and h["hooks"][0]["type"] == "command" and h["hooks"][0]["command"].endswith("/.claude/hooks/depviewer-check.sh\""), h
s = open(sys.argv[2]).read().split("---\n")
assert s[0] == "" and "\nname: depviewer\n" in "\n" + s[1] and "\ndescription: " in "\n" + s[1], s[1]
' "$AG/shop/.claude/settings.json" "$AG/shop/.claude/skills/depviewer/SKILL.md" || fail "docs/agents.md: the Claude Code hook or the skill"
grep -qxF 'depviewer check --baseline architecture-baseline.json .' "$AG/shop/.git/hooks/pre-commit" || fail "docs/agents.md: the pre-commit hook"
# hook <want exit> <file> [<project>]: runs a hook of the page in a copy (default: shop), as Claude Code or
# Git would run it there.
hook() {
  hp="$(pwd -P)/$AG/${3:-shop}"
  set +e; (CLAUDE_PROJECT_DIR="$hp" PATH="$AGB:$PATH"; export CLAUDE_PROJECT_DIR PATH; cd "$hp" && sh "$2") > "$AG/hook.out" 2> "$AG/hook.err"; got=$?; set -e
  [ "$got" = "$1" ] || { cat "$AG/hook.out" "$AG/hook.err"; fail "docs/agents.md: $2 exits $got, expected $1"; }
}
hook 0 .claude/hooks/depviewer-check.sh
[ ! -s "$AG/hook.err" ] || { cat "$AG/hook.err"; fail "docs/agents.md: the hook reports a baselined violation"; }
(cd "$AG/shop" && PATH="$AGB:$PATH" depviewer check --baseline architecture-baseline.json --update-baseline . > /dev/null 2>&1) || fail "docs/agents.md: the baseline of the pre-commit hook"
hook 0 .git/hooks/pre-commit
page 0 'depviewer query allowed package:com.example.service package:com.example.infra --model deps.json --rules architecture.json'
page 1 'depviewer query path package:com.example.service package:com.example.infra --model deps.json'
grep -qx 'no path from package:com.example.service to package:com.example.infra' "$AG/out.txt" || { cat "$AG/out.txt"; fail "docs/agents.md: no path"; }
python3 -I -c 'import sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace("        repository.save(order);\n", "        repository.save(order);\n        new com.example.infra.InMemoryOrderRepository().save(order);\n"))' "$AG/shop/src/main/java/com/example/service/OrderService.java"
hook 2 .claude/hooks/depviewer-check.sh
# Claude Code runs the command of .claude/settings.json in the agent's current folder, which may be
# a subfolder after a cd: the command must find the script there too.
claude_cmd=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["hooks"]["PostToolUse"][0]["hooks"][0]["command"])' "$AG/shop/.claude/settings.json")
set +e; (CLAUDE_PROJECT_DIR="$(pwd -P)/$AG/shop" PATH="$AGB:$PATH"; export CLAUDE_PROJECT_DIR PATH; cd "$AG/shop/src/main" && sh -c "$claude_cmd") > /dev/null 2> "$AG/hook-sub.err"; got=$?; set -e
[ "$got" = 2 ] && cmp -s "$AG/hook.err" "$AG/hook-sub.err" || { cat "$AG/hook-sub.err"; fail "docs/agents.md: the Claude Code hook from a subfolder exits $got"; }
grep -q '^src/main/java/com/example/service/OrderService.java:21  error  layering  svc -> infra$' "$AG/hook.err" \
  && grep -q '  error  no-pkg-cycles  cycle com.example.domain, com.example.infra, com.example.service$' "$AG/hook.err" \
  && ! grep -q 'baselined$\|domain-pure' "$AG/hook.err" || { cat "$AG/hook.err"; fail "docs/agents.md: the hook after the change"; }
grep -q 'InMemoryOrderRepository.save(Order) (call)  src/main/java/com/example/service/OrderService.java:21  new$' "$AG/hook.err" \
  || { cat "$AG/hook.err"; fail "docs/agents.md: the hook does not mark the new dependency of the grown cycle"; }
# A warning that is not in the baseline counts too, though check exits 0 for it.
cp "$AG/shop/architecture.json" "$AG/architecture.keep"
python3 -I -c 'import json,sys; a=json.load(open(sys.argv[1])); [r.update(severity="warning") for v in a["views"] for r in v.get("rules", [])]; json.dump(a, open(sys.argv[1], "w"))' "$AG/shop/architecture.json"
hook 2 .claude/hooks/depviewer-check.sh
grep -q '  warning  layering  svc -> infra$' "$AG/hook.err" || { cat "$AG/hook.err"; fail "docs/agents.md: the hook misses a new warning"; }
cp "$AG/architecture.keep" "$AG/shop/architecture.json"
# A new dependency inside a cycle that keeps its members: the cycle stays baselined, its new reference shows.
cp -R test/fixture "$AG/kept"; cp test/fixture-architecture.json "$AG/kept/architecture.json"
(cd "$AG/kept" && PATH="$AGB:$PATH" && depviewer check --baseline before.json --update-baseline . && depviewer -o deps-before.json .) > "$AG/kept.log" 2>&1 \
  || { cat "$AG/kept.log"; fail "docs/agents.md: the baseline of the kept cycle"; }
python3 -I -c 'import sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace("        order.setStatus(Status.PLACED);\n", "        order.setStatus(Status.PLACED);\n        order.total();\n"))' "$AG/kept/src/main/java/com/example/service/OrderService.java"
hook 2 "$(pwd -P)/$AG/shop/.claude/hooks/depviewer-check.sh" kept
grep -q '^    com.example.service.OrderService.place(String) -> com.example.domain.Order.total() (call)  src/main/java/com/example/service/OrderService.java:20  new$' "$AG/hook.err" \
  || { cat "$AG/hook.err"; fail "docs/agents.md: the hook misses a new dependency inside a baselined cycle"; }
hook 1 .git/hooks/pre-commit
grep -q 'layering  svc -> infra' "$AG/hook.out" || { cat "$AG/hook.out"; fail "docs/agents.md: the pre-commit hook after the change"; }
page 0 'depviewer -o deps.json .'
page 1 'depviewer check --model deps.json --rules architecture.json --baseline before.json --before deps-before.json --format json > report.json'
python3 -I -c '
import json, sys
r = json.load(open(sys.argv[1]))
new = sorted((v["rule"], v.get("from", {}).get("key", "")) for v in r["violations"] if not v["baselined"])
want = [("layering", "T:fixture:com.example.service.OrderService"), ("no-pkg-cycles", "")]
assert new == want, new
assert r["summary"]["resolved"] == 1, r["summary"]
' "$AG/shop/report.json" || fail "docs/agents.md: the report does not show the added violations"
if command -v jq > /dev/null; then
  page 0 "jq '.violations[] | select(.baselined | not) | {rule, from: .from.q, to: .to.q, members: [.members[]?.q], path: .from.path, lines}' report.json"
  grep -q '"from": "com.example.service.OrderService.place(String)"' "$AG/out.txt" || { cat "$AG/out.txt"; fail "docs/agents.md: jq filter"; }
  # FR-080: only the three references the change added are new.
  page 0 "jq '.violations[] | select(.kind == \"no-cycles\") | .refs[] | select(.new) | {from, to, kind, path, lines}' report.json"
  [ "$(grep -c '"from": "com.example.service.OrderService.place(String)"' "$AG/out.txt")" = 3 ] && ! grep -q '"from": "com.example.infra' "$AG/out.txt" \
    || { cat "$AG/out.txt"; fail "docs/agents.md: the new references of the grown cycle"; }
else
  [ -z "${CI:-}" ] || fail "jq is not installed, CI must run the jq line of docs/agents.md"
  echo "jq not installed: the jq line of docs/agents.md is not run"
  grep -x "jq .*report.json" docs/agents.md >> "$AG/ran.txt"
fi
page 0 'depviewer query path type:com.example.service.OrderService type:com.example.infra.InMemoryOrderRepository --model deps.json'
grep -qx '  com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository.save(Order)  call  src/main/java/com/example/service/OrderService.java:21' "$AG/out.txt" \
  || { cat "$AG/out.txt"; fail "docs/agents.md: query path does not name the added dependency"; }
page 0 'depviewer query path package:com.example.domain package:com.example.infra --model deps.json'
grep -qx 'com.example.service -> com.example.infra' "$AG/out.txt" || { cat "$AG/out.txt"; fail "docs/agents.md: the cycle's path"; }
page 0 'depviewer query cycles --no-tests --model deps.json'
grep -qx 'cycle: com.example.domain, com.example.infra, com.example.service' "$AG/out.txt" \
  && grep -q '^  com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository  new  src/main/java/com/example/service/OrderService.java:21$' "$AG/out.txt" \
  || { cat "$AG/out.txt"; fail "docs/agents.md: query cycles"; }
# The loop of an agent that shapes the architecture, from the last commit of the copy.
(cd "$AG/shop" && git init -q && git add architecture.json && git -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false -c core.hooksPath=/dev/null commit -qm base) || fail "the repository of the copy"
python3 -I -c 'import json,sys; a=json.load(open(sys.argv[1])); a["views"][0]["rules"][0]["description"]="From top to bottom."; json.dump(a, open(sys.argv[1], "w"), indent=2)' "$AG/shop/architecture.json"
page 0 'depviewer changes --model deps.json --rules architecture.json'
grep -q '^changed *rule *layering' "$AG/out.txt" || { cat "$AG/out.txt"; fail "docs/agents.md: changes"; }
page 0 'cp architecture.json draft.json'
page 1 'depviewer check --model deps.json --rules draft.json'
page 0 'depviewer changes --model deps.json --rules draft.json --since-file architecture.json'
python3 -I test/checks/agent_doc.py docs/agents.md --all-run "$AG/ran.txt" || fail "docs/agents.md: a command the check does not run"
echo ok
}

step_mcp() {
need_model
step "MCP server (spec/wiki/functional-requirements/FR-047-serve-scan-query-and-check-over-mcp.md)"
# test/checks/mcp.py speaks MCP to depviewer mcp over stdio and compares its answers with the CLI's.
MC="$OUT/mcp"; rm -rf "$MC"; mkdir -p "$MC"
cp "$OUT/fixture.json" "$MC/model.json"
set +e; dv check --rules test/fixture-architecture.json --format json test/fixture > "$MC/check.json" 2> "$MC/check.err"; got=$?; set -e
[ "$got" = 1 ] || { cat "$MC/check.err"; fail "check --format json of the fixture: exit $got, expected 1"; }
dv query dependents package:com.example.domain --format json --model "$MC/model.json" > "$MC/query.json" || fail "query dependents of the fixture"
# FR-116: the CLI's answers with --exclude, which the MCP tools with exclude must give too.
dv -o "$MC/model-excluded-cli.json" --exclude '**/infra' test/fixture 2> "$MC/scan-excluded.err" || { cat "$MC/scan-excluded.err"; fail "scan of the fixture with --exclude"; }
set +e; dv query cycles --exclude '**/infra' --format json test/fixture > "$MC/cycles-excluded.json" 2> "$MC/cycles-excluded.err"; got=$?; set -e
[ "$got" != 2 ] || { cat "$MC/cycles-excluded.err"; fail "query cycles of the fixture with --exclude: exit 2"; }
dv query dependents package:com.example.domain --exclude '**/infra' --format json test/fixture > "$MC/dependents-excluded.json" 2> "$MC/dependents-excluded.err" \
  || { cat "$MC/dependents-excluded.err"; fail "query dependents of the fixture with --exclude"; }
set +e; dv check --rules test/fixture-architecture.json --exclude '**/service' --format json test/fixture > "$MC/check-excluded.json" 2> "$MC/check-excluded.err"; got=$?; set -e
[ "$got" != 2 ] || { cat "$MC/check-excluded.err"; fail "check of the fixture with --exclude: exit 2"; }
dvenv python3 -I test/checks/mcp.py "$MC" "$DV_GO" mcp
# FR-159: an agent starts a file, adds a group and a rule, reads the effect and writes the baseline over MCP.
MCB="$(pwd -P)/$MC/bin/depviewer"; as_command "$(pwd -P)/$MC/bin"
rm -rf "$MC/cli" "$MC/loop"; mkdir -p "$MC/cli"; cp -R test/fixture "$MC/cli/loop"; cp -R test/fixture "$MC/loop"
(cd "$MC/cli/loop" && "$MCB" init) > "$MC/init.out" 2> "$MC/init.err" || { cat "$MC/init.err"; fail "init of the fixture"; }
python3 -I test/checks/agent_loop.py "$MC" "$MC/cli/loop/architecture.json" "$MCB" || fail "an agent without a browser"
# The client configuration of docs/agents.md starts this server.
python3 -I test/checks/agent_doc.py docs/agents.md --file .mcp.json "$MC/mcp.json" || fail "docs/agents.md: the file .mcp.json"
python3 -I -c 'import json,sys; s=json.load(open(sys.argv[1]))["mcpServers"]["depviewer"]; sys.exit(s != {"command": "depviewer", "args": ["mcp"]})' "$MC/mcp.json" \
  || fail "docs/agents.md: .mcp.json does not start depviewer mcp"
echo ok
}
