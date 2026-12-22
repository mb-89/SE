package acts

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/pages/data"
)

// desk is a page of decisions in memory: its decisions, what it was asked to do, and the lines in the log.
type desk struct {
	*Module
	t     *testing.T
	clock *clock.Fake
	ds    []data.Decision
	did   []data.Answer
	who   []data.Who
	log   []string
}

func newDesk(t *testing.T, ds ...data.Decision) *desk {
	t.Helper()
	d := &desk{t: t, ds: ds, clock: clock.NewFake(time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC))}
	page := data.Page{Name: "retro", Decisions: func(data.Ask) ([]data.Decision, error) { return d.ds, nil },
		Decide: func(w data.Who, as []data.Answer) (out []data.Outcome, err error) {
			if r := w.Refused(); r != nil {
				return nil, r
			}
			d.did, d.who = append(d.did, as...), append(d.who, w)
			for _, a := range as {
				out = append(out, data.Outcome{ID: a.ID, Text: "done"})
			}
			return out, nil
		}}
	d.Module = &Module{Page: func(name string) (data.Page, bool) {
		p := page
		p.Name = name
		return p, name == "retro" || name == "other"
	},
		Name: func() string { return "Ana  Example\n" }, Clock: d.clock, Log: func(s string) error { d.log = append(d.log, s); return nil }}
	return d
}

func (d *desk) arm(as ...data.Answer) Armed {
	d.t.Helper()
	a, err := d.Arm("retro", "", as)
	if err != nil {
		d.t.Fatal(err)
	}
	return a
}

func (d *desk) refused(page, key string) {
	d.t.Helper()
	n := len(d.did)
	_, err := d.Confirm(page, key)
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != "page/key" || r.Cause == "" || r.Expectation == "" || r.Remedy == "" || len(d.did) != n {
		d.t.Errorf("the key %q on the page %s: %v; %d acts", key, page, err, len(d.did)-n)
	}
}

func cache() data.Decision {
	return data.Decision{ID: "decision-01", Title: "Keep a cache", Version: "v1", Suggest: "small", Acts: []string{data.ActBless, data.ActDecline, data.ActAsk, data.ActPick},
		Options: []data.Option{{ID: "small", Text: "A small one"}, {ID: "big", Text: "A big one"}}}
}

// PG4 (Q9.b): the answers of one press go to the page together, and each is one line in the log with who; the time is that
// of the line. A key does nothing twice.
func TestActIsLoggedWithWhoAndWhen(t *testing.T) {
	second := data.Decision{ID: "decision-02", Title: "Drop the list", Version: "v9", Acts: []string{data.ActBless, data.ActDecline}}
	d := newDesk(t, cache(), second)
	a := d.arm(data.Answer{ID: "decision-01", Act: data.ActPick, Option: "big", Version: "v1"}, data.Answer{ID: "decision-02", Act: data.ActDecline, Text: " no ", Version: "v9"})
	if a.Direct || len(a.Refused) != 0 || !slices.Equal(a.Lines, []string{"Keep a cache – Picked: A big one", "Drop the list – Declined"}) || len(d.did) != 0 {
		t.Fatalf("%+v; done before the confirm: %v", a, d.did)
	}
	got, err := d.Confirm("retro", a.Key)
	if err != nil || got.By != "Ana Example" || !got.At.Equal(d.clock.Now()) || len(got.Outcomes) != 2 || len(d.did) != 2 || d.did[1].Text != "no" {
		t.Errorf("%+v %v; %+v", got, err, d.did)
	}
	if w := d.who[0]; w.Actor != "person" || w.Proof != "page button" || w.Name != "Ana Example" {
		t.Errorf("%+v", w)
	}
	if !slices.Equal(d.log, []string{`"Keep a cache" picked: a big one by Ana Example on the page retro: done`, `"Drop the list" declined by Ana Example on the page retro: done`}) {
		t.Errorf("the log: %q", d.log)
	}
	d.refused("retro", a.Key)
	d.Name = func() string { return "" } // a Git that knows no name
	a = d.arm(data.Answer{ID: "decision-02", Act: data.ActBless, Version: "v9"})
	if got, err := d.Confirm("retro", a.Key); err != nil || got.By != Nobody {
		t.Errorf("%+v %v", got, err)
	}
}

// PG4 (F56.e): no key, a made-up one, a used one, one of another page and one older than five minutes do nothing.
func TestForgedConfirmIsRefused(t *testing.T) {
	d := newDesk(t, cache())
	yes := data.Answer{ID: "decision-01", Act: data.ActBless, Version: "v1"}
	d.refused("retro", "")
	d.refused("retro", strings.Repeat("0", 32))
	a, b := d.arm(yes), d.arm(yes)
	if len(a.Key) != 32 || a.Key == b.Key {
		t.Errorf("the keys %q and %q", a.Key, b.Key)
	}
	d.refused("other", a.Key)
	d.refused("retro", a.Key) // it was tried on another page: it is spent
	d.clock.Advance(5*time.Minute + time.Second)
	d.refused("retro", b.Key)
	if len(d.log) != 5 || !strings.Contains(d.log[0], "refused") {
		t.Errorf("the log: %q", d.log)
	}
}

// PG4: an answer that the decision does not take is refused by itself, before and after the key; the others are taken.
func TestActNotOfferedIsRefused(t *testing.T) {
	open := cache()
	closed := data.Decision{ID: "decision-02", Title: "Old", Version: "v1", Acts: []string{data.ActBless}, Off: "Retro 4 is newer"}
	yes := data.Decision{ID: "decision-03", Title: "Release", Version: "v1", Acts: []string{data.ActBless}, Reason: "Why now"}
	for name, a := range map[string]data.Answer{
		"no such decision":    {ID: "decision-09", Act: data.ActBless},
		"it is closed":        {ID: "decision-02", Act: data.ActBless, Version: "v1"},
		"another version":     {ID: "decision-01", Act: data.ActBless, Version: "v0"},
		"an act it has not":   {ID: "decision-03", Act: data.ActDecline, Text: "no", Version: "v1"},
		"no reason":           {ID: "decision-03", Act: data.ActBless, Version: "v1"},
		"a no with no why":    {ID: "decision-01", Act: data.ActDecline, Version: "v1"},
		"an empty question":   {ID: "decision-01", Act: data.ActAsk, Text: " ", Version: "v1"},
		"no such option":      {ID: "decision-01", Act: data.ActPick, Option: "huge", Version: "v1"},
		"a pick of the first": {ID: "decision-01", Act: data.ActPick, Option: "small", Version: "v1"},
		"an option and a yes": {ID: "decision-01", Act: data.ActBless, Option: "big", Version: "v1"},
		"nothing at all":      {ID: "decision-01", Version: "v1"},
	} {
		d := newDesk(t, open, closed, yes)
		if got := d.arm(a); got.Key != "" || len(got.Refused) != 1 || got.Refused[0].Refusal.Remedy == "" {
			t.Errorf("%s: %+v", name, got)
		}
	}
	d := newDesk(t, open, closed, yes)
	comment := data.Answer{ID: "decision-01", Text: "later", Version: "v1"}
	a := d.arm(comment, comment, data.Answer{ID: "decision-03", Act: data.ActBless, Text: "it is time", Version: "v1"})
	if a.Key == "" || len(a.Lines) != 2 || len(a.Refused) != 1 {
		t.Fatalf("%+v", a)
	}
	d.ds[2].Version = "v2" // it changes while the panel is open
	got, err := d.Confirm("retro", a.Key)
	if err != nil || len(d.did) != 1 || len(got.Refused) != 1 || got.Refused[0].Text != "it is time" || !strings.Contains(d.log[1], "refused: this decision has changed") {
		t.Errorf("%+v %v; %q", got, err, d.log)
	}
	if _, err := d.Arm("retro", "", nil); err == nil {
		t.Error("an empty press is armed")
	}
}

// hub is the asked side of a request: it holds what was asked and gives its answer.
type hub struct {
	asked  []*msg.Request
	answer func(*msg.Request) (msg.Message, error)
}

func (h *hub) ask(_ string, r *msg.Request) (msg.Message, error) {
	h.asked = append(h.asked, r)
	return h.answer(r)
}

func onRequests(t *testing.T, h *hub, rs ...Request) *desk {
	d := newDesk(t)
	p := data.Page{Name: "retro"}
	p.Decisions, p.Decide = Requests(func(data.Ask) ([]Request, error) { return rs, nil }, h.ask)
	d.Page = func(string) (data.Page, bool) { return p, true }
	return d
}

// PG4 (Q20): a confirmed yes reaches the hub as the act of a person from a button on a page, with what the page fixes and
// what the person typed.
func TestConfirmAsksForThePerson(t *testing.T) {
	h := &hub{answer: func(*msg.Request) (msg.Message, error) { return &msg.Verdict{Allow: true}, nil }}
	d := onRequests(t, h, Request{Decision: data.Decision{ID: "gate-3", Title: "Gate 3", Button: "Pass gate 3"}, Name: "gate/verdict", Args: map[string]any{"gate": "3", "verdict": "passed"}},
		Request{Decision: data.Decision{ID: "level", Title: "The rule git.force-push", Reason: "Why"}, Name: "cfg/set", Args: map[string]any{"query": "guard.git.force-push", "value": "warn", "scope": "project"}, Text: "why"})
	a := d.arm(data.Answer{ID: "gate-3", Act: data.ActBless}, data.Answer{ID: "level", Act: data.ActBless, Text: "one push by hand"})
	if len(h.asked) != 0 {
		t.Fatal("asked before the confirm")
	}
	if _, err := d.Confirm("retro", a.Key); err != nil || len(h.asked) != 2 {
		t.Fatalf("%v: %v", h.asked, err)
	}
	for i, r := range h.asked {
		if r.Actor != "person" || r.Proof != "page button" || r.Kind != []string{"gate/verdict", "cfg/set"}[i] {
			t.Errorf("%+v", r)
		}
	}
	if h.asked[0].Args["verdict"] != "passed" || h.asked[1].Args["why"] != "one push by hand" {
		t.Errorf("%v %v", h.asked[0].Args, h.asked[1].Args)
	}
}

// PG4 (F15.e): one press on the release button asks once, for exactly that version. An agent's decide is refused.
func TestReleaseInOnePress(t *testing.T) {
	h := &hub{answer: func(*msg.Request) (msg.Message, error) { return &msg.Verdict{Allow: true}, nil }}
	d := onRequests(t, h, Request{Decision: data.Decision{ID: "release", Title: "0.4.0", Button: "Release 0.4.0", Direct: true, Version: "0.4.0"}, Name: "release/confirm", Args: map[string]any{"version": "0.4.0"}})
	yes := data.Answer{ID: "release", Act: data.ActBless, Version: "0.4.0"}
	a := d.arm(yes)
	if !a.Direct {
		t.Error("the release has a panel")
	}
	if _, err := d.Confirm("retro", a.Key); err != nil || len(h.asked) != 1 || h.asked[0].Args["version"] != "0.4.0" {
		t.Errorf("%v %v", h.asked, err)
	}
	p, _ := d.Page("retro")
	for _, w := range []data.Who{{Actor: "agent", Proof: "page button"}, {Actor: "person"}, {}} {
		if _, err := p.Decide(w, []data.Answer{yes}); err == nil || len(h.asked) != 1 {
			t.Errorf("%+v decides", w)
		}
	}
}

// PG4: the page gets the refusal of the part that answers unchanged, as a verdict and as an error.
func TestRefusalPassesOn(t *testing.T) {
	for _, h := range []*hub{
		{answer: func(*msg.Request) (msg.Message, error) {
			return &msg.Verdict{Cause: "the gate changed", Expectation: "the gate as you saw it", Remedy: "read it again"}, nil
		}},
		{answer: func(*msg.Request) (msg.Message, error) {
			return nil, &msg.Refusal{Cause: "the gate changed", Expectation: "the gate as you saw it", Remedy: "read it again"}
		}},
	} {
		d := onRequests(t, h, Request{Decision: data.Decision{ID: "gate-3", Title: "Gate 3"}, Name: "gate/verdict"})
		a := d.arm(data.Answer{ID: "gate-3", Act: data.ActBless})
		got, err := d.Confirm("retro", a.Key)
		if err != nil || len(got.Refused) != 1 {
			t.Fatalf("%+v %v", got, err)
		}
		if r := got.Outcomes[0].Refusal; r.Cause != "the gate changed" || r.Expectation != "the gate as you saw it" || r.Remedy != "read it again" {
			t.Errorf("%+v", r)
		}
		if !strings.HasSuffix(d.log[0], "refused: the gate changed") {
			t.Errorf("%q", d.log)
		}
	}
}
