package testsel

import (
	"bytes"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	sio "se/internal/io"
)

// openIDs gives the ids of the tests with an open finding that waits for a pass, and red those of them that failed.
func openIDs(open []checks.Finding) (out, red []string) {
	for _, f := range open {
		if f.Rule == TestRule {
			red = append(red, idOf(f))
		}
		if Waits(f.Rule) {
			out = append(out, idOf(f))
		}
	}
	return out, red
}

// idOf gives the id of the test, or of the build, that a finding of the tests is about: the reverse of findings.
func idOf(f api.Finding) string {
	name := f.Cause
	for _, end := range []string{failed, noPass, twoResults} {
		name = strings.TrimSuffix(name, end)
	}
	return f.Path + "::" + name
}

// again runs by its name each test of s.open in the language that the run left out: its finding names se test as the
// remedy, also when nothing changed since HEAD. A test with a kept pass or a passing contract needs no run, and a work
// run has no suite-only test. A test that failed (s.red) is not closed by a contract, so it ran already when the change
// touches it.
func (r *ran) again(x sio.IO, s selection, lang string) error {
	var names []string
	for _, id := range s.open {
		file, _, _ := strings.Cut(id, "::")
		if _, err := x.Files.Read(file); err != nil || language(file) != lang || r.has(id) || settled(r.left[id]) {
			continue
		}
		if lang != "go" { // pytest stops at a name that is gone, and Jest takes files
			id = file
		}
		names = append(names, id)
	}
	if len(names) == 0 {
		return nil
	}
	s.ask, s.all, s.fresh, s.reuse = Ask{Names: names}, true, false, false
	o, err := adapters()[lang](x, s)
	if err != nil {
		return err
	}
	o.tests = slices.DeleteFunc(o.tests, func(t Result) bool { return r.has(t.ID) })
	o.left, o.suiteOnly = pick(o.left, names), nil
	o.total = max(o.total-r.total, 0) // both know the same tests
	r.add(o)
	for _, t := range o.tests {
		delete(r.left, t.ID)
	}
	r.asked = append(r.asked, names...)
	return nil
}

// pick gives the entries of m with the keys.
func pick(m map[string]string, keys []string) map[string]string {
	out := map[string]string{}
	for _, k := range keys {
		if v, ok := m[k]; ok {
			out[k] = v
		}
	}
	return out
}

func (r ran) has(id string) bool {
	return slices.ContainsFunc(r.tests, func(t Result) bool { return t.ID == id })
}

// settled says whether a test that did not run for the reason has no open failure: it holds a pass, or the release
// suite judges it.
func settled(reason string) bool {
	return reason == ReasonPassed || reason == ReasonContract || reason == ReasonSuiteOnly
}

// KeepFindings reports the run to E6. A close is for a whole file, so an open finding of the file that this run says
// nothing of is reported again. A measurement that did not run stays open until its test ran and measured.
func KeepFindings(x sio.IO, o Outcome) error {
	open, err := checks.Open(x)
	if err != nil {
		return err
	}
	result, met := map[string]string{}, map[string]bool{} // of each test that ran, and each file that the run read
	for _, t := range o.Tests {
		file, _, _ := strings.Cut(t.ID, "::")
		result[t.ID], met[file] = t.Result, true
	}
	for id := range o.Left {
		file, _, _ := strings.Cut(id, "::")
		met[file] = true
	}
	for _, id := range o.asked {
		file, _, _ := strings.Cut(id, "::")
		met[file] = true
	}
	missing := unmeasured(o.skipped)
	waits := func(f api.Finding) bool { // whether a finding chk-042 stays; a new one takes the place of a missing measurement
		id := measuredBy(f)
		if id == "" {
			return true
		}
		_, name, _ := strings.Cut(id, "::")
		b, err := x.Files.Read(f.Path)
		there := err == nil && bytes.Contains(b, []byte("func "+name+"(")) // the run can say nothing of a test that it did not ask for
		return there && result[id] != "pass" && missing[id] == ""
	}
	stays := func(f api.Finding) bool {
		id := idOf(f)
		if strings.HasSuffix(id, "::"+buildName) && slices.Contains(o.built, path.Dir(f.Path)) {
			return false
		}
		if r := result[id]; r != "" {
			return r == "skip" || r == "stopped"
		}
		if why := o.Left[id]; why == ReasonContract { // it waits for no pass, and a contract repairs no failure
			return f.Rule == TestRule
		} else if why != "" {
			return !settled(why)
		}
		_, err := x.Files.Read(f.Path)
		return err == nil && !met[f.Path] // else the test is gone
	}
	var closed, kept []api.Finding
	for _, f := range open.Findings {
		switch {
		case f.Rule == NotRunRule:
			if waits(f) {
				kept = append(kept, f)
			} else {
				closed = append(closed, api.Closed(f.Rule, f.Path))
			}
			continue
		case !Judged(f.Rule):
			continue
		}
		if stays(f) {
			kept = append(kept, f)
		} else {
			closed = append(closed, api.Closed(f.Rule, f.Path))
		}
	}
	return checks.Apply(x, slices.Concat(closed, leveled(x, findings(o.Tests)), measuring(o.Tests, o.skipped), kept))
}
