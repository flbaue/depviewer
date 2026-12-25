package toolchain

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// tree writes files below a new folder and returns it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		f := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestDeclaredKotlin(t *testing.T) {
	pom := func(props, version string) string {
		return `<project xmlns="http://maven.apache.org/POM/4.0.0"><properties>` + props + `</properties><build><plugins><plugin>
<groupId>org.jetbrains.kotlin</groupId><artifactId>kotlin-maven-plugin</artifactId>` + version + `</plugin></plugins></build></project>`
	}
	for name, c := range map[string]struct {
		files map[string]string
		want  []string
	}{
		"plugins block":        {map[string]string{"app/build.gradle.kts": `plugins { kotlin("jvm") version "2.2.21" }`}, []string{"2.2.21"}},
		"plugin id":            {map[string]string{"app/build.gradle.kts": `plugins { id("org.jetbrains.kotlin.android") version "2.3.0" apply false }`}, []string{"2.3.0"}},
		"Groovy":               {map[string]string{"app/build.gradle": `plugins { id 'org.jetbrains.kotlin.jvm' version '2.2.0' }`}, []string{"2.2.0"}},
		"parent folder":        {map[string]string{"build.gradle.kts": `plugins { kotlin("jvm") version "2.4.0" apply false }`, "app/build.gradle.kts": `plugins { kotlin("jvm") }`}, []string{"2.4.0"}},
		"settings":             {map[string]string{"settings.gradle.kts": `pluginManagement { plugins { kotlin("jvm") version "2.4.10" } }`}, []string{"2.4.10"}},
		"gradle.properties":    {map[string]string{"app/build.gradle.kts": "val kotlinVersion: String by project\nplugins { kotlin(\"jvm\") version kotlinVersion }", "gradle.properties": "x=1\nkotlinVersion=2.3.20\n"}, []string{"2.3.20"}},
		"buildscript":          {map[string]string{"build.gradle": "buildscript { ext.kotlin_version = '2.3.21'\n dependencies { classpath \"org.jetbrains.kotlin:kotlin-gradle-plugin:$kotlin_version\" } }"}, []string{"2.3.21"}},
		"catalog ref":          {map[string]string{"gradle/libs.versions.toml": "[versions]\nagp = \"8.1\"\nkotlin = \"2.5.0\"\n[plugins]\njvm = { id = \"org.jetbrains.kotlin.jvm\", version.ref = \"kotlin\" }\n"}, []string{"2.5.0"}},
		"catalog version":      {map[string]string{"gradle/libs.versions.toml": "[plugins]\njvm = { id = \"org.jetbrains.kotlin.jvm\", version = \"2.2.10\" }\n"}, []string{"2.2.10"}},
		"catalog short":        {map[string]string{"gradle/libs.versions.toml": "[plugins]\njvm = \"org.jetbrains.kotlin.jvm:2.2.20\"\n"}, []string{"2.2.20"}},
		"catalog library":      {map[string]string{"gradle/libs.versions.toml": "[versions]\nk = { strictly = \"2.2.20\" }\n[libraries]\np = { module = \"org.jetbrains.kotlin:kotlin-gradle-plugin\", version.ref = \"k\" }\n"}, []string{"2.2.20"}},
		"another library":      {map[string]string{"gradle/libs.versions.toml": "[plugins]\nx = { id = \"org.jetbrains.kotlinx.kover\", version = \"0.9.0\" }\n"}, nil},
		"commented out":        {map[string]string{"app/build.gradle.kts": "plugins {\n  // kotlin(\"jvm\") version \"2.0.0\"\n  /* kotlin(\"jvm\") version \"2.1.0\" */\n}"}, nil},
		"property comment":     {map[string]string{"build.gradle": "plugins { id 'org.jetbrains.kotlin.jvm' version \"${kv}\" }", "gradle.properties": "#kv=2.1.0\n ! kv=2.1.10\nkv=2.3.0\n"}, []string{"2.3.0"}},
		"catalog comment":      {map[string]string{"gradle/libs.versions.toml": "[versions]\n# kotlin = \"2.1.0\"\nkotlin = \"2.3.0\"\n[plugins]\njvm = { id = \"org.jetbrains.kotlin.jvm\", version.ref = \"kotlin\" }\n"}, []string{"2.3.0"}},
		"Maven":                {map[string]string{"app/pom.xml": pom("", "<version>2.2.21</version>")}, []string{"2.2.21"}},
		"Maven property":       {map[string]string{"app/pom.xml": pom("", "<version>${kotlin.version}</version>"), "pom.xml": `<project><properties><kotlin.version>2.3.10</kotlin.version></properties></project>`}, []string{"2.3.10"}},
		"Maven parent":         {map[string]string{"app/pom.xml": pom("<kotlin.version>2.3.0</kotlin.version>", "")}, []string{"2.3.0"}},
		"unknown variable":     {map[string]string{"app/build.gradle.kts": `plugins { kotlin("jvm") version embeddedVersion }`}, nil},
		"nothing":              {map[string]string{"app/a.kt": ""}, nil},
		"catalog group":        {map[string]string{"gradle/libs.versions.toml": "[versions]\nkotlin = \"2.2.0\"\n[libraries]\np = { group = \"org.jetbrains.kotlin\", name = \"kotlin-gradle-plugin\", version.ref = \"kotlin\" }\ns = { group = \"org.jetbrains.kotlin\", name = \"kotlin-stdlib\", version = \"2.1.0\" }\n"}, []string{"2.2.0"}},
		"catalog accessor":     {map[string]string{"gradle/libs.versions.toml": "[versions]\nkotlin = \"2.2.0\"\n", "build.gradle.kts": `plugins { kotlin("jvm") version libs.versions.kotlin.get() }`}, []string{"2.2.0"}},
		"catalog accessor -":   {map[string]string{"gradle/libs.versions.toml": "[versions]\njvm = \"21.0\"\nkotlin-jvm = \"2.2.0\"\n", "build.gradle.kts": `plugins { kotlin("jvm") version libs.versions.kotlin.jvm.get() }`}, []string{"2.2.0"}},
		"catalog table":        {map[string]string{"gradle/libs.versions.toml": "[versions]\nkotlin = \"2.2.0\"\n[plugins.jvm]\nid = \"org.jetbrains.kotlin.jvm\"\nversion.ref = \"kotlin\"\n[plugins.other]\nid = \"x\"\nversion = \"3.0\"\n"}, []string{"2.2.0"}},
		"catalog table, last":  {map[string]string{"gradle/libs.versions.toml": "[versions]\nkotlin = \"2.2.0\"\n[plugins.jvm]\nversion.ref = \"kotlin\"\nid = \"org.jetbrains.kotlin.jvm\"\n"}, []string{"2.2.0"}},
		"catalog keys":         {map[string]string{"gradle/libs.versions.toml": "[versions]\nkotlin = \"2.2.0\"\n[plugins]\njvm.id = \"org.jetbrains.kotlin.jvm\"\njvm.version.ref = \"kotlin\"\nother.id = \"x\"\nother.version = \"3.0\"\n"}, []string{"2.2.0"}},
		"names of themselves":  {map[string]string{"build.gradle.kts": `plugins { kotlin("jvm") version version }` + strings.Repeat("\nversion = version", 60)}, nil},
		"project of that name": {map[string]string{"settings.gradle.kts": "include(\":x:kotlin\", \":x:java\")\ninclude(\"kotlin\", \"java\")", "gradle/libs.versions.toml": "[versions]\nkotlin = \"2.2.0\"\n[plugins]\njvm = { id = \"org.jetbrains.kotlin.jvm\", version.ref = \"kotlin\" }\n"}, []string{"2.2.0"}},
		"catalog in settings":  {map[string]string{"settings.gradle.kts": "version(\"kotlin\", \"2.2.0\")\nplugin(\"jvm\", \"org.jetbrains.kotlin.jvm\").versionRef(\"kotlin\")", "app/build.gradle": `plugins { id 'org.jetbrains.kotlin.jvm' version kotlin }`}, []string{"2.2.0"}},
		"extra set":            {map[string]string{"build.gradle.kts": `extra.set("kv", "2.2.0")`, "app/build.gradle.kts": `plugins { kotlin("jvm") version kv }`}, []string{"2.2.0"}},
		"second project":       {map[string]string{"build.gradle.kts": `val kv = "2.2.0"`, "app/a.kt": "", "lib/build.gradle.kts": `plugins { kotlin("jvm") version kv }`}, []string{"2.2.0"}},
		"second Maven module":  {map[string]string{"pom.xml": `<project><properties><kotlin.version>2.3.10</kotlin.version></properties></project>`, "app/a.kt": "", "lib/pom.xml": pom("", "<version>${kotlin.version}</version>")}, []string{"2.3.10"}},
		"above the repository": {map[string]string{"build.gradle.kts": `plugins { kotlin("jvm") version "2.4.0" }`, "app/.git/HEAD": "", "lib/.git/HEAD": ""}, nil},
		"newest first":         {map[string]string{"app/build.gradle.kts": `plugins { kotlin("jvm") version "2.2.9" }`, "lib/build.gradle.kts": `plugins { kotlin("jvm") version "2.2.21" }`}, []string{"2.2.21", "2.2.9"}},
	} {
		c.files[".git/HEAD"] = ""
		dir := tree(t, c.files)
		if got := declaredKotlin([]string{filepath.Join(dir, "app"), filepath.Join(dir, "lib")}); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	sorted := []string{"2.2", "2.2.1", "2.2.10", "2.4.0-Beta1", "2.4.0-RC", "2.4.0", "2.10.0"}
	for i, a := range sorted {
		for j, b := range sorted {
			if got, want := compareVersions(a, b), min(1, max(-1, i-j)); got != want {
				t.Errorf("%s and %s: %d, want %d", a, b, got, want)
			}
		}
	}
}

const compilerPom = `<project><dependencies>
<dependency><groupId>org.jetbrains.kotlin</groupId><artifactId>kotlin-stdlib</artifactId><version>2.2.21</version><scope>runtime</scope></dependency>
<dependency><groupId>org.jetbrains.kotlinx</groupId><artifactId>kotlinx-coroutines-core-jvm</artifactId><version>1.8.0</version></dependency>
<dependency><groupId>junit</groupId><artifactId>junit</artifactId><version>4</version><scope>test</scope></dependency>
</dependencies></project>`

// caches are the files that a build of a project with Kotlin 2.2.21 leaves.
func caches(tool string) map[string]string {
	if tool == "gradle" {
		g := ".gradle/caches/modules-2/files-2.1/"
		return map[string]string{
			g + "org.jetbrains.kotlin/kotlin-compiler-embeddable/2.2.21/ab/kotlin-compiler-embeddable-2.2.21.jar":    "",
			g + "org.jetbrains.kotlin/kotlin-compiler-embeddable/2.2.21/cd/kotlin-compiler-embeddable-2.2.21.pom":    compilerPom,
			g + "org.jetbrains.kotlin/kotlin-stdlib/2.2.21/ef/kotlin-stdlib-2.2.21.jar":                              "",
			g + "org.jetbrains.kotlinx/kotlinx-coroutines-core-jvm/1.7.3/01/kotlinx-coroutines-core-jvm-1.7.3.jar":   "",
			g + "org.jetbrains.kotlinx/kotlinx-coroutines-core-jvm/1.10.2/23/kotlinx-coroutines-core-jvm-1.10.2.jar": "",
		}
	}
	m := ".m2/repository/org/jetbrains/"
	return map[string]string{
		m + "kotlin/kotlin-compiler/2.2.21/kotlin-compiler-2.2.21.jar":                        "",
		m + "kotlin/kotlin-compiler/2.2.21/kotlin-compiler-2.2.21.pom":                        compilerPom,
		m + "kotlin/kotlin-stdlib/2.2.21/kotlin-stdlib-2.2.21.jar":                            "",
		m + "kotlinx/kotlinx-coroutines-core-jvm/1.8.0/kotlinx-coroutines-core-jvm-1.8.0.jar": "",
	}
}

func TestMavenRepository(t *testing.T) {
	const args = "-B -Dmaven.repo.local="
	for name, c := range map[string]struct{ settings, args, want string }{
		"default":        {"", "", "HOME/.m2/repository"},
		"settings":       {"<settings><localRepository>/a/repo</localRepository></settings>", "", "/a/repo"},
		"home":           {"<settings><localRepository>${user.home}/r</localRepository></settings>", "", "HOME/r"},
		"environment":    {"<settings><localRepository>${env.REPO_DIR}/r</localRepository></settings>", "", "/env/r"},
		"empty":          {"<settings><localRepository> </localRepository></settings>", "", "HOME/.m2/repository"},
		"command line":   {"<settings><localRepository>/a/repo</localRepository></settings>", args + "/b/repo -q", "/b/repo"},
		"quoted options": {"", args + `"/b c/repo" -q`, "/b c/repo"},
	} {
		home := tree(t, map[string]string{".m2/settings.xml": c.settings})
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("REPO_DIR", "/env")
		t.Setenv("MAVEN_OPTS", "")
		t.Setenv("MAVEN_ARGS", c.args)
		if got, want := filepath.ToSlash(localRepositories().maven), strings.Replace(c.want, "HOME", filepath.ToSlash(home), 1); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

func TestKotlinCompilers(t *testing.T) {
	project := func(version string) string {
		return tree(t, map[string]string{".git/HEAD": "", "build.gradle.kts": `plugins { kotlin("jvm") version "` + version + `" }`})
	}
	dist := tree(t, map[string]string{"kotlinc/build.txt": "2.4.0-release-540\n", "kotlinc/bin/kotlinc": "", "kotlinc/lib/kotlin-compiler.jar": "", "kotlinc/lib/kotlin-stdlib.jar": "", "kotlinc/lib/kotlin-test.jar": ""})
	brew := tree(t, map[string]string{"libexec/build.txt": "2.5.0-Beta1-release-1", "bin/kotlinc": "", "libexec/lib/kotlin-compiler.jar": ""})
	for _, k := range []string{filepath.Join(dist, "kotlinc", "bin", "kotlinc"), filepath.Join(brew, "bin", "kotlinc")} {
		if err := os.Chmod(k, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	incomplete := caches("maven")
	delete(incomplete, ".m2/repository/org/jetbrains/kotlin/kotlin-stdlib/2.2.21/kotlin-stdlib-2.2.21.jar")
	for name, c := range map[string]struct {
		home                    map[string]string
		version, path, override string
		want                    []string // source version jars
	}{
		"Gradle's cache":     {home: caches("gradle"), version: "2.2.21", want: []string{"project 2.2.21 kotlin-compiler-embeddable-2.2.21.jar kotlin-stdlib-2.2.21.jar kotlinx-coroutines-core-jvm-1.10.2.jar"}},
		"Maven's repository": {home: caches("maven"), version: "2.2.21", want: []string{"project 2.2.21 kotlin-compiler-2.2.21.jar kotlin-stdlib-2.2.21.jar kotlinx-coroutines-core-jvm-1.8.0.jar"}},
		"another version":    {home: caches("maven"), version: "2.2.20", want: []string{"project 2.2.20"}},
		"incomplete":         {home: incomplete, version: "2.2.21", want: []string{"project 2.2.21"}},
		"in order": {home: caches("maven"), version: "2.2.21", path: filepath.Join(dist, "kotlinc", "bin"), override: brew,
			want: []string{"override 2.5.0-Beta1 kotlin-compiler.jar", "project 2.2.21 kotlin-compiler-2.2.21.jar kotlin-stdlib-2.2.21.jar kotlinx-coroutines-core-jvm-1.8.0.jar", "path 2.4.0 kotlin-compiler.jar kotlin-stdlib.jar"}},
		"Homebrew":         {version: "2.2.21", path: filepath.Join(brew, "bin"), want: []string{"project 2.2.21", "path 2.5.0-Beta1 kotlin-compiler.jar"}},
		"override folder":  {version: "2.2.21", override: filepath.Join(dist, "kotlinc"), want: []string{"override 2.4.0 kotlin-compiler.jar kotlin-stdlib.jar", "project 2.2.21"}},
		"override program": {version: "2.2.21", override: filepath.Join(dist, "kotlinc", "bin", "kotlinc"), want: []string{"override 2.4.0 kotlin-compiler.jar kotlin-stdlib.jar", "project 2.2.21"}},
		"wrong override":   {version: "2.2.21", override: filepath.Join(dist, "none"), want: []string{"override ", "project 2.2.21"}},
	} {
		home := tree(t, c.home)
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("GRADLE_USER_HOME", "")
		t.Setenv("MAVEN_OPTS", "")
		t.Setenv("MAVEN_ARGS", "")
		t.Setenv("PATH", c.path)
		t.Setenv("DEPVIEWER_KOTLIN", c.override)
		var got []string
		for _, o := range KotlinCompilers([]string{project(c.version)}) {
			k := o.(*jsonv.Object)
			s := str(k, "source") + " " + str(k, "version")
			for _, j := range k.Get("jars").([]any) {
				s += " " + filepath.Base(j.(string))
			}
			got = append(got, s)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
