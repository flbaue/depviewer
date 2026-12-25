package toolchain

import (
	"slices"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// KotlinProject is a module with Kotlin code and the folder of its project.
type KotlinProject struct{ Module, Dir string }

// kotlinModule is a module and the Kotlin version it declares, "" if depviewer can read none.
type kotlinModule struct{ name, version string }

// UseKotlin gives the jvm extractor the compilers for the projects, and keeps what they declare for the provenance.
func (t *Toolchain) UseKotlin(projects []KotlinProject) {
	t.kotlin = declaredBy(projects)
	t.Options.Set("kotlin", kotlinCompilers(versionsOf(t.kotlin)))
}

// versionsOf are the versions the modules declare, the newest first.
func versionsOf(modules []kotlinModule) []string {
	var out []string
	for _, m := range modules {
		if m.version != "" && !slices.Contains(out, m.version) {
			out = append(out, m.version)
		}
	}
	slices.SortStableFunc(out, func(a, b string) int { return compareVersions(b, a) })
	return out
}

// kotlinUse is the compiler that read the Kotlin code of a run, as the extractor's entry of `languages` names it.
type kotlinUse struct {
	version, source, supportedRange string
	supported                       []any
}

// declaredIn is the field `declared` of the provenance of Kotlin: each version the modules declare with its
// modules, and where another minor version read them, what a report says and what to try
// (spec/wiki/functional-requirements/FR-164-report-when-kotlin-is-read-with-another-version.md).
func (t *Toolchain) declaredIn(language *jsonv.Object, modules []string) []any {
	if read, ok := language.Get("read").([]any); ok {
		modules = retain(modules, read)
	}
	supported, _ := language.Get("supported").([]any)
	use := kotlinUse{str(language, "version"), str(language, "source"), str(language, "range"), supported}
	var versions []string
	named := map[string][]string{}
	for _, m := range t.kotlin {
		if !slices.Contains(modules, m.name) || slices.Contains(named[m.version], m.name) {
			continue
		}
		if named[m.version] == nil {
			versions = append(versions, m.version)
		}
		named[m.version] = append(named[m.version], m.name)
	}
	out := []any{}
	for _, v := range versions {
		o := jsonv.NewObject().Set("version", orNil(v)).Set("modules", anyList(named[v]))
		if v == "" || minor(v) != minor(use.version) {
			message, fix := t.otherVersion(v, use)
			o.Set("message", message).Set("fix", orNil(fix))
		}
		out = append(out, o)
	}
	return out
}

func orNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// placeOf says where a compiler was found, by its source.
var placeOf = map[string]string{"override": "the override DEPVIEWER_KOTLIN", "project": "the project's build cache", "path": "the PATH"}

// otherVersion says that another compiler read the code than the declared one, "" if that is unknown, and what
// to try, "" for nothing. The first case that applies counts. DEPVIEWER_JVM_EXTRACTOR can bring an extractor that
// names no range.
func (t *Toolchain) otherVersion(declared string, use kotlinUse) (message, fix string) {
	read := "its code was read with Kotlin " + use.version + " from " + placeOf[use.source] + "."
	differs := "The project declares Kotlin " + declared + ", but " + read
	unknown := "depviewer cannot read which Kotlin version the project declares, and " + read
	switch {
	case declared != "" && use.supportedRange != "" && !slices.Contains(use.supported, any(declared)):
		return differs + " depviewer supports Kotlin " + use.supportedRange + ".", ""
	case declared == "" && use.source == "override":
		return unknown + " So it cannot compare the versions.", ""
	case declared == "":
		return unknown, "Set DEPVIEWER_KOTLIN to a Kotlin compiler of the project's version."
	case t.newerDeclared(declared, use):
		return differs + " One compiler reads all modules, and another module declares a newer version.", ""
	case use.source == "override":
		return differs, "Unset DEPVIEWER_KOTLIN, or set it to a Kotlin compiler of that version."
	}
	return differs, "Build the project once, so that its Kotlin compiler is in the cache of Gradle or Maven, and scan again."
}

// newerDeclared tells whether a module declares a newer supported minor version.
func (t *Toolchain) newerDeclared(than string, use kotlinUse) bool {
	return slices.ContainsFunc(t.kotlin, func(m kotlinModule) bool {
		return m.version != "" && slices.Contains(use.supported, any(m.version)) && compareVersions(minor(m.version), minor(than)) > 0
	})
}

// minor is the major and minor number of a version: 2.2 of 2.2.21.
func minor(version string) string { return number.FindString(version) }
