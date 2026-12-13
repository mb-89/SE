package clock

import (
	"fmt"
	"regexp"
	"time"

	"se/internal/msg"
)

// The pure core of clock/minute (CL1). It takes the time as an argument and reads no wall clock; a test parses this
// file and fails on any call that reads the clock or waits (TestCoreReadsNoWallClock).

// Name is the standard name the clock writes.
const Name = "clock/minute"

// minuteForm is the form of the minute: the invariant of clock/minute in contracts.cue.
var minuteForm = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}Z$`)

// Minute gives t in UTC, cut (not rounded) to the minute: "2026-12-14T09:12Z".
func Minute(t time.Time) string { return t.UTC().Format("2006-01-02T15:04Z") }

// Message gives the clock/minute message for t.
func Message(t time.Time) *msg.State {
	return &msg.State{
		Stamp:  msg.Stamp{Type: "state", V: 1},
		Kind:   "clock",
		Values: map[string]any{"minute": Minute(t)},
	}
}

// Check is the invariant of clock/minute: a valid state of kind clock whose values.minute has the form of Minute.
func Check(m msg.Message) error {
	s, ok := m.(*msg.State)
	if !ok {
		return fmt.Errorf("clock/minute holds a state, not a %T", m)
	}
	if err := s.Check(); err != nil {
		return err
	}
	if s.Kind != "clock" {
		return fmt.Errorf("clock/minute holds kind clock, not %q", s.Kind)
	}
	minute, ok := s.Values["minute"].(string)
	if !ok || !minuteForm.MatchString(minute) {
		return fmt.Errorf("clock/minute holds values.minute as YYYY-MM-DDTHH:MMZ, not %v", s.Values["minute"])
	}
	return nil
}
