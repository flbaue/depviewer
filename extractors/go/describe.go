//go:build ignore

// --describe of the depviewer Go extractor (spec/wiki/functional-requirements/FR-010-choose-the-toolchain-in-a-fixed-order.md,
// spec/wiki/building-blocks/BB-017-go-extractor.md).
//
// Usage: go run describe.go --describe <go> [<source>]
// Prints the extractor's name, version and contract and whether the go binary is supported. It imports
// only the standard library, so an old go can still run it and be told that it is not supported.
// The core runs it with `go run` and GOTOOLCHAIN=local GOWORK=off in an empty folder, outside this
// module, whose go line an older go would refuse.

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// The extractor's own version. Raise it when the fragment it prints changes.
const extractorVersion = "1.2.0"

// The Go releases the vendored x/tools runs on: the older of the two latest releases at the time
// x/tools was last bumped (go.mod says go 1.26.0), with no upper bound (FR-053).
const goMin = "1.26.0"

var versionRe = regexp.MustCompile(`go(\d+)\.(\d+)(?:\.(\d+)|((?:rc|beta)\d+))?`)

// goVersion is the version of the go binary at path, "major.minor.patch" or "major.minor" with a
// pre-release such as rc2, or "" when it does not run.
func goVersion(path string) string {
	out, err := exec.Command(path, "version").Output()
	if err != nil {
		return ""
	}
	// "go version go1.27.4 darwin/amd64"
	m := versionRe.FindStringSubmatch(string(out))
	if m == nil {
		return ""
	}
	v := m[1] + "." + m[2]
	if m[3] != "" {
		v += "." + m[3]
	}
	return v + m[4]
}

// cmp compares two Go versions in Go's order: 1.26rc2 comes before 1.26.0.
func cmp(a, b string) int {
	as, bs := parts(a), parts(b)
	for i := range as {
		if as[i] != bs[i] {
			return as[i] - bs[i]
		}
	}
	return 0
}

// parts are major, minor and patch in Go's order, where 1.27 < 1.27beta1 < 1.27rc1 < 1.27.0: a
// language version without a patch counts -300, a beta -200 and a release candidate -100 plus its number.
func parts(v string) [3]int {
	var p [3]int
	pre := -300 // 1.27, a language version
	for _, kind := range []struct {
		s    string
		base int
	}{{"beta", -200}, {"rc", -100}} {
		if i := strings.Index(v, kind.s); i >= 0 {
			n, _ := strconv.Atoi(v[i+len(kind.s):])
			v, pre = v[:i], kind.base+n
		}
	}
	parts := strings.SplitN(v, ".", 3)
	for i, s := range parts {
		p[i], _ = strconv.Atoi(s)
	}
	if len(parts) < 3 {
		p[2] = pre
	}
	return p
}

func describe(goPath, source string) map[string]any {
	v := goVersion(goPath)
	supported := v != "" && cmp(v, goMin) >= 0 // no upper bound
	tc := map[string]any{
		"tool":      "go",
		"version":   v,
		"source":    source,
		"path":      goPath,
		"supported": supported,
		"range":     ">=" + goMin,
	}
	if !supported {
		if v == "" {
			tc["problem"] = "could not run 'go version'"
		} else {
			tc["problem"] = "version not supported"
		}
	}
	return map[string]any{
		"name":      "depviewer-go-extractor",
		"version":   extractorVersion,
		"contract":  1,
		"languages": []string{"go"},
		"exact":     true,
		"toolchain": tc,
	}
}

func main() {
	args := os.Args[1:]
	source := "path"
	goPath := "go"
	if len(args) >= 2 && args[0] == "--describe" {
		goPath = args[1]
		if len(args) >= 3 {
			source = args[2]
		}
	} else if len(args) >= 1 {
		source = args[0]
	}
	out, err := json.Marshal(describe(goPath, source))
	if err != nil {
		fmt.Fprintln(os.Stderr, "go: describe:", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
