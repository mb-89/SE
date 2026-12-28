// Package work is the Work queue's module on the hub (WQ1.2). It answers next/get: the earliest out-of-date step,
// done, or what SE cannot place. It runs WQ1.1's writer of work/state after each change it sees.
package work

import (
	"fmt"
	"slices"
	"strings"

	"se/internal/work/state"
)

// Fault is a state that SE cannot place: the cause and the remedy (F7.f).
type Fault struct {
	Cause, Remedy string
	unknown       string // the step of a checkpoint that the process does not know
	wait          bool   // nothing is broken: SE did not read the steps yet
}

// Answer is the answer of next/get. Exactly one holds: Broken, Next or Done.
type Answer struct {
	Next   string   // the earliest out-of-date step
	Do     []string // what to do for Next: its output, its command and what the output must hold
	Reason string   // why Next is out of date; "" when the reason is not known
	Marks  string   // that Next stands on a provisional gate, as a line (state.ProvisionalLine)
	Then   []string // the steps that read from Next and are not green, in model order: they wait for it
	Done   bool     // no step is out of date
	Broken []Fault
	// Flow says that se-flow manages the project. It has the next step, so the text names none of SE: only what is broken.
	Flow bool
	// Foreign is the folder of a foreign project (no se.yaml marks it, C13): SE keeps no state there (WQ1.7).
	Foreign string
	// Below names the checkouts in a foreign folder that se-flow manages (state.FlowBelow).
	Below string
	// Handover is the handover note when it is newer than the last checkpoint: the agent reads it first (AB5.7).
	Handover string
	// Unneeded is what no requirement needs any more, once no look at a changed text is open (story 3.2).
	Unneeded []string
}

// Next gives the answer for the derived states st of the steps (N1). It is computed each time and changes nothing
// (R6.22). A state SE cannot place gives no next step: a checkpoint of a step the process does not know, an input
// that names no step, or a cycle in the inputs (N2).
func Next(st state.States, steps []state.Step) Answer {
	var a Answer
	for _, t := range st.Strange {
		a.Broken = append(a.Broken, Fault{
			Cause:   "a checkpoint names step " + t + ", which the process does not know",
			Remedy:  `name the step it became with renamed_from: ["` + t + `"] in the process, or add step ` + t + " back",
			unknown: t,
		})
	}
	ids := map[string]bool{}
	for _, s := range steps {
		ids[s.ID] = true
	}
	for _, s := range steps {
		for _, in := range s.Inputs {
			if !ids[in] {
				a.Broken = append(a.Broken, Fault{
					Cause:  "step " + s.ID + " reads from step " + in + ", which the process does not define",
					Remedy: "define step " + in + ", or take it out of the inputs of " + s.ID,
				})
			}
		}
	}
	if c := cycle(steps); c != nil {
		a.Broken = append(a.Broken, Fault{
			Cause:  "the inputs form a cycle: " + strings.Join(c, " -> "),
			Remedy: "take one input out of the cycle, so that no step reads from itself",
		})
	}
	if len(a.Broken) > 0 {
		return a
	}
	if st.Next == "" {
		return Answer{Done: true}
	}
	a.Next, a.Reason, a.Marks = st.Next, reason(st, st.Next), state.ProvisionalLine(st.HandIn, st.Next)
	readers := readersOf(steps, st.Next)
	for _, s := range steps {
		if s.ID == st.Next && st.Waits[s.ID] == "" {
			do := state.Do
			if a.Reason == rested && len(s.Owns) > 0 && !s.Gate {
				do = state.Again
			}
			a.Do = do(s.ID, s.Name, s.Owns, s.Holds)
		}
		if readers[s.ID] && st.Of[s.ID] != state.Green && st.Of[s.ID] != "" {
			a.Then = append(a.Then, s.ID)
		}
	}
	return a
}

// reason says why the step is out of date. States read back from work/state carry no reason: "".
func reason(st state.States, id string) string {
	switch {
	case st.Waits[id] != "":
		return st.Waits[id]
	case len(st.Missing[id]) > 0:
		return "its output is not enough: " + strings.Join(st.Missing[id], "; ")
	case len(st.Changed[id]) > 0:
		return "changed: " + strings.Join(st.Changed[id], ", ")
	case st.Changed == nil:
		return ""
	case !slices.Contains(st.Done, id):
		return "no checkpoint yet"
	}
	return rested
}

// rested is the reason of a step that was done and whose output is as it was.
const rested = "its inputs or its definition changed"

// readersOf gives the steps that read from id, directly or through other steps.
func readersOf(steps []state.Step, id string) map[string]bool {
	out := map[string]bool{}
	for grew := true; grew; {
		grew = false
		for _, s := range steps {
			if out[s.ID] {
				continue
			}
			if slices.ContainsFunc(s.Inputs, func(in string) bool { return in == id || out[in] }) {
				out[s.ID], grew = true, true
			}
		}
	}
	return out
}

// cycle gives the first cycle in the inputs, from a step back to itself, or nil.
func cycle(steps []state.Step) []string {
	inputs := map[string][]string{}
	for _, s := range steps {
		inputs[s.ID] = s.Inputs
	}
	const (
		open = 1
		shut = 2
	)
	mark := map[string]int{}
	var path, found []string
	var visit func(id string) bool
	visit = func(id string) bool {
		switch mark[id] {
		case shut:
			return false
		case open:
			i := slices.Index(path, id)
			found = append(slices.Clone(path[i:]), id)
			return true
		}
		mark[id] = open
		path = append(path, id)
		for _, in := range inputs[id] {
			if visit(in) {
				return true
			}
		}
		path = path[:len(path)-1]
		mark[id] = shut
		return false
	}
	for _, s := range steps {
		if visit(s.ID) {
			return found
		}
	}
	return nil
}

// shownUnneeded is how many things that nothing needs the answer names.
const shownUnneeded = 10

// Text gives the answer's lines: "next:" and "then:", or "done:", or a "broken:" and "remedy:" pair per fault. In a
// project that se-flow manages the lines of the flow come first, and no step of SE follows.
func (a Answer) Text() string {
	var lines []string
	if a.Flow {
		lines = append(lines, state.FlowNext, state.FlowRole)
		for _, f := range a.Broken {
			if !f.wait {
				lines = append(lines, "broken: "+f.Cause, "remedy: "+f.Remedy)
			}
		}
		return strings.Join(append(lines, a.unneeded()...), "\n")
	}
	switch {
	case a.Foreign != "" && a.Below != "":
		lines = append(lines, "foreign: "+a.Foreign+" is no SE project: SE keeps no state here", a.Below)
	case a.Foreign != "":
		lines = append(lines, "foreign: "+a.Foreign+" is no SE project: SE keeps no state here",
			"remedy: se new makes this folder an SE project")
	case len(a.Broken) > 0:
		for _, f := range a.Broken {
			lines = append(lines, "broken: "+f.Cause, "remedy: "+f.Remedy)
		}
	case a.Done:
		lines = append(lines, "done: every step is green")
	default:
		l := fmt.Sprintf("next: %s: out of date", a.Next)
		if a.Reason != "" {
			l += " (" + a.Reason + ")"
		}
		lines = append(append(lines, l), a.Do...)
		if len(a.Then) > 0 {
			lines = append(lines, fmt.Sprintf("then: %s wait until %s is green", strings.Join(a.Then, " "), a.Next))
		}
		if a.Marks != "" {
			lines = append(lines, a.Marks)
		}
	}
	lines = append(lines, a.unneeded()...)
	if a.Handover != "" && a.Foreign == "" {
		lines = append(lines, "handover: "+a.Handover)
	}
	return strings.Join(lines, "\n")
}

// unneeded gives the line for what no requirement needs any more; none for nothing. A removal is a part of the issue that made it so, and the yes to
// that issue is the yes to it (F37.d). A project without the flow tool has no issues: there the person says yes in the chat.
func (a Answer) unneeded() []string {
	if len(a.Unneeded) == 0 || a.Foreign != "" {
		return nil
	}
	names := strings.Join(a.Unneeded[:min(len(a.Unneeded), shownUnneeded)], ", ")
	if n := len(a.Unneeded) - shownUnneeded; n > 0 {
		names += fmt.Sprintf(" and %d more", n)
	}
	how := "ask the person, and remove them only on their yes"
	if a.Flow {
		how = "remove them on the branch of the issue that made them so, and name each in its hand-in"
	}
	return []string{"no requirement needs any more: " + names + "; " + how + "; se check --trace says why"}
}
