package run

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"se/internal/errid"
	"se/internal/msg"
)

// The element tests of BM1.2 (ch7/i2/packages/BM1.2.md, B-T1 to B-T7). Each runs in memory: a fake hub port, a
// suite in a map file system, scripted outcomes and a fake clock. No test starts a real session.

// B-T1: a release asks and runs nothing without yes (F55.a).
// serves: F55.a
func TestAReleaseAsksAndRunsNothingWithoutYes(t *testing.T) {
	p := newPort()
	p.waiting()
	b, o, _ := bench(p, "opus-4")
	a := answer(t, b.Run, request(RunName, map[string]any{}))
	if !a.NeedsPerson || a.Text != "Run the benchmark on 0.4.0?" {
		t.Errorf("the answer %+v; want needs_person and the question", a)
	}
	if len(p.calls) != 0 || len(o.seen) != 0 {
		t.Errorf("calls %v, sessions %v; want none without a yes", p.names, o.seen)
	}
}

// B-T2: a new model starts a new baseline (F55.c): two runs with model A, then one with B.
// serves: F55.c
func TestANewModelStartsANewBaseline(t *testing.T) {
	p := newPort()
	yes := request(RunName, map[string]any{"no_ask": true})
	a1, _, _ := bench(p, "opus-4")
	answer(t, a1.Run, yes)
	a2, _, _ := bench(p, "opus-4")
	a2.o.Version = "0.4.1"
	answer(t, a2.Run, yes)
	bb, _, _ := bench(p, "sonnet-5")
	bb.o.Version = "0.4.1"
	text := answer(t, bb.Run, yes).Text

	if f := only(t, p, "0.4.0-opus-4").Fields; f["baseline"] != true {
		t.Errorf("the first run of opus-4: baseline %v; want true", f["baseline"])
	}
	if f := only(t, p, "0.4.1-opus-4").Fields; f["baseline"] != false {
		t.Errorf("the second run of opus-4: baseline %v; want false", f["baseline"])
	}
	if f := only(t, p, "0.4.1-sonnet-5").Fields; f["baseline"] != true {
		t.Errorf("the first run of sonnet-5: baseline %v; want true", f["baseline"])
	}
	if strings.Contains(text, "opus-4") || !strings.Contains(text, "new baseline") {
		t.Errorf("the answer of the sonnet-5 run %q; want a new baseline, compared with nothing of opus-4", text)
	}
	h := answer(t, bb.History, request(HistoryName, map[string]any{})).Text
	rows := strings.Split(strings.TrimSpace(h), "\n")
	if len(rows) != 3 {
		t.Fatalf("the history %q; want three rows", h)
	}
	if !strings.Contains(rows[1], "0.4.1 opus-4") || !strings.Contains(rows[1], "against baseline 0.4.0") {
		t.Errorf("the row of the second opus-4 run %q; want it compared with baseline 0.4.0", rows[1])
	}
}

// B-T3: the result is in the history (F55.c, IF7.b): one record with all fields of IF7.b.
// serves: F55.c, IF7.b
func TestTheResultIsInTheHistory(t *testing.T) {
	p := newPort()
	b, o, s := bench(p, "opus-4")
	o.script["t2-add-a-flag/off"] = Outcome{Passed: false, Tokens: 4000}
	o.mins["t2-add-a-flag/off"] = 3
	a := answer(t, b.Run, request(RunName, map[string]any{"no_ask": true}))
	puts := p.asks("items/put")
	if len(puts) != 1 {
		t.Fatalf("items/put asks %d; want one record", len(puts))
	}
	_, hash, err := LoadSuite(s)
	if err != nil {
		t.Fatal(err)
	}
	path := "tools/benchmark/history/0.4.0-opus-4-" + hash[:8] + ".md"
	if r := puts[0]; r.Args["path"] != path || r.Args["template"] != Template {
		t.Errorf("the put %+v; want %s of template %s", r.Args, path, Template)
	}
	if !strings.Contains(a.Text, path) || a.NeedsPerson {
		t.Errorf("the answer %+v; want the record's path, no person needed", a)
	}
	f := only(t, p, path).Fields
	for k, want := range map[string]any{"version": "0.4.0", "model": "opus-4", "harness": "claude-code",
		"suite": hash, "baseline": true, "status": "unreleased", "at": "2026-12-14T09:00:00Z"} {
		if f[k] != want {
			t.Errorf("the record's %s = %v; want %v", k, f[k], want)
		}
	}
	if !reflect.DeepEqual(f["settings"], map[string]any{"effort": "high"}) {
		t.Errorf("the record's settings %v", f["settings"])
	}
	tasks, _ := f["tasks"].([]any)
	if len(tasks) != 4 {
		t.Fatalf("the record's tasks %v; want two tasks, two arms each", f["tasks"])
	}
	want := map[string]any{"id": "t2-add-a-flag", "arm": "off", "passed": false, "seconds": 180.0, "tokens": 4000.0}
	if !reflect.DeepEqual(tasks[3], want) {
		t.Errorf("the last task %v; want %v", tasks[3], want)
	}
}

// B-T4: the tasks are unchanged (IF7.a): the record's suite hash is the hash of the files; a task changed during
// the run gives a refusal and no record.
// serves: IF7.a
func TestTheTasksAreUnchanged(t *testing.T) {
	s := twoTasks()
	tasks, hash, err := LoadSuite(s)
	if err != nil || len(tasks) != 2 {
		t.Fatalf("LoadSuite: %v %v", tasks, err)
	}
	var sums []string
	for _, k := range []string{"t1-fix-the-typo.md", "t2-add-a-flag.md"} {
		h := sha256.Sum256(s[k].Data)
		sums = append(sums, hex.EncodeToString(h[:]))
	}
	sort.Strings(sums)
	all := sha256.Sum256([]byte(strings.Join(sums, "\n")))
	if hash != hex.EncodeToString(all[:]) {
		t.Errorf("the suite hash %s; want the hash of the sorted task hashes", hash)
	}
	if string(tasks[0].Text) != string(s["t1-fix-the-typo.md"].Data) {
		t.Errorf("the task text %q; want the file's bytes unchanged", tasks[0].Text)
	}

	p := newPort()
	b, o, fsys := bench(p, "opus-4")
	o.change = func() { fsys["t2-add-a-flag.md"] = &fstest.MapFile{Data: []byte("Add the flag --wet.")} }
	_, err = b.Run(request(RunName, map[string]any{"no_ask": true}))
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.BenchmarkTaskChanged || !strings.Contains(r.Cause, "t2-add-a-flag") {
		t.Errorf("the run with a changed task: %v; want the refusal benchmark.task-changed naming t2-add-a-flag", err)
	}
	if len(p.asks("items/put")) != 0 {
		t.Errorf("a record was written for a run with a changed task")
	}

	_, err = New(newPort(), Options{Suite: fstest.MapFS{}, Version: "0.4.0", Model: "opus-4"}).
		Run(request(RunName, map[string]any{"no_ask": true}))
	if !errors.As(err, &r) || r.ID != errid.BenchmarkEmptySuite {
		t.Errorf("a run with no tasks: %v; want the refusal benchmark.empty-suite", err)
	}
}

// B-T5: both arms have the same setup (F55.b): the two session/start asks of a task differ only in se, each in its
// own session.
// serves: F55.b
func TestBothArmsHaveTheSameSetup(t *testing.T) {
	p := newPort()
	b, o, _ := bench(p, "opus-4")
	answer(t, b.Run, request(RunName, map[string]any{"no_ask": true}))
	starts := p.asks("session/start")
	if len(starts) != 4 {
		t.Fatalf("session/start asks %d; want two tasks times two arms", len(starts))
	}
	for i := 0; i < 4; i += 2 {
		on, off := starts[i].Args, starts[i+1].Args
		if on["se"] != "on" || off["se"] != "off" {
			t.Errorf("the arms %v and %v; want se on, then se off", on["se"], off["se"])
		}
		strip := func(m map[string]any) map[string]any {
			c := map[string]any{}
			for k, v := range m {
				if k != "se" {
					c[k] = v
				}
			}
			return c
		}
		if !reflect.DeepEqual(strip(on), strip(off)) || on["role"] != "worker" {
			t.Errorf("the asks %v and %v differ in more than se", on, off)
		}
	}
	if want := []string{"t1-fix-the-typo/on/b-1", "t1-fix-the-typo/off/b-2", "t2-add-a-flag/on/b-3",
		"t2-add-a-flag/off/b-4"}; !reflect.DeepEqual(o.seen, want) {
		t.Errorf("the sessions %v; want %v, each arm in its own session", o.seen, want)
	}
}

// B-T6: advice: a tiny change gets skip, a large one run, no earlier run run.
func TestAdvice(t *testing.T) {
	cases := []struct {
		name    string
		earlier bool
		lines   int
		want    string
	}{
		{"no earlier run", false, 3, "Run"},
		{"a tiny change", true, 12, "Skip"},
		{"a large change", true, 400, "Run"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := newPort()
			if c.earlier {
				b, _, _ := bench(p, "opus-4")
				answer(t, b.Run, request(RunName, map[string]any{"no_ask": true}))
			}
			p.waiting()
			b, _, _ := bench(p, "opus-4")
			b.o.Version = "0.4.1"
			var since string
			b.o.Lines = func(v string) (int, error) { since = v; return c.lines, nil }
			if err := b.Advise(); err != nil {
				t.Fatal(err)
			}
			ms := p.written[AdviceName]
			if len(ms) != 1 {
				t.Fatalf("the advice %+v; want one answer", ms)
			}
			a := ms[0].(*msg.Answer)
			if !strings.HasPrefix(a.Text, c.want) || !a.NeedsPerson {
				t.Errorf("the advice %q; want %s, with the person needed", a.Text, c.want)
			}
			if c.earlier && (since != "0.4.0" || !strings.Contains(a.Text, "0.4.0")) {
				t.Errorf("the advice %q counted the lines since %q; want since the last run, 0.4.0", a.Text, since)
			}
		})
	}
	p := newPort()
	b, _, _ := bench(p, "opus-4")
	if err := b.Advise(); err != nil {
		t.Fatal(err)
	}
	if ms := p.written[AdviceName]; len(ms) != 0 || len(p.calls) != 0 {
		t.Errorf("no release waits: the advice %+v, calls %v; want empty, no call", ms, p.names)
	}
}

// B-T7: history with a filter and head: the filter goes to items/query unchanged; head keeps the newest runs.
func TestHistoryWithAFilterAndHead(t *testing.T) {
	p := newPort()
	for i, v := range []string{"0.4.0", "0.4.1", "0.4.2"} {
		b, _, _ := bench(p, "opus-4")
		b.o.Version = v
		b.o.Clock.Sleep(timeOf(i))
		answer(t, b.Run, request(RunName, map[string]any{"no_ask": true}))
	}
	b, _, _ := bench(p, "opus-4")
	h := answer(t, b.History, request(HistoryName, map[string]any{"filter": "model: opus*", "head": 2})).Text
	q := p.asks("items/query")
	if last := q[len(q)-1].Args; last["filter"] != "model: opus*" || last["template"] != Template {
		t.Errorf("the items/query ask %v; want the filter unchanged and the template", last)
	}
	rows := strings.Split(strings.TrimSpace(h), "\n")
	if len(rows) != 2 || !strings.HasPrefix(rows[0], "0.4.2 ") || !strings.HasPrefix(rows[1], "0.4.1 ") {
		t.Errorf("the history %q; want the two newest runs, newest first", h)
	}
	if _, err := b.History(request(HistoryName, map[string]any{"head": 0})); err == nil {
		t.Errorf("head 0 was taken; want a refusal")
	}
}

// timeOf gives the time between the runs of B-T7: run i comes i+1 hours after the start.
func timeOf(i int) time.Duration { return time.Duration(i+1) * time.Hour }

// The question comes as an issue with its recommendation, and it starts nothing. An agent's run starts only after the bless of
// the issue of this version; the act of a person is a yes too.
// serves: F55.a
func TestARunNeedsTheBlessOfItsIssue(t *testing.T) {
	p := newPort()
	b, o, _ := bench(p, "opus-4")
	blessed := ""
	b.o.Blessed = func(step string) (bool, error) { return step == blessed, nil }
	ask, err := b.Ask()
	text := ask.Text(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	for _, want := range []string{"id: benchmark-0.4.0\nstep: benchmark-0.4.0\n", "Run the benchmark on 0.4.0: no earlier run of opus-4.", "no earlier run is recorded", "A bless starts the run"} {
		if err != nil || !strings.Contains(text, want) {
			t.Errorf("no %q: %v\n%s", want, err, text)
		}
	}
	agent := request(RunName, map[string]any{"no_ask": true})
	agent.Actor, agent.Proof = "agent", ""
	for _, blessed = range []string{"", "benchmark-0.3.0"} {
		if _, err := b.Run(agent); err == nil || len(o.seen) != 0 {
			t.Fatalf("with the bless %q: %v, %d sessions", blessed, err, len(o.seen))
		}
	}
	blessed = "benchmark-0.4.0"
	if a := answer(t, b.Run, agent); !strings.Contains(a.Text, HistoryDir) || len(o.seen) == 0 {
		t.Errorf("after the bless: %+v", a)
	}
	if ask, err = b.Ask(); err != nil || !strings.Contains(ask.Check, "the last run was on 0.4.0 with opus-4") {
		t.Errorf("the last run: %+v %v", ask, err)
	}
	blessed = ""
	person := request(RunName, map[string]any{"no_ask": true})
	person.Actor, person.Proof = "person", "typed command"
	if _, err := b.Run(person); err != nil {
		t.Errorf("the act of a person: %v", err)
	}
}
