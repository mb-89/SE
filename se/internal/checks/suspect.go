package checks

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
)

// The verdict per requirement: which test serves it, did that test pass, and does the test still fit the text. A person
// changes a requirement by hand, and every test passes with the old value: only the text against the test shows it.
// Nothing is stored for it. The order of the changes comes from Git and from the runs that se test keeps.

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

// ReqVerdict is what a requirement stands at: its state, its tests, and why. Look is the open look of a suspect.
type ReqVerdict struct {
	Req   Node
	State string
	Tests []string
	Why   string
	Look  Look
	again []string // of a state "not run": what se test takes
}

// verdicts gives each requirement with its tests: each listed one, and each other item that a test names. A suspect has
// an open look at a test of it.
func verdicts(g *graph, open []Look) (out []ReqVerdict, tests [][]Node) {
	for i, n := range g.nodes {
		if n.Kind == kindTest || n.Kind == kindCode {
			continue
		}
		var ts []Node
		v := ReqVerdict{Req: n}
		for _, e := range g.below[i] {
			if t := g.nodes[e.to]; t.Kind == kindTest {
				ts, v.Tests = append(ts, t), append(v.Tests, t.ID)
			}
		}
		if len(ts) == 0 {
			if n.Kind != items.KindRequirement || !n.List {
				continue
			}
			v.State, v.Why = StateNoTest, "no test names it"
		}
		var old []string
		for _, l := range open {
			if l.On.ID == n.ID && l.At.Kind == kindTest {
				old, v.Look = append(old, l.At.ID), l
			}
		}
		if len(old) > 0 {
			v.State, v.Why = StateSuspect, "its text changed and "+few(old)+" did not"
		}
		out, tests = append(out, v), append(tests, ts)
	}
	return out, tests
}

// Serving gives what a run of the tests sees, for its kept results: the hash of each test that serves a requirement, and the IDs of
// these requirements. Nil maps: no test names one.
func Serving(x sio.IO) (tests map[string]string, serves map[string][]string, err error) {
	t := newRun(x)
	g := t.graph()
	if t.broken != nil {
		return nil, nil, t.broken
	}
	for i, n := range g.nodes {
		if n.Kind != kindTest {
			continue
		}
		for _, e := range g.above[i] {
			if tests == nil {
				tests, serves = map[string]string{}, map[string][]string{}
			}
			tests[n.ID] = n.Hash
			serves[n.ID] = append(serves[n.ID], g.nodes[e.to].ID)
		}
	}
	return tests, serves, nil
}

// Requirements gives what each requirement of the project stands at, and the ids that a test names and no requirement
// has. The results are the ones that hold for the files as they are now (E7.holds).
func Requirements(x sio.IO) ([]ReqVerdict, []Look, []string, error) {
	t := newRun(x)
	g := t.graph()
	if t.broken != nil {
		return nil, nil, nil, t.broken
	}
	return t.requirements(g)
}

// requirements is Requirements in the trace g.
func (t *checkRun) requirements(g *graph) ([]ReqVerdict, []Look, []string, error) {
	x := t.x
	var open []Look
	var err error
	if t.se() {
		if open, _, err = looks(t, g); err != nil {
			return nil, nil, nil, err
		}
	}
	vs, tests := verdicts(g, open)
	var asked []string
	for _, ts := range tests {
		for _, s := range ts {
			asked = append(asked, s.ID)
		}
	}
	if len(asked) == 0 {
		return vs, open, nil, nil
	}
	args, _ := json.Marshal(map[string][]string{"tests": slices.Compact(slices.Sorted(slices.Values(asked)))})
	got, err := api.Call(x, "E7.holds", args)
	if err != nil {
		return nil, nil, nil, err
	}
	results, _ := got.(map[string]string)
	for i := range vs {
		vs[i].judge(tests[i], results)
	}
	return vs, open, t.nameless(g), nil
}

// judge sets the state that the results of the tests give: a failed test, a test with no result, else fine. A suspect
// whose test did not fail stays suspect.
func (r *ReqVerdict) judge(tests []Node, results map[string]string) {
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
			file := s.Path
			if CaseOf(s.ID) != "" {
				file = "--all" // the file of a case names no test that se test can take
			}
			if !slices.Contains(files, file) {
				files = append(files, file)
			}
		}
	}
	switch {
	case len(failed) > 0:
		r.State, r.Why = StateFailed, few(failed)+" failed"
	case r.State == StateSuspect:
	case len(open) > 0:
		r.State, r.Why = StateNotRun, "no result of "+few(open)+" for the files as they are now"
		if r.again = files; slices.Contains(files, "--all") {
			r.again = []string{"--all"}
		}
	default:
		r.State = StateFine
	}
}

// nameless gives one line for each ID that a test names and that nothing of the project has: a slip, or a requirement that
// is gone. An ID that a case has is that of a story or of an integration test, which the case itself defines.
func (t *checkRun) nameless(g *graph) []string {
	cases := map[string]bool{}
	for _, n := range g.nodes {
		if n.Kind == kindTest && CaseOf(n.ID) != "" {
			cases[n.Name] = true
		}
	}
	by := map[string][]string{}
	for _, n := range g.nodes {
		if n.Kind != kindTest {
			continue
		}
		for _, l := range n.On {
			if _, _, ok := g.find(l.ID); !ok && !g.inBacklog(l.ID) && !cases[l.ID] && reqID.MatchString(l.ID) && !contractUse.MatchString(l.ID) {
				by[l.ID] = append(by[l.ID], n.ID)
			}
		}
	}
	var out []string
	for _, id := range slices.Sorted(maps.Keys(by)) {
		word := "1 test names"
		if n := len(by[id]); n > 1 {
			word = fmt.Sprintf("%d tests name", n)
		}
		out = append(out, fmt.Sprintf("%s %s, which nothing in the project defines: %s", word, id, few(by[id])))
	}
	return out
}

// lines gives what a person reads of the requirement: one line, and for a suspect the two texts and the ways out.
func (r ReqVerdict) lines() []string {
	head := fmt.Sprintf("%s %s (%s:%d): %s", r.Req.ID, r.State, r.Req.Path, r.Req.Line, r.Why)
	switch r.State {
	case StateFine:
		return []string{r.Req.ID + " fine: " + few(r.Tests)}
	case StateSuspect:
		return append([]string{head}, r.Look.lines()...)
	case StateFailed:
		return []string{head + "; remedy: fix the code, or the test, then se test"}
	case StateNotRun:
		return []string{head + "; remedy: se test " + strings.Join(r.again, " ")}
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

// traceCheck is `se check --trace [<id>...]`: what is open now. First the open looks in the order of work, then what each
// requirement of the project, or each named one, stands at, the worst first.
func traceCheck(x sio.IO, args []string) cli.Answer {
	const usage = `se check --trace [<id>...]`
	var names []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			return cli.Refuse(errid.CliUsage, "unknown option "+a, usage)
		}
		names = append(names, strings.TrimSuffix(a, ","))
	}
	t := newRun(x)
	g := t.graph()
	if t.broken != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot check the requirements ("+t.broken.Error()+")", "se check --trace")
	}
	all, open, strange, err := t.requirements(g)
	if err != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot check the requirements ("+err.Error()+")", "se check --trace")
	}
	vs := all
	if len(names) > 0 {
		vs = nil
		for _, n := range names {
			i := slices.IndexFunc(all, func(v ReqVerdict) bool { return v.Req.ID == n })
			if i < 0 {
				return cli.Refuse(errid.ChecksTraceUnknown, "no requirement "+n, "se check --trace names the requirements; se trace "+n+" tells of any other item")
			}
			vs = append(vs, all[i])
		}
	}
	free := unneededLines(unneeded(g))
	if len(all) == 0 && len(open) == 0 && len(free) == 0 {
		place := "docs/requirements.md"
		if at := newRun(x).needs(); len(at) > 0 {
			place = strings.Join(at, ", ")
		}
		return cli.Result("no requirement found: SE reads the lines, table rows and headings with an ID on the Markdown pages of " +
			"requirements (" + place + ": - R1: <text>), and each ID that a test names in a comment line serves: <id>")
	}
	var lines []string
	if len(names) == 0 {
		lines = lookLines(slices.DeleteFunc(todo(open), func(l Look) bool { return l.At.Kind == kindTest }), looksAsked) // a requirement tells of its tests
	}
	if len(vs) > 0 {
		lines = append(lines, headOf(vs))
	}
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
		lines = append(lines, free...)
		lines = append(lines, strange[:min(len(strange), shownReqs)]...)
		if n := len(strange) - shownReqs; n > 0 {
			lines = append(lines, fmt.Sprintf("%d more IDs that tests name and nothing defines", n))
		}
		if state.Mode(x) == "SE" {
			head, rows := preparedLines(open)
			if len(rows) > 0 {
				lines = append(lines, head+", with se fits "+yesOption+" or the bless of the work; the agent says:")
			}
			for _, r := range rows {
				lines = append(lines, "  "+r)
			}
			change, shown := followers(open)
			lines = append(lines, followLines(change, looksAsked)...)
			if len(shown) > 0 {
				lines = append(lines, unwanted)
			}
			for _, r := range shown {
				lines = append(lines, "  "+r)
			}
		}
		more, err := parts(x, g)
		if err != nil {
			return cli.Fail(errid.ChecksFindings, "cannot read the open findings ("+err.Error()+")", "se check --trace")
		}
		lines = append(lines, more...)
		gone, err := LostSincePush(x)
		if err != nil {
			return cli.Fail(errid.ChecksTraceUnread, "cannot tell what the work since the last push took away ("+err.Error()+")", "se check --trace")
		}
		if len(gone) > 0 {
			lines = append(append(lines, "what the work since the last push takes away:"), gone...)
		}
	}
	if state.Mode(x) != "SE" && slices.ContainsFunc(vs, func(v ReqVerdict) bool { return v.State == StateNotRun }) {
		lines = append(lines, "SE keeps no test results and no looks here: this is no SE project. A file se.yaml at the top of the repository, empty or not, makes it one")
	}
	a := cli.Result(strings.Join(lines, "\n"))
	if ExitsRed(x) && (len(todo(open))+len(preparedOf(open)) > 0 && len(names) == 0 || slices.ContainsFunc(vs, func(v ReqVerdict) bool { return v.State != StateFine })) {
		a.Exit = 1
	}
	return a
}

// parts gives the last parts of se check --trace: each design item with the requirements that it reaches (F31.a), what
// serves only one requirement (F31.d), and what serves nothing (F31.c). That one the rules chk-028 and trace.test-not-requirement found already: it reads their findings.
func parts(x sio.IO, g *graph) ([]string, error) {
	shown := func(head string, all []string) []string {
		if len(all) == 0 {
			return nil
		}
		out := append([]string{head}, all[:min(len(all), shownReqs)]...)
		if n := len(all) - shownReqs; n > 0 {
			out = append(out, fmt.Sprintf("  %d more", n))
		}
		return out
	}
	var design, free, bare []string
	for i, n := range g.nodes {
		if n.Kind == "" || stage(n.Kind) != stage(items.KindDesign) {
			continue
		}
		reqs := slices.DeleteFunc(g.reach(i, g.above), func(u int) bool { return g.nodes[u].Kind != items.KindRequirement })
		if len(reqs) == 0 {
			free = append(free, n.ID)
			continue
		}
		design = append(design, fmt.Sprintf("  %s (%s): %s", n.ID, n.Path, g.shorts(reqs)))
	}
	out := shown("what each design item serves:", design)
	if len(free) > 0 && len(design) > 0 {
		out = append(out, "design items that reach no requirement: "+few(free))
	}
	var sole []string
	for i, n := range g.nodes {
		if n.Kind != items.KindRequirement {
			continue
		}
		if alone := g.alone(i, g.reach(i, g.below)); len(alone) > 0 {
			sole = append(sole, "  "+n.ID+": "+g.shorts(alone))
		}
	}
	out = append(out, shown("what serves only one requirement:", sole)...)
	o, err := openAt(x, testRule)
	if err != nil {
		return nil, err
	}
	for _, f := range o.Findings {
		if f.Rule != testRule && (f.Rule != string(errid.TraceNothing) || strings.Contains(f.Cause, noItemHas)) {
			continue
		}
		if !strings.HasPrefix(f.Cause, f.Path) && f.Path != codePath {
			f.Cause = f.Path + ": " + f.Cause
		}
		bare = append(bare, "  "+f.Cause)
	}
	slices.Sort(bare)
	return append(out, shown("serves nothing:", bare)...), nil
}

// The number of open looks that an answer tells in full: of a person who asks for them, with a prompt, and after the tests.
const (
	looksAsked  = 10
	looksPrompt = 5
	looksTests  = 3
)

// lookLines tells the open looks: how many, then the first ones in the order of work, at most shown.
func lookLines(ls []Look, shown int) []string {
	if len(ls) == 0 {
		return nil
	}
	head := "look again at 1:"
	if len(ls) > 1 {
		head = fmt.Sprintf("look again at %d, in the order of work:", len(ls))
	}
	if len(ls) > shown {
		var on []string
		for _, l := range ls {
			if !slices.Contains(on, quoted(l.On.ID)) {
				on = append(on, quoted(l.On.ID))
			}
		}
		slices.Sort(on)
		head = fmt.Sprintf("look again at %d. These changed: %s. In the order of work:", len(ls), strings.Join(on, " "))
	}
	out := []string{head}
	for i, l := range ls {
		if i == shown {
			out = append(out, fmt.Sprintf("  %d more; se check --trace names the next ones", len(ls)-i))
			break
		}
		f := l.finding()
		out = append(out, fmt.Sprintf("  %s (%s): %s; remedy: %s", kindName(l.At.Kind), place(f), strings.TrimPrefix(f.Cause, "look again at "), f.Remedy))
	}
	return append(out, fmt.Sprintf(`  if only the wording of %s changed, the person can close all that rests on it: se fits %s --why "<reason>"`, ls[0].On.ID, quoted(ls[0].On.ID)))
}

// unwanted begins what an agent shows the person of a design or a work package that follows a changed text.
const unwanted = "a consequence that nobody wanted, says the agent; it stops nothing:"

// followLines names the designs and the work packages that follow a changed text, at most shown.
func followLines(ls []Look, shown int) []string {
	if len(ls) == 0 {
		return nil
	}
	out := []string{fmt.Sprintf("form follows function: change these %d with the text, and ask nobody:", len(ls))}
	if len(ls) == 1 {
		out[0] = "form follows function: change this one with the text, and ask nobody:"
	}
	for i, l := range ls {
		if i == shown {
			out = append(out, fmt.Sprintf("  %d more; se check --trace names the next ones", len(ls)-i))
			break
		}
		f, kind := l.finding(), kindName(l.At.Kind)
		out = append(out, fmt.Sprintf("  %s (%s): %s; remedy: %s", kind, place(f), strings.TrimPrefix(f.Cause, kind+" "), f.Remedy))
	}
	return out
}

func place(f Finding) string {
	if f.Line > 0 {
		return f.Path + ":" + itoa(f.Line)
	}
	return f.Path
}

// lines are the two texts of a look and the ways out, below a line that says what is open.
func (l Look) lines() []string {
	was, now := l.Was, l.On.says()
	if len(was)+len(now) > 400 { // a long text: the words that changed
		was, now = apart(was, now)
	}
	return []string{"  it was written for: " + was, "  the text now:       " + now, "  remedy: " + l.finding().Remedy}
}

// exitKey is the switch of the exit codes of se test and se check --trace: off, the default, keeps the contract that a
// command that worked ends with 0, whatever it found.
const exitKey = "tests.exit"

// ExitsRed says whether the exit code tells the result of the tests and the requirements (tests.exit on).
func ExitsRed(x sio.IO) bool {
	v, err := state.Read(x, state.Schema{exitKey: "off"}, "").Get(exitKey) // the project's value: a chat does not change a CI job
	return err != nil || fmt.Sprint(v.Value) == "on" || v.Value == true
}

// AfterTests is what se test tells of the requirements after its run: nothing for a project with none, else one line with
// the verdict of those that a test names and the number of the others, and in full each one whose test failed or no
// longer fits. fs are the findings to keep and to close.
func AfterTests(x sio.IO) (lines []string, fs []Finding, err error) {
	vs, open, _, err := Requirements(x)
	if err != nil || len(vs) == 0 {
		return nil, nil, err
	}
	if fs, err = lookChanges(x, open); err != nil {
		return nil, nil, err
	}
	traced := slices.DeleteFunc(slices.Clone(vs), func(v ReqVerdict) bool { return len(v.Tests) == 0 })
	n := len(vs) - len(traced)
	if len(traced) == 0 {
		return []string{fmt.Sprintf("requirements: no test names one of the %d; a test names what it checks in a comment line serves: <id>", n)}, fs, nil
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
	if ls := slices.DeleteFunc(todo(open), func(l Look) bool { return l.At.Kind == kindTest }); len(ls) > 0 {
		lines = append(lines, lookLines(ls, looksTests)...)
	}
	return lines, fs, nil
}

// lookChanges gives the findings to keep and to close so that the rule chk-027 has the open looks and no other.
func lookChanges(x sio.IO, open []Look) ([]Finding, error) {
	return graphChanges(x, []string{lookRule}, lookFound(open))
}

// LookText is what SE tells the agent of the open looks with the person's prompt; "" for none. The owner of the findings
// works them out after each change, so a prompt starts no program. While the owner does not know them, as in its first check of
// the project or after a change of many files, nobody tells: the next prompt does.
func LookText(x sio.IO) string {
	if x.Hub == nil {
		return ""
	}
	res, ok := askOwner(x, "", map[string]any{"looks": true})
	if !ok {
		return ""
	}
	follow, _ := followers(res.Looks)
	lines := followLines(follow, looksPrompt)
	if len(todo(res.Looks)) == 0 { // what waits for the person is no work of the agent
		if len(lines) > 0 {
			lines[0] = "se: a text changed. Form follows function: change what rests on it at once, and ask nobody."
		}
		return strings.Join(lines, "\n")
	}
	return "se: a text changed, and what rests on it was not looked at again. Do these with what the person asks for, one after the " +
		"other, and tell the person. The next step opens when one is done.\n" + strings.Join(append(lookLines(todo(res.Looks), looksPrompt), lines...), "\n")
}

// few names the first three of the ids and counts the rest.
func few(ids []string) string {
	if len(ids) <= 3 {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(ids[:3], ", "), len(ids)-3)
}
