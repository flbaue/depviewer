package toolchain

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// The Kotlin version a module declares, and what a report says when another one read its code
// (spec/wiki/functional-requirements/FR-164-report-when-kotlin-is-read-with-another-version.md).

func kotlinPlugin(version string) string {
	return `plugins { kotlin("jvm") version "` + version + `" }`
}

func TestTheNearestDeclarationCounts(t *testing.T) {
	const catalog = "[plugins]\njvm = { id = \"org.jetbrains.kotlin.jvm\", version = \"2.4.0\" }\n"
	for name, c := range map[string]struct {
		files map[string]string
		want  string
	}{
		"module before root":     {map[string]string{"build.gradle.kts": kotlinPlugin("2.4.0"), "app/build.gradle.kts": kotlinPlugin("2.2.21")}, "2.2.21"},
		"module before catalog":  {map[string]string{"gradle/libs.versions.toml": catalog, "app/build.gradle.kts": kotlinPlugin("2.2.21")}, "2.2.21"},
		"module before buildSrc": {map[string]string{"app/build.gradle.kts": kotlinPlugin("2.2.21"), "app/buildSrc/build.gradle.kts": kotlinPlugin("2.4.0")}, "2.2.21"},
		"own file, own catalog":  {map[string]string{"app/build.gradle.kts": kotlinPlugin("2.2.21"), "app/gradle/libs.versions.toml": catalog}, "2.2.21"},
		"pom before parent pom": {map[string]string{
			"pom.xml":     `<project><build><pluginManagement><plugins><plugin><artifactId>kotlin-maven-plugin</artifactId><version>2.4.0</version></plugin></plugins></pluginManagement></build></project>`,
			"app/pom.xml": `<project><build><plugins><plugin><artifactId>kotlin-maven-plugin</artifactId><version>2.2.21</version></plugin></plugins></build></project>`}, "2.2.21"},
		"version of the parent pom": {map[string]string{
			"pom.xml":     `<project><properties><kotlin.version>2.2.21</kotlin.version></properties><build><pluginManagement><plugins><plugin><artifactId>kotlin-maven-plugin</artifactId><version>2.4.0</version></plugin></plugins></pluginManagement></build></project>`,
			"app/pom.xml": `<project><build><plugins><plugin><artifactId>kotlin-maven-plugin</artifactId></plugin></plugins></build></project>`}, "2.4.0"},
		"property of Spring's parent": {map[string]string{
			"pom.xml":     `<project><properties><kotlin.version>2.2.21</kotlin.version></properties></project>`,
			"app/pom.xml": `<project><build><plugins><plugin><artifactId>kotlin-maven-plugin</artifactId></plugin></plugins></build></project>`}, "2.2.21"},
		"line break in a version":     {map[string]string{"app/pom.xml": "<project><build><plugins><plugin><artifactId>kotlin-maven-plugin</artifactId><version>2.2.0\n::error::x</version></plugin></plugins></build></project>"}, "2.2.0"},
		"strict version":              {map[string]string{"app/build.gradle.kts": kotlinPlugin("2.2.21!!")}, "2.2.21"},
		"root without a module's own": {map[string]string{"build.gradle.kts": kotlinPlugin("2.4.0"), "app/build.gradle.kts": `plugins { kotlin("jvm") }`}, "2.4.0"},
		"unreadable, then root":       {map[string]string{"build.gradle.kts": kotlinPlugin("2.4.0"), "app/build.gradle.kts": `plugins { kotlin("jvm") version embedded }`}, "2.4.0"},
		"newest of one folder":        {map[string]string{"app/build.gradle.kts": kotlinPlugin("2.2.21") + "\n" + `plugins { id("org.jetbrains.kotlin.plugin.spring") version "2.3.0" }`}, "2.3.0"},
		"none":                        {map[string]string{"app/a.kt": ""}, ""},
	} {
		c.files[".git/HEAD"] = ""
		got := declaredBy([]KotlinProject{{"app", filepath.Join(tree(t, c.files), "app")}})
		if len(got) != 1 || got[0].version != c.want {
			t.Errorf("%s: %v, want %q", name, got, c.want)
		}
	}
}

// TestOtherKotlinVersions: each case of "What to try", the first that applies counts.
func TestOtherKotlinVersions(t *testing.T) {
	const (
		build = "Build the project once, so that its Kotlin compiler is in the cache of Gradle or Maven, and scan again."
		unset = "Unset DEPVIEWER_KOTLIN, or set it to a Kotlin compiler of that version."
		set   = "Set DEPVIEWER_KOTLIN to a Kotlin compiler of the project's version."
	)
	for name, c := range map[string]struct {
		declared     string // module=version
		used, source string
		want         []string // version|modules|part of the message|fix
	}{
		"another minor":             {"app=2.2.21", "2.4.0", "path", []string{"2.2.21|app|read with Kotlin 2.4.0 from the PATH|" + build}},
		"another patch":             {"app=2.2.0", "2.2.21", "path", []string{"2.2.0|app||"}},
		"a preview":                 {"app=2.4.0", "2.4.0-RC", "path", []string{"2.4.0|app||"}},
		"2.1 is not 2.10":           {"app=2.1.0", "2.10.0", "path", []string{"2.1.0|app|supports Kotlin 2.2 to 2.5|"}},
		"a dynamic patch":           {"app=2.2.+", "2.4.0", "path", []string{"2.2.+|app|declares Kotlin 2.2.+|" + build}},
		"override":                  {"app=2.2.21", "2.4.0", "override", []string{"2.2.21|app|from the override DEPVIEWER_KOTLIN|" + unset}},
		"unknown":                   {"app=", "2.4.0", "path", []string{"|app|cannot read which Kotlin version|" + set}},
		"unknown, override":         {"app=", "2.4.0", "override", []string{"|app|cannot compare the versions|"}},
		"too old":                   {"app=2.1.21", "2.4.0", "path", []string{"2.1.21|app|supports Kotlin 2.2 to 2.5|"}},
		"too old, override":         {"app=2.1.21", "2.4.0", "override", []string{"2.1.21|app|supports Kotlin 2.2 to 2.5|"}},
		"newer module":              {"app=2.4.0 legacy=2.2.21", "2.4.0", "project", []string{"2.4.0|app||", "2.2.21|legacy|One compiler reads all modules|"}},
		"newer module, override":    {"app=2.4.0 legacy=2.2.21", "2.4.0", "override", []string{"2.4.0|app||", "2.2.21|legacy|One compiler reads all modules|"}},
		"newer module not built":    {"app=2.4.0 legacy=2.2.21", "2.2.21", "project", []string{"2.4.0|app|read with Kotlin 2.2.21 from the project's build cache|" + build, "2.2.21|legacy||"}},
		"none built":                {"app=2.4.0 legacy=2.2.21", "2.5.0", "path", []string{"2.4.0|app|read with Kotlin 2.5.0|" + build, "2.2.21|legacy|One compiler reads all modules|"}},
		"newer module out of range": {"app=2.9.0 legacy=2.2.21", "2.4.0", "path", []string{"2.9.0|app|supports Kotlin 2.2 to 2.5|", "2.2.21|legacy|declares Kotlin 2.2.21|" + build}},
		"newer patch only":          {"app=2.2.21 legacy=2.2.0", "2.4.0", "path", []string{"2.2.21|app|declares|" + build, "2.2.0|legacy|declares|" + build}},
		"one version, two modules":  {"a=2.2.0 b=2.4.0 c=2.2.0", "2.4.0", "project", []string{"2.2.0|a c|One compiler|", "2.4.0|b||"}},
	} {
		got := declaredAs(c.declared, c.used, c.source)
		if len(got) != len(c.want) {
			t.Errorf("%s: %s", name, jsonv.Write(got))
			continue
		}
		for i, w := range c.want {
			if e := got[i].(*jsonv.Object); !isEntry(e, strings.Split(w, "|")) {
				t.Errorf("%s: %s, want %s", name, jsonv.Write(e), w)
			}
		}
	}
}

// declaredAs is the field `declared` for modules (module=version, ...) that a compiler read.
func declaredAs(modules, used, source string) []any {
	tc := &Toolchain{}
	var names []string
	supported := []any{}
	for _, d := range strings.Fields(modules) {
		m, v, _ := strings.Cut(d, "=")
		tc.kotlin = append(tc.kotlin, kotlinModule{m, v})
		names = append(names, m)
		if v != "" && compareVersions(minor(v), "2.2") >= 0 && compareVersions(minor(v), "2.5") <= 0 {
			supported = append(supported, v)
		}
	}
	return tc.declaredIn(jsonv.NewObject().Set("version", used).Set("source", source).Set("range", "2.2 to 2.5").Set("supported", supported), names)
}

// isEntry compares an entry with its version, modules, a part of its message ("" for no message) and its fix.
func isEntry(e *jsonv.Object, want []string) bool {
	return str(e, "version") == want[0] && jsonv.Write(e.Get("modules")) == jsonv.Write(strings.Fields(want[1])) &&
		strings.Contains(str(e, "message"), want[2]) && e.Has("message") == (want[2] != "") && str(e, "fix") == want[3]
}

// TestDeclaredOnlyOfReadModules: a module whose Kotlin code no compiler read has no entry.
func TestDeclaredOnlyOfReadModules(t *testing.T) {
	tc := &Toolchain{kotlin: []kotlinModule{{"app", "2.2.0"}, {"lib", "2.2.0"}}}
	lang := jsonv.NewObject().Set("version", "2.4.0").Set("source", "path").Set("range", "2.2 to 2.5").Set("supported", []any{"2.2.0"})
	if got := jsonv.Write(tc.declaredIn(lang, []string{"lib"})); !strings.Contains(got, `"modules":["lib"]`) {
		t.Error(got)
	}
}
