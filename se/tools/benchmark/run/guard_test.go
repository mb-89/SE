package run

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/msg"
)

// The tests of the fault stop (BM1.3, F55.d): in memory, with scripted faults.

// crash is a harness fault with an ID and a text that differs at each session.
func crash(id, text string) error {
	return &msg.Refusal{ID: errid.Read(id), Cause: text, Expectation: "the agent runs", Remedy: "look at the agent"}
}

// yes asks for the run of the suite and gives what comes back.
func yes(b *Benchmark) (*msg.Answer, error) {
	ms, err := b.Run(request(RunName, map[string]any{"no_ask": true}))
	if err != nil {
		return nil, err
	}
	return ms[0].(*msg.Answer), nil
}

// stopped checks that err is the stop of the run by the fault key at the three jobs.
func stopped(t *testing.T, err error, key string, jobs ...string) {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.BenchmarkHarnessFault {
		t.Fatalf("%v; want the stop by a harness fault", err)
	}
	if got, _ := r.Detail["jobs"].([]string); r.Detail["fault"] != key || !slices.Equal(got, jobs) {
		t.Errorf("the detail %v; want the fault %s and the jobs %v", r.Detail, key, jobs)
	}
	for _, w := range append(jobs, key) {
		if !strings.Contains(r.Cause, w) {
			t.Errorf("the cause %q does not name %s", r.Cause, w)
		}
	}
	if r.Remedy == "" || r.Expectation == "" {
		t.Errorf("%+v; want what was expected and the remedy", r)
	}
}

// F55.d: the same fault in three jobs stops the run and is named. No session starts after it, and no record is written.
// serves: F55.d
func TestAFaultInThreeJobsStopsTheRun(t *testing.T) {
	p := newPort()
	b, o, _ := bench(p, "opus-4")
	o.faults = map[string]error{"t1-fix-the-typo/on": crash("har-001", "session b-1 died"),
		"t1-fix-the-typo/off": crash("har-001", "session b-2 died"), "t2-add-a-flag/on": crash("har-001", "session b-3 died")}
	_, err := yes(b)
	stopped(t, err, "har-001", "t1-fix-the-typo/on", "t1-fix-the-typo/off", "t2-add-a-flag/on")
	if len(o.starts) != 3 || len(p.asks("items/put")) != 0 {
		t.Errorf("the sessions %v and %d records; want three sessions and no record", o.starts, len(p.asks("items/put")))
	}
}

// F55.d: a fault in two jobs does not stop the run. The record names it at its two jobs, and the answer counts it.
// serves: F55.d
func TestTwoFaultsAreRecorded(t *testing.T) {
	p := newPort()
	b, o, _ := bench(p, "opus-4")
	o.faults = map[string]error{"t1-fix-the-typo/on": crash("har-001", "a"), "t2-add-a-flag/on": crash("har-001", "b")}
	a, err := yes(b)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := only(t, p, "0.4.0-opus-4").Fields["tasks"].([]any)
	var got []string
	for _, x := range rows {
		if m := x.(map[string]any); m["fault"] != nil {
			got = append(got, m["id"].(string)+"/"+m["arm"].(string)+" "+m["fault"].(string))
			if m["passed"] != false || m["tokens"] != 0.0 {
				t.Errorf("the row of a fault: %v", m)
			}
		}
	}
	if !slices.Equal(got, []string{"t1-fix-the-typo/on har-001", "t2-add-a-flag/on har-001"}) || len(rows) != 4 {
		t.Errorf("the faults of the record %v in %d rows", got, len(rows))
	}
	if !strings.Contains(a.Text, "with SE 0/2 passed (2 faults)") || !strings.Contains(a.Text, "without SE 2/2 passed,") {
		t.Errorf("the answer %q", a.Text)
	}
	if h := answer(t, b.History, request(HistoryName, map[string]any{})).Text; !strings.Contains(h, "(2 faults)") {
		t.Errorf("the history %q; want the faults of the record", h)
	}
}

// F55.d: different faults never add up. One with no ID counts by its cause, and an error that is no refusal by its text.
// serves: F55.d
func TestDifferentFaultsDoNotAdd(t *testing.T) {
	b, o, _ := bench(newPort(), "opus-4")
	o.faults = map[string]error{"t1-fix-the-typo/on": crash("har-001", "died"), "t1-fix-the-typo/off": crash("", "died"),
		"t2-add-a-flag/on": errors.New("no network"), "t2-add-a-flag/off": errors.New("no network")}
	if _, err := yes(b); err != nil {
		t.Errorf("three faults in four jobs: %v", err)
	}
}

// F55.d: a task whose own check fails is a result, not a fault, however often it happens.
// serves: F55.d
func TestAFailedCheckIsNoFault(t *testing.T) {
	p := newPort()
	b, o, _ := bench(p, "opus-4")
	for _, k := range []string{"t1-fix-the-typo/on", "t1-fix-the-typo/off", "t2-add-a-flag/on", "t2-add-a-flag/off"} {
		o.script[k] = Outcome{Tokens: 10}
	}
	a, err := yes(b)
	if err != nil || strings.Contains(a.Text, "fault") {
		t.Fatalf("%v %v", a, err)
	}
	for _, x := range only(t, p, "0.4.0-opus-4").Fields["tasks"].([]any) {
		if _, ok := x.(map[string]any)["fault"]; ok {
			t.Errorf("the row %v has a fault", x)
		}
	}
}

// F55.d: a session that does not start is a fault too, also where the harness gives none and no error.
// serves: F55.d
func TestARefusedStartIsAFault(t *testing.T) {
	b, o, _ := bench(newPort(), "opus-4")
	o.noStart = func() error { return crash("har-002", "not signed in") }
	_, err := yes(b)
	stopped(t, err, "har-002", "t1-fix-the-typo/on", "t1-fix-the-typo/off", "t2-add-a-flag/on")
	b, _, _ = bench(newPort(), "opus-4")
	b.o.Start = func(Task, string) (*msg.Session, error) { return nil, nil }
	_, err = yes(b)
	stopped(t, err, errid.BenchmarkNoSession.String(), "t1-fix-the-typo/on", "t1-fix-the-typo/off", "t2-add-a-flag/on")
}
