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
		Away: func() func() { note("away"); return func() { note("back") } },
		Start: func(env []string, alone bool) error {
			note(map[bool]string{false: "start", true: "tell"}[alone])
			return nil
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

// After three starts within a minute the next one comes when the first of them is a minute old, and each hook has an answer until then.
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

// A start that fails is tried again, and counts for the three of a minute.
func TestAHubThatDoesNotStartIsTriedAgain(t *testing.T) {
	r, _, run := reviver(t, nil)
	r.Env = nil
	start, n := r.Start, 0
	r.Start = func(env []string, alone bool) error {
		_ = start(env, alone)
		if n++; n < 5 {
			return errors.New("exec format error")
		}
		return nil
	}
	if got := run(); strings.Count(got, "start") != 5 || strings.Count(got, "start 0s")+strings.Count(got, "start 1s")+strings.Count(got, "start 2s") != 3 {
		t.Error(got)
	}
}

// Nobody needs a hub when no session is open, and none comes after SE was removed.
func TestNoHubComesBackForNobody(t *testing.T) {
	_, l, _ := reviver(t, nil)
	now := l.Clock.Now()
	for name, s := range map[string]map[string]time.Time{"no session": {}, "an old one": {"s": now.Add(-SessionLimit)}} {
		if _, _, run := reviver(t, s); run() != "away 0s, back 0s" {
			t.Errorf("%s: a hub comes", name)
		}
	}
	r, _, run := reviver(t, nil)
	r.Removed = func() bool { return true }
	if got := run(); got != "away 0s, back 2s" {
		t.Errorf("SE is removed: %s", got)
	}
}

// A hub that a command started meanwhile gets the port of the door, and hears what was open.
func TestAHubThatACommandStartedTakesOver(t *testing.T) {
	_, l, run := reviver(t, nil)
	if err := l.Spawn(); err != nil {
		t.Fatal(err)
	}
	if got := run(); got != "away 0s, back 1s, tell 1s" {
		t.Error(got)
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
