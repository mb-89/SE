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
	"se/internal/keep"
	wstate "se/internal/work/state"
)

// Item is one node of the trace (C30): its id, kind, gate (a decision only), file and the ids it rests on, a part of an item
// as it names it (F1.a). A code file and a test are items too.
type Item struct {
	ID, Kind, Gate, Path string
	Title, State, Reason string // State is "backlogged" for an item in the backlog, with its Reason
	Traces               []string
}

// Items gives the trace of the project (E6, C30).
type Items func(x sio.IO) ([]Item, error)

// changeUse is how se change is typed.
const changeUse = `se change add "<idea>" --enters <step> | add "<idea>" --changes <id>,<id> | enter <CR> now|gate | suspects <CR> | gates <CR> | drop <CR> --reason "<why>"`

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
		c, _, a, ok := readChange(x.Files, args[1])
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
	return cli.Refuse(errid.CliUsage, words, changeUse)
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
			return cli.Refuse(errid.CliUsage, "se change add takes --changes and --enters, not "+opts[0], changeUse)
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
		return cli.Refuse(errid.CliUsage, "the idea has no place", "name the items that it changes, or the step: "+changeUse)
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
	if a, ok := writeChange(x, c, nil, c.Text(), "add"); !ok {
		return a
	}
	return cli.Result("kept as change request " + c.ID + " (enters at " + enters + ")\n" + says +
		"ask the person: now, or at the next gate? then se change enter " + c.ID + " now, or se change enter " + c.ID + " gate")
}

// writeChange writes now over the file of the request, which was was.
func writeChange(x sio.IO, c wstate.Request, was, now []byte, word string) (cli.Answer, bool) {
	if err := keep.Replace(x.Files, c.Path(), owner, was, now); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+c.Path()+" ("+err.Error()+")", "run se change "+word+" again"), false
	}
	return cli.Answer{}, true
}

// enter keeps the person's word on when the request goes in: now, or at the next gate, which it names, so that a gate that
// passes unseen does not lose the request.
func enter(x sio.IO, model []Step, id, word string) cli.Answer {
	c, old, a, ok := readChange(x.Files, id)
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
		if a, ok := writeChange(x, c, old, withKeys(old, "when: "+c.When), "enter"); !ok {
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
	if a, ok := writeChange(x, c, old, withKeys(old, "when: "+c.When), "enter"); !ok {
		return a
	}
	return cli.Result(c.ID + " waits for " + gate + "; the work goes on")
}

// drop closes a change request with the reason; the file stays (C34 use 5).
func drop(x sio.IO, id, reason string) cli.Answer {
	c, old, a, ok := readChange(x.Files, id)
	if !ok {
		return a
	}
	if c.State == "closed" {
		return cli.Refuse(errid.StateChangeClosed, c.ID+" is closed already", "nothing to do")
	}
	if a, ok := writeChange(x, c, old, withKeys(old, "state: closed", "reason: "+strings.Join(strings.Fields(reason), " ")), "drop"); !ok {
		return a
	}
	return cli.Result("closed " + c.ID)
}

// readChange reads the change request id, with its bytes; else the refusal, with the closest names.
func readChange(f sio.Files, id string) (wstate.Request, []byte, cli.Answer, bool) {
	c := wstate.Request{ID: id}
	b, err := f.Read(c.Path())
	if errors.Is(err, sio.ErrNotFound) {
		names, _ := f.List(wstate.ChangesDir)
		var known []string
		for _, n := range names {
			known = append(known, strings.TrimSuffix(n, ".md"))
		}
		if len(known) == 0 {
			return c, nil, cli.Refuse(errid.StateChangeUnknown, "no change request "+id, `se change add "<idea>" --enters <step> keeps one`), false
		}
		return c, nil, cli.Refuse(errid.StateChangeUnknown, "no change request "+id, "use "+strings.Join(cli.Closest(id, known), " or ")), false
	}
	if err != nil {
		return c, nil, cli.Fail(errid.StateRead, "cannot read "+c.Path()+" ("+err.Error()+")", "run the command again"), false
	}
	c, format := wstate.ParseRequest(id, b)
	if err := api.Format(c.Path(), format, wstate.ChangeFormat); err != nil {
		return c, nil, unreadable(err, "check "+c.Path()), false
	}
	return c, b, cli.Answer{}, true
}

// partOf gives the item and the letter of a part of it: F1 and a for F1.a, "" for any other ID.
func partOf(id string) (whole, letter string) {
	if len(id) < 3 || id[len(id)-1] < 'a' || id[len(id)-1] > 'z' {
		return "", ""
	}
	whole, letter = id[:len(id)-1], id[len(id)-1:]
	whole = strings.TrimSuffix(whole, ".")
	if last := whole[len(whole)-1]; last < '0' || last > '9' {
		return "", ""
	}
	return whole, letter
}

// suspects gives the items to rework, those that rest on a changed item, and the items to check, all that rest on these, to
// the end of the trace. A changed item is in neither. A change of a part of an item (F1.a) reaches what rests on that part
// or on the whole.
func suspects(changed []string, all []Item) (rework, check map[string]bool) {
	rework, check = map[string]bool{}, map[string]bool{}
	is := map[string]bool{}
	below := map[string][]string{} // an ID as the items name it -> the items that rest on it
	for _, it := range all {
		is[it.ID] = true
	}
	for _, it := range all {
		for _, on := range it.Traces {
			below[on] = append(below[on], it.ID)
			if w, _ := partOf(on); w != "" && !is[on] {
				below[w+".*"] = append(below[w+".*"], it.ID)
			}
		}
	}
	from := func(id string) []string { return slices.Concat(below[id], below[id+".*"]) }
	done := map[string]bool{}
	for _, id := range changed {
		done[id] = true
	}
	var next []string
	for _, id := range changed {
		direct := from(id)
		if w, letter := partOf(id); w != "" && !is[id] {
			direct = slices.Concat(below[w], below[w+"."+letter])
		}
		for _, on := range direct {
			if !done[on] {
				done[on], rework[on], next = true, true, append(next, on)
			}
		}
	}
	for ; len(next) > 0; next = next[1:] {
		for _, on := range from(next[0]) {
			if !done[on] {
				done[on], check[on], next = true, true, append(next, on)
			}
		}
	}
	return rework, check
}

// suspectLines names the suspects of each later step, and then each later chapter without one (C34 use 2, error 1; F37.f):
// "s3: F11 (rework); s6: C04 (check); not reached: chapter 8". A step of no chapter stands for itself, and a gate is no
// chapter.
func suspectLines(later []Step, rework, check map[string]bool, all []Item) string {
	var parts, unreached []string
	reached := map[int]bool{}
	var free []Step // the steps with no suspect, without the gates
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
			reached[s.Chapter] = true
		case !s.Gate:
			free = append(free, s)
		}
	}
	for _, s := range free {
		name := s.ID
		if s.Chapter > 0 {
			name = "chapter " + strconv.Itoa(s.Chapter)
		}
		if (s.Chapter == 0 || !reached[s.Chapter]) && !slices.Contains(unreached, name) {
			unreached = append(unreached, name)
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
	var changed, reached []Item
	for _, it := range all {
		if it.Kind == "" {
			continue // a row of a table that says nothing of its kind: the forecast leaves it to the review
		}
		if slices.Contains(c.Changes, it.ID) {
			changed = append(changed, it)
		} else if rework[it.ID] || check[it.ID] {
			reached = append(reached, it)
		}
	}
	var touched []string
	for _, kind := range []string{"requirement", "interface", "budget", kindDecision} {
		if slices.ContainsFunc(slices.Concat(changed, reached), func(it Item) bool { return it.Kind == kind }) {
			touched = append(touched, kind)
		}
	}
	for _, s := range later {
		if !s.Gate {
			continue
		}
		switch size, why := sizeOf(s, changed, reached); size {
		case SizeFull:
			lines = append(lines, "gate "+s.ID+" "+strings.TrimSuffix(strings.TrimPrefix(why, "the "), "changed")+"changes: full review of gate "+s.ID)
		case SizeDelta:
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

// withKeys gives the Markdown file b with the front matter lines "key: value" in the place of those with the same key, or
// behind the line before it. The front matter is read by its lines (FrontMatter), so it is written by its lines too.
func withKeys(b []byte, keys ...string) []byte {
	f, _ := keep.Cut(b)
	lines, eol := strings.SplitAfter(f.Head, "\n"), keep.EOL(f.Open)
	at := len(lines) - 1 // the last is the empty text behind the last line end
	for _, kv := range keys {
		key, _, _ := strings.Cut(kv, ":")
		if i := slices.IndexFunc(lines, func(l string) bool { k, _, ok := strings.Cut(l, ":"); return ok && strings.TrimSpace(k) == key }); i >= 0 {
			_, why, noted := strings.Cut(strings.TrimRight(lines[i], "\r\n"), " #")
			if lines[i], at = kv+eol, i+1; noted {
				lines[i] = kv + " #" + why + eol
			}
			continue
		}
		lines = slices.Insert(lines, at, kv+eol)
		at++
	}
	f.Head = strings.Join(lines, "")
	return f.Bytes()
}

// ids gives the ids of the steps.
func ids(model []Step) []string {
	out := make([]string, len(model))
	for i, s := range model {
		out[i] = s.ID
	}
	return out
}
