package runner

import (
	"errors"
	"fmt"
	"se/internal/testkit/fakehub"
	"strings"
	"testing"
	"time"

	"se/internal/agent"
	"se/internal/api"
	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/cost"
)

// cli gives a cli case with the want.
func cli(want map[string]any) Case {
	return Case{ID: "X.u1", Kind: "cli", Status: "ready", Run: []byte(`{"cmd": "se x"}`), Want: want}
}

// world gives a state with one file and main at one commit.
func world(files map[string]string) *State {
	s := NewState()
	for k, v := range files {
		s.Files[k] = v
	}
	s.Head = "main"
	s.Refs["refs/heads/main"] = Ref{ID: "a1", Msg: "start", Log: "start\n", IDs: map[string]bool{"a1": true}}
	s.Refs["HEAD"] = s.Refs["refs/heads/main"]
	return s
}

// noResponder gives the refusal a hub gives for a request that no element answers: a static hub, the instance vc,
// and log/append with no log element.
func noResponder(t *testing.T) error {
	t.Helper()
	b, err := hub.OpenStatic(hub.NewStatic(clock.Real{}), clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)), "ws-at11",
		fakehub.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatalf("OpenStatic: %v", err)
	}
	t.Cleanup(b.Close)
	p, err := b.Port("vc")
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Call("log/append", &msg.Log{Session: "s1", Kind: "operation", Text: "x"})
	if err == nil {
		t.Fatal("log/append with no log element answered")
	}
	return err
}

// T1: in red mode a case that fails only because a part is not built is red for the right reason.
func TestRedRightReason(t *testing.T) {
	red := Mode{Red: true, Wave: -1}
	c := cli(map[string]any{"exit": float64(0), "stdout_contains": "done"})
	s := world(nil)
	for name, r := range map[string]Result{
		"exit 3":             {Exit: 3, Stderr: "se: not implemented: new: not built yet: no element of this build answers project/new"},
		"api":                {Err: fmt.Errorf("E2.setting: %w", api.ErrNotImplemented)},
		"not built refusal":  {Err: msg.Refuse(nil, "not built yet: no element of this build answers item/plan", "e", "r")},
		"no responder (hub)": {Err: noResponder(t)},
		"no responder (cli)": {Exit: 2, Stderr: "se: no responder answers log/append\nremedy: run the command again"},
	} {
		v := Judge(red, c, s, s, r)
		if v.Outcome != RightRed {
			t.Errorf("%s: %s (%v); want %s", name, v.Outcome, v.Fails, RightRed)
		}
	}
	if v := Judge(red, c, s, s, Result{Err: noResponder(t)}); v.Reason != "no responder" {
		t.Errorf("the hub's refusal: reason %q; want \"no responder\"", v.Reason)
	}
	if v := Judge(red, c, s, s, Result{Exit: 3, Stderr: "se: not implemented: x"}); v.Reason != "not implemented" {
		t.Errorf("exit 3: reason %q; want \"not implemented\"", v.Reason)
	}
}

// T2: in red mode a case that fails for any other reason is red for the wrong reason.
func TestRedWrongReason(t *testing.T) {
	red := Mode{Red: true, Wave: -1}
	c := cli(map[string]any{"exit": float64(0), "stdout_contains": "done"})
	s := world(nil)
	for name, r := range map[string]Result{
		"a crash":              {Exit: 1, Stderr: "panic: nil map"},
		"exit 3 with no text":  {Exit: 3},
		"a refusal":            {Exit: 2, Stderr: "se: the setting is guarded\nremedy: ask the person"},
		"an api error":         {Err: errors.New("bad args")},
		"a responder's answer": {Err: msg.Refuse(nil, "the responder of log/append did not answer: timeout", "e", "r")},
	} {
		if v := Judge(red, c, s, s, r); v.Outcome != WrongRed {
			t.Errorf("%s: %s; want %s", name, v.Outcome, WrongRed)
		}
	}
}

// T3 (the card): in red mode a case that passes is an error: it checks nothing the stand-in lacks.
func TestRedEarlyPass(t *testing.T) {
	c := cli(map[string]any{"exit": float64(0)})
	s := world(nil)
	v := Judge(Mode{Red: true, Wave: -1}, c, s, s, Result{})
	if v.Outcome != EarlyPass {
		t.Errorf("a case that passes in red mode: %s; want %s", v.Outcome, EarlyPass)
	}
	if l := NewTally(); true {
		l.Add(c.ID, v)
		if !l.Failed() {
			t.Error("an early pass does not fail the run")
		}
	}
}

// T4 (the card): in can-fail mode a want that holds when SE does nothing, or with the wrong exit, is the finding.
func TestWrongFindsAWantThatCannotFail(t *testing.T) {
	wrong := Mode{Wrong: true, Wave: -1}
	before := world(map[string]string{"a.md": "old"})
	after := world(map[string]string{"a.md": "new", "b.md": "made"})
	for _, tc := range []struct {
		name  string
		c     Case
		r     Result
		finds []string
	}{
		{"only a negation", cli(map[string]any{"exit": float64(0), "stdout_not_contains": "error"}), Result{Stdout: "ok"},
			[]string{"holds when SE does nothing"}},
		{"only the exit", cli(map[string]any{"exit": float64(0)}), Result{}, []string{"holds when SE does nothing"}},
		{"an api want of no error", Case{ID: "X.u2", Kind: "api", Status: "ready", Want: map[string]any{"result": map[string]any{}}},
			Result{Value: map[string]any{"ok": true}}, []string{"holds when SE does nothing"}},
		{"a want that reads no exit", Case{ID: "X.u3", Kind: "api", Status: "ready", Want: map[string]any{"files": map[string]any{"b.md": "made"}}},
			Result{}, nil},
		{"a positive output", cli(map[string]any{"exit": float64(0), "stdout_contains": "done"}), Result{Stdout: "done"}, nil},
		{"a positive file", cli(map[string]any{"files": map[string]any{"b.md": "made"}}), Result{}, nil},
		{"a refusal with its remedy", cli(map[string]any{"exit": float64(2), "remedy": "ask"}), Result{Exit: 2, Stderr: "remedy: ask"}, nil},
	} {
		v := Judge(wrong, tc.c, before, after, tc.r)
		if v.Outcome != Pass {
			t.Errorf("%s: %s %v; want a pass", tc.name, v.Outcome, v.Fails)
			continue
		}
		if fmt.Sprint(v.CannotFail) != fmt.Sprint(tc.finds) {
			t.Errorf("%s: cannot fail %q; want %q", tc.name, v.CannotFail, tc.finds)
		}
	}
	// a want whose exit cannot be wrong: it holds with the wrong exit
	c := Case{ID: "X.u4", Kind: "api", Status: "ready", Want: map[string]any{"exit": float64(0), "files": map[string]any{"b.md": "made"}}}
	if v := Judge(wrong, c, before, after, Result{}); len(v.CannotFail) != 0 {
		t.Errorf("a want with exit and a file: cannot fail %q; want none", v.CannotFail)
	}
	l := NewTally()
	l.Add("X.u1", Judge(wrong, cli(map[string]any{"exit": float64(0)}), before, after, Result{}))
	if !l.Failed() || !strings.Contains(strings.Join(l.Report(wrong, 1), "\n"), "want cannot fail: 1 [X.u1 (holds when SE does nothing)]") {
		t.Errorf("the tally of a want that cannot fail: failed %v, report %q", l.Failed(), l.Report(wrong, 1))
	}
	if v := Judge(Mode{Wave: -1}, cli(map[string]any{"exit": float64(0)}), before, after, Result{}); len(v.CannotFail) != 0 {
		t.Errorf("without SE_WRONG the can-fail check ran: %q", v.CannotFail)
	}
}

// T5: a want that asks that SE changes and says nothing skips "SE did nothing"; a suite case too.
func TestWrongSkipsASilentWant(t *testing.T) {
	wrong := Mode{Wrong: true, Wave: -1}
	s := world(nil)
	for name, c := range map[string]Case{
		"silent": cli(map[string]any{"exit": float64(0), "unchanged": true, "stdout_empty": true}),
		"suite":  {ID: "X.s1", Kind: "suite", Status: "ready", Want: map[string]any{"exit": float64(0)}},
	} {
		v := Judge(wrong, c, s, s, Result{})
		if v.Outcome != Pass || len(v.CannotFail) != 0 || v.WrongNA != 1 {
			t.Errorf("%s: %s, cannot fail %q, not checked %d; want a pass, no finding, 1 not checked", name, v.Outcome, v.CannotFail, v.WrongNA)
		}
	}
	// silent, but its exit 0 can be wrong: exit 2 fails it
	if v := Judge(wrong, cli(map[string]any{"unchanged": true}), s, s, Result{}); len(v.CannotFail) != 0 {
		t.Errorf("a silent want: %q; want no finding (its exit can fail)", v.CannotFail)
	}
}

// T6: normal mode: a pass, a fail, and a case not built yet (skipped and counted).
func TestNormalMode(t *testing.T) {
	m := Mode{Wave: -1}
	c := cli(map[string]any{"stdout_contains": "done"})
	s := world(nil)
	for _, tc := range []struct {
		r    Result
		want Outcome
	}{
		{Result{Stdout: "done"}, Pass},
		{Result{Stdout: "nope"}, Fail},
		{Result{Exit: 1, Stdout: "done"}, Fail},
		{Result{Exit: 3, Stderr: "se: not implemented: x"}, NotYet},
		{Result{Err: noResponder(t)}, NotYet},
	} {
		v := Judge(m, c, s, s, tc.r)
		if v.Outcome != tc.want {
			t.Errorf("%+v: %s; want %s", tc.r, v.Outcome, tc.want)
		}
	}
	if !Judge(m, c, s, s, Result{Stdout: "done"}).DefaultExit {
		t.Error("a cli case with no exit in want does not count as relying on the default exit")
	}
	if v := Judge(m, Case{ID: "X.n", Kind: "cli", Status: "ready"}, s, s, Result{}); v.Outcome != Fail {
		t.Errorf("a case with no want: %s; want a fail", v.Outcome)
	}
}

// T7: each want key fails on a wrong answer and holds on a right one, so no key is a want that cannot fail.
func TestEveryWantKeyCanFail(t *testing.T) {
	before := world(map[string]string{"a.md": "old"})
	after := world(map[string]string{"a.md": "new", "b.md": "made", "{x}": ""})
	after.Home["h.txt"] = "home text"
	after.Inst["checks/git.toml"] = "inst"
	tip := Ref{ID: "b2", Msg: "se: done", Log: "se: done\nstart\n", IDs: map[string]bool{"a1": true, "b2": true}, Tree: map[string]string{"b.md": "made"}}
	after.Refs["refs/heads/main"], after.Refs["HEAD"] = tip, tip
	after.Refs["refs/tags/v1"] = Ref{ID: "b2"}
	after.RTags["origin/v1"] = Ref{ID: "b2"}
	after.Remote["origin/main"] = Ref{ID: "b2", Log: "se: done\n"}
	right := Result{Stdout: "\nfirst line\nlast\n", Stderr: "warn: x\nremedy: run se fix\n", Transcript: "used se_note",
		Value: map[string]any{"n": 2}}
	wrongR := Result{Exit: 1, Stdout: "other", Stderr: "", Value: map[string]any{"n": 3}, Err: errors.New("bad")}
	for _, tc := range []struct {
		key   string
		value any
		wrong *State // a wrong world; nil: the state before the run
	}{
		{"exit", float64(0), nil},
		{"stdout_contains", "last", nil},
		{"stderr_contains", "warn", nil},
		{"stdout_not_contains", "other", nil},
		{"stdout_starts", "first line", nil},
		{"stdout_ends", "last", nil},
		{"stdout_says", "no such word | first line", nil},
		{"remedy", "se fix", nil},
		{"transcript_contains", "se_note", nil},
		{"files", map[string]any{"b.md": "made", "gone.md": nil}, nil},
		{"files", map[string]any{"{home}/h.txt": "home", "{install}/checks/git.toml": "inst"}, nil},
		{"files_not_contains", map[string]any{"a.md": "old"}, nil},
		{"commit_files", map[string]any{"main": []any{"b.md"}}, nil},
		{"commit_files", map[string]any{"main": map[string]any{"b.md": "made", "a.md": nil}}, nil},
		{"stderr_empty", false, nil},
		{"count", map[string]any{"stdout": map[string]any{"l": float64(2)}}, nil},
		{"git_log_contains", "se: done", nil},
		{"refs", map[string]any{"refs/heads/main": "se: done", "refs/heads/gone": nil}, nil},
		{"branch_log", map[string]any{"main": []any{"se: done"}}, nil},
		{"tags", map[string]any{"v1": map[string]any{"at": "main", "on": "main", "remote": "origin"}}, nil},
		{"remote", map[string]any{"origin/main": []any{"se: done"}}, nil},
		{"head", "main", detached(after)},
		{"unchanged", []any{"a.md", "b.md", "{x}", "refs/heads/main", "refs/tags/v1", "origin/main", "origin/v1", "HEAD"}, moved(after)},
		{"result", map[string]any{"n": float64(2)}, nil},
		{"error", "bad", nil},
	} {
		c := Case{ID: "K." + tc.key, Kind: "api", Status: "ready", Want: map[string]any{tc.key: tc.value}}
		r, w := right, tc.wrong
		if tc.key == "error" {
			r.Err, wrongR.Err = errors.New("bad args"), nil
		}
		if fails := Check(c, before, after, r); len(fails) > 0 {
			t.Errorf("%s: fails on the right answer: %v", tc.key, fails)
		}
		if w == nil {
			w = before
		}
		if fails := Check(c, before, w, wrongR); len(fails) == 0 {
			t.Errorf("%s: holds on a wrong answer", tc.key)
		}
		wrongR.Err = errors.New("bad")
	}
	if fails := Check(Case{ID: "K.x", Kind: "api", Want: map[string]any{"colour": "red"}}, before, after, right); len(fails) == 0 {
		t.Error("an unknown want key holds")
	}
}

func detached(s *State) *State {
	w := *s
	w.Head = "HEAD"
	return &w
}

// moved gives the state with a change no "unchanged" list allows.
func moved(s *State) *State {
	w := *s
	w.Files = map[string]string{"c.md": "x"}
	return &w
}

// mapReader is a Reader of tables in memory.
type mapReader map[string]string

func (m mapReader) List(dir string) ([]string, error) {
	var out []string
	for k := range m {
		if rest, ok := strings.CutPrefix(k, dir+"/"); ok {
			out = append(out, rest)
		}
	}
	return out, nil
}

func (m mapReader) Read(p string) ([]byte, error) {
	if s, ok := m[p]; ok {
		return []byte(s), nil
	}
	return nil, errors.New("no file " + p)
}

// T8: the loader takes ready and judged cases; another status is an error; SE_CASES and SE_WAVE filter.
func TestLoad(t *testing.T) {
	r := mapReader{
		"cases/S1.json":  `[{"id": "S1.r2", "status": "ready", "wave": 2}, {"id": "S1.r1", "status": "ready", "wave": 1}]`,
		"cases/UC1.json": `[{"id": "UC1.main", "status": "judged", "wave": 1}, {"id": "UC1.f1", "status": "draft"}]`,
		"cases/notes.md": `not a table`,
	}
	ids := func(cs []Case) string {
		var out []string
		for _, c := range cs {
			out = append(out, c.ID)
		}
		return strings.Join(out, " ")
	}
	cs, errs := Load(r, "cases", Mode{Wave: -1})
	if got := ids(cs); got != "S1.r1 S1.r2 UC1.main" {
		t.Errorf("all: %q; want the ready and judged cases in order", got)
	}
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "UC1.f1") {
		t.Errorf("errors %v; want one for the status of UC1.f1", errs)
	}
	if cs, _ := Load(r, "cases", Mode{Wave: -1, Cases: map[string]bool{"S1": true}}); ids(cs) != "S1.r1 S1.r2" {
		t.Errorf("SE_CASES=S1: %q", ids(cs))
	}
	if cs, _ := Load(r, "cases", Mode{Wave: 1}); ids(cs) != "S1.r1 UC1.main" {
		t.Errorf("SE_WAVE=1: %q", ids(cs))
	}
	if _, errs := Load(mapReader{"cases/B.json": `{`}, "cases", Mode{Wave: -1}); len(errs) != 1 {
		t.Errorf("a broken table: %v; want one error", errs)
	}
}

// T9: the variables give the mode.
func TestModeFromEnv(t *testing.T) {
	env := map[string]string{"SE_RED": "1", "SE_WRONG": "1", "SE_SUITE": "1", "SE_OVERHAUL": "1", "SE_MODE": "real",
		"SE_CASES": "S1,UC2", "SE_WAVE": "3"}
	m := ModeFrom(func(k string) string { return env[k] })
	if !m.Red || !m.Wrong || !m.Suite || !m.Overhaul || !m.Real || !m.Cases["S1"] || !m.Cases["UC2"] || len(m.Cases) != 2 || m.Wave != 3 {
		t.Errorf("all set: %+v", m)
	}
	m = ModeFrom(func(string) string { return "" })
	if m.Red || m.Wrong || m.Suite || m.Overhaul || m.Real || len(m.Cases) != 0 || m.Wave != -1 {
		t.Errorf("none set: %+v", m)
	}
}

// T9: each tier runs alone; a todo, a release, an overhaul and a real-mode case are skipped under their list.
func TestSkip(t *testing.T) {
	work := Mode{Wave: -1}
	for _, tc := range []struct {
		m    Mode
		c    Case
		r    Run
		list string
	}{
		{work, Case{Todo: "later"}, Run{}, "todo"},
		{work, Case{Status: "judged"}, Run{}, "release"},
		{work, Case{}, Run{Agent: "do it"}, "release"},
		{Mode{Red: true, Suite: true, Wave: -1}, Case{Status: "judged"}, Run{}, "release"},
		{work, Case{Suite: true}, Run{}, "overhaul"},
		{Mode{Suite: true, Wave: -1}, Case{}, Run{}, "work"},
		{work, Case{RealOnly: true}, Run{}, "real"},
		{Mode{Real: true, Wave: -1}, Case{}, Run{}, "memory"},
		{work, Case{}, Run{}, ""},
		{Mode{Suite: true, Real: true, Wave: -1}, Case{}, Run{Agent: "do it"}, ""},
	} {
		if list, _ := Skip(tc.m, &tc.c, tc.r); list != tc.list {
			t.Errorf("%+v %+v %+v: skipped under %q; want %q", tc.m, tc.c, tc.r, list, tc.list)
		}
	}
}

// T10: the report names each kind of skip, so a skip is never silent.
func TestTallyNamesEverySkip(t *testing.T) {
	l := NewTally()
	for _, list := range []string{"todo", "release", "overhaul", "real", "memory only"} {
		l.Skipped("C."+list, list)
	}
	l.Add("C.yet", Verdict{Outcome: NotYet})
	report := strings.Join(l.Report(Mode{Wave: -1}, 6), "\n")
	for _, want := range []string{"todo (not written yet): 1 [C.todo]", "release tier", "[C.release]", "overhaul tier",
		"[C.overhaul]", "real mode only", "[C.real]", "memory only", "[C.memory only]", "not built yet (skipped): 1"} {
		if !strings.Contains(report, want) {
			t.Errorf("the report lacks %q:\n%s", want, report)
		}
	}
	if l.Failed() {
		t.Error("skips fail the run")
	}
}

// Q2.v: the time of an agent run counts without the model's, and a slow run names its slowest step.
func TestCountedWithin(t *testing.T) {
	c := cli(map[string]any{"counted_within": float64(300)})
	of := func(wall, model int) Result {
		return Result{Agent: &cost.AgentRun{Wall: time.Duration(wall) * time.Second, Model: time.Duration(model) * time.Second,
			Steps: []cost.AgentStep{{Call: agent.Call{Tool: "Bash", Command: "se push"}, Tool: 200 * time.Second}}}}
	}
	if got := Check(c, world(nil), world(nil), of(400, 200)); len(got) != 0 {
		t.Errorf("200 s: %q", got)
	}
	if got := Check(c, world(nil), world(nil), of(400, 50)); len(got) != 1 || !strings.Contains(got[0], "took 5m50s") || !strings.Contains(got[0], "se push") {
		t.Errorf("350 s: %q", got)
	}
	if got := Check(c, world(nil), world(nil), Result{}); len(got) != 1 {
		t.Errorf("no record: %q", got)
	}
}

// IF1.v: guidance that the work does not need fails the case, with its step.
func TestGuidanceOnly(t *testing.T) {
	r := Result{Agent: &cost.AgentRun{Steps: []cost.AgentStep{{}, {Guidance: "skill se:help"}}}}
	if got := Check(cli(map[string]any{"guidance_only": []any{}}), world(nil), world(nil), r); len(got) != 1 || !strings.Contains(got[0], "step 2: skill se:help") {
		t.Errorf("%q", got)
	}
	if got := Check(cli(map[string]any{"guidance_only": []any{"skill se:help"}}), world(nil), world(nil), r); len(got) != 0 {
		t.Errorf("%q", got)
	}
	r = Result{Agent: &cost.AgentRun{Loaded: []string{"rule tst-001 (step build)"}}}
	if got := Check(cli(map[string]any{"guidance_only": []any{}}), world(nil), world(nil), r); len(got) != 1 || !strings.Contains(got[0], "loaded by SE: rule tst-001 (step build)") {
		t.Errorf("what SE loads by itself: %q", got)
	}
}
