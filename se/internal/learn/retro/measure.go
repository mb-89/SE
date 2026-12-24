// Package retro measures the steps of the agent sessions from SE's own log (LN2.1, F22.a, DEC-10e): how long each
// step took, which SE commands it ran and how many tokens it used. The log is the only source: AB2.4 reads the
// transcript once and writes each step's tokens into the log; this package never opens a transcript.
package retro

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	sio "se/internal/io/port"
	"se/internal/msg"
)

// The names the measure reads and calls.
const (
	LogReadName  = "log/read"
	SessionsName = "session/events"
)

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
	type timed struct {
		at time.Time
		*msg.Log
	}
	var ts []timed
	for _, l := range lines {
		if l == nil {
			continue
		}
		if at, err := time.Parse(time.RFC3339Nano, l.At); err == nil {
			ts = append(ts, timed{at.UTC(), l})
		}
	}
	slices.SortStableFunc(ts, func(a, b timed) int { return a.at.Compare(b.at) })

	out := []StepMeasure{}
	index := map[string]int{} // step -> its place in out
	var step string           // the one that runs, since from
	var from, last time.Time
	stop := func(at time.Time) {
		if step != "" {
			m := &out[index[step]]
			m.End, m.Duration, m.Runs = at, m.Duration+at.Sub(from), m.Runs+1
		}
	}
	for _, t := range ts {
		if t.Tokens != nil || t.Step == "" {
			continue
		}
		if last = t.at; t.Step == step {
			continue
		}
		stop(t.at)
		if _, ok := index[t.Step]; !ok {
			index[t.Step] = len(out)
			out = append(out, StepMeasure{Session: ts[0].Session, Step: t.Step, Start: t.at, Tokens: -1})
		}
		step, from = t.Step, t.at
	}
	stop(last)
	for _, t := range ts {
		i, ok := index[t.Step]
		switch {
		case !ok:
		case t.Tokens != nil:
			out[i].Tokens = max(out[i].Tokens, 0) + *t.Tokens
		case t.Kind == "operation" && (strings.HasPrefix(t.Text, "se ") || strings.HasPrefix(t.Text, "/se:")):
			out[i].Commands = append(out[i].Commands, t.Text) // M3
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
	for _, m := range ms {
		per[m.Step] += m.Duration
	}
	all := sum(ms, func(m StepMeasure) time.Duration { return m.Duration })
	if all <= 0 {
		return "most time: no step measured"
	}
	top := slices.MaxFunc(slices.Sorted(maps.Keys(per)), func(a, b string) int { return int(per[a] - per[b]) })
	return fmt.Sprintf("most time: %s (%d %%)", top, per[top]*100/all)
}
