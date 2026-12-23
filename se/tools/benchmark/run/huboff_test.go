package run

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/msg"
)

// The tests of the run with the hub off (BM1.3, F55.e): in memory.

// off gives a benchmark on p whose process has the hub off.
func off(p *port, model string) (*Benchmark, *outcomes) {
	b, o, _ := bench(p, model)
	b.o.HubOff = true
	return b, o
}

// F55.e: a run with the hub off runs the same tasks, with SE only. Its record says so, the record of the first run stays, and
// the answer gives both results and the task that has another one.
func TestAHubOffRunRecordsBothResults(t *testing.T) {
	p := newPort()
	on, _, _ := bench(p, "opus-4")
	if _, err := yes(on); err != nil {
		t.Fatal(err)
	}
	b, o := off(p, "opus-4")
	o.script["t2-add-a-flag/on"] = Outcome{Tokens: 500}
	a, err := yes(b)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"t1-fix-the-typo/on", "t2-add-a-flag/on"}; !slices.Equal(o.starts, want) {
		t.Errorf("the sessions %v; want %v", o.starts, want)
	}
	f := only(t, p, "-hub-off").Fields
	if rows, _ := f["tasks"].([]any); f["hub"] != "off" || f["baseline"] != false || len(rows) != 2 {
		t.Errorf("the record %v; want hub: off, no baseline and two rows", f)
	}
	if len(p.items) != 2 {
		t.Errorf("%d records; want both", len(p.items))
	}
	for k, it := range p.items {
		if _, ok := it.Fields["hub"]; ok != strings.Contains(k, "hub-off") {
			t.Errorf("%s: hub %v", k, it.Fields["hub"])
		}
	}
	for _, w := range []string{"with SE, hub off 1/2 passed", "Hub on: with SE 2/2 passed", "Another result: t2-add-a-flag."} {
		if !strings.Contains(a.Text, w) {
			t.Errorf("the answer %q lacks %q", a.Text, w)
		}
	}
}

// F55.e: with no run with the hub on of the same version, model and suite, nothing starts and nothing is written.
func TestAHubOffRunNeedsAHubOnRun(t *testing.T) {
	p := newPort()
	other, _, _ := bench(p, "sonnet-5")
	if _, err := yes(other); err != nil {
		t.Fatal(err)
	}
	b, o := off(p, "opus-4")
	_, err := yes(b)
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.BenchmarkNoHubOnRun || r.Remedy == "" {
		t.Errorf("%v; want the refusal of a run with nothing to compare with", err)
	}
	if len(o.starts) != 0 || len(p.items) != 1 {
		t.Errorf("the sessions %v and %d records; want none new", o.starts, len(p.items))
	}
}

// F55.e: a record with the hub off is no baseline, the advice does not count from it, and the history names what it compares
// with.
func TestAHubOffRunIsNoBaseline(t *testing.T) {
	p := newPort()
	on, _, _ := bench(p, "opus-4")
	if _, err := yes(on); err != nil {
		t.Fatal(err)
	}
	b, _ := off(p, "opus-4")
	b.o.Clock.Sleep(timeOf(0))
	if _, err := yes(b); err != nil {
		t.Fatal(err)
	}
	next, _, _ := bench(p, "opus-4")
	next.o.Version = "0.4.1"
	next.o.Clock.Sleep(timeOf(1))
	a, err := yes(next)
	if err != nil || !strings.Contains(a.Text, "Baseline 0.4.0: with SE 2/2 passed") {
		t.Errorf("%v %v; want the baseline with the hub on", a, err)
	}
	rows := answer(t, next.History, request(HistoryName, map[string]any{})).Lines
	if len(rows) != 3 || !strings.Contains(rows[1], "; hub off, against "+HistoryDir+"0.4.0-opus-4-") || !strings.HasSuffix(rows[2], "; baseline") {
		t.Errorf("the history %q", rows)
	}
	p = newPort() // a history with nothing but a run with the hub off
	p.items["x"] = &msg.Item{Path: "x", Template: Template, Fields: map[string]any{"version": "0.4.0", "model": "opus-4", "hub": "off", "at": "2026-12-14T09:00:00Z"}}
	p.waiting()
	alone, _, _ := bench(p, "opus-4")
	if err := alone.Advise(); err != nil {
		t.Fatal(err)
	}
	if got := p.written[AdviceName][0].(*msg.Answer).Text; !strings.Contains(got, "no earlier run") {
		t.Errorf("the advice %q; want none to count from", got)
	}
}
