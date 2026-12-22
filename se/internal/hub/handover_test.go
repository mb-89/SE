package hub

import (
	"errors"
	"slices"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/msg"
)

// The values of a workspace come over to the daemon that takes the place of the old one, and a reader with the same
// contracts finds them written. Contracts that changed still reset them (HUB1.5 V6).
func TestValuesComeOver(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	old, next := machine{m: NewFake(c), c: c}, machine{m: NewFake(c), c: c}
	b := openOn(t, old, "a", embedded(t))
	if err := portOf(t, b, "clock").Write(clock.Name, clock.Message(c.Now())); err != nil {
		t.Fatal(err)
	}
	if err := portOf(t, b, "checks").Write(findingsSet, found("a.md", 1, "error")); err != nil {
		t.Fatal(err)
	}
	kept, err := bucketOf(t, b).All()
	if err != nil {
		t.Fatal(err)
	}
	probe := openOn(t, next, "a", embedded(t)) // gives the bucket of the new hub, seeded with defaults
	if err := putAll(bucketOf(t, probe), kept); err != nil {
		t.Fatal(err)
	}
	again := openOn(t, next, "a", embedded(t))
	if v, err := portOf(t, again, "checks").Read(clock.Name); err != nil || !v.Provided {
		t.Errorf("clock/minute in the new hub: %+v %v; want the value of the old one", v, err)
	}
	if v, err := portOf(t, again, "checks").Read(findingsSet); err != nil || len(v.Messages) != 1 {
		t.Errorf("%s in the new hub: %+v %v; want the one finding", findingsSet, v, err)
	}
	other := openOn(t, next, "a", otherDefaults(t))
	if v, err := portOf(t, other, "checks").Read(clock.Name); err != nil || v.Provided {
		t.Errorf("with other contracts: %+v %v; want the default", v, err)
	}
}

// The hub starts again by itself at most three times within a minute: a fault at every start ends the tries.
func TestTheHubStartsAgainThreeTimesAMinute(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	env := []string{"HOME=/h", WhyEnv + "=an old reason"}
	for i := range maxFaults {
		var ok bool
		if env, ok = AgainEnv(env, "it crashed", now.Add(time.Duration(i)*time.Second)); !ok {
			t.Fatalf("start %d refused; want three", i+1)
		}
	}
	if !slices.Contains(env, "HOME=/h") || !slices.Contains(env, WhyEnv+"=it crashed") || len(env) != 3 {
		t.Errorf("the environment is %v; want the old one, one reason and the times", env)
	}
	if _, ok := AgainEnv(env, "it crashed", now.Add(10*time.Second)); ok {
		t.Error("a fourth start within a minute; want none")
	}
	if _, ok := AgainEnv(env, "it crashed", now.Add(2*time.Minute)); !ok {
		t.Error("no start after a quiet minute")
	}
}

// A stuck part of the daemon asks for a new daemon; a stuck part of the module host ends that process only. Both
// are critical findings, and a panic that cost one ask is a warning.
func TestAStuckPartIsEnded(t *testing.T) {
	r := newMachineRig(t)
	var ended []string
	r.ph.endHost = func(ws, name string) bool {
		if name == "doc/get" {
			ended = append(ended, name)
			return true
		}
		return false
	}
	r.ph.again = make(chan stuck, 1)
	r.findings(t, "/w/a")
	ws := Workspace("/w/a")
	r.ph.fault(ws)(Fault{Name: "doc/get", Stuck: true, Cause: "late"})
	if len(ended) != 1 || len(r.ph.again) != 0 {
		t.Errorf("a stuck part of the module host: ended %v, a new daemon %v; want its process ended", ended, len(r.ph.again) > 0)
	}
	r.ph.fault(ws)(Fault{Name: "guard/check", Stuck: true, Cause: "late"})
	select {
	case s := <-r.ph.again:
		if s.workspace != ws {
			t.Errorf("stuck in %q; want %q", s.workspace, ws)
		}
	default:
		t.Error("a stuck guard asks for no new daemon")
	}
	r.ph.fault(ws)(Fault{Name: "vc/read", Cause: "panic: planted"})
	var got []string
	for _, f := range r.ph.machine.list {
		got = append(got, f.ID+" "+f.Severity)
	}
	slices.Sort(got)
	want := []string{"hub.part.panic@vc/read warning", "hub.part.stuck@doc/get critical", "hub.part.stuck@guard/check critical"}
	if !slices.Equal(got, want) {
		t.Errorf("findings %v; want %v", got, want)
	}
}

// Only a new build and a stuck part hand over to another daemon.
func TestWhoHandsOver(t *testing.T) {
	for _, err := range []error{ErrReplaced, ErrStuck} {
		if !HandsOver(err) {
			t.Errorf("%v: no handover", err)
		}
	}
	for _, err := range []error{nil, errors.New("x"), error(&msg.Refusal{})} {
		if HandsOver(err) {
			t.Errorf("%v: a handover", err)
		}
	}
}
