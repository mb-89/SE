package part

import (
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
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

// CK3.3 C-1: the clock part writes clock/minute on each workspace bus at once and again when the minute turns.
func TestClockPartWritesTheMinute(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 30, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	stop := Minutes(c)("/work/proj", busHub{b})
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

// CK3.3 C-2: the checks part starts the element only in an SE project (se.yaml at the top).
func TestChecksPartOnlyInAProject(t *testing.T) {
	var started []string
	start := Checker(func(top string) (sio.IO, bool) { return sio.IO{}, top == "/work/se-project" },
		func(top string, x sio.IO, h sio.Hub) func() { started = append(started, top); return func() {} })
	start("/work/foreign", nil)()
	start("/work/se-project", nil)()
	if len(started) != 1 || started[0] != "/work/se-project" {
		t.Errorf("started in %v; want only /work/se-project", started)
	}
}
