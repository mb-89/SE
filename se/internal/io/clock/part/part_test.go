package part

import (
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/module/modname"
	"se/internal/msg"
	"se/internal/testkit/hubkit"
)

// busHub is a workspace's hub on the bus b.
type busHub struct{ b *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h busHub) Close()                             {}

// minuteOf reads clock/minute on the bus b as the checks read it; "" while nothing was written.
func minuteOf(t *testing.T, b *hub.Bus) string {
	t.Helper()
	p, err := b.Port("checks")
	if err != nil {
		t.Fatal(err)
	}
	v, err := p.Read(clock.Name)
	if err != nil || !v.Provided || len(v.Messages) != 1 {
		return ""
	}
	m, _ := v.Messages[0].(*msg.State).Values["minute"].(string)
	return m
}

// CK3.3 C-1, MOD1.16.a: the clock module's part writes clock/minute on each workspace bus at once and again when the minute turns. T2 of
// MOD1.9.2: the same through the module host's subjects.
func TestClockPartWritesTheMinute(t *testing.T) {
	t.Run("in the daemon", func(t *testing.T) { clockPartWritesTheMinute(t, false) })
	t.Run("in the module host", func(t *testing.T) { clockPartWritesTheMinute(t, true) })
}

// viaHost gives the hub of the bus b as the part sees it: directly, or through the module host's subjects.
func viaHost(t *testing.T, b *hub.Bus, forwarded bool) sio.Hub {
	t.Helper()
	if !forwarded {
		return busHub{b}
	}
	hb, stop, err := hubkit.Machine(t, clock.NewFake(time.Date(2026, 12, 17, 9, 0, 30, 0, time.UTC))).Forwarded("/work/proj", busHub{b}, modname.Clock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return hb
}

func clockPartWritesTheMinute(t *testing.T, forwarded bool) {
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 30, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	stop := Minutes(c)("/work/proj", viaHost(t, b, forwarded))
	t.Cleanup(stop)
	if got := minuteOf(t, b); got != "2026-12-17T09:00Z" {
		t.Fatalf("at the start: clock/minute %q; want 2026-12-17T09:00Z", got)
	}
	p, err := b.Port("checks")
	if err != nil {
		t.Fatal(err)
	}
	turned := make(chan string, 4)
	unwatch, err := p.Watch(clock.Name, func(v sio.Value) {
		m, _ := v.Messages[0].(*msg.State).Values["minute"].(string)
		turned <- m
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unwatch)
	// The writer sets its wait in its own goroutine; a move of the clock before that is missed, so the test moves it
	// a minute at a time until a later minute arrives (each wait is a hang guard only).
	for range 20 {
		c.Advance(time.Minute)
		select {
		case got := <-turned:
			if got <= "2026-12-17T09:00Z" {
				t.Errorf("after the turn of the minute: clock/minute %q; want a later minute", got)
			}
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
	t.Error("no clock/minute after the turn of the minute")
}

// MOD1.16.a: Run, the entry point that the module host calls, starts the minutes in each workspace.
func TestClockRunStartsTheMinutes(t *testing.T) {
	var starts []func(string, sio.Hub) func()
	stop, err := Run(module.Host{Each: func(start func(string, sio.Hub) func()) { starts = append(starts, start) }})
	if err != nil || len(starts) != 1 {
		t.Fatalf("Run: %d starters, %v; want one", len(starts), err)
	}
	t.Cleanup(stop)
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 30, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	t.Cleanup(starts[0]("/work/proj", busHub{b}))
	if minuteOf(t, b) == "" {
		t.Error("no clock/minute at the start")
	}
}
