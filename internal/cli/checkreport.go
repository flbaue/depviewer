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
	if missing, err := r.missingBaseline(); missing || err != nil {
		r.noBaseline = missing
		return err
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

// missingBaseline tells whether the baseline does not exist yet where it may be made. In edit mode a link that leads
// nowhere is an error, because writing would replace the link.
func (r *checkRun) missingBaseline() (bool, error) {
	_, err := os.Stat(r.baseline)
	if !r.update && !r.newBaseline || !errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if _, e := os.Readlink(r.baseline); r.newBaseline && e == nil {
		return false, deadLink(r.baseline, err)
	}
	return true, nil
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

// newEntries are the sorted fingerprints of all violations and those of other views, which a new baseline keeps
// (spec FR-039). It returns how many of them are kept.
func (r *checkRun) newEntries(all []*arch.Violation) (sorted []string, kept int) {
	fps := map[string]bool{}
	for _, f := range r.baselineIn {
		if !r.ours(f) {
			fps[f] = true
		}
	}
	kept = len(fps)
	for _, v := range all {
		fps[v.Fingerprint] = true
	}
	sorted = make([]string, 0, len(fps))
	for f := range fps {
		sorted = append(sorted, f)
	}
	sort.Strings(sorted)
	return sorted, kept
}

// baselineText is the file of a baseline with these entries.
func baselineText(sorted []string) string {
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
	return sb.String()
}

// updateBaseline writes the baseline of --update-baseline.
func (r *checkRun) updateBaseline(all []*arch.Violation, info io.Writer) error {
	entries, kept := r.newEntries(all)
	if err := os.WriteFile(r.baseline, []byte(baselineText(entries)), 0o644); err != nil {
		return bad(r.baseline + ": cannot write (" + err.Error() + ")")
	}
	msg := fmt.Sprintf("wrote %d fingerprints to %s", len(entries)-kept, r.baseline)
	if kept > 0 {
		msg += fmt.Sprintf(" (kept %d of other views)", kept)
	}
	_, err := fmt.Fprintln(info, jsonv.OneLine(msg))
	return err
}

// incomplete is why the gaps of the scan fail the check, nil when they do not
// (spec/wiki/functional-requirements/FR-145-report-the-gaps-of-a-scan-in-check.md).
func (r *checkRun) incomplete(g *arch.Gaps) error {
	switch {
	case r.allowGaps:
		return nil
	case g.Unknown:
		return bad("the model does not say whether code was skipped. Scan again, or pass --allow-incomplete to accept that")
	case len(g.Skipped) > 0:
		return bad("the scan skipped code, so the check is incomplete. Pass --allow-incomplete to accept that")
	case r.requireComplete && len(g.Errors) > 0:
		return bad("the scan has errors in " + g.ErrorLanguages() + ", and --require-complete does not accept them")
	}
	return nil
}

// finish writes the baseline or the report. The gaps of the scan fail the check after its report, and
// leave the baseline as it is: it would drop the entries of the code the scan did not see.
func (r *checkRun) finish(m *checkModel, f *checkFound, gaps *arch.Gaps, stdout, stderr io.Writer) (int, error) {
	incomplete := r.incomplete(gaps)
	if r.update {
		if incomplete != nil {
			_, _ = io.WriteString(stderr, gaps.Text()) // there is no report that lists them
			return 0, incomplete
		}
		info := stdout
		if r.format != "text" {
			info = stderr
		}
		return 0, r.updateBaseline(f.all, info)
	}
	code, err := r.report(m, f, gaps, stdout)
	if err == nil {
		err = incomplete
	}
	return code, err
}

// resolved are the entries of the baseline, of the views this run checks, that no violation has any more.
func (r *checkRun) resolved(all []*arch.Violation) []string {
	current := map[string]bool{}
	for _, v := range all {
		current[v.Fingerprint] = true
	}
	out := []string{}
	for _, fp := range r.baselineIn {
		if !current[fp] && r.ours(fp) {
			out = append(out, fp)
		}
	}
	sort.Strings(out)
	return out
}

// report writes the report and returns the exit code. With
// --changed, it reports only the violations whose source is in a listed file, but the baseline
// entries it reports as resolved are those no violation of the whole model has (FR-050).
func (r *checkRun) report(m *checkModel, f *checkFound, gaps *arch.Gaps, stdout io.Writer) (int, error) {
	resolved := r.resolved(f.all)
	vs := f.all
	if r.given["changed"] {
		vs = r.touched(m, vs)
	}
	var err error
	switch r.format {
	case "json":
		_, err = fmt.Fprintln(stdout, jsonv.Write(arch.JSONReport(m.root, vs, m.graph, f.groups, resolved, f.overlaps, gaps)))
	case "sarif":
		err = r.sarif(m, f, vs, gaps, stdout)
	default:
		err = r.text(vs, f, m, resolved, gaps, stdout)
	}
	return r.exitCode(vs), err
}

func (r *checkRun) text(vs []*arch.Violation, f *checkFound, m *checkModel, resolved []string, gaps *arch.Gaps, stdout io.Writer) error {
	var sb strings.Builder
	if len(r.checked) == 0 {
		sb.WriteString(jsonv.OneLine("no rules in "+r.rules) + "\n")
	}
	sb.WriteString(arch.Text(vs, m.graph, f.groups))
	for _, fp := range resolved {
		sb.WriteString("resolved  " + jsonv.OneLine(fp) + "\n")
	}
	sb.WriteString(gaps.Text())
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
