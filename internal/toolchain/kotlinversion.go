package toolchain

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// declaredKotlin are the versions of the Kotlin plugin that the builds of the projects declare, the newest
// first. They are read from the text of the build files. No build tool runs (ISS-006).
func declaredKotlin(dirs []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, dir := range dirs {
		var props, wanted []string // the files' texts with variables, and versions or names of variables
		for ; !seen[dir]; dir = filepath.Dir(dir) {
			seen[dir] = true
			p, w, root := kotlinIn(dir)
			props, wanted = append(props, p...), append(wanted, w...)
			if root || filepath.Dir(dir) == dir {
				break
			}
		}
		for _, w := range wanted {
			if v := resolved(w, props); v != "" && !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b string) int { return compareVersions(b, a) })
	return out
}

var gradleFiles = []string{"build.gradle.kts", "build.gradle", "settings.gradle.kts", "settings.gradle",
	"buildSrc/build.gradle.kts", "buildSrc/build.gradle", "buildSrc/settings.gradle.kts", "build-logic/build.gradle.kts", "build-logic/build.gradle"}

const text = `["']([^"'\s]+)["']`

var (
	comments = regexp.MustCompile(`(?s)/\*.*?\*/|(?m:(?:^|\s)//.*$)`)
	// The version of a Kotlin plugin: a text, or the name of a variable.
	pluginVersion = regexp.MustCompile(`(?:\bkotlin\s*\(\s*["'][\w.-]+["']\s*\)|\bid\s*\(?\s*["']org\.jetbrains\.kotlin\.[\w.-]+["']\s*\)?)\s*\.?version\s*\(?\s*(?:` + text + `|([A-Za-z_][\w.]*))`)
	pluginLibrary = regexp.MustCompile(`["']org\.jetbrains\.kotlin:kotlin-gradle-plugin:([^"'\s]+)["']`)
	// Lines of a version catalog.
	catalogPlugin  = regexp.MustCompile(`(?m)^[^#\n]*["'](?:org\.jetbrains\.kotlin\.[\w.-]+|org\.jetbrains\.kotlin:kotlin-gradle-plugin)(?::([^"']+))?["'].*$`)
	catalogRef     = regexp.MustCompile(`version\.ref\s*=\s*` + text)
	catalogVersion = regexp.MustCompile(`version\s*=\s*` + text)
	variable       = regexp.MustCompile(`^\$?\{?([A-Za-z_][\w.-]*)\}?$`)
	number         = regexp.MustCompile(`^\d+\.\d+`)
)

// kotlinIn reads the build files of a folder: their texts, what they declare as the version of the Kotlin
// plugin, and whether the folder is the root of a build or of a repository.
func kotlinIn(dir string) (props, wanted []string, root bool) {
	for _, name := range gradleFiles {
		if s := comments.ReplaceAllString(textOf(dir, name), " "); s != "" {
			props, wanted = append(props, s), append(wanted, inGradle(s)...)
		}
	}
	if s := textOf(dir, "gradle.properties"); s != "" {
		props = append(props, s)
	}
	if s := textOf(dir, "gradle/libs.versions.toml"); s != "" {
		props, wanted = append(props, s), append(wanted, inCatalog(s)...)
	}
	if file := filepath.Join(dir, "pom.xml"); isRegular(file) {
		p, w := inPom(readPom(file))
		props, wanted = append(props, p), append(wanted, w...)
	}
	for _, name := range []string{"settings.gradle.kts", "settings.gradle", ".git"} {
		root = root || exists(filepath.Join(dir, name))
	}
	return props, wanted, root
}

// textOf is the text of a file in a folder, "" if there is none.
func textOf(dir, name string) string {
	data, _ := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	return string(data)
}

func inGradle(s string) (wanted []string) {
	for _, m := range pluginVersion.FindAllStringSubmatch(s, -1) {
		wanted = append(wanted, m[1]+m[2])
	}
	for _, m := range pluginLibrary.FindAllStringSubmatch(s, -1) {
		wanted = append(wanted, m[1])
	}
	return wanted
}

func inCatalog(s string) (wanted []string) {
	for _, m := range catalogPlugin.FindAllStringSubmatch(s, -1) {
		if m[1] != "" {
			wanted = append(wanted, m[1])
		} else if r := catalogRef.FindStringSubmatch(m[0]); r != nil {
			wanted = append(wanted, r[1])
		} else if v := catalogVersion.FindStringSubmatch(m[0]); v != nil {
			wanted = append(wanted, v[1])
		}
	}
	return wanted
}

func inPom(p pom) (props string, wanted []string) {
	for _, e := range p.Properties.All {
		props += e.XMLName.Local + "=" + strings.TrimSpace(e.Value) + "\n"
	}
	for _, a := range slices.Concat(p.Plugins, p.Managed) {
		if a.Artifact == "kotlin-maven-plugin" {
			wanted = append(wanted, cmp.Or(strings.TrimSpace(a.Version), "kotlin.version")) // the property of Spring Boot's parent
		}
	}
	return props, wanted
}

// resolved is a version, or that of the variable it names: `name = "2.2.0"` or `name=2.2.0` in one of the texts.
func resolved(wanted string, props []string) string {
	for range 5 { // a variable can name another one
		if number.MatchString(wanted) {
			return wanted
		}
		m := variable.FindStringSubmatch(wanted)
		if m == nil {
			return ""
		}
		name := regexp.QuoteMeta(m[1][strings.LastIndex(m[1], ".")+1:]) // also ext.kotlin_version
		if strings.Contains(m[1], ".") {
			name = "(?:" + regexp.QuoteMeta(m[1]) + "|" + name + ")"
		}
		set := regexp.MustCompile(`(?:^|[^\w.-]|ext\.)` + name + `["'\]]*\s*(?:by\s+extra\s*\(|=|,)\s*(?:\{[^}\n]*?=\s*)?["']?([^"'\s;{}]+)`)
		next := ""
		for _, p := range props {
			if v := set.FindStringSubmatch(p); v != nil {
				next = v[1]
				break
			}
		}
		if next == "" || next == wanted {
			return ""
		}
		wanted = next
	}
	return ""
}

// compareVersions compares the numbers of two versions; a release is newer than its previews.
func compareVersions(a, b string) int {
	an, ap, _ := strings.Cut(a, "-")
	bn, bp, _ := strings.Cut(b, "-")
	as, bs := strings.Split(an, "."), strings.Split(bn, ".")
	for i := range max(len(as), len(bs)) {
		if c := cmp.Compare(part(as, i), part(bs, i)); c != 0 {
			return c
		}
	}
	if (ap == "") != (bp == "") {
		if ap == "" {
			return 1
		}
		return -1
	}
	return strings.Compare(ap, bp)
}

func part(s []string, i int) int {
	if i >= len(s) {
		return 0
	}
	n, _ := strconv.Atoi(s[i])
	return n
}
