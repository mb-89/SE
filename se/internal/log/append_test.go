package log

import (
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/logfile"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// at is the time the element's fake clock starts at.
var at = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

// served gives the Log element on a fake hub as the instance log, with a fake store and its own fake clock (the
// fake hub's clock moves with each call).
func served(t *testing.T) (*fakehub.Hub, *logfile.Fake, *clock.Fake) {
	t.Helper()
	h := fakehub.New(t, "log")
	store := logfile.NewFake(Head)
	c := clock.NewFake(at)
	stop, err := New(store, c).Serve(h.Port())
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h, store, c
}

func example(t *testing.T) *msg.Log { return kit.Load(t, "log/an-operation.yaml")[0].(*msg.Log) }

func lines(file string) []string { return strings.Split(strings.TrimSuffix(file, "\n"), "\n") }

// L1, contract test 1: log/append answers example "an operation"; the answer meets guarantee and the example; the
// element makes no call.
func TestContractAnswersAnOperation(t *testing.T) {
	h, store, _ := served(t)
	a, err := h.Ask(Name, example(t))
	if err != nil || len(a) != 1 {
		t.Fatalf("Ask: %v %v", a, err)
	}
	kit.Sends(t, a[0], "answer/a-log-line-appended.yaml")
	if ans := a[0].(*msg.Answer); ans.Text != "" || ans.NeedsPerson {
		t.Errorf("the answer of the example: %+v; want text \"\" and needs_person false", ans)
	}
	if ls := lines(store.File("s-41")); len(ls) != 2 || ls[0] != Head ||
		!strings.Contains(ls[1], "\toperation\tcfg set finding.no-example warn\t") {
		t.Errorf("the session's file: %q", ls)
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("the element made calls: %+v", m)
	}
	h.Done()
}

// L2, contract test 2: the first example's ask with v: 2 is refused with Q5, by the hub's strict read and by the
// element's own bytes entry point; nothing is written.
func TestContractRefusesNewer(t *testing.T) {
	store := logfile.NewFake(Head)
	l := New(store, clock.NewFake(at))
	newer := kit.Newer(t, "log/an-operation.yaml")
	_, err := l.AppendRaw(newer)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Remedy, "update se") {
		t.Errorf("the remedy: %q", r.Remedy)
	}
	e := example(t)
	e.V = 2
	_, err = l.Append(e)
	kit.Refused(t, err)
	if f := store.File("s-41"); f != "" {
		t.Errorf("a newer ask was written: %q", f)
	}
}

// L3, the card: lines in order with the clock's times. Three callers, the clock moving.
func TestLinesInOrderWithClockTimes(t *testing.T) {
	h, store, c := served(t)
	callers := []string{"settings", "process", "agent"}
	for i, text := range []string{"first", "second", "third"} {
		e := example(t)
		e.Text = text
		if i > 0 {
			e.Step, e.Tokens = "", nil
		}
		if _, err := h.Ask(Name, e); err != nil {
			t.Fatalf("%s: %v", callers[i], err)
		}
		c.Advance(1500 * time.Millisecond)
	}
	got := lines(store.File("s-41"))
	want := []string{
		Head,
		"2026-12-14T09:00:00.000Z\ts-41\t" + "SRC" + "\toperation\tfirst\tstep=6.3\ttokens=1200",
		"2026-12-14T09:00:01.500Z\ts-41\tSRC\toperation\tsecond",
		"2026-12-14T09:00:03.000Z\ts-41\tSRC\toperation\tthird",
	}
	if len(got) != len(want) {
		t.Fatalf("the file:\n%s", strings.Join(got, "\n"))
	}
	for i := range want {
		f := strings.Split(got[i], "\t")
		if i > 0 && len(f) > 2 {
			if f[2] == "" || f[2] == "-" {
				t.Errorf("line %d has no source: %q", i, got[i])
			}
			f[2] = "SRC"
		}
		if g := strings.Join(f, "\t"); g != want[i] {
			t.Errorf("line %d:\n%q\nwant\n%q", i, g, want[i])
		}
	}
}

// L4: one file per session; each starts with the format line.
func TestOneFilePerSession(t *testing.T) {
	h, store, _ := served(t)
	for _, s := range []string{"s-41", "s-42", "s-41"} {
		e := example(t)
		e.Session = s
		if _, err := h.Ask(Name, e); err != nil {
			t.Fatal(err)
		}
	}
	if a, b := lines(store.File("s-41")), lines(store.File("s-42")); len(a) != 3 || len(b) != 2 || a[0] != Head ||
		b[0] != Head || !strings.Contains(b[1], "\ts-42\t") {
		t.Errorf("s-41: %q\ns-42: %q", a, b)
	}
}

// L5: a tab or a line break in a field stays in one line, as its escape.
func TestEscapes(t *testing.T) {
	h, store, _ := served(t)
	e := example(t)
	e.Text, e.Step, e.Tokens = "a\tb\nc\rd", "", nil
	if _, err := h.Ask(Name, e); err != nil {
		t.Fatal(err)
	}
	ls := lines(store.File("s-41"))
	if len(ls) != 2 || !strings.HasSuffix(ls[1], "\toperation\t"+`a\tb\nc\rd`) {
		t.Errorf("the file: %q", ls)
	}
}

// L6: a line not written is never silent. The ask is refused with Q5; the next line of the session comes after a
// gap line with the time of the first loss, and the answer warns.
func TestLostLineGivesGapAndWarning(t *testing.T) {
	h, store, c := served(t)
	ask := func(text string) ([]msg.Message, error) {
		e := example(t)
		e.Text, e.Step, e.Tokens = text, "", nil
		return h.Ask(Name, e)
	}
	if _, err := ask("one"); err != nil {
		t.Fatal(err)
	}
	store.Fail(errors.New("disk full"))
	c.Advance(time.Second)
	_, err := ask("lost one")
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "disk full") {
		t.Errorf("the cause: %q", r.Cause)
	}
	c.Advance(time.Second)
	_, err = ask("lost two")
	kit.Refused(t, err)
	store.Fail(nil)
	c.Advance(time.Second)
	a, err := ask("three")
	if err != nil || len(a) != 1 {
		t.Fatalf("after the store heals: %v %v", a, err)
	}
	warn := a[0].(*msg.Answer).Text
	if !strings.Contains(warn, "2 log lines") || !strings.Contains(warn, "2026-12-14T09:00:01.000Z") {
		t.Errorf("the warning: %q; want the count and the time of the first loss", warn)
	}
	ls := lines(store.File("s-41"))
	if len(ls) != 4 || !strings.HasPrefix(ls[2], "2026-12-14T09:00:03.000Z\ts-41\tlog\tgap\t") ||
		!strings.Contains(ls[2], "2026-12-14T09:00:01.000Z") || !strings.HasSuffix(ls[3], "\tthree") {
		t.Errorf("the file:\n%s", strings.Join(ls, "\n"))
	}
	a, _ = ask("four")
	if len(a) != 1 || a[0].(*msg.Answer).Text != "" {
		t.Errorf("the gap is reported twice: %+v", a)
	}
}

// L7: a session name that is no file name is refused with Q5; nothing is written.
func TestBadSessionRefused(t *testing.T) {
	store := logfile.NewFake(Head)
	l := New(store, clock.NewFake(at))
	for _, s := range []string{"../x", "a/b", `a\b`, "..", "."} {
		e := example(t)
		e.Session = s
		_, err := l.Append(e)
		kit.Refused(t, err)
		if f := store.File(s); f != "" {
			t.Errorf("session %q was written: %q", s, f)
		}
	}
}

// Another type on the element's entry point is refused with Q5.
func TestWrongTypeRefused(t *testing.T) {
	l := New(logfile.NewFake(Head), clock.NewFake(at))
	_, err := l.Append(kit.Load(t, "answer/a-log-line-appended.yaml")[0])
	kit.Refused(t, err)
}
