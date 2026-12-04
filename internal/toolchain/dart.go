package toolchain

import (
	"net/url"
	"os"
	"path/filepath"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// projectDart is the Dart SDK a Flutter project names: FVM's .fvm/flutter_sdk, or flutterRoot in the
// nearest .dart_tool/package_config.json. "" if there is none.
func projectDart(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		if fvm := program(filepath.Join(d, ".fvm", "flutter_sdk", "bin", "dart")); fvm != "" {
			return fvm
		}
		if config := filepath.Join(d, ".dart_tool", "package_config.json"); isRegular(config) {
			return flutterDart(config) // the nearest package config decides
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

// flutterDart is bin/dart of the package config's flutterRoot, a file: URI, if it is executable.
func flutterDart(config string) string {
	data, err := os.ReadFile(config)
	if err != nil {
		return ""
	}
	v, _ := jsonv.Parse(string(data))
	o, _ := v.(*jsonv.Object)
	if o == nil || o.Get("flutterRoot") == nil {
		return ""
	}
	root := fileURIPath(jsonv.Show(o.Get("flutterRoot")))
	if root == "" {
		return ""
	}
	if windows && len(root) > 2 && root[0] == '/' && root[2] == ':' {
		root = root[1:] // file:///C:/flutter
	}
	return program(filepath.Join(filepath.FromSlash(root), "bin", "dart"))
}

// fileURIPath is the path of an absolute file: URI without authority, query or fragment, else "".
func fileURIPath(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "file" || u.Host != "" || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return ""
	}
	return u.Path
}
