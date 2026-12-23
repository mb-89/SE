package state

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	wstate "se/internal/work/state"
)

// Item is one node of the trace (C30): its id, kind, gate (a decision only), file and the ids it rests on, a part of an item
// as it names it (F1.a). A code file and a test are items too.
type Item struct {
	ID, Kind, Gate, Path string
	Traces               []string
}

// Items gives the trace of the project (E6, C30).
type Items func(x sio.IO) ([]Item, error)

// ChangeUse is how se change is typed.
const ChangeUse = `se change add "<idea>" --enters <step> | add "<idea>" --changes <id>,<id> | enter <CR> now|gate | suspects <CR> | gates <CR> | drop <CR> --reason "<why>"`

// Change is `se change add|enter|suspects|gates|drop` (C34): it keeps an idea for an earlier step as a change request with
// the earliest step it touches, and with the person's word on when it goes in (F37.b). It names what the change makes suspect
// and the review each gate it crosses needs, from the traces (C30).
func Change(x sio.IO, args []string, items Items) cli.Answer {
	if Mode(x) != "SE" {
		return Foreign(x, "SE keeps no change requests here", "")
	}
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return unreadable(err, "check "+ModelPath)
	}
	switch {
	case len(args) >= 2 && args[0] == "add" && strings.TrimSpace(args[1]) != "" && !strings.HasPrefix(args[1], "-"):
		return add(x, model, args[1], args[2:], items)
	case len(args) == 3 && args[0] == "enter":
		return enter(x, model, args[1], args[2])
	case len(args) == 4 && args[0] == "drop" && args[2] == "--reason" && strings.TrimSpace(args[3]) != "":
		return drop(x, args[1], args[3])
	case len(args) == 2 && (args[0] == "suspects" || args[0] == "gates"):
		c, a, ok := readChange(x.Files, args[1])
		if !ok {
			return a
		}
		i, no := stepOf(model, c)
		if no != nil {
			return *no
		}
		all, err := items(x)
		if err != nil {
			return cli.Fail(errid.StateRead, "cannot read the trace data ("+err.Error()+")", "run se change "+args[0]+" "+c.ID+" again")
		}
		later := model[i+1:]
		rework, check := suspects(c.Changes, all)
		if args[0] == "suspects" {
			return cli.Result(suspectLines(later, rework, check, all))
		}
		return cli.Result(gateLines(later, c, rework, check, all))
	}
	const words = "se change takes add, enter, suspects, gates or drop"
	if len(args) == 1 && !strings.HasPrefix(args[0], "-") { // a plain idea: the add command with it, at the next step
		enters := "<step>"
		if st, err := ReadStatus(x); err == nil && st.Next != nil {
			enters = st.Next.ID
		}
		return cli.Refuse(errid.CliUsage, words, "se change add "+strconv.Quote(args[0])+" --enters "+enters)
	}
	return cli.Refuse(errid.CliUsage, words, ChangeUse)
}

// stepOf gives the place in the model of the step that the request enters, else the refusal.
func stepOf(model []Step, c wstate.Request) (int, *cli.Answer) {
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == c.Enters })
	if i < 0 {
		a := cli.Refuse(errid.StateStepUnknown, c.ID+" enters at "+c.Enters+", no step of the process model", "set enters in "+c.Path()+" to a step id")
		return i, &a
	}
	return i, nil
}

// earliest gives the first step, in the order of the model, that owns the file of one of the items ids. A gate is no
// place for a change: it owns only its report.
func earliest(model []Step, ids []string, items Items, x sio.IO, idea string) (Step, *cli.Answer) {
	no := func(a cli.Answer) (Step, *cli.Answer) { return Step{}, &a }
	again := "se change add " + strconv.Quote(idea) + " --enters <step>"
	if len(ids) == 0 {
		return no(cli.Refuse(errid.CliUsage, "--changes names no item", "name the items that the idea changes, or give the step: "+again))
	}
	all, err := items(x)
	if err != nil {
		return no(cli.Fail(errid.StateRead, "cannot read the trace data ("+err.Error()+")", "run se change add again"))
	}
	first := len(model)
	for _, id := range ids {
		i := slices.IndexFunc(all, func(it Item) bool { return it.ID == id })
		if whole, part, ok := strings.Cut(id, "."); i < 0 && ok && len(part) == 1 { // F37.b is a part of F37
			i = slices.IndexFunc(all, func(it Item) bool { return it.ID == whole })
		}
		if i < 0 {
			var known []string
			for _, it := range all {
				known = append(known, it.ID)
			}
			fix := again
			if near := cli.Closest(id, known); len(near) > 0 {
				fix = "use " + strings.Join(near, " or ") + ", or give the step: " + again
			}
			return no(cli.Refuse(errid.ChecksTraceUnknown, "nothing has the ID "+id, fix))
		}
		at := slices.IndexFunc(model, func(s Step) bool { return !s.Gate && s.owned(all[i].Path) })
		if at < 0 {
			return no(cli.Refuse(errid.StateStepUnknown, "no step owns "+all[i].Path+", the file of "+id, "give the step: "+again))
		}
		first = min(first, at)
	}
	return model[first], nil
}

// add writes a new change request, state open, with the next free number (C34 use 4). opts are --changes, the items that
// the idea changes, and --enters, the step for an idea that touches no item yet. It commits nothing: the open step stays
// open.
func add(x sio.IO, model []Step, idea string, opts []string, items Items) cli.Answer {
	var enters string
	var changes []string
	named := false
	for ; len(opts) > 0; opts = opts[2:] {
		if len(opts) == 1 || opts[0] != "--enters" && opts[0] != "--changes" {
			return cli.Refuse(errid.CliUsage, "se change add takes --changes and --enters, not "+opts[0], ChangeUse)
		}
		if opts[0] == "--enters" {
			enters = opts[1]
			continue
		}
		named = true
		for _, id := range wstate.List(opts[1]) {
			if !slices.Contains(changes, id) {
				changes = append(changes, id)
			}
		}
	}
	if !named && enters == "" {
		return cli.Refuse(errid.CliUsage, "the idea has no place", "name the items that it changes, or the step: "+ChangeUse)
	}
	if enters != "" {
		if _, ok := findStep(model, enters); !ok {
			return noStep(model, enters)
		}
	}
	says := ""
	if named {
		s, no := earliest(model, changes, items, x, idea)
		if no != nil {
			return *no
		}
		at := func(id string) int { return slices.IndexFunc(model, func(s Step) bool { return s.ID == id }) }
		if enters != "" && at(enters) > at(s.ID) {
			return cli.Refuse(errid.StateStepUnknown, enters+" is too late: "+strings.Join(changes, ", ")+" is changed at "+s.ID+" already",
				"se change add "+strconv.Quote(idea)+" --changes "+strings.Join(changes, ","))
		}
		if enters == "" {
			enters = s.ID
			place := "step " + s.ID
			if s.Chapter > 0 {
				place = "chapter " + strconv.Itoa(s.Chapter)
			}
			says = place + " is the earliest one it touches; "
		}
	}
	names, err := x.Files.List(wstate.ChangesDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail(errid.StateRead, "cannot read "+wstate.ChangesDir+" ("+err.Error()+")", "run se change add again")
	}
	n := 0
	for _, name := range names {
		n = max(n, wstate.RequestNumber(name))
	}
	c := wstate.Request{ID: fmt.Sprintf("CR-%d", n+1), Enters: enters, State: "open", Changes: changes, Idea: idea}
	if a, ok := writeChange(x, c, "add"); !ok {
		return a
	}
	return cli.Result("kept as change request " + c.ID + " (enters at " + enters + ")\n" + says +
		"ask the person: now, or at the next gate? then se change enter " + c.ID + " now, or se change enter " + c.ID + " gate")
}

func writeChange(x sio.IO, c wstate.Request, word string) (cli.Answer, bool) {
	if err := x.Files.Write(c.Path(), c.Text(), owner); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+c.Path()+" ("+err.Error()+")", "run se change "+word+" again"), false
	}
	return cli.Answer{}, true
}

// enter keeps the person's word on when the request goes in: now, or at the next gate, which it names, so that a gate that
// passes unseen does not lose the request.
func enter(x sio.IO, model []Step, id, word string) cli.Answer {
	c, a, ok := readChange(x.Files, id)
	if !ok {
		return a
	}
	if word != wstate.Now && word != "gate" {
		return cli.Refuse(errid.CliUsage, word+" is no time to enter", "ask the person, then se change enter "+id+" now, or se change enter "+id+" gate")
	}
	if c.State != "open" {
		return cli.Refuse(errid.StateChangeClosed, c.ID+" is closed", "keep the idea anew: se change add \"<idea>\" --changes <id>,<id>")
	}
	i, no := stepOf(model, c)
	if no != nil {
		return *no
	}
	if word == wstate.Now {
		c.When = wstate.Now
		if a, ok := writeChange(x, c, "enter"); !ok {
			return a
		}
		return cli.Result(fmt.Sprintf("write %s into %s now, in %s; what rests on it follows\nwhen that is done: se change drop %s --reason \"it is in\"",
			c.ID, c.Enters, strings.Join(model[i].Owns, ", "), c.ID))
	}
	st, err := wstate.Read(workSteps(model), x.VCS, x.Files)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the states of the steps ("+err.Error()+")", "run se change enter again")
	}
	gate := st.NextGate(workSteps(model))
	if gate == "" {
		return cli.Refuse(errid.StateStepUnknown, "no gate comes any more", "ask the person whether it goes in now: se change enter "+c.ID+" now")
	}
	c.When = gate
	if a, ok := writeChange(x, c, "enter"); !ok {
		return a
	}
	return cli.Result(c.ID + " waits for " + gate + "; the work goes on")
}

// drop closes a change request with the reason; the file stays (C34 use 5).
func drop(x sio.IO, id, reason string) cli.Answer {
	c, a, ok := readChange(x.Files, id)
	if !ok {
		return a
	}
	if c.State == "closed" {
		return cli.Refuse(errid.StateChangeClosed, c.ID+" is closed already", "nothing to do")
	}
	c.State, c.Reason = "closed", reason
	if a, ok := writeChange(x, c, "drop"); !ok {
		return a
	}
	return cli.Result("closed " + c.ID)
}

// readChange reads the change request id; else the refusal, with the closest names.
func readChange(f sio.Files, id string) (wstate.Request, cli.Answer, bool) {
	c := wstate.Request{ID: id}
	b, err := f.Read(c.Path())
	if errors.Is(err, sio.ErrNotFound) {
		names, _ := f.List(wstate.ChangesDir)
		var known []string
		for _, n := range names {
			known = append(known, strings.TrimSuffix(n, ".md"))
		}
		if len(known) == 0 {
			return c, cli.Refuse(errid.StateChangeUnknown, "no change request "+id, `se change add "<idea>" --enters <step> keeps one`), false
		}
		return c, cli.Refuse(errid.StateChangeUnknown, "no change request "+id, "use "+strings.Join(cli.Closest(id, known), " or ")), false
	}
	if err != nil {
		return c, cli.Fail(errid.StateRead, "cannot read "+c.Path()+" ("+err.Error()+")", "run the command again"), false
	}
	c, format := wstate.ParseRequest(id, b)
	if err := api.Format(c.Path(), format, wstate.ChangeFormat); err != nil {
		return c, unreadable(err, "check "+c.Path()), false
	}
	return c, cli.Answer{}, true
}

// suspects gives the items to rework, those that trace to a changed item, and the items to check, those that trace
// to an item to rework; a check is not followed further (the E2 design's evidence, iteration 2).
func suspects(changed []string, all []Item) (rework, check map[string]bool) {
	rework, check = map[string]bool{}, map[string]bool{}
	tracesTo := func(it Item, set func(string) bool) bool { return slices.ContainsFunc(it.Traces, set) }
	for _, it := range all {
		if !slices.Contains(changed, it.ID) && tracesTo(it, func(id string) bool { return slices.Contains(changed, id) }) {
			rework[it.ID] = true
		}
	}
	for _, it := range all {
		if !rework[it.ID] && !slices.Contains(changed, it.ID) && tracesTo(it, func(id string) bool { return rework[id] }) {
			check[it.ID] = true
		}
	}
	return rework, check
}

// suspectLines names the suspects of each later step and the later steps that are no gate and hold no suspect
// (C34 use 2, error 1): "s3: F11 (rework); s6: C04 (check); not reached: s7".
func suspectLines(later []Step, rework, check map[string]bool, all []Item) string {
	var parts, unreached []string
	for _, s := range later {
		var r, c []string
		for _, it := range all {
			if s.owned(it.Path) && rework[it.ID] {
				r = append(r, it.ID)
			}
			if s.owned(it.Path) && check[it.ID] {
				c = append(c, it.ID)
			}
		}
		var ps []string
		if len(r) > 0 {
			ps = append(ps, strings.Join(r, ", ")+" (rework)")
		}
		if len(c) > 0 {
			ps = append(ps, strings.Join(c, ", ")+" (check)")
		}
		switch {
		case len(ps) > 0:
			parts = append(parts, s.ID+": "+strings.Join(ps, ", "))
		case !s.Gate:
			unreached = append(unreached, s.ID)
		}
	}
	if len(parts) == 0 {
		parts = []string{"no suspects"}
	}
	if len(unreached) > 0 {
		parts = append(parts, "not reached: "+strings.Join(unreached, ", "))
	}
	return strings.Join(parts, "; ")
}

// gateLines names the review of each later gate (C34 use 3, error 2): a full review where the change overturns a
// decision of the gate; a delta review where the change or its suspects touch a requirement, interface, budget or
// decision; else the tools only.
func gateLines(later []Step, c wstate.Request, rework, check map[string]bool, all []Item) string {
	var lines, delta, tools []string
	var touched []string
	for _, kind := range []string{"requirement", "interface", "budget", "decision"} {
		if slices.ContainsFunc(all, func(it Item) bool {
			return it.Kind == kind && (rework[it.ID] || check[it.ID] || slices.Contains(c.Changes, it.ID))
		}) {
			touched = append(touched, kind)
		}
	}
	for _, s := range later {
		if !s.Gate {
			continue
		}
		var overturned []string
		for _, it := range all {
			if it.Kind == "decision" && it.Gate == s.ID && slices.Contains(c.Changes, it.ID) {
				overturned = append(overturned, it.ID)
			}
		}
		switch {
		case len(overturned) > 0:
			lines = append(lines, "gate "+s.ID+" decision "+strings.Join(overturned, ", ")+" changes: full review of gate "+s.ID)
		case len(touched) > 0:
			delta = append(delta, s.ID)
		default:
			tools = append(tools, s.ID)
		}
	}
	if len(delta) > 0 {
		lines = append(lines, "delta review: "+strings.Join(delta, ", ")+" ("+strings.Join(touched, ", ")+" touched)")
	}
	if len(tools) > 0 {
		lines = append(lines, "tools only: "+strings.Join(tools, ", "))
	}
	if len(lines) == 0 {
		return "no gate after " + c.Enters + ": no review"
	}
	return strings.Join(lines, "\n")
}

// ids gives the ids of the steps.
func ids(model []Step) []string {
	out := make([]string, len(model))
	for i, s := range model {
		out[i] = s.ID
	}
	return out
}
