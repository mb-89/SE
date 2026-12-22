package clock

import (
	"time"

	"se/internal/msg"
)

// The pure core of clock/minute (CL1). It takes the time as an argument and reads no wall clock; a test parses this
// file and fails on any call that reads the clock or waits (TestCoreReadsNoWallClock).

// Name is the standard name the clock writes.
const Name = "clock/minute"

// Minute gives t in UTC, cut (not rounded) to the minute: "2026-12-14T09:12Z".
func Minute(t time.Time) string { return t.UTC().Format("2006-01-02T15:04Z") }

// Message gives the clock/minute message for t.
func Message(t time.Time) *msg.State {
	return &msg.State{
		Type: "state", V: 1,
		Kind:   "clock",
		Values: map[string]any{"minute": Minute(t)},
	}
}
