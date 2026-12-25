package toolchain

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// declaredBy reads the version of the Kotlin plugin that each project's build declares: the nearest one to its
// folder that can be read, up to the root of the build. In a folder its own build file comes before what it
// shares with other projects. They are read from the text of the build files. No build tool runs (ISS-006).
func declaredBy(projects []KotlinProject) []kotlinModule {
	out := make([]kotlinModule, len(projects))
	read := map[string]kotlinBuild{} // projects share the folders above them
	for i, p := range projects {
		out[i] = kotlinModule{p.Module, nearestKotlin(p.Dir, read)}
	}
	return out
}

// nearestKotlin is the version a project declares, "" if none can be read. read keeps the folders read before.
func nearestKotlin(dir string, read map[string]kotlinBuild) string {
	var props []string // of all folders: a parent can declare a version that a variable of the project sets
	var wanted [][]string
	var managed [][]string // of Maven: these count after the plugins in use
	unversioned := false
	for ; ; dir = filepath.Dir(dir) {
		b, ok := read[dir]
		if !ok {
			b = kotlinIn(dir)
			read[dir] = b
		}
		props, wanted = append(props, b.props...), append(wanted, b.own, b.shared)
		managed, unversioned = append(managed, b.managed), unversioned || b.unversioned
		if b.root || filepath.Dir(dir) == dir {
			break
		}
	}
	for _, near := range append(wanted, managed...) {
		if v := newestOf(near, props); v != "" {
			return v
		}
	}
	if unversioned {
		return newestOf([]string{"kotlin.version"}, props) // the property of Spring Boot's parent
	}
	return ""
}

// newestOf is the newest version among what files declare, "" if none can be read.
func newestOf(wanted, props []string) string {
	newest := ""
	for _, w := range wanted {
		if v := resolved(w, props, map[string]bool{}); v != "" && (newest == "" || compareVersions(v, newest) > 0) {
			newest = v
		}
	}
	return newest
}

// kotlinBuild is what the build files of a folder say: their texts, which can set variables, what they declare
// as the version of the Kotlin plugin, a version or the name of a variable, in the folder's own build file and in
// the files it shares with the projects below it, and whether the folder is the root of a build or of a repository.
// managed is what the pluginManagement of a pom declares, unversioned that its plugin has no version.
type kotlinBuild struct {
	props, own, shared, managed []string
	unversioned, root           bool
}

var gradleFiles = []string{"build.gradle.kts", "build.gradle", "settings.gradle.kts", "settings.gradle",
	"buildSrc/build.gradle.kts", "buildSrc/build.gradle", "buildSrc/settings.gradle.kts", "build-logic/build.gradle.kts", "build-logic/build.gradle"}

const text = `["']([^"'\s]+)["']`

var (
	comments     = regexp.MustCompile(`(?s)/\*.*?\*/|(?m:(?:^|\s)//.*$)`)
	hashComments = regexp.MustCompile(`(?m)^[ \t]*[#!].*$`) // of properties and catalogs
	// The version of a Kotlin plugin: a text, or the name of a variable.
	pluginVersion = regexp.MustCompile(`(?:\bkotlin\s*\(\s*["'][\w.-]+["']\s*\)|\bid\s*\(?\s*["']org\.jetbrains\.kotlin\.[\w.-]+["']\s*\)?)\s*\.?version\s*\(?\s*(?:` + text + `|([A-Za-z_][\w.]*))`)
	pluginLibrary = regexp.MustCompile(`["']org\.jetbrains\.kotlin:kotlin-gradle-plugin:([^"'\s]+)["']`)
	// Lines of a version catalog.
	catalogPlugin  = regexp.MustCompile(`(?m)^[^#\n]*["'](?:org\.jetbrains\.kotlin\.[\w.-]+|org\.jetbrains\.kotlin:kotlin-gradle-plugin)(?::([^"']+))?["'].*$`)
	catalogParts   = regexp.MustCompile(`(?m)^[^#\n]*\bgroup\s*=\s*["']org\.jetbrains\.kotlin["'].*$`)
	catalogName    = regexp.MustCompile(`\bname\s*=\s*["']kotlin-gradle-plugin["']`)
	catalogKey     = regexp.MustCompile(`(?m)^[ \t]*(?:\[([\w.-]+)\]|((?:[\w-]+\.)*?)(id|version|version\.ref)\s*=\s*` + text + `)`)
	catalogRef     = regexp.MustCompile(`version\.ref\s*=\s*` + text)
	catalogVersion = regexp.MustCompile(`version\s*=\s*` + text)
	variable       = regexp.MustCompile(`^\$?\{?([A-Za-z_][\w.-]*)\}?$`)
	number         = regexp.MustCompile(`^\d+\.\d+`)
	// A version up to a character none has: the reports print it, and Gradle has 2.2.21!! for a strict one.
	wholeVersion = regexp.MustCompile(`^\d+\.\d+[\w.+-]*`)
)

// kotlinIn reads the build files of a folder.
func kotlinIn(dir string) kotlinBuild {
	var b kotlinBuild
	for _, name := range gradleFiles {
		if s := comments.ReplaceAllString(textOf(dir, name), " "); s != "" {
			b.props = append(b.props, s)
			if strings.HasPrefix(name, "build.gradle") {
				b.own = append(b.own, inGradle(s)...)
			} else {
				b.shared = append(b.shared, inGradle(s)...)
			}
		}
	}
	if s := hashComments.ReplaceAllString(textOf(dir, "gradle.properties"), ""); s != "" {
		b.props = append(b.props, s)
	}
	if s := hashComments.ReplaceAllString(textOf(dir, "gradle/libs.versions.toml"), ""); s != "" {
		b.props, b.shared = append(b.props, s), append(b.shared, inCatalog(s)...)
	}
	if file := filepath.Join(dir, "pom.xml"); isRegular(file) {
		p := readPom(file)
		used, unversioned := pluginVersions(p.Plugins)
		managed, _ := pluginVersions(p.Managed)
		b.props, b.own, b.managed, b.unversioned = append(b.props, propsOf(p)), append(b.own, used...), managed, unversioned
	}
	for _, name := range []string{"settings.gradle.kts", "settings.gradle", ".git"} {
		b.root = b.root || exists(filepath.Join(dir, name))
	}
	return b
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
	add := func(line string) {
		if r := catalogRef.FindStringSubmatch(line); r != nil {
			wanted = append(wanted, r[1])
		} else if v := catalogVersion.FindStringSubmatch(line); v != nil {
			wanted = append(wanted, v[1])
		}
	}
	for _, m := range catalogPlugin.FindAllStringSubmatch(s, -1) {
		if m[1] != "" {
			wanted = append(wanted, m[1])
		} else {
			add(m[0])
		}
	}
	for _, line := range catalogParts.FindAllString(s, -1) {
		if catalogName.MatchString(line) {
			add(line)
		}
	}
	return append(wanted, inCatalogTables(s)...)
}

// inCatalogTables reads the entries of a catalog that have their keys on lines of their own.
func inCatalogTables(s string) (wanted []string) {
	table, ids, versions := "", map[string]bool{}, [][2]string{}
	for _, m := range catalogKey.FindAllStringSubmatch(s, -1) {
		switch entry := table + "." + strings.TrimSuffix(m[2], "."); {
		case m[1] != "":
			table = m[1]
		case m[3] == "id":
			ids[entry] = strings.HasPrefix(m[4], "org.jetbrains.kotlin.")
		default:
			versions = append(versions, [2]string{entry, m[4]})
		}
	}
	for _, v := range versions {
		if ids[v[0]] {
			wanted = append(wanted, v[1])
		}
	}
	return wanted
}

// propsOf are the properties of a pom, one in a line.
func propsOf(p pom) (props string) {
	for _, e := range p.Properties.All {
		props += e.XMLName.Local + "=" + strings.TrimSpace(e.Value) + "\n"
	}
	return props
}

// pluginVersions are the versions of the Kotlin plugin among the plugins of a pom, and whether one has none.
func pluginVersions(plugins []pomArtifact) (wanted []string, unversioned bool) {
	for _, a := range plugins {
		if a.Artifact != "kotlin-maven-plugin" {
			continue
		}
		if v := strings.TrimSpace(a.Version); v != "" {
			wanted = append(wanted, v)
		} else {
			unversioned = true
		}
	}
	return wanted, unversioned
}

// resolved is a version, or that of the variable it names: `name = "2.2.0"`, `name=2.2.0` or `set("name", "2.2.0")`
// in one of the texts. A variable can name another one; tried are those that were looked up.
func resolved(wanted string, props []string, tried map[string]bool) string {
	if v := wholeVersion.FindString(wanted); v != "" {
		return v
	}
	m := variable.FindStringSubmatch(wanted)
	if m == nil || tried[wanted] {
		return ""
	}
	tried[wanted] = true
	for _, p := range props {
		for _, v := range setting(strings.TrimSuffix(m[1], ".get")).FindAllStringSubmatch(p, -1) { // the same name can stand for something else
			if got := resolved(v[1], props, tried); got != "" {
				return got
			}
		}
	}
	return ""
}

// setting finds where a variable gets its value. `libs.versions.kotlin.jvm` is `kotlin-jvm` in the catalog.
func setting(variable string) *regexp.Regexp {
	name := regexp.QuoteMeta(variable[strings.LastIndex(variable, ".")+1:]) // also ext.kotlin_version
	if _, entry, ok := strings.Cut(variable, ".versions."); ok {
		name = strings.ReplaceAll(regexp.QuoteMeta(entry), `\.`, "[._-]")
	} else if strings.Contains(variable, ".") {
		name = "(?:" + regexp.QuoteMeta(variable) + "|" + name + ")"
	}
	return regexp.MustCompile(`(?:(?:^|[^\w.-]|ext\.)` + name + `["'\]]*\s*(?:by\s+extra\s*\(|=)|\b(?:set|version)\s*\(\s*["']` + name + `["']\s*,)` +
		`\s*(?:\{[^}\n]*?=\s*)?["']?([^"'\s;{}]+)`)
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
