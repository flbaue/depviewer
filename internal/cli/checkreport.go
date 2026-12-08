package cli

import (
	"errors"
	"fmt"
	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
	"io"
	"io/fs"
	"os"
	"sort"
	"strings"
	"unicode/utf8"
)

// readBaseline reads the fingerprints of --baseline; --update-baseline may create the file.
func (r *checkRun) readBaseline() error {
	r.inBaseline = map[string]bool{}
	if !r.given["baseline"] {
		return nil
	}
	if _, err := os.Stat(r.baseline); r.update && errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	v, err := readJSON(r.baseline)
	if err != nil {
		return err
	}
	list, ok := v.([]any)
	if !ok {
		return bad(r.baseline + ": a baseline is a JSON array of fingerprints")
	}
	for _, f := range list {
		s, ok := f.(string)
		if !ok {
			return bad(r.baseline + ": a baseline is a JSON array of fingerprints")
		}
		if !r.inBaseline[s] {
			r.inBaseline[s] = true
			r.baselineIn = append(r.baselineIn, s)
		}
	}
	return nil
}

// readJSON reads and parses a JSON file; it fails as invalid input.
func readJSON(file string) (any, error) {
	text, err := readText(file)
	if err != nil {
		return nil, err
	}
	v, err := jsonv.Parse(text)
	if err != nil {
		return nil, bad(file + ": " + err.Error())
	}
	return v, nil
}

func readText(file string) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) { // the reason alone: the message names the file already
			err = pe.Err
		}
		return "", bad(file + ": cannot read (" + err.Error() + ")")
	}
	if !utf8.Valid(data) {
		return "", bad(file + ": cannot read (not UTF-8)")
	}
	return string(data), nil
}

// ours tells whether a fingerprint belongs to a view this run checks: a fingerprint starts with its
// view, and entries of other views stay as they are.
func (r *checkRun) ours(fp string) bool {
	view, _, found := strings.Cut(fp, "|")
	if !found {
		view = "" // as in the former Java core: an entry without "|" names the view ""
	}
	for v := range r.checked {
		if id, _ := v.Get("id").(string); id == view {
			return true
		}
	}
	return false
}

// updateBaseline writes the fingerprints of all violations, and keeps those of other views (spec FR-039).
func (r *checkRun) updateBaseline(all []*arch.Violation, info io.Writer) error {
	fps := map[string]bool{}
	for _, f := range r.baselineIn {
		if !r.ours(f) {
			fps[f] = true
		}
	}
	kept := len(fps)
	for _, v := range all {
		fps[v.Fingerprint] = true
	}
	sorted := make([]string, 0, len(fps))
	for f := range fps {
		sorted = append(sorted, f)
	}
	sort.Strings(sorted)
	var sb strings.Builder
	sb.WriteByte('[')
	for i, f := range sorted {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString("\n  " + jsonv.JS(f))
	}
	if len(sorted) > 0 {
		sb.WriteByte('\n')
	}
	sb.WriteString("]\n")
	if err := os.WriteFile(r.baseline, []byte(sb.String()), 0o644); err != nil {
		return bad(r.baseline + ": cannot write (" + err.Error() + ")")
	}
	msg := fmt.Sprintf("wrote %d fingerprints to %s", len(sorted)-kept, r.baseline)
	if kept > 0 {
		msg += fmt.Sprintf(" (kept %d of other views)", kept)
	}
	_, err := fmt.Fprintln(info, msg)
	return err
}

// report marks the baselined violations, writes the report and returns the exit code. With
// --changed, it reports only the violations whose source is in a listed file, but the baseline
// entries it reports as resolved are those no violation of the whole model has (FR-050).
func (r *checkRun) report(m *checkModel, f *checkFound, stdout io.Writer) (int, error) {
	current := map[string]bool{}
	for _, v := range f.all {
		v.Baselined = r.inBaseline[v.Fingerprint]
		current[v.Fingerprint] = true
	}
	resolved := []string{}
	for _, fp := range r.baselineIn {
		if !current[fp] && r.ours(fp) {
			resolved = append(resolved, fp)
		}
	}
	sort.Strings(resolved)
	vs := f.all
	if r.given["changed"] {
		vs = r.touched(m, vs)
	}
	var err error
	switch r.format {
	case "json":
		_, err = fmt.Fprintln(stdout, jsonv.Write(arch.JSONReport(m.root, vs, m.graph, f.groups, resolved, f.overlaps)))
	case "sarif":
		err = r.sarif(m, f, vs, stdout)
	default:
		err = r.text(vs, f, m, resolved, stdout)
	}
	return r.exitCode(vs), err
}

func (r *checkRun) text(vs []*arch.Violation, f *checkFound, m *checkModel, resolved []string, stdout io.Writer) error {
	var sb strings.Builder
	if len(r.checked) == 0 {
		sb.WriteString("no rules in " + r.rules + "\n")
	}
	sb.WriteString(arch.Text(vs, m.graph, f.groups))
	for _, fp := range resolved {
		sb.WriteString("resolved  " + fp + "\n")
	}
	s := arch.Summarize(vs, len(resolved), f.overlaps)
	fmt.Fprintf(&sb, "errors: %d, warnings: %d, baselined: %d, resolved: %d, overlaps: %d\n",
		s.Error, s.Warning, s.Baselined, s.Resolved, s.Overlaps)
	_, err := io.WriteString(stdout, sb.String())
	return err
}

// exitCode is 1 when a violation not in the baseline fails the check at --fail-on, else 0.
func (r *checkRun) exitCode(all []*arch.Violation) int {
	for _, v := range all {
		if !v.Baselined && (r.failOn == "warning" || r.failOn == "error" && v.Severity == "error") {
			return 1
		}
	}
	return 0
}
