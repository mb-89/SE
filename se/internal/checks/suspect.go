package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
)

// The verdict per requirement: which test serves it, did that test pass, and does the test still fit the text. A person
// changes a requirement by hand, and every test passes with the old value: only the text against the test shows it.
// Nothing is stored for it. The order of the changes comes from Git and from the runs that se test keeps.

// suspectRule is the rule of a requirement whose text changed after its test.
const suspectRule = "trc-002"

// ConfirmTrailer is the commit trailer that says that a test fits a text as it is: "<id> <hash of the text>". The
// message of the commit gives the reason.
const ConfirmTrailer = "SE-Confirms"

// The states of a requirement, the worst first.
const (
	StateNoTest  = "no test"
	StateFailed  = "test failed"
	StateSuspect = "suspect"
	StateNotRun  = "not run"
	StateFine    = "fine"
)

// reqStates are the states that are not fine, in the order the answer counts them.
func reqStates() []string { return []string{StateFailed, StateSuspect, StateNotRun, StateNoTest} }

// Seen is what one kept run of se test saw (E7.seen): the text of each requirement that a test serves, and the hash of
// each of these tests. The runs come newest first.
type Seen struct {
	Time  time.Time
	Texts map[string]string
	Tests map[string]string
}

// ReqVerdict is what a requirement stands at: its state, the ids of its tests, and why. Was is the text that the test of a
// suspect was written for. Confirmed is the reason of a person's confirmation in force.
type ReqVerdict struct {
	Req       Requirement
	State     string
	Tests     []string
	Why       string
	Was       string
	Confirmed string
}

// reqVerdicts are the requirements of a run of the checks with their tests, and the ids that a test names and no
// requirement has. suspicion is known without the results of the tests: trc-002 needs no more.
type reqVerdicts struct {
	all    []ReqVerdict
	tests  [][]ServingTest // per requirement
	traced bool            // a test names a requirement
	err    error
}

// served gives the requirements all with their tests: each listed one, and each one that a test names. An ID
// that stands at two places is the listed one, then the first. A test of a facet (R1.a) that is no requirement of its own
// serves the whole.
func (t *checkRun) served(all []Requirement) ([]Requirement, [][]ServingTest) {
	at := map[string]int{}
	var reqs []Requirement
	for _, r := range all {
		if i, ok := at[r.ID]; !ok {
			at[r.ID], reqs = len(reqs), append(reqs, r)
		} else if r.Listed && !reqs[i].Listed {
			reqs[i] = r
		}
	}
	tests := make([][]ServingTest, len(reqs))
	for _, s := range t.serving() {
		for _, id := range slices.Compact(slices.Sorted(slices.Values(s.Serves))) {
			i, ok := at[id]
			if m := facetOf.FindStringSubmatch(id); !ok && m != nil {
				i, ok = at[m[1]]
			}
			if ok && !slices.ContainsFunc(tests[i], func(o ServingTest) bool { return o.ID == s.ID }) {
				tests[i] = append(tests[i], s)
			}
		}
	}
	var keep []Requirement
	var keepTests [][]ServingTest
	for i, r := range reqs {
		if r.Listed || len(tests[i]) > 0 {
			keep, keepTests = append(keep, r), append(keepTests, tests[i])
		}
	}
	return keep, keepTests
}

// Served gives what a run of the tests sees, for its kept results: the text of each requirement that a test serves,
// and the hash of each of these tests. Nil maps: no test names a requirement.
func Served(x sio.IO) (texts, tests map[string]string, err error) {
	t := newRun(x)
	reqs, by := t.served(t.pages())
	if t.broken != nil {
		return nil, nil, t.broken
	}
	for i, r := range reqs {
		for _, s := range by[i] {
			if texts == nil {
				texts, tests = map[string]string{}, map[string]string{}
			}
			texts[r.ID], tests[s.ID] = r.Text, s.Hash
		}
	}
	return texts, tests, nil
}

// judged gives the verdicts of the requirements all: no test, suspect or, for the rest, "" (the results tell).
func (t *checkRun) judged(all []Requirement) *reqVerdicts {
	v := &reqVerdicts{}
	reqs, tests := t.served(all)
	v.tests = tests
	for i := range reqs {
		v.traced = v.traced || len(tests[i]) > 0
	}
	if v.traced && t.hist == nil {
		h := &history{x: t.x, pages: map[string]map[string]Requirement{}, files: map[string][]ServingTest{}}
		h.log, _ = t.x.VCS.Log("HEAD") // no commit: the kept runs alone
		got, err := api.Call(t.x, "E7.seen", nil)
		if err != nil && !errors.Is(err, api.ErrNotImplemented) {
			v.err = err
			return v
		}
		h.seen, _ = got.([]Seen)
		t.hist = h
	}
	h := t.hist
	for i, r := range reqs {
		o := ReqVerdict{Req: r}
		for _, s := range tests[i] {
			o.Tests = append(o.Tests, s.ID)
		}
		if len(tests[i]) == 0 {
			o.State, o.Why = StateNoTest, "no test names it"
		}
		// One test that fits the text is enough: a requirement can have tests of a part that did not change.
		var old []string
		for _, s := range tests[i] {
			was, why := h.fits(r, s)
			if was == "" {
				old, o.Confirmed = nil, why
				break
			}
			old, o.Was = append(old, s.ID), was
		}
		if len(old) > 0 {
			o.State, o.Why = StateSuspect, "its text changed after "+few(old)+" last changed"
		}
		v.all = append(v.all, o)
	}
	return v
}

// history reads the commits of HEAD and the kept runs, each file at each commit once.
type history struct {
	x     sio.IO
	log   []sio.Commit
	seen  []Seen
	pages map[string]map[string]Requirement // "<commit>:<page>" -> its requirements; "<commit>" -> all
	files map[string][]ServingTest          // "<commit>:<file>" -> its tests
}

// fits says whether the test s was last changed for the text r has now: "" when it was, else the text it was written for.
// That text is the one that stood beside the test when the test got its present form. A person's confirmation of the
// text now makes it fit, and why is its reason.
func (h *history) fits(r Requirement, s ServingTest) (was, why string) {
	at := h.born(s)
	if at >= 0 {
		if old, ok := h.text(at, r); ok && old != r.Text {
			was = old
		}
	}
	committed := was != ""
	if first := h.first(s); was == "" && first != nil {
		if old, ok := first.Texts[r.ID]; ok && old != r.Text {
			was = old
		}
	}
	if was == "" {
		return "", ""
	}
	want := r.ID + " " + textHash(r.Text)
	for i, c := range h.log {
		if committed && i >= at {
			break // a confirmation from before the test's last change is about another test
		}
		for _, t := range c.Trailers {
			if t.Key == ConfirmTrailer && t.Value == want {
				_, why, _ = strings.Cut(c.Message, "\n\n")
				why, _, _ = strings.Cut(why, "\n")
				return "", why
			}
		}
	}
	return was, ""
}

// first gives the oldest of the kept runs that saw the test in its present form, back to the last run that saw another
// form; nil for none.
func (h *history) first(s ServingTest) *Seen {
	var out *Seen
	for i := range h.seen {
		switch sum, ok := h.seen[i].Tests[s.ID]; {
		case !ok:
		case sum != s.Hash:
			return out
		default:
			out = &h.seen[i]
		}
	}
	return out
}

// born gives the index in the log of the commit that gave the test its present form; -1 when the form is not committed.
// A file that a commit moved is followed.
func (h *history) born(s ServingTest) int {
	at, p := -1, s.File
	for i, c := range h.log {
		if !slices.Contains(c.Files, p) {
			continue
		}
		same := func(rev, p string) bool {
			return slices.ContainsFunc(h.testsAt(rev, p), func(o ServingTest) bool { return o.Name == s.Name && o.Hash == s.Hash })
		}
		if !same(c.ID, p) {
			break
		}
		at = i
		if i+1 < len(h.log) && h.testsAt(h.log[i+1].ID, p) == nil {
			from := slices.IndexFunc(c.Files, func(q string) bool { return q != p && path.Ext(q) == path.Ext(p) && same(h.log[i+1].ID, q) })
			if from < 0 {
				break
			}
			p = c.Files[from]
		}
	}
	return at
}

// testsAt gives the tests of the file p at the commit rev; nil for no file.
func (h *history) testsAt(rev, p string) []ServingTest {
	k := rev + ":" + p
	ts, ok := h.files[k]
	if !ok {
		if b, err := h.x.VCS.Show(rev, p); err == nil {
			ts = testsIn(p, b)
		}
		h.files[k] = ts
	}
	return ts
}

// text gives the text of the requirement r at the commit log[i]: on its page of today, else on any page.
func (h *history) text(i int, r Requirement) (string, bool) {
	rev := h.log[i].ID
	read := func(k string, ps []string) map[string]Requirement {
		m, ok := h.pages[k]
		if ok {
			return m
		}
		m = map[string]Requirement{}
		for _, p := range ps {
			b, err := h.x.VCS.Show(rev, p)
			if err != nil {
				continue
			}
			for _, q := range items.Requirements(p, b) {
				if o, ok := m[q.ID]; !ok || q.Listed && !o.Listed {
					m[q.ID] = q
				}
			}
		}
		h.pages[k] = m
		return m
	}
	if q, ok := read(rev+":"+r.Path, []string{r.Path})[r.ID]; ok {
		return q.Text, true
	}
	if _, ok := h.pages[rev]; !ok {
		all, _ := h.x.VCS.Files(rev)
		read(rev, slices.DeleteFunc(all, func(p string) bool { return path.Ext(p) != ".md" || items.Planted(p) }))
	}
	q, ok := h.pages[rev][r.ID]
	return q.Text, ok
}

// suspects is trc-002: a requirement on the page p whose text changed after its test.
func suspects(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
	reqs := items.Requirements(p, b)
	if len(reqs) == 0 { // the tests are read only for a page with requirements
		return nil
	}
	v := t.judged(reqs)
	if v.err != nil {
		t.broken = v.err
	}
	var out []Finding
	for _, r := range v.all {
		if r.State == StateSuspect && r.Req.Path == p {
			out = append(out, r.finding())
		}
	}
	return out
}

func (r ReqVerdict) finding() Finding {
	return Finding{Rule: suspectRule, Path: r.Req.Path, Line: r.Req.Line, Severity: levels()[suspectRule],
		Cause:  r.Req.ID + " is suspect: " + r.Why,
		Remedy: "change the test and the code to the text now, then se test; se check --trace " + r.Req.ID + " tells more"}
}

// Requirements gives what each requirement of the project stands at, and the ids that a test names and no requirement
// has. The results are the ones that hold for the files as they are now (E7.holds).
func Requirements(x sio.IO) ([]ReqVerdict, []string, error) {
	t := newRun(x)
	v := t.judged(t.pages())
	if err := errors.Join(t.broken, v.err); err != nil {
		return nil, nil, err
	}
	if !v.traced {
		return v.all, nil, nil
	}
	var asked []string
	for _, ts := range v.tests {
		for _, s := range ts {
			asked = append(asked, s.ID)
		}
	}
	args, _ := json.Marshal(map[string][]string{"tests": slices.Compact(slices.Sorted(slices.Values(asked)))})
	got, err := api.Call(x, "E7.holds", args)
	if err != nil {
		return nil, nil, err
	}
	results, _ := got.(map[string]string)
	for i := range v.all {
		v.all[i].judge(v.tests[i], results)
	}
	return v.all, t.nameless(), nil
}

// judge sets the state that the results of the tests give: a failed test, a test with no result, else fine. A suspect
// whose test did not fail stays suspect.
func (r *ReqVerdict) judge(tests []ServingTest, results map[string]string) {
	if r.State == StateNoTest {
		return
	}
	var failed, open, files []string
	for _, s := range tests {
		pass, fail := false, false
		for id, res := range results {
			if s.ran(id) {
				pass, fail = pass || res == "pass", fail || res == "fail"
			}
		}
		switch {
		case fail:
			failed = append(failed, s.ID)
		case !pass:
			open = append(open, s.ID)
			if !slices.Contains(files, s.File) {
				files = append(files, s.File)
			}
		}
	}
	switch {
	case len(failed) > 0:
		r.State, r.Why = StateFailed, few(failed)+" failed"
	case r.State == StateSuspect:
	case len(open) > 0:
		r.State, r.Why = StateNotRun, "no result of "+few(open)+" for the files as they are now"
		r.Was = strings.Join(files, " ") // what se test takes
	default:
		r.State = StateFine
	}
}

// nameless gives the ids that a test names and that nothing of the project has: a slip, or a requirement that is gone.
func (t *checkRun) nameless() []string {
	names := map[string]string{} // "<test> names <id>" -> the id
	var all []string
	for _, s := range t.tests {
		for _, id := range s.Serves {
			if reqID.MatchString(id) && !contractUse.MatchString(id) {
				names[s.ID+" names "+id] = id
				all = append(all, traceIDs([]string{id})...)
				if m := facetOf.FindStringSubmatch(id); m != nil {
					all = append(all, m[1])
				}
			}
		}
	}
	t.look(all)
	if t.index != nil {
		return nil // no program keeps an index here, or it did not answer: nothing is known of an ID
	}
	var out []string
	for text, id := range names {
		m := facetOf.FindStringSubmatch(id)
		if one, _ := t.holds("", traceIDs([]string{id})); !one && (m == nil || !t.known[m[1]]) {
			out = append(out, text+", which nothing in the project defines")
		}
	}
	slices.Sort(out)
	return out
}

// lines gives what a person reads of the requirement: one line, and for a suspect the two texts and the ways out.
func (r ReqVerdict) lines() []string {
	head := fmt.Sprintf("%s %s (%s:%d): %s", r.Req.ID, r.State, r.Req.Path, r.Req.Line, r.Why)
	switch r.State {
	case StateFine:
		l := r.Req.ID + " fine: " + few(r.Tests)
		if r.Confirmed != "" {
			l += " (confirmed: " + r.Confirmed + ")"
		}
		return []string{l}
	case StateSuspect:
		return []string{head, "  the test was written for: " + r.Was, "  the text now:             " + r.Req.Text,
			"  remedy: change the test and the code to the text now, then se test; a test that fits as it is: se check --trace --confirm " +
				r.Req.ID + ` --why "<reason>"`}
	case StateFailed:
		return []string{head + "; remedy: fix the code, or the test, then se test"}
	case StateNotRun:
		return []string{head + "; remedy: se test " + r.Was}
	}
	return []string{head + "; remedy: add a test with the comment line serves: " + r.Req.ID}
}

// headOf gives the first line for the verdicts: whether every requirement is fine, with the count of each state.
func headOf(vs []ReqVerdict) string {
	count := map[string]int{}
	for _, v := range vs {
		count[v.State]++
	}
	word := "requirements"
	if len(vs) == 1 {
		word = "requirement"
	}
	if count[StateFine] == len(vs) {
		return fmt.Sprintf("fine: %d %s, each with a test that fits its text and passed", len(vs), word)
	}
	var parts []string
	for _, s := range reqStates() {
		if count[s] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", count[s], s))
		}
	}
	return fmt.Sprintf("NOT fine: %d of %d %s (%s)", len(vs)-count[StateFine], len(vs), word, strings.Join(parts, ", "))
}

// shownReqs is the number of requirements of one state up to which se check --trace names each.
const shownReqs = 30

// traceCheck is `se check --trace [<id>...]`: what each requirement of the project, or each named one, stands at, the
// worst first. `--confirm <id> --why <reason>` keeps a person's word that the test fits the new text, as a commit with
// the trailer SE-Confirms.
func traceCheck(x sio.IO, args []string) cli.Answer {
	const usage = `se check --trace [<id>...], or se check --trace --confirm <id> --why "<reason>"`
	var names []string
	confirm, why := false, ""
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--confirm":
			confirm = true
		case a == "--why" && i+1 < len(args):
			i++
			why = strings.Join(strings.Fields(args[i]), " ")
		case strings.HasPrefix(a, "-"):
			return cli.Refuse("unknown option "+a, usage)
		default:
			names = append(names, strings.TrimSuffix(a, ","))
		}
	}
	all, strange, err := Requirements(x)
	if err != nil {
		return cli.Fail("cannot check the requirements ("+err.Error()+")", "se check --trace")
	}
	vs := all
	if len(names) > 0 {
		vs = nil
		for _, n := range names {
			i := slices.IndexFunc(all, func(v ReqVerdict) bool { return v.Req.ID == n })
			if i < 0 {
				return cli.Refuse("no requirement "+n, "se check --trace names the requirements")
			}
			vs = append(vs, all[i])
		}
	}
	if confirm {
		if a, ok := confirmed(x, vs, len(names), why); !ok {
			return a
		}
		return traceCheck(x, names)
	}
	if len(all) == 0 {
		return cli.Result("no requirement found: SE reads the lines, table rows and headings with an ID on the Markdown pages of " +
			"requirements (docs/requirements.md: - R1: <text>), and each ID that a test names in a comment line serves: <id>")
	}
	lines := []string{headOf(vs)}
	for _, s := range append(reqStates(), StateFine) {
		n := 0
		for _, v := range vs {
			if v.State != s {
				continue
			}
			if n++; n <= shownReqs {
				lines = append(lines, v.lines()...)
			}
		}
		if n > shownReqs {
			lines = append(lines, fmt.Sprintf("%d more %s", n-shownReqs, s))
		}
	}
	if len(names) == 0 {
		lines = append(lines, strange...)
	}
	if state.Mode(x) != "SE" && slices.ContainsFunc(vs, func(v ReqVerdict) bool { return v.State == StateNotRun }) {
		lines = append(lines, "SE keeps no test results here: this is no SE project. A file se.yaml at the top of the repository, empty or not, makes it one")
	}
	a := cli.Result(strings.Join(lines, "\n"))
	if state.Mode(x) == "SE" {
		a = a.Report(findingsOfReqs(all)...)
	}
	if ExitsRed(x) && slices.ContainsFunc(vs, func(v ReqVerdict) bool { return v.State != StateFine }) {
		a.Exit = 1
	}
	return a
}

// exitKey is the switch of the exit codes of se test and se check --trace: off, the default, keeps the contract that a
// command that worked ends with 0, whatever it found.
const exitKey = "tests.exit"

// ExitsRed says whether the exit code tells the result of the tests and the requirements (tests.exit on).
func ExitsRed(x sio.IO) bool {
	v, _ := state.Read(x, state.Schema{exitKey: "off"}, "").Get(exitKey) // the project's value: a chat does not change a CI job
	return fmt.Sprint(v.Value) == "on" || v.Value == true
}

// findingsOfReqs closes trc-002 on each page of the verdicts, then opens it for each suspect.
func findingsOfReqs(vs []ReqVerdict) []Finding {
	var out []Finding
	for _, v := range vs {
		if !slices.ContainsFunc(out, func(f Finding) bool { return f.Path == v.Req.Path }) {
			out = append(out, api.Closed(suspectRule, v.Req.Path))
		}
	}
	for _, v := range vs {
		if v.State == StateSuspect {
			out = append(out, v.finding())
		}
	}
	return out
}

// confirmed keeps the confirmation of the suspects vs in a commit with no files; ok is false with the refusal.
func confirmed(x sio.IO, vs []ReqVerdict, named int, why string) (cli.Answer, bool) {
	form := `se check --trace --confirm <id> --why "<reason>"`
	if named == 0 {
		return cli.Refuse("--confirm with no requirement named", form), false
	}
	if why == "" {
		return cli.Refuse("a confirmation without its reason", form+": the reason why the test fits the new text as it is"), false
	}
	var tr sio.Trailers
	var ids []string
	for _, v := range vs {
		if v.State != StateSuspect {
			return cli.Refuse(v.Req.ID+" is "+v.State+", not suspect: there is nothing to confirm", "se check --trace"), false
		}
		tr, ids = append(tr, sio.Trailer{Key: ConfirmTrailer, Value: v.Req.ID + " " + textHash(v.Req.Text)}), append(ids, v.Req.ID)
	}
	if _, err := x.VCS.CommitEmpty("the test fits the new text of "+strings.Join(ids, ", ")+"\n\n"+why, tr); err != nil {
		return cli.Fail("cannot commit the confirmation ("+err.Error()+")", form), false
	}
	return cli.Answer{}, true
}

// AfterTests is what se test tells of the requirements after its run: nothing for a project with none, else one line with
// the verdict of those that a test names and the number of the others, and in full each one whose test failed or no
// longer fits. fs are the findings to keep and to close.
func AfterTests(x sio.IO) (lines []string, fs []Finding, err error) {
	vs, _, err := Requirements(x)
	if err != nil || len(vs) == 0 {
		return nil, nil, err
	}
	traced := slices.DeleteFunc(slices.Clone(vs), func(v ReqVerdict) bool { return len(v.Tests) == 0 })
	n := len(vs) - len(traced)
	if len(traced) == 0 {
		return []string{fmt.Sprintf("requirements: no test names one of the %d; a test names what it checks in a comment line serves: <id>", n)}, nil, nil
	}
	head := "requirements " + headOf(traced)
	if n > 0 {
		head += fmt.Sprintf("; %d more with no test", n)
	}
	if n > 0 || strings.Contains(head, "NOT fine") {
		head += "; se check --trace names each"
	}
	lines = []string{head}
	for _, v := range traced {
		if v.State == StateSuspect || v.State == StateFailed {
			lines = append(lines, v.lines()...)
		}
	}
	return lines, findingsOfReqs(vs), nil
}

// SuspectText is what SE tells the agent of the suspects with the person's prompt; "" for none. It needs no test result.
func SuspectText(x sio.IO) (string, error) {
	t := newRun(x)
	v := t.judged(t.pages())
	if err := errors.Join(t.broken, v.err); err != nil {
		return "", err
	}
	var lines []string
	n := 0
	for _, r := range v.all {
		if r.State == StateSuspect {
			n++
			lines = append(lines, r.lines()...)
		}
	}
	if n == 0 {
		return "", nil
	}
	head := "se: 1 requirement is suspect: its text changed after its test. "
	if n > 1 {
		head = fmt.Sprintf("se: %d requirements are suspect: their texts changed after their tests. ", n)
	}
	return head + "Bring the test and the code to the text now, with what the person asks for, and tell the person.\n" + strings.Join(lines, "\n"), nil
}

// few names the first three of the ids and counts the rest.
func few(ids []string) string {
	if len(ids) <= 3 {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(ids[:3], ", "), len(ids)-3)
}
