# Part of scripts/check.sh, which sources it with the clone as working folder: the scan of the Go fixture, the odd Go modules and the choice of the go toolchain.
# Each step is a function step_<name>; its body is not indented.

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
  grep -q "^note: example.com/shop (go): go-module-missing: A module is not downloaded: example.com/missing/api/v1, example.com/missing/other/v2, example.com/missing/thing\. " "$OUT/fixture-go.log" \
    || { cat "$OUT/fixture-go.log"; fail "no hint for the missing module"; }
  grep -q "not downloaded.*strings" "$OUT/fixture-go.log" && { cat "$OUT/fixture-go.log"; fail "a typo in a package that resolved gave a hint"; }
  grep -q "example.com/toolkit.*not downloaded" "$OUT/fixture-go.log" && { cat "$OUT/fixture-go.log"; fail "the vendored module gave a hint"; }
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
  # A fragment without nodes or externals is still a fragment: here no module loads. The one that needs a
  # newer Go is an error in an entry without modules, as every module that does not load (FR-119).
  dv -o "$OUT/fixture-go-none.json" test/fixture-go/toonew > "$OUT/fixture-go-none.log" 2>&1
  grep -q "broken fragment" "$OUT/fixture-go-none.log" && { cat "$OUT/fixture-go-none.log"; fail "an empty Go fragment is broken"; }
  python3 -I -c 'import json,sys; sys.exit([(a["language"], a["modules"], a.get("errors")) for a in json.load(open(sys.argv[1]))["analysis"]] != [("go", [], 1)])' "$OUT/fixture-go-none.json" \
    || { cat "$OUT/fixture-go-none.log"; fail "a Go module that needs a newer Go must be one error in an entry without modules"; }
  # FR-109: the go switches toolchains where the environment allows it; one that cannot be had skips the
  # module with a note and counts as one error (GOPROXY=off: nothing is downloaded here).
  GOPROXY=off GOTOOLCHAIN=auto dv -o "$OUT/fixture-go-switch.json" test/fixture-go/toonew > "$OUT/fixture-go-switch.log" 2>&1
  grep -q "^go: example.com/toonew: the Go it needs could not be started, skipped: " "$OUT/fixture-go-switch.log" \
    || { cat "$OUT/fixture-go-switch.log"; fail "a toolchain switch that fails is not reported"; }
  python3 -I -c 'import json,sys; sys.exit([(a["language"], a["modules"], a.get("errors")) for a in json.load(open(sys.argv[1]))["analysis"]] != [("go", [], 1)])' "$OUT/fixture-go-switch.json" \
    || { cat "$OUT/fixture-go-switch.log"; fail "a Go module whose toolchain cannot be started must be one error in an entry without modules"; }
  # FR-110: build tags the user set with go env -w apply.
  printf 'GOFLAGS=-tags=depviewer\nGOOS=windows\n' > "$OUT/goenv"
  GOENV="$OUT/goenv" dv -o "$OUT/fixture-go-tags.json" test/fixture-go > "$OUT/fixture-go-tags.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit(not any(n.get("q") == "example.com/util.Tagged" for n in json.load(open(sys.argv[1]))["nodes"]))' "$OUT/fixture-go-tags.json" \
    || { cat "$OUT/fixture-go-tags.log"; fail "GOFLAGS from the go env file do not apply"; }
  python3 -I -c 'import json,sys; sys.exit(not any(n.get("path") == "cart/windows.go" for n in json.load(open(sys.argv[1]))["nodes"]))' "$OUT/fixture-go-tags.json" \
    || { cat "$OUT/fixture-go-tags.log"; fail "GOOS from the go env file does not apply"; }
  # FR-110: with --no-tests a type error in a test file does not count.
  dv --no-tests -o "$OUT/fixture-go-notests.json" test/fixture-go > "$OUT/fixture-go-notests.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit(json.load(open(sys.argv[1]))["errors"] != 5)' "$OUT/fixture-go-notests.json" \
    || { cat "$OUT/fixture-go-notests.log"; fail "--no-tests: errors of test files must not count"; }
  # FR-109: with GOTOOLCHAIN=local the toolchain line of the nested module, go1.99.0, is not followed.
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
  # FR-147: with what the environment says about cgo, which is nothing here, a linux/amd64 host with a
  # C compiler has the cgo file in the model.
  if [ "$("$GO_BIN" env GOHOSTOS GOHOSTARCH | tr '\n' ' ')" = "linux amd64 " ] && command -v cc > /dev/null 2>&1; then
    dvenv env -u CGO_ENABLED "$DV_GO" -o "$OUT/fixture-go-cgo.json" test/fixture-go > "$OUT/fixture-go-cgo.log" 2>&1
    python3 -I -c 'import json,sys; sys.exit(not any(n.get("path") == "cart/cgo.go" for n in json.load(open(sys.argv[1]))["nodes"]))' "$OUT/fixture-go-cgo.json" \
      || { cat "$OUT/fixture-go-cgo.log"; fail "cart/cgo.go is not in the model"; }
  else
    skip "skipped: cgo needs a linux/amd64 host with a C compiler"
  fi
  go_unchanged
  # FR-053: with DEPVIEWER_GO set, it is chosen over the go on the PATH, and provenance records its
  # version and exact: true. The override says it is go1.26.7; other commands go to the real go.
  fakego() { # fakego <folder> <version>: a go that says it is <version>, also as the go of its own GOROOT, which the extractor asks
    rm -rf "$1"; mkdir -p "$1/bin"; root=$(cd "$1" && pwd -P)
    printf '#!/bin/sh\n[ "$1" = version ] && { echo "go version go%s linux/amd64"; exit 0; }\n[ "$1 $2" = "env GOVERSION" ] && { echo "go%s"; exit 0; }\n[ "$1 $2 $3" = "env GOROOT " ] && { echo "%s"; exit 0; }\nexec "%s" "$@"\n' "$2" "$2" "$root" "$REALGO" > "$1/bin/go"
    chmod +x "$1/bin/go"
  }
  fakego "$OUT/fakego" 1.26.7; FAKEGO=$(cd "$OUT/fakego" && pwd -P)/bin/go
  DEPVIEWER_GO="$FAKEGO" dv -o "$OUT/fixture-go-override.json" test/fixture-go > "$OUT/fixture-go-override.log" 2>&1
  python3 -I -c 'import json,sys; a=[x for x in json.load(open(sys.argv[1]))["analysis"] if x["language"]=="go"]; sys.exit(not (len(a)==2 and a[1]["modules"]==[] and a[0]["source"]=="override" and a[0]["exact"] is True and a[0]["version"]=="1.26.7"))' "$OUT/fixture-go-override.json" \
    || { cat "$OUT/fixture-go-override.log"; fail "DEPVIEWER_GO is not recorded as override 1.26.7 with exact true"; }
  # A release candidate of the oldest supported Go comes before it, and the next candidate is used.
  fakego "$OUT/rcgo" 1.26rc2; RCGO=$(cd "$OUT/rcgo" && pwd -P)/bin/go
  DEPVIEWER_GO="$RCGO" dv -o "$OUT/fixture-go-rc.json" test/fixture-go > "$OUT/fixture-go-rc.log" 2>&1
  grep -q "^Go: Go 1.26rc2 (override: $RCGO) is not supported (needs >=1.26.0)" "$OUT/fixture-go-rc.log" \
    || { cat "$OUT/fixture-go-rc.log"; fail "go1.26rc2 is not reported as not supported"; }
  grep -q "^Go: go [0-9.]* (path: " "$OUT/fixture-go-rc.log" || { cat "$OUT/fixture-go-rc.log"; fail "after go1.26rc2 the go on the PATH is not used"; }
  # A release candidate newer than the oldest supported Go is used, and the modules are not too new for it.
  fakego "$OUT/rcnew" 1.27rc1; RCNEW=$(cd "$OUT/rcnew" && pwd -P)/bin/go
  DEPVIEWER_GO="$RCNEW" dv -o "$OUT/fixture-go-rcnew.json" test/fixture-go > "$OUT/fixture-go-rcnew.log" 2>&1
  python3 -I -c 'import json,sys; a=[x for x in json.load(open(sys.argv[1]))["analysis"] if x["language"]=="go"]; sys.exit(not (len(a)==2 and a[1]["modules"]==[] and a[0]["version"]=="1.27rc1" and "example.com/shop" in a[0]["modules"]))' "$OUT/fixture-go-rcnew.json" \
    || { cat "$OUT/fixture-go-rcnew.log"; fail "with go1.27rc1 the fixture modules must be scanned"; }
  # FR-147: with GOPROXY=off a scan downloads nothing: the module cache stays empty.
  EMPTY="$OUT/gomodcache-empty"; [ ! -d "$EMPTY" ] || { chmod -R u+w "$EMPTY"; rm -rf "$EMPTY"; }; mkdir -p "$EMPTY"
  GOPROXY=off GOMODCACHE="$(cd "$EMPTY" && pwd -P)" dv -o "$OUT/fixture-go-nodl.json" test/fixture-go > "$OUT/fixture-go-nodl.log" 2>&1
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
  # A module two go.work files list links from both; a member go.work lists below a module's root
  # that discovery skips (_examples) is an external, not a lost edge.
  mkdir -p "$G/two/sub"; printf 'go 1.26.0\n\nuse (\n\t./ta\n\t./tb\n)\n' > "$G/two/go.work"
  printf 'go 1.26.0\n\nuse (\n\t./tc\n\t../ta\n)\n' > "$G/two/sub/go.work"
  mod two/ta example.com/ta; printf 'package ta\n\nfunc A() {}\n' > "$G/two/ta/ta.go"
  mod two/tb example.com/tb; printf 'package tb\n\nimport "example.com/ta"\n\nfunc B() { ta.A() }\n' > "$G/two/tb/tb.go"
  mod two/sub/tc example.com/tc; printf 'package tc\n\nimport "example.com/ta"\n\nfunc C() { ta.A() }\n' > "$G/two/sub/tc/tc.go"
  mod sx example.com/sx; printf 'go 1.26.0\n\nuse (\n\t.\n\t./_examples\n)\n' > "$G/sx/go.work"
  printf 'package sx\n\nimport "example.com/sx/examples"\n\nfunc S() { examples.Run() }\n' > "$G/sx/sx.go"
  mod sx/_examples example.com/sx/examples; printf 'package examples\n\nfunc Run() {}\n' > "$G/sx/_examples/run.go"
  # A call into a skipped member below a sibling module's root is an external; with workspace
  # vendoring both modules keep their edges into the vendored module; a module name the core reads
  # differently from go (a comment without a space) keeps its packages.
  mkdir -p "$G/sib"; printf 'go 1.26.0\n\nuse (\n\t./sa\n\t./sb\n\t./sb/_ex\n)\n' > "$G/sib/go.work"
  mod sib/sa example.com/sa; printf 'package sa\n\nimport "example.com/exother"\n\nfunc A() { exother.Go() }\n' > "$G/sib/sa/sa.go"
  mod sib/sb example.com/sb; printf 'package sb\n\nfunc B() {}\n' > "$G/sib/sb/sb.go"
  mod sib/sb/_ex example.com/exother; printf 'package exother\n\nfunc Go() {}\n' > "$G/sib/sb/_ex/ex.go"
  VD="$OUT/go-vdep"; rm -rf "$VD"; mkdir -p "$VD"; printf 'module example.com/vroot/vx\n\ngo 1.26.0\n' > "$VD/go.mod"; printf 'package vx\n\nfunc D() {}\n' > "$VD/d.go"
  VDABS=$(cd "$VD" && pwd -P)
  mkdir -p "$G/vw"; printf 'go 1.26.0\n\nuse (\n\t.\n\t./vother\n)\n' > "$G/vw/go.work"
  for v in vroot vother; do # vroot is the workspace's root module, so vendor/ lies below its root
    d="vw/$v"; [ $v = vroot ] && d=vw
    mod $d example.com/$v; printf 'require example.com/vroot/vx v0.0.0\n\nreplace example.com/vroot/vx => %s\n' "$VDABS" >> "$G/$d/go.mod"
    printf 'package %s\n\nimport "example.com/vroot/vx"\n\nfunc F() { vx.D() }\n' "$v" > "$G/$d/$v.go"
  done
  (cd "$G/vw" && GOFLAGS= GOPROXY=off GOTOOLCHAIN=local "$REALGO" work vendor) > "$OUT/go-vw-vendor.log" 2>&1 || { cat "$OUT/go-vw-vendor.log"; fail "go work vendor failed"; }
  mkdir -p "$G/cm"; printf 'module example.com/cm// a comment\n\ngo 1.26.0\n' > "$G/cm/go.mod"; printf 'package cm\n\nfunc F() {}\n' > "$G/cm/cm.go"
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
  grep -q "^note: example.com/x (go): go-module-missing: A module is not downloaded: example.com/y\. " "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "an unresolved import of a scanned module gives no hint"; }
  grep -q "example.com/ign: .*excluded" "$OUT/go-odd.log" && { cat "$OUT/go-odd.log"; fail "files of an ignored folder must not be in the request"; }
  grep -q "extractor failed" "$OUT/go-odd.log" && { cat "$OUT/go-odd.log"; fail "the Go extractor failed on the odd modules"; }
  grep -q "^note: example.com/miss (go): go-module-missing: A module is not downloaded: example.com/missing/client\. " "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "the hint must name the missing module and not the module's own package"; }
  grep -q "^go: example.com/badmod: go/packages failed, skipped: " "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "a failed load is not reported"; }
  grep -q "^note: example.com/req (go): go-module-missing: A module is not downloaded: example.com/req/api\. " "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "a nested module the go.mod requires gets no download hint"; }
  grep -q "not downloaded.*fmt" "$OUT/go-odd.log" && { cat "$OUT/go-odd.log"; fail "a standard-library package gave a download hint"; }
  grep -q "^go: example.com/ok: its go.work does not load, so it loads alone: .*gone" "$OUT/go-odd.log" \
    || { cat "$OUT/go-odd.log"; fail "a go.work whose load fails is not reported"; }
  # FR-119: the errors of a module that did not load are in an entry of its language without modules,
  # also when no module loads.
  python3 -I test/checks/errors.py "$OUT/go-odd.json" go=+
  dv -o "$OUT/go-badmod.json" "$G/badmod" > "$OUT/go-badmod.log" 2>&1
  python3 -I test/checks/errors.py "$OUT/go-badmod.json" go=1
  for f in go-odd:2 go-badmod:1; do # badmod, and in go-odd also the module that needs go 1.99.0
    n=${f#*:} f=${f%:*}
    python3 -I -c 'import json,sys; sys.exit([a.get("errors") for a in json.load(open(sys.argv[1]))["analysis"] if not a["modules"]] != [int(sys.argv[2])])' "$OUT/$f.json" "$n" \
      || { cat "$OUT/$f.log"; fail "$f: no Go entry without modules holds the error of badmod"; }
  done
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
if n[q.get("example.com/exother.Go", 0)]["k"] != "ext-type" or (q.get("example.com/sa.A"), q.get("example.com/exother.Go")) not in e:
    bad.append("a call into a skipped member below a sibling module must be an external")
for src in ("example.com/vroot.F", "example.com/vother.F"):
    if (q.get(src), q.get("example.com/vroot/vx.D")) not in e or n[q["example.com/vroot/vx.D"]]["k"] != "ext-type":
        bad.append(src + " must keep its edge into the vendored module, an external below the root module's path")
if "example.com/cm.F" not in q:
    bad.append("a module whose go.mod has a comment without a space must keep its packages")
for src in ("example.com/tb.B", "example.com/tc.C"):
    if (q.get(src), q.get("example.com/ta.A")) not in e or n[q["example.com/ta.A"]]["k"] != "method":
        bad.append(src + " must link to example.com/ta.A, which its go.work joins")
if n[q.get("example.com/sx/examples.Run", 0)]["k"] != "ext-type" or (q.get("example.com/sx.S"), q.get("example.com/sx/examples.Run")) not in e:
    bad.append("a call into a skipped go.work member must be an external")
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
  # a dot import of a missing package: one error, an external and a hint
  mkdir -p "$E/d"; printf 'package d\n\nimport . "example.com/missing/dot"\n\nfunc D(v any) int {\n\tFoo()\n\tswitch t := v.(type) {\n\tcase int:\n\t\treturn t\n\t}\n\treturn 0\n}\n' > "$E/d/d.go"
  printf 'package c1\n\nimport "example.com/errs/c2"\n\nvar X = c2.Y\n' > "$E/c1/c1.go"
  printf 'package c2\n\nimport "example.com/errs/c1"\n\nvar Y = c1.X\n' > "$E/c2/c2.go"
  rm -rf "$OUT/go-errs-frag"; mkdir -p "$OUT/go-errs-frag"
  DEPVIEWER_FRAGMENTS="$OUT/go-errs-frag" dv -o "$OUT/go-errs.json" "$E" > "$OUT/go-errs.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit(json.load(open(sys.argv[1]))["errors"] != 7)' "$OUT/go-errs.json" \
    || { cat "$OUT/go-errs.log"; fail "each Go error must count once: errors should be 7"; }
  python3 -I -c 'import json,sys; sys.exit(sorted(n["q"] for n in json.load(open(sys.argv[1]))["nodes"] if n.get("q", "").startswith("example.com/missing/dot.")) != ["example.com/missing/dot.Foo"])' "$OUT/go-errs.json" \
    || { cat "$OUT/go-errs.log"; fail "a name from a missing dot import must be the only external of it"; }
  grep -q "^note: example.com/errs (go): go-module-missing: A module is not downloaded: .*example.com/missing/dot" "$OUT/go-errs.log" \
    || { cat "$OUT/go-errs.log"; fail "a missing dot import gives no hint"; }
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
  python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); sys.exit(not ([x.get("errors") for x in d["analysis"] if x["modules"]] == [1] and not any(n.get("path") == "a/gen2.go" for n in d["nodes"])))' "$OUT/go-line.json" \
    || { cat "$OUT/go-line.log"; fail "//line files: one type error counts, the file that does not parse is skipped"; }
  grep -q "^go: example.com/line: 1 file(s) skipped - does not parse$" "$OUT/go-line.log" || { cat "$OUT/go-line.log"; fail "//line files: no note for the file that does not parse"; }
  grep -q "^go: example.com/line: 1 file(s) skipped - folder name is no valid import path$" "$OUT/go-line.log" || { cat "$OUT/go-line.log"; fail "a folder that is no import path is not named as the reason"; }
  grep -q "^go: example.com/rc: needs go >= 1.99rc1, skipped$" "$OUT/go-line.log" || { cat "$OUT/go-line.log"; fail "a pre-release go line is not named as it is"; }
  # FR-109: GO111MODULE=off does not change the model.
  GO111MODULE=off dv -o "$OUT/fixture-go-gopath.json" test/fixture-go > "$OUT/fixture-go-gopath.log" 2>&1
  python3 -I test/checks/same_data.py json "$OUT/fixture-go.json" "$OUT/fixture-go-gopath.json" \
    || { cat "$OUT/fixture-go-gopath.log"; fail "GO111MODULE=off changes the Go model"; }
  # FR-109: a devel Go loads the modules (it reports devel go1.28-abc123). The
  # fake is its own GOROOT, so the extractor, which runs the go in GOROOT/bin, asks it too.
  rm -rf "$OUT/develgo"; mkdir -p "$OUT/develgo/bin"; DEVROOT=$(cd "$OUT/develgo" && pwd -P)
  printf '#!/bin/sh\n[ "$1" = version ] && { echo "go version devel go1.28-abc123 Mon Jan 1 linux/amd64"; exit 0; }\n[ "$1 $2" = "env GOVERSION" ] && { echo "devel go1.28-abc123 Mon Jan 1"; exit 0; }\n[ "$1 $2 $3" = "env GOROOT " ] && { echo "%s"; exit 0; }\nexec "%s" "$@"\n' "$DEVROOT" "$REALGO" > "$DEVROOT/bin/go"
  chmod +x "$DEVROOT/bin/go"; DEVELGO="$DEVROOT/bin/go"
  DEPVIEWER_GO="$DEVELGO" dv -o "$OUT/fixture-go-devel.json" test/fixture-go/util > "$OUT/fixture-go-devel.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit(not any(n.get("q") == "example.com/util.Sum" for n in json.load(open(sys.argv[1]))["nodes"]))' "$OUT/fixture-go-devel.json" \
    || { cat "$OUT/fixture-go-devel.log"; fail "a devel Go must load the modules"; }
  # FR-119: the entry of a module that does not load names the Go that tried, here one a toolchain
  # line switched to: the fake says so and leaves the rest to the real go.
  sed -e '2d' -e 's/devel go1.28-abc123 Mon Jan 1/go1.28.1/' "$DEVELGO" > "$DEVROOT/bin/go.new" && chmod +x "$DEVROOT/bin/go.new" && mv "$DEVROOT/bin/go.new" "$DEVELGO"
  DEPVIEWER_GO="$DEVELGO" dv -o "$OUT/go-badmod-switch.json" "$OUT/go-odd/badmod" > "$OUT/go-badmod-switch.log" 2>&1
  python3 -I -c 'import json,sys; sys.exit([(a["version"], a["modules"], a.get("errors")) for a in json.load(open(sys.argv[1]))["analysis"]] != [("1.28.1", [], 1)])' "$OUT/go-badmod-switch.json" \
    || { cat "$OUT/go-badmod-switch.log"; fail "the errors of a module that did not load must name the Go that tried"; }
  # FR-109: the go switches toolchains as GOTOOLCHAIN says, and provenance names
  # the Go that loaded each module, also for toonew, which go1.26.1 tries and cannot load (FR-119).
  # This downloads go1.26.1 into an empty module cache, so it runs
  # only with DEPVIEWER_CHECK_NETWORK=1 (CI sets it).
  if [ "${DEPVIEWER_CHECK_NETWORK:-}" = 1 ]; then
    # The cache lies outside the clone: a Go toolchain in build/ would be part of the core's ./...
    [ ! -d "$OUT/gomodcache-network" ] || { chmod -R u+w "$OUT/gomodcache-network"; rm -rf "$OUT/gomodcache-network"; } # where it used to be
    NC=$(mktemp -d "${TMPDIR:-/tmp}/depviewer-gomodcache.XXXXXX")
    GOMODCACHE="$NC" GOTOOLCHAIN=go1.26.1 GOPROXY=https://proxy.golang.org GOFLAGS=-modcacherw \
      dv -o "$OUT/fixture-go-network.json" test/fixture-go > "$OUT/fixture-go-network.log" 2>&1
    python3 -I -c 'import json,sys; a=[x for x in json.load(open(sys.argv[1]))["analysis"] if x["language"]=="go"]; sys.exit(not (len(a)==2 and all(x["version"]=="1.26.1" for x in a) and "example.com/shop" in a[0]["modules"] and a[1]["modules"]==[] and a[1]["errors"]==1))' "$OUT/fixture-go-network.json" \
      || { chmod -R u+w "$NC"; rm -rf "$NC"; cat "$OUT/fixture-go-network.log"; fail "provenance does not name go1.26.1, the Go that loaded the modules"; }
    chmod -R u+w "$NC"; rm -rf "$NC"
  else
    skip "skipped: the toolchain switch downloads Go (set DEPVIEWER_CHECK_NETWORK=1)"
  fi
else
  skip "skipped: go not installed (set DEPVIEWER_GO)"
fi
}

# go_unchanged: a scan never writes go.mod, go.sum or go.work.sum, whatever GOFLAGS says, although Go may
# download (FR-147). The modules need example.com/dep, whose checksum no go.sum has, from a proxy in a folder.
go_unchanged() {
  U="$(pwd -P)/$OUT/go-unchanged"; [ ! -d "$U" ] || { chmod -R u+w "$U"; rm -rf "$U"; }
  python3 -I - "$U/proxy/example.com/dep/@v" <<'PY'
import os, sys, zipfile
d = sys.argv[1]
os.makedirs(d)
for v in ("v1.0.0", "v1.1.0"):
    mod = "module example.com/dep\n\ngo 1.26.0\n"
    open(f"{d}/{v}.mod", "w").write(mod)
    open(f"{d}/{v}.info", "w").write('{"Version": "%s"}' % v)
    with zipfile.ZipFile(f"{d}/{v}.zip", "w") as z:
        z.writestr(f"example.com/dep@{v}/go.mod", mod)
        z.writestr(f"example.com/dep@{v}/dep.go", "package dep\n\nfunc D() {}\n")
open(f"{d}/list", "w").write("v1.0.0\nv1.1.0\n")
PY
  # The modules of the workspace need two versions of it, and the folders have a space in their names, as
  # a workspace may also name with quotes. The replaced module lies beside the workspace.
  for m in single "a work/m1" "a work/m 2"; do
    n=$(printf %s "${m##*/}" | tr -d ' '); v=v1.0.0; [ "$n" = m1 ] || v=v1.1.0
    mkdir -p "$U/p/$m"
    printf 'module example.com/%s\n\ngo 1.26.0\n\nrequire example.com/dep %s\n' "$n" "$v" > "$U/p/$m/go.mod"
    printf 'package %s\n\nimport "example.com/dep"\n\nfunc F() { dep.D() }\n' "$n" > "$U/p/$m/f.go"
  done
  printf 'package m1\n\nimport "example.com/beside"\n\nfunc G() { beside.B() }\n' > "$U/p/a work/m1/g.go"
  printf 'require example.com/beside v1.0.0\n' >> "$U/p/a work/m1/go.mod"
  mkdir -p "$U/beside"; printf 'module example.com/beside\n\ngo 1.26.0\n' > "$U/beside/go.mod"; printf 'package beside\n\nfunc B() {}\n' > "$U/beside/b.go"
  printf 'go 1.26.0\n\nuse (\n\tm1 // bare\n\t"./m 2"\n)\n\nreplace example.com/beside => ../../beside\n' > "$U/p/a work/go.work"
  cp -R "$U/p" "$U/before"
  for flags in -mod=mod "" -mod=readonly; do
    GOFLAGS="$flags -modcacherw" GOMODCACHE="$U/cache" GOPROXY="file://$U/proxy" GOSUMDB=off \
      dv -o "$U/out.json" "$U/p" > "$U/out.log" 2>&1 || { cat "$U/out.log"; fail "scan with GOFLAGS=$flags failed"; }
    diff -r "$U/before" "$U/p" || { cat "$U/out.log"; fail "a scan with GOFLAGS=$flags changes the project"; }
    grep -q "does not load\|failed" "$U/out.log" && { cat "$U/out.log"; fail "GOFLAGS=$flags: a module does not load"; }
    # The workspace is loaded as the project has it: both modules reach dep, and m1 the replaced module.
    python3 -I - "$U/out.json" <<'PY' || { cat "$U/out.log"; fail "GOFLAGS=$flags: the workspace gives a wrong model"; }
import json, sys
d = json.load(open(sys.argv[1]))
q = [n.get("q") for n in d["nodes"]]
e = {(q[f], q[t]) for f, t, *_ in d["edges"]}
want = {("example.com/m1.F", "example.com/dep.D"), ("example.com/m2.F", "example.com/dep.D"), ("example.com/m1.G", "example.com/beside.B")}
sys.exit(str(want - e) if want - e else 0)
PY
  done
  [ -z "$(find "${TMPDIR:-/tmp}" -maxdepth 1 -name 'depviewer-go-work*' 2>/dev/null)" ] || fail "the copy of the go.work is left"
}
