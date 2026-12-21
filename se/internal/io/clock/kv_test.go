package clock_test

import (
	"se/internal/testkit/fakehub"
	"testing"
	"time"

	"se/internal/hub"
	. "se/internal/io/clock"
	"se/internal/msg"
)

// K4 (HUB1.5): clock/minute is a key of the hub's value bucket like any value. The minute stays after the writer
// and its connection are gone, and another process reads it.
func TestMinuteOutlivesItsWriter(t *testing.T) {
	c := NewFake(time.Date(2026, 12, 14, 9, 12, 41, 0, time.UTC))
	m := hub.NewStatic(Real{})
	writer, err := hub.OpenStatic(m, c, "ws-clock", fakehub.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatal(err)
	}
	port, err := writer.Port("clock")
	if err != nil {
		t.Fatal(err)
	}
	w, err := Start(c, port)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	w.Stop()
	writer.Close()
	reader, err := hub.OpenStatic(m, c, "ws-clock", fakehub.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	work, err := reader.Port("work")
	if err != nil {
		t.Fatal(err)
	}
	v, err := work.Read(Name)
	if err != nil || !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("clock/minute after its writer closed: %+v %v; want the last minute, provided", v, err)
	}
	if got := v.Messages[0].(*msg.State).Values["minute"]; got != "2026-12-14T09:12Z" {
		t.Errorf("the minute read: %v, want 2026-12-14T09:12Z", got)
	}
}
