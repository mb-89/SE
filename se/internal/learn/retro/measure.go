// Package retro measures the steps of the agent sessions from SE's own log (LN2.1, F22.a, DEC-10e): how long each
// step took, which SE commands it ran and how many tokens it used. The log is the only source: AB2.4 reads the
// transcript once and writes each step's tokens into the log; this package never opens a transcript.
package retro

import (
	"fmt"
	"maps"
	"slices"
	"sort"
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

// run is one stretch of a step: from its first line to the first line of another step.
type run struct {
	step       string
	start, end time.Time
}

// Measure gives the measures of one session's log lines, one per step, in the order the steps first ran (M1).
// A step runs from its first line to the first line of another step, or to the session's last line; a step that
// comes back adds a run (M2). Lines with tokens are cost lines: they add tokens (M4), not time. A line whose time
// is not a time is left out.
func Measure(lines []*msg.Log) []StepMeasure {
	type timed struct {
		at time.Time
		l  *msg.Log
	}
	var ts []timed
	for _, l := range lines {
		if l == nil {
			continue
		}
		at, err := time.Parse(time.RFC3339Nano, l.At)
		if err != nil {
			continue
		}
		ts = append(ts, timed{at.UTC(), l})
	}
	sort.SliceStable(ts, func(i, j int) bool { return ts[i].at.Before(ts[j].at) })

	var runs []run
	var last time.Time
	for _, t := range ts {
		if t.l.Tokens != nil || t.l.Step == "" {
			continue
		}
		last = t.at
		if len(runs) > 0 && runs[len(runs)-1].step == t.l.Step {
			continue
		}
		if len(runs) > 0 {
			runs[len(runs)-1].end = t.at
		}
		runs = append(runs, run{step: t.l.Step, start: t.at})
	}
	if len(runs) > 0 {
		runs[len(runs)-1].end = last
	}

	by := map[string]*StepMeasure{}
	var order []string
	session := ""
	for _, t := range ts {
		session = t.l.Session
		break
	}
	for _, r := range runs {
		m := by[r.step]
		if m == nil {
			m = &StepMeasure{Session: session, Step: r.step, Start: r.start, Tokens: -1}
			by[r.step] = m
			order = append(order, r.step)
		}
		m.End = r.end
		m.Duration += r.end.Sub(r.start)
		m.Runs++
	}
	for _, t := range ts {
		m := by[t.l.Step]
		if m == nil {
			continue
		}
		switch {
		case t.l.Tokens != nil:
			if m.Tokens < 0 {
				m.Tokens = 0
			}
			m.Tokens += *t.l.Tokens
		case t.l.Kind == "operation" && (strings.HasPrefix(t.l.Text, "se ") || strings.HasPrefix(t.l.Text, "/se:")):
			m.Commands = append(m.Commands, t.l.Text) // M3
		}
	}
	out := make([]StepMeasure, 0, len(order))
	for _, s := range order {
		out = append(out, *by[s])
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
