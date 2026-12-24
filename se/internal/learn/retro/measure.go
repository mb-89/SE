// Package retro is the retro and the overhaul: it reads what the sessions left, measures it, writes the report, and takes the answers of the
// person (LN2, F22). The bench, the notes part of the module and the register of risks are here too, for they share its doors.
package retro

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// The names the measure reads and calls.
const (
	LogReadName  = "log/read"
	SessionsName = "session/events"
)

// The steps are measured from SE's own log (LN2.1, F22.a, DEC-10e): how long each step took, which SE commands it ran and how many tokens it
// used. AB2.4 reads the transcript once and writes each step's tokens into the log; this measure never opens a transcript.

// StepMeasure is the measure of one step of one session. Duration is the sum of its runs. Tokens is -1 when no
// line of the step carries tokens: unknown, never 0.
type StepMeasure struct {
	Session    string
	Step       string
	Start, End time.Time
	Duration   time.Duration
	Commands   []string
	Tokens     int
	Runs       int
}

// Measure gives the measures of one session's log lines, one per step, in the order the steps first ran (M1).
// A step runs from its first line to the first line of another step, or to the session's last line; a step that
// comes back adds a run (M2). Lines with tokens are cost lines: they add tokens (M4), not time. A line whose time
// is not a time is left out.
func Measure(lines []*msg.Log) []StepMeasure {
	at := func(l *msg.Log) time.Time {
		t, _ := time.Parse(time.RFC3339Nano, l.At) // else the zero time
		return t.UTC()
	}
	lines = slices.DeleteFunc(slices.Clone(lines), func(l *msg.Log) bool { return l == nil || at(l).IsZero() })
	slices.SortStableFunc(lines, func(a, b *msg.Log) int { return at(a).Compare(at(b)) })
	var out []StepMeasure
	find := func(step string) int {
		return slices.IndexFunc(out, func(m StepMeasure) bool { return m.Step == step })
	}
	now, last := -1, time.Time{} // the step that runs, and the time of the last line
	for _, l := range lines {
		if l.Tokens != nil || l.Step == "" {
			continue
		}
		i := find(l.Step)
		if i < 0 {
			i, out = len(out), append(out, StepMeasure{Session: lines[0].Session, Step: l.Step, Start: at(l), End: at(l), Tokens: -1})
		}
		if now >= 0 {
			out[now].Duration += at(l).Sub(last)
			out[now].End = at(l)
		}
		if i != now {
			out[i].Runs, out[i].End = out[i].Runs+1, at(l)
		}
		now, last = i, at(l)
	}
	for _, l := range lines {
		i := find(l.Step)
		switch {
		case i < 0:
		case l.Tokens != nil:
			out[i].Tokens = max(out[i].Tokens, 0) + *l.Tokens
		case l.Kind == "operation" && (strings.HasPrefix(l.Text, "se ") || strings.HasPrefix(l.Text, "/se:")):
			out[i].Commands = append(out[i].Commands, l.Text) // M3
		}
	}
	return out
}

// Session asks log/read for the log of session and measures it (M5).
func Session(port sio.HubPort, session string) ([]StepMeasure, error) {
	a, err := port.Call(LogReadName, &msg.Request{Kind: LogReadName, Actor: "agent",
		Args: map[string]any{"session": session}})
	if err != nil {
		return nil, err
	}
	var lines []*msg.Log
	for _, m := range a {
		if l, ok := m.(*msg.Log); ok {
			lines = append(lines, l)
		}
	}
	return Measure(lines), nil
}

// Sessions measures each session of session/events that has ended, in the order of the session ids, and keeps
// the sessions whose log runs at since or later (M5). A session that has not ended is not read. The time comes
// from the log: the hub stamps a set value anew at each write, so a member's stamp is no end time.
func Sessions(port sio.HubPort, since time.Time) ([]StepMeasure, error) {
	v, err := port.Read(SessionsName)
	if err != nil {
		return nil, err
	}
	ended := map[string]bool{}
	for _, m := range v.Messages {
		if s, ok := m.(*msg.Session); ok && s.Event == "end" {
			ended[s.Session] = true
		}
	}
	var out []StepMeasure
	for _, s := range slices.Sorted(maps.Keys(ended)) {
		ms, err := Session(port, s)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(ms, func(m StepMeasure) bool { return !m.End.Before(since) }) {
			out = append(out, ms...)
		}
	}
	return out, nil
}

// MostTime names the step with the most time across ms, with its share (C31 use 1): "most time: 3.2 (62 %)".
func MostTime(ms []StepMeasure) string {
	per := map[string]time.Duration{}
	var all time.Duration
	for _, m := range ms {
		per[m.Step] += m.Duration
		all += m.Duration
	}
	if all <= 0 {
		return "most time: no step measured"
	}
	top := slices.MaxFunc(slices.Sorted(maps.Keys(per)), func(a, b string) int { return int(per[a] - per[b]) })
	return fmt.Sprintf("most time: %s (%d %%)", top, per[top]*100/all)
}
