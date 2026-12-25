package toolchain

import (
	"cmp"
	"encoding/xml"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// KotlinCompilers are the Kotlin compilers for the projects in dirs as the jvm extractor's option `kotlin`, the first
// choice first: DEPVIEWER_KOTLIN, those of the versions the projects declare, from the caches of Gradle and
// Maven, and the kotlinc on the PATH. The extractor takes the first one it supports. One without jars was not
// found, which the extractor says. Nothing is downloaded
// (spec/wiki/functional-requirements/FR-052-analyse-kotlin-with-the-kotlin-compiler.md).
func KotlinCompilers(dirs []string) []any {
	out := []any{}
	add := func(source, version, path string, jars []string) {
		out = append(out, jsonv.NewObject().Set("version", version).Set("source", source).Set("path", path).Set("jars", anyList(jars)))
	}
	if o := os.Getenv("DEPVIEWER_KOTLIN"); o != "" {
		version, home, jars := kotlinHome(absolute(o))
		add("override", version, cmp.Or(home, o), jars)
	}
	repos := localRepositories()
	for _, v := range declaredKotlin(dirs) {
		jars := repos.kotlinCompiler(v)
		path := ""
		if len(jars) > 0 {
			path = jars[0]
		}
		add("project", v, path, jars)
	}
	if k := onPath("kotlinc"); k != "" {
		if real, err := realPath(k); err == nil {
			k = real
		}
		if version, home, jars := kotlinHome(k); len(jars) > 0 {
			add("path", version, home, jars)
		}
	}
	return out
}

// kotlinSkipped is toolchain-missing as the jvm extractor reports it: for a module without a supported Kotlin
// compiler, and for Java code with errors that come from the skipped Kotlin code (FR-052).
var kotlinSkipped = map[string]advice{
	"kotlin": {"No supported Kotlin compiler was found", "The module's Kotlin code is not scanned.", kotlinFix},
	"java":   {"No supported Kotlin compiler was found", "References to the project's Kotlin code are unresolved.", kotlinFix},
}

const kotlinFix = "Build the project once, so that its Kotlin compiler is in the cache of Gradle or Maven, and scan again. " +
	"If the project uses another version, put a supported kotlinc on the PATH or set DEPVIEWER_KOTLIN."

func anyList(l []string) []any {
	out := make([]any, len(l))
	for i, s := range l {
		out[i] = s
	}
	return out
}

// The jars of a kotlinc folder that the compiler needs.
var distribution = []string{"kotlin-compiler.jar", "kotlin-stdlib.jar", "kotlin-script-runtime.jar", "kotlin-reflect.jar",
	"kotlin-daemon-client.jar", "kotlinx-coroutines-core-jvm.jar", "trove4j.jar", "annotations-13.0.jar"}

var release = regexp.MustCompile(`-release-\d+$`)

// kotlinHome is the compiler of a kotlinc folder, given that folder or its bin/kotlinc: its version, "" if
// there is none, its folder and its jars. Homebrew puts the folder into libexec.
func kotlinHome(path string) (version, home string, jars []string) {
	up := filepath.Dir(filepath.Dir(path))
	for _, h := range []string{path, filepath.Join(path, "libexec"), up, filepath.Join(up, "libexec")} {
		if !isRegular(filepath.Join(h, "lib", "kotlin-compiler.jar")) {
			continue
		}
		text, err := os.ReadFile(filepath.Join(h, "build.txt"))
		if err != nil {
			continue
		}
		for _, j := range distribution {
			if j = filepath.Join(h, "lib", j); isRegular(j) {
				jars = append(jars, j)
			}
		}
		return release.ReplaceAllString(strings.TrimSpace(string(text)), ""), h, jars
	}
	return "", "", nil
}

// repositories are local folders with the artifacts of builds.
type repositories struct{ gradle, maven string }

func localRepositories() repositories {
	home, _ := os.UserHomeDir()
	return repositories{filepath.Join(Env("GRADLE_USER_HOME", filepath.Join(home, ".gradle")), "caches", "modules-2", "files-2.1"),
		mavenRepository(home)}
}

var (
	mavenOption   = regexp.MustCompile(`-Dmaven\.repo\.local=(?:"([^"]+)"|'([^']+)'|(\S+))`)
	mavenVariable = regexp.MustCompile(`\$\{(user\.home|env\.\w+)\}`)
)

// mavenRepository is Maven's local repository, as the variables with its options and the user's settings place it.
func mavenRepository(home string) string {
	if m := mavenOption.FindStringSubmatch(os.Getenv("MAVEN_ARGS") + " " + os.Getenv("MAVEN_OPTS")); m != nil {
		return m[1] + m[2] + m[3]
	}
	var settings struct {
		Repository string `xml:"localRepository"`
	}
	readXML(filepath.Join(home, ".m2", "settings.xml"), &settings)
	set := mavenVariable.ReplaceAllStringFunc(strings.TrimSpace(settings.Repository), func(v string) string {
		if name, ok := strings.CutPrefix(v[2:len(v)-1], "env."); ok {
			return os.Getenv(name)
		}
		return home
	})
	return cmp.Or(set, filepath.Join(home, ".m2", "repository"))
}

// file is the file of an artifact, "" if no build left it there.
func (r repositories) file(group, artifact, version, ext string) string {
	name := artifact + "-" + version + "." + ext
	if f := filepath.Join(r.maven, filepath.FromSlash(strings.ReplaceAll(group, ".", "/")), artifact, version, name); isRegular(f) {
		return f
	}
	dir := filepath.Join(r.gradle, group, artifact, version) // below it a folder for each checksum
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if f := filepath.Join(dir, e.Name(), name); isRegular(f) {
			return f
		}
	}
	return ""
}

// newest is the jar of the newest version of an artifact: a build may have replaced the version a pom names.
func (r repositories) newest(group, artifact string) string {
	var versions []string
	for _, dir := range []string{filepath.Join(r.maven, filepath.FromSlash(strings.ReplaceAll(group, ".", "/")), artifact), filepath.Join(r.gradle, group, artifact)} {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			versions = append(versions, e.Name())
		}
	}
	slices.SortFunc(versions, func(a, b string) int { return compareVersions(b, a) })
	for _, v := range versions {
		if f := r.file(group, artifact, v, "jar"); f != "" {
			return f
		}
	}
	return ""
}

// kotlinCompiler is the compiler of a version with the jars it needs, nil if a build did not leave all of them.
func (r repositories) kotlinCompiler(version string) []string {
	const group = "org.jetbrains.kotlin"
	for _, artifact := range []string{"kotlin-compiler-embeddable", "kotlin-compiler"} { // Gradle's and Maven's
		jar, pom := r.file(group, artifact, version, "jar"), r.file(group, artifact, version, "pom")
		if jar == "" || pom == "" {
			continue
		}
		if needed, complete := r.dependencies(pom); complete {
			return append([]string{jar}, needed...)
		}
	}
	return nil
}

// dependencies are the jars a pom needs at run time, and whether all of them are there.
func (r repositories) dependencies(pom string) (jars []string, complete bool) {
	for _, d := range readPom(pom).Dependencies {
		if d.Scope == "test" || d.Scope == "provided" || d.Optional == "true" {
			continue
		}
		j := cmp.Or(r.file(d.Group, d.Artifact, d.Version, "jar"), r.newest(d.Group, d.Artifact))
		if j == "" {
			return nil, false
		}
		jars = append(jars, j)
	}
	return jars, true
}

// pom is what depviewer reads of a pom.xml.
type pom struct {
	Properties struct {
		All []struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		} `xml:",any"`
	} `xml:"properties"`
	Dependencies []pomArtifact `xml:"dependencies>dependency"`
	Plugins      []pomArtifact `xml:"build>plugins>plugin"`
	Managed      []pomArtifact `xml:"build>pluginManagement>plugins>plugin"`
}

type pomArtifact struct {
	Group    string `xml:"groupId"`
	Artifact string `xml:"artifactId"`
	Version  string `xml:"version"`
	Scope    string `xml:"scope"`
	Optional string `xml:"optional"`
}

func readPom(path string) pom {
	var p pom
	readXML(path, &p)
	return p
}

// readXML reads what a file has of the value, a broken one up to the fault.
func readXML(path string, into any) {
	if f, err := os.Open(path); err == nil {
		d := xml.NewDecoder(f)
		d.Strict = false
		_ = d.Decode(into)
		_ = f.Close()
	}
}
