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
	Reason string   // why Next is out of date; "" when the reason is not known
	Then   []string // the steps that read from Next and are not green, in model order: they wait for it
	Done   bool     // no step is out of date
	// Comments says how many comments of a review wait, and on which documents; "" for none.
	Comments string
	Broken   []Fault
	// Again says that SE reads the step states again now, and that the answer is from the last ones.
	Again bool
	// Flow says that se-flow manages the project. It has the next step, so the text names none of SE: only what is broken.
	Flow bool
	// Foreign is the folder of a foreign project (no se.yaml marks it, C13): SE keeps no state there (WQ1.7).
	Foreign string
	// Below names the checkouts in a foreign folder that se-flow manages (state.FlowBelow).
	Below string
	// Handover is the handover note when it is newer than the last checkpoint: the agent reads it first (AB5.7).
	Handover string
	// Behind is the line on the commits that the remote had more at the last fetch; "" for none.
	Behind string
	// Due is the line on the change requests that waited for a gate that is open now, or passed; "" for none (F37.b).
	Due string
	// Need is the one decision that waits for the person: the last line of each answer (F7.e).
	Need Need
	// Unneeded is the line on what no requirement needs any more, once no look at a changed text is open (story 3.2); "" when
	// there is nothing.
	Unneeded string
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
	a.Next, a.Reason = st.Next, reason(st, st.Next)
	readers := readersOf(steps, st.Next)
	for _, s := range steps {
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
	return "its inputs or its definition changed"
}

// due names the change requests that waited for their gate, in the order of the process: "waits for gate-6: CR-4 (enters at
// 3.1), CR-5 (enters at 4.2); write them in now, from 3.1 on". "" for none.
func due(st state.States, rs []state.Request, steps []state.Step) string {
	rs = st.Due(rs, steps)
	if len(rs) == 0 {
		return ""
	}
	var gates []string
	of := map[string][]string{}
	for _, r := range rs {
		if of[r.When] == nil {
			gates = append(gates, r.When)
		}
		of[r.When] = append(of[r.When], r.ID+" (enters at "+r.Enters+")")
	}
	var parts []string
	for _, g := range gates {
		parts = append(parts, "waits for "+g+": "+strings.Join(of[g], ", "))
	}
	them := "it"
	if len(rs) > 1 {
		them = "them"
	}
	return fmt.Sprintf("%s; write %s in now, from %s on: se change enter %s now", strings.Join(parts, "; "), them, rs[0].Enters, rs[0].ID)
}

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
// project that se-flow manages the lines of the flow come first, and no step of SE follows. The need ends each answer.
func (a Answer) Text() string { return strings.Join(append(a.lines(), a.Need.Line()), "\n") }

func (a Answer) lines() []string {
	var lines []string
	if a.Again && a.Foreign == "" && !a.Flow { // before the states: they can be old
		lines = append(lines, readsAgain)
	}
	if a.Comments != "" && a.Foreign == "" {
		lines = append(lines, a.Comments)
	}
	if a.Flow {
		lines = append(lines, state.FlowNext, state.FlowRole)
		for _, f := range a.Broken {
			if !f.wait {
				lines = append(lines, "broken: "+f.Cause, "remedy: "+f.Remedy)
			}
		}
		if a.Due != "" {
			lines = append(lines, a.Due)
		}
		return lines
	}
	if a.Behind != "" && a.Foreign == "" { // first: what is next may be done there already
		lines = append(lines, a.Behind)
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
		lines = append(lines, l)
		if len(a.Then) > 0 {
			lines = append(lines, fmt.Sprintf("then: %s wait until %s is green", strings.Join(a.Then, " "), a.Next))
		}
	}
	if a.Due != "" && a.Foreign == "" {
		lines = append(lines, a.Due)
	}
	if a.Unneeded != "" && a.Foreign == "" {
		lines = append(lines, a.Unneeded)
	}
	if a.Handover != "" && a.Foreign == "" {
		lines = append(lines, "handover: "+a.Handover)
	}
	return lines
}
