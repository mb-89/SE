package hub

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// reviver gives a Reviver on a machine of its own, where three hubs crashed just now, and what it did, each with the seconds since.
func reviver(t *testing.T, sessions map[string]time.Time) (r *Reviver, l *Local, run func() string) {
	t.Helper()
	l, c := localMachine(t)
	from := c.Now()
	var did []string
	note := func(what string) { did = append(did, what+" "+c.Now().Sub(from).Round(time.Second).String()) }
	r = &Reviver{Machine: l, Clock: steps{c, func() bool { return true }}, Removed: func() bool { return false },
		Away: func() func() { note("away"); return func() { note("back") } }, Yield: func() { note("yield") }, Starting: func() bool { return false },
		Start: func(env []string, alone bool) error {
			note(map[bool]string{false: "start", true: "tell"}[alone])
			if !slices.ContainsFunc(env, func(kv string) bool { return strings.HasPrefix(kv, WhyEnv+"="+crashed) }) {
				t.Errorf("a hub starts with %q; want one that hears why", env)
			}
			if alone {
				return nil
			}
			return l.Spawn()
		}}
	for range maxFaults {
		r.Env, _ = AgainEnv(r.Env, crashed, c.Now())
	}
	return r, l, func() string {
		stand, _ := json.Marshal(Left{Sessions: sessions})
		r.Run(stand)
		return strings.Join(did, ", ")
	}
}

// After three starts within a minute the next one comes when the first of them is a minute old.
func TestAHubThatCrashesAgainAndAgainComesBack(t *testing.T) {
	_, _, run := reviver(t, nil)
	if got := run(); got != "away 0s, back 1m0s, start 1m0s" {
		t.Error(got)
	}
	r, _, run := reviver(t, nil)
	start := r.Start
	r.Start = func(env []string, alone bool) error {
		if !slices.Contains(env, WhyEnv+"="+crashed+"; no call was checked for 1m0s") {
			t.Errorf("the next hub hears %q; want for how long no call was checked", env)
		}
		return start(env, alone)
	}
	run()
	r, _, run = reviver(t, nil)
	r.Env = nil
	if got := run(); got != "start 0s" {
		t.Errorf("the first crash: %s", got)
	}
}

// A start that fails, and a hub that dies before it stands, are tried again, and count for the three of a minute.
func TestAHubThatDoesNotStartIsTriedAgain(t *testing.T) {
	for _, dies := range []error{errors.New("exec format error"), nil} {
		r, _, run := reviver(t, nil)
		r.Env = nil
		from, start := r.Clock.Now(), r.Start
		var at []time.Duration
		r.Start = func(env []string, alone bool) error {
			if at = append(at, r.Clock.Now().Sub(from)); len(at) < 5 {
				return dies
			}
			return start(env, alone)
		}
		run()
		if len(at) != 5 || at[3]-at[0] < faultWindow || at[4] > 2*faultWindow+startWait {
			t.Errorf("a start that gives %v: the starts at %v; want five, three a minute at most", dies, at)
		}
	}
}

// Nobody needs a hub when no session is open, and none comes after SE was removed, also when a start is free.
func TestNoHubComesBackForNobody(t *testing.T) {
	_, l, _ := reviver(t, nil)
	now := l.Clock.Now()
	for name, s := range map[string]map[string]time.Time{"no session": {}, "an old one": {"s": now.Add(-SessionLimit)}} {
		if _, _, run := reviver(t, s); run() != "away 0s, back 0s" {
			t.Errorf("%s: a hub comes", name)
		}
	}
	r, _, run := reviver(t, nil)
	r.Env = nil
	for range maxFaults {
		r.Env, _ = AgainEnv(r.Env, crashed, now.Add(time.Second-faultWindow)) // free at the first look
	}
	r.Removed = func() bool { return true }
	if got := run(); got != "away 0s, back 2s" {
		t.Errorf("SE is removed: %s", got)
	}
}

// A hub that somebody else starts meanwhile gets the port of the door before it stands, and hears what was open. When it does not come, the
// wait goes on.
func TestAHubThatACommandStartedTakesOver(t *testing.T) {
	for _, comes := range []bool{true, false} {
		r, l, run := reviver(t, nil)
		looks := 0
		r.Starting = func() bool {
			if looks++; looks == 3 && comes {
				if err := l.Spawn(); err != nil {
					t.Fatal(err)
				}
			}
			return looks == 2 || looks == 3
		}
		want := "away 0s, back 2s, yield 2s, yield 3s, tell 4s"
		if !comes {
			want = "away 0s, back 2s, yield 2s, yield 3s, start 1m0s"
		}
		if got := run(); got != want {
			t.Errorf("it comes %v: %s; want %s", comes, got, want)
		}
	}
}

// A client that claims the start, and a hub that has its lock, are a hub that starts; the look itself holds nothing.
func TestAHubThatStartsIsSeen(t *testing.T) {
	l, _ := localMachine(t)
	if l.Starting() || l.Starting() {
		t.Error("nobody starts a hub, and one is seen")
	}
	if ok, err := l.Claim(); !ok || err != nil || !l.Starting() {
		t.Errorf("a claim: %v %v, and no hub is seen", ok, err)
	}
	l.Release()
	l.Silent = true // it takes the lock and then stands never
	if err := l.Spawn(); err != nil || waitFor(l.Starting) != nil {
		t.Errorf("a hub with the lock is not seen: %v", err)
	}
}

// A clock that was set back makes the wait no longer.
func TestAClockThatWasSetBackHoldsNoHub(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	var env []string
	for range maxFaults {
		env, _ = AgainEnv(env, crashed, now.Add(time.Hour))
	}
	if _, may := AgainEnv(env, crashed, now); !may {
		t.Error("the starts of an hour ahead count")
	}
}

// The finding of a hub that comes after a crash has the last words of the one before, or says that there are none.
func TestTheNextHubSaysWhyTheLastOneEnded(t *testing.T) {
	const words = "panic: planted at se/internal/hub/x.go:1"
	for _, c := range []struct{ why, words, want string }{
		{"", "", ""},
		{crashed, words, "it crashed (" + words + "); its values are derived again"},
		{"", words, "it crashed (" + words + ")"}, // a command started this one
		{"none ran while a session was open", words, "it crashed (" + words + "); none ran while a session was open"},
		{"a part of the hub is stuck: doc/get", "", "a part of the hub is stuck: doc/get"},
	} {
		if got := (Doors{}).noted(c.why, c.words); got != c.want {
			t.Errorf("%q, %q: %q; want %q", c.why, c.words, got, c.want)
		}
	}
	if got := (Doors{}).noted(crashed, ""); !strings.Contains(got, "left no word") || !strings.HasSuffix(got, "; its values are derived again") {
		t.Errorf("no words: %q", got)
	}
}
