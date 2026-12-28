// Package spoken is the log of what SE said to the agents: each warning and refusal, each finding that opened, and how it ended. The
// retro counts from these lines alone how the agents take what SE says (F22.b, F51.d).
package spoken

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"time"
)

// Path is the log. Git ignores it: it is of this machine.
const Path = ".se/spoken.jsonl"

// The kinds of a line.
const (
	Warning = "warning"
	Refusal = "refusal"
	Finding = "finding" // a finding that opened in the session
	Closed  = "closed"  // the end of a finding: How says it
	End     = "end"     // the session ended, or forgot by a compaction, at the turn
)

// The ways in which a finding ends.
const (
	Fixed = "fixed"
	Off   = "off" // its rule was switched off
)

// Window is how many turns decide whether the agent took a warning: it met the rule again within them, or not.
const Window = 10

// Line is one line of the log. Thing is what it is about: a file, a folder or a form of a command, and never the whole call. A turn
// is one message of the agent with a call.
type Line struct {
	At       string `json:"at"`
	Session  string `json:"session"`
	Role     string `json:"role,omitempty"`
	Kind     string `json:"kind"`
	Rule     string `json:"rule,omitempty"`
	Thing    string `json:"thing,omitempty"`
	Severity string `json:"severity,omitempty"`
	Turn     int    `json:"turn"`
	Call     int    `json:"call,omitempty"`
	How      string `json:"how,omitempty"`
}

// Text gives the line for the log.
func (l Line) Text() string {
	b, _ := json.Marshal(l)
	return string(b)
}

// Read gives the lines of the log. One that does not read is left out.
func Read(b []byte) []Line {
	var out []Line
	for _, s := range strings.Split(string(b), "\n") {
		var l Line
		if json.Unmarshal([]byte(s), &l) == nil && l.Kind != "" {
			out = append(out, l)
		}
	}
	return out
}

// Since gives the lines from the time at on, and those before it.
func Since(lines []Line, at time.Time) (now, before []Line) {
	for _, l := range lines {
		if t, err := time.Parse(time.RFC3339, l.At); err == nil && t.Before(at) {
			before = append(before, l)
		} else {
			now = append(now, l)
		}
	}
	return now, before
}

// Row is what became of what one rule said.
type Row struct {
	Rule, Kind                            string
	Given, Heeded, Ignored, Off, NotKnown int
	Turns                                 []int // the turns until each heeded one was heeded, sorted
	Agents                                int   // the sessions that heard it
}

// Middle gives the middle number of turns until the agents heeded, and the most.
func (r Row) Middle() (middle, most int) {
	if len(r.Turns) == 0 {
		return 0, 0
	}
	return r.Turns[len(r.Turns)/2], r.Turns[len(r.Turns)-1]
}

// Part gives the share of the heeded ones among those that are settled, and false where none is.
func Part(rows []Row) (part float64, ok bool) {
	yes, all := 0, 0
	for _, r := range rows {
		yes, all = yes+r.Heeded, all+r.Heeded+r.Ignored
	}
	if all == 0 {
		return 0, false
	}
	return float64(yes) / float64(all), true
}

// Table gives a row for each rule that spoke, the most ignored first.
//
// A warning or a refusal counts once until the agent leaves its rule alone for Window turns. It is heeded then, with the turns from
// the first to the last time, 0 when it never came again. When the session ends before, one that came again is ignored, and one that
// came once is not known. A finding is heeded when it closes, and ignored when it is open at the end of its session.
func Table(lines []Line) []Row {
	type key struct{ kind, rule string }
	rows := map[key]*Row{}
	agents := map[key]map[string]bool{}
	row := func(l Line) *Row {
		k := key{l.Kind, l.Rule}
		if rows[k] == nil {
			rows[k], agents[k] = &Row{Rule: l.Rule, Kind: l.Kind}, map[string]bool{}
		}
		agents[k][l.Session] = true
		return rows[k]
	}
	heeded := func(r *Row, turns int) { r.Heeded, r.Turns = r.Heeded+1, append(r.Turns, max(turns, 0)) }

	type run struct{ first, last Line }
	bySession := map[string][]Line{}
	for _, l := range lines {
		bySession[l.Session] = append(bySession[l.Session], l)
	}
	for _, id := range slices.Sorted(maps.Keys(bySession)) {
		runs, open := map[key]*run{}, map[string]Line{}
		// settle ends the runs that the agent left alone up to the turn; over: nothing more comes.
		settle := func(turn int, over, ended bool) {
			for _, k := range slices.SortedFunc(maps.Keys(runs), func(a, b key) int { return cmp.Compare(a.kind+a.rule, b.kind+b.rule) }) {
				switch r, u := rows[k], runs[k]; {
				case turn-u.last.Turn >= Window:
					heeded(r, u.last.Turn-u.first.Turn)
				case !over:
					continue
				case u.last.Turn > u.first.Turn:
					r.Ignored++
				default:
					r.NotKnown++
				}
				delete(runs, k)
			}
			if !over {
				return
			}
			for k, l := range open {
				if ended {
					row(l).Ignored++
				} else {
					row(l).NotKnown++
				}
				delete(open, k)
			}
		}
		turn := 0
		for _, l := range bySession[id] {
			if l.Turn < turn { // the daemon started anew, and it counts from the start
				settle(turn, true, false)
			}
			turn = l.Turn
			switch l.Kind {
			case Warning, Refusal:
				settle(turn, false, false)
				k := key{l.Kind, l.Rule}
				r := row(l)
				if u := runs[k]; u != nil {
					u.last = l
					continue
				}
				r.Given++
				runs[k] = &run{l, l}
			case Finding:
				row(l).Given++
				open[l.Rule+"\x00"+l.Thing] = l
			case Closed:
				if was, ok := open[l.Rule+"\x00"+l.Thing]; ok {
					if delete(open, l.Rule+"\x00"+l.Thing); l.How == Off {
						row(was).Off++
					} else {
						heeded(row(was), l.Turn-was.Turn)
					}
				}
			case End:
				settle(turn, true, true)
				turn = 0
			}
		}
		settle(turn, true, false)
	}
	var out []Row
	for k, r := range rows {
		r.Agents = len(agents[k])
		slices.Sort(r.Turns)
		out = append(out, *r)
	}
	slices.SortFunc(out, func(a, b Row) int {
		return cmp.Or(b.Ignored-a.Ignored, b.Given-a.Given, cmp.Compare(a.Kind+a.Rule, b.Kind+b.Rule))
	})
	return out
}
