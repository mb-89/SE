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
const changeUse = `se change add "<idea>" --enters <step> | enter <CR> now|gate | drop <CR> --reason "<why>"`

// Change is `se change add|enter|drop` (C34): it keeps an idea for an earlier step as a change request with the step it
// enters, and with the person's word on when it goes in (F37.b).
func Change(x sio.IO, args []string) cli.Answer {
	if Mode(x) != "SE" {
		return Foreign(x, "SE keeps no change requests here", "")
	}
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return unreadable(err, "check "+ModelPath)
	}
	switch {
	case len(args) >= 2 && args[0] == "add" && strings.TrimSpace(args[1]) != "" && !strings.HasPrefix(args[1], "-"):
		return add(x, model, args[1], args[2:])
	case len(args) == 3 && args[0] == "enter":
		return enter(x, model, args[1], args[2])
	case len(args) == 4 && args[0] == "drop" && args[2] == "--reason" && strings.TrimSpace(args[3]) != "":
		return drop(x, args[1], args[3])
	}
	const words = "se change takes add, enter or drop"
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

// add writes a new change request, state open, with the next free number (C34 use 4). opts are --enters and the step. It
// commits nothing: the open step stays open.
func add(x sio.IO, model []Step, idea string, opts []string) cli.Answer {
	if len(opts) != 2 || opts[0] != "--enters" {
		return cli.Refuse(errid.CliUsage, "the idea has no place", "name the first step that it changes: "+changeUse)
	}
	enters := opts[1]
	if _, ok := findStep(model, enters); !ok {
		return noStep(model, enters)
	}
	names, err := x.Files.List(wstate.ChangesDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail(errid.StateRead, "cannot read "+wstate.ChangesDir+" ("+err.Error()+")", "run se change add again")
	}
	n := 0
	for _, name := range names {
		n = max(n, wstate.RequestNumber(name))
	}
	c := wstate.Request{ID: fmt.Sprintf("CR-%d", n+1), Enters: enters, State: "open", Idea: idea}
	if a, ok := writeChange(x, c, nil, c.Text(), "add"); !ok {
		return a
	}
	return cli.Result("kept as change request " + c.ID + " (enters at " + enters + ")\n" +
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
		return cli.Refuse(errid.StateChangeClosed, c.ID+" is closed", "keep the idea anew: se change add \"<idea>\" --enters <step>")
	}
	i, no := stepOf(model, c)
	if no != nil {
		return *no
	}
	if word == wstate.Now {
		c.When = wstate.Now
		if a, ok := setKeys(x, c, old, "enter", [2]string{"when", c.When}); !ok {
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
	if a, ok := setKeys(x, c, old, "enter", [2]string{"when", c.When}); !ok {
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
	if a, ok := setKeys(x, c, old, "drop", [2]string{"state", "closed"}, [2]string{"reason", strings.Join(strings.Fields(reason), " ")}); !ok {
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

// setKeys writes the values of the keys into the front matter of the request, whose file was old. Every other line stays.
func setKeys(x sio.IO, c wstate.Request, old []byte, word string, kvs ...[2]string) (cli.Answer, bool) {
	f, _ := keep.Cut(old) // readChange read it
	h, err := keep.Set([]byte(f.Head), kvs...)
	if err != nil {
		if l := (keep.Lost{}); errors.As(err, &l) {
			err = l.Below(1)
		}
		var by []string
		for _, kv := range kvs {
			by = append(by, kv[0]+": "+kv[1])
		}
		return cli.Refuse(errid.StateWrite, "cannot change "+c.Path()+" ("+err.Error()+")", "write there by hand: "+strings.Join(by, "; ")), false
	}
	f.Head = string(h)
	return writeChange(x, c, old, f.Bytes(), word)
}

// ids gives the ids of the steps.
func ids(model []Step) []string {
	out := make([]string, len(model))
	for i, s := range model {
		out[i] = s.ID
	}
	return out
}
