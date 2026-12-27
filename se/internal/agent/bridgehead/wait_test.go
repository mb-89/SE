package bridgehead

import (
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/localdoor"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// asks is a hub whose guard/check gives what answer gives.
type asks struct {
	sio.HubPort
	answer func() ([]msg.Message, error)
}

func (a asks) Port(string) (sio.HubPort, error)                { return a, nil }
func (a asks) Close()                                          {}
func (a asks) Call(string, msg.Message) ([]msg.Message, error) { return a.answer() }
func (a asks) place(string) (Place, bool)                      { return Place{Hub: a, Files: barWorld()}, true }
func (a asks) bridge(c interface {
	After(time.Duration) <-chan time.Time
}) Bridge {
	return Bridge{Clock: c, At: a.place}
}

// denied fails t unless the answer refuses the call with the cause, and names a remedy.
func denied(t *testing.T, what string, b []byte, cause string) {
	t.Helper()
	if s := string(b); !strings.Contains(s, `"permissionDecision":"deny"`) || !strings.Contains(s, cause) || !strings.Contains(s, "again") && !strings.Contains(s, "several calls") {
		t.Errorf("%s: %s; want a refusal that says %q and what to do", what, s, cause)
	}
}

// The person on #3030: "No timeout". A verdict that comes long after the two seconds of before still counts: the call waits for it.
func TestACallWaitsForItsVerdict(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	asked, ready := make(chan struct{}), make(chan struct{})
	b := asks{answer: func() ([]msg.Message, error) {
		close(asked)
		<-ready
		return []msg.Message{&msg.Verdict{Guard: "git.force-push", Cause: "a force push", Expectation: "none", Remedy: "send it again without it"}}, nil
	}}.bridge(c)
	got := make(chan []byte, 1)
	go func() { got <- b.Route("claude", pre("Bash", map[string]any{"command": "git push -f"}), noHeader) }()
	<-asked
	c.Advance(59 * time.Second)
	select {
	case a := <-got:
		t.Errorf("an answer before the verdict: %s", a)
	default:
	}
	close(ready)
	denied(t, "a verdict after 59 s", <-got, "a force push")
}

// A check that began and does not come back refuses the call, also when the route itself hangs in it; a new start of the hub heals it.
// SE that is broken before the check lets the call pass (TestSentinelDownPassesAndSaysSo, TestAHookAlwaysGetsAnAnswer).
func TestACheckThatHangsRefusesTheCall(t *testing.T) {
	tool := pre("Bash", map[string]any{"command": "git push -f"})
	silent := asks{answer: func() ([]msg.Message, error) {
		return nil, sio.Silent{Err: msg.Refuse(errid.HubUnanswered, "the responder of guard/check did not answer", "e", "r")}
	}}.bridge(nil)
	denied(t, "no answer of the sentinel", silent.Route("claude", tool, noHeader), "hangs")

	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	asked, never := make(chan struct{}), make(chan struct{})
	defer close(never)
	b := asks{answer: func() ([]msg.Message, error) { close(asked); <-never; return nil, nil }}.bridge(c)
	got := make(chan []byte, 1)
	go func() { got <- b.Route("claude", tool, noHeader) }()
	<-asked
	c.Advance(checkWait + time.Second)
	denied(t, "a route that hangs in the check", <-got, "hangs")

	// The project works, and the look at a folder that the line names hangs, before the sentinel hears of the call.
	c = clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	looks := make(chan struct{})
	b = asks{}.bridge(c)
	b.Holder = func() func(string) (sio.Holder, bool) {
		return func(string) (sio.Holder, bool) { close(looks); <-never; return sio.Holder{}, false }
	}
	go func() {
		got <- b.Route("claude", pre("Bash", map[string]any{"command": "git push -f; touch /far/f"}), noHeader)
	}()
	<-looks
	c.Advance(checkWait + time.Second)
	denied(t, "a look that hangs before the check", <-got, "hangs")
}

// A daemon that goes answers the call in hand before it closes the door: with its verdict when that comes in a moment, else with a
// refusal. A broken connection would let the call pass.
func TestADaemonThatGoesCutsNoCall(t *testing.T) {
	for _, comes := range []bool{true, false} {
		c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		asked, ready, leaving := make(chan struct{}), make(chan struct{}), make(chan struct{})
		b := asks{answer: func() ([]msg.Message, error) {
			close(asked)
			<-ready
			return []msg.Message{&msg.Verdict{Guard: "g", Cause: "the verdict", Remedy: "send it again"}}, nil
		}}.bridge(ticking{c})
		b.Leaving = leaving
		got := make(chan []byte, 1)
		go func() { got <- b.Route("claude", pre("Bash", map[string]any{"command": "git push -f"}), noHeader) }()
		<-asked
		close(leaving)
		want := "place for a new start"
		if comes {
			want = "the verdict"
			close(ready)
		} else {
			defer close(ready)
		}
		denied(t, want, <-got, want)
	}
}

// ticking is a fake clock whose short waits end by themselves, a moment later.
type ticking struct{ *clock.Fake }

func (k ticking) After(d time.Duration) <-chan time.Time {
	if d > leaveGrace {
		return k.Fake.After(d)
	}
	return clock.Real{}.After(50 * time.Millisecond)
}

// No length of a call gets it past the rules: one that the hub does not carry is refused.
func TestACallTooLongForTheHubIsRefused(t *testing.T) {
	h, b := static(t, 2*time.Second)
	p, err := b.Port("process")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Answer("guard/check", func(msg.Message) ([]msg.Message, error) { return []msg.Message{allow()}, nil }); err != nil {
		t.Fatal(err)
	}
	place := func(string) (Place, bool) { return Place{Hub: h, Files: barWorld()}, true }
	for n, long := range map[int]bool{1 << 20: false, 9 << 20: true} {
		got := Bridge{At: place}.Route("claude", pre("Bash", map[string]any{"command": "echo " + strings.Repeat("x", n)}), noHeader)
		if long {
			denied(t, "9 MB", got, "too long")
		} else if string(got) != "{}" {
			t.Errorf("1 MB: %.300s; want a pass", got)
		}
	}
}

// Each wait is longer than the one inside it, so the call always gets an answer that says what happened: the harness, which lets the
// call pass in silence, waits longest.
func TestTheWaitsOfACallAreInOrder(t *testing.T) {
	names, err := fakehub.Contracts(t).Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	check := names[GuardName].Wait
	if check < time.Minute || check <= hub.PartWait || checkWait <= check || localdoor.Wait("PreToolUse") <= 2*checkWait {
		t.Errorf("the check %s, the hook %s, the harness %s; want each longer than the one before, and a minute at least", check, checkWait, localdoor.Wait("PreToolUse"))
	}
}

// A tool call waits for a project that still opens; a project that does not open, and a folder of no SE project, hold it no longer
// than that.
func TestACallWaitsForAProjectThatOpens(t *testing.T) {
	for _, c := range []struct {
		slow, asked int
		want        string
	}{{20, 21, "deny"}, {1 << 20, 1 + checkTries, "not checked"}} {
		n := 0
		b := Bridge{At: func(string) (Place, bool) {
			p := Place{Files: barWorld()}
			if n++; n > c.slow {
				p.Hub = asks{answer: func() ([]msg.Message, error) { return []msg.Message{&msg.Verdict{Guard: "g", Cause: "c"}}, nil }}
			}
			return p, true
		}}
		if got := string(b.Route("claude", pre("Bash", map[string]any{"command": "ls"}), noHeader)); n != c.asked || !strings.Contains(got, c.want) {
			t.Errorf("open at ask %d: %d asks, %s; want %d and %q", c.slow+1, n, got, c.asked, c.want)
		}
	}
	n := 0
	shut := Bridge{Shut: new(sync.Map), At: func(string) (Place, bool) { n++; return Place{Files: barWorld()}, true }}
	for range 3 { // one call waits for the whole time, and the next ones say at once that nobody checked them: somebody must repair it
		if got := string(shut.Route("claude", pre("Bash", map[string]any{"command": "ls"}), noHeader)); !strings.Contains(got, "not checked") {
			t.Errorf("a project that never opens: %s", got)
		}
	}
	if n != 1+checkTries+2 {
		t.Errorf("a project that never opens: %d asks for three calls; want %d", n, 1+checkTries+2)
	}
	n = 0
	late := Bridge{At: func(string) (Place, bool) { n++; return Place{Late: true}, false }}
	if got := string(late.Route("claude", pre("Bash", map[string]any{"command": "ls"}), noHeader)); n != 1+lateTries || !strings.Contains(got, "not checked") || !strings.Contains(got, "Git did not say") {
		t.Errorf("a folder that Git does not know in time: %d asks, %s", n, got)
	}
	n = 0
	foreign := Bridge{At: func(string) (Place, bool) { n++; return Place{}, true }}
	if got := string(foreign.Route("claude", pre("Bash", map[string]any{"command": "ls"}), noHeader)); n != 1 || got != "{}" {
		t.Errorf("a folder of no SE project: %d asks, %s; want 1 and a pass", n, got)
	}
}
