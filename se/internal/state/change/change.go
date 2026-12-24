// Package change is se change: an idea for an earlier step, kept as a change request until it goes in.
package change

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
	"se/internal/io/programs/quote"
	"se/internal/keep"
	"se/internal/resolve/spelling"
	"se/internal/state"
	"se/internal/state/late"
	"se/internal/state/session"
	wstate "se/internal/work/state"
)

// changeUse is how se change is typed.
const changeUse = `se change add "<idea>" --enters <step> | add "<idea>" --changes <id>,<id> | enter <CR> now|gate | suspects <CR> | gates <CR> | drop <CR> --reason "<why>"`

// Run is `se change add|enter|suspects|gates|drop` (C34): it keeps an idea for an earlier step as a change request with
// the earliest step it touches, and with the person's word on when it goes in (F37.b). It names what the change makes suspect
// and the review each gate it crosses needs, from the traces (C30).
func Run(x sio.IO, args []string, items state.Items) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE keeps no change requests here", "")
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return session.Unreadable(err, "check "+state.ModelPath)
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
		rework, check := late.Suspects(c.Changes, all)
		if args[0] == "suspects" {
			return cli.Result(suspectLines(later, rework, check, all))
		}
		return cli.Result(gateLines(later, c, rework, check, all))
	}
	const words = "se change takes add, enter, suspects, gates or drop"
	if len(args) == 1 && !strings.HasPrefix(args[0], "-") { // a plain idea: the add command with it, at the next step
		enters := "<step>"
		if st, err := session.ReadStatus(x); err == nil && st.Next != nil {
			enters = st.Next.ID
		}
		return cli.Refuse(errid.CliUsage, words, "se change add "+ideaWord(args[0])+" --enters "+enters)
	}
	return cli.Refuse(errid.CliUsage, words, changeUse)
}

// stepOf gives the place in the model of the step that the request enters, else the refusal.
func stepOf(model []state.Step, c wstate.Request) (int, *cli.Answer) {
	i := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == c.Enters })
	if i < 0 {
		a := cli.Refuse(errid.StateStepUnknown, c.ID+" enters at "+c.Enters+", no step of the process model", "set enters in "+c.Path()+" to a step id")
		return i, &a
	}
	return i, nil
}

// ideaWord gives the words of an idea as one word of a line to type: in double quotes, as people write them, where the shell reads nothing in them.
func ideaWord(idea string) string {
	if strings.ContainsAny(idea, "$`\"\\!") {
		return quote.Word(idea)
	}
	return `"` + idea + `"`
}

// earliest gives the first step, in the order of the model, that owns the file of one of the items ids. A gate is no
// place for a change: it owns only its report.
func earliest(model []state.Step, ids []string, items state.Items, x sio.IO, idea string) (state.Step, *cli.Answer) {
	no := func(a cli.Answer) (state.Step, *cli.Answer) { return state.Step{}, &a }
	again := "se change add " + ideaWord(idea) + " --enters <step>"
	if len(ids) == 0 {
		return no(cli.Refuse(errid.CliUsage, "--changes names no item", "name the items that the idea changes, or give the step: "+again))
	}
	all, err := items(x)
	if err != nil {
		return no(cli.Fail(errid.StateRead, "cannot read the trace data ("+err.Error()+")", "run se change add again"))
	}
	first := len(model)
	for _, id := range ids {
		i := slices.IndexFunc(all, func(it state.Item) bool { return it.ID == id })
		if whole, part, ok := strings.Cut(id, "."); i < 0 && ok && len(part) == 1 { // F37.b is a part of F37
			i = slices.IndexFunc(all, func(it state.Item) bool { return it.ID == whole })
		}
		if i < 0 {
			var known []string
			for _, it := range all {
				known = append(known, it.ID)
			}
			fix := again
			if near := spelling.Closest(id, known); len(near) > 0 {
				fix = "use " + strings.Join(near, " or ") + ", or give the step: " + again
			}
			return no(cli.Refuse(errid.ChecksTraceUnknown, "nothing has the ID "+id, fix))
		}
		at := slices.IndexFunc(model, func(s state.Step) bool { return !s.Gate && s.Owned(all[i].Path) })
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
func add(x sio.IO, model []state.Step, idea string, opts []string, items state.Items) cli.Answer {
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
		if _, ok := state.Find(model, enters); !ok {
			return session.NoStep(model, enters)
		}
	}
	says := ""
	if named {
		s, no := earliest(model, changes, items, x, idea)
		if no != nil {
			return *no
		}
		at := func(id string) int { return slices.IndexFunc(model, func(s state.Step) bool { return s.ID == id }) }
		if enters != "" && at(enters) > at(s.ID) {
			var words []string
			for _, id := range changes {
				words = append(words, quote.Word(id))
			}
			return cli.Refuse(errid.StateStepUnknown, enters+" is too late: "+strings.Join(changes, ", ")+" is changed at "+s.ID+" already",
				"se change add "+ideaWord(idea)+" --changes "+strings.Join(words, ","))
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
	c := wstate.Request{Enters: enters, State: "open", Changes: changes, Idea: idea}
	for { // another session can take the number in between
		names, err := x.Files.List(wstate.ChangesDir)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return cli.Fail(errid.StateRead, "cannot read "+wstate.ChangesDir+" ("+err.Error()+")", "run se change add again")
		}
		n := 0
		for _, name := range names {
			n = max(n, wstate.RequestNumber(name))
		}
		c.ID = fmt.Sprintf("CR-%d", n+1)
		if err = keep.Replace(x.Files, c.Path(), session.Owner, nil, c.Text()); err == nil {
			break
		}
		if !errors.Is(err, keep.ErrChanged) {
			return notWritten(c, err, "add")
		}
	}
	ask := "ask the person: now, or at the next gate? then se change enter " + c.ID + " now, or se change enter " + c.ID + " gate"
	if !slices.ContainsFunc(model, func(s state.Step) bool { return s.Gate }) { // the small process has none
		ask = "ask the person when it goes in; on their word, se change enter " + c.ID + " now"
	}
	return cli.Result("kept as change request " + c.ID + " (enters at " + enters + ")\n" + says + ask)
}

// writeChange writes now over the file of the request, which was was.
func writeChange(x sio.IO, c wstate.Request, was, now []byte, word string) (cli.Answer, bool) {
	if err := keep.Replace(x.Files, c.Path(), session.Owner, was, now); err != nil {
		return notWritten(c, err, word), false
	}
	return cli.Answer{}, true
}

func notWritten(c wstate.Request, err error, word string) cli.Answer {
	return cli.Fail(errid.StateWrite, "cannot write "+c.Path()+" ("+err.Error()+")", "run se change "+word+" again")
}

// enter keeps the person's word on when the request goes in: now, or at the next gate, which it names, so that a gate that
// passes unseen does not lose the request.
func enter(x sio.IO, model []state.Step, id, word string) cli.Answer {
	c, old, a, ok := readChange(x.Files, id)
	if !ok {
		return a
	}
	if word != wstate.Now && word != "gate" {
		return cli.Refuse(errid.CliUsage, word+" is no time to enter", "ask the person, then se change enter "+quote.Word(id)+" now, or se change enter "+quote.Word(id)+" gate")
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
		if a, ok := setKeys(x, c, old, "enter", [2]string{"when", c.When}); !ok {
			return a
		}
		return cli.Result(fmt.Sprintf("write %s into %s now, in %s; what rests on it follows\nwhen that is done: se change drop %s --reason \"it is in\"",
			c.ID, c.Enters, strings.Join(model[i].Owns, ", "), c.ID))
	}
	st, err := wstate.Read(state.Work(model), x.VCS, x.Files)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the states of the steps ("+err.Error()+")", "run se change enter again")
	}
	gate := st.NextGate(state.Work(model))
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
		return c, nil, cli.Refuse(errid.StateChangeUnknown, "no change request "+id, "use "+strings.Join(spelling.Closest(id, known), " or ")), false
	}
	if err != nil {
		return c, nil, cli.Fail(errid.StateRead, "cannot read "+c.Path()+" ("+err.Error()+")", "run the command again"), false
	}
	c, format := wstate.ParseRequest(id, b)
	if err := api.Format(c.Path(), format, wstate.ChangeFormat); err != nil {
		return c, nil, session.Unreadable(err, "check "+c.Path()), false
	}
	return c, b, cli.Answer{}, true
}

// suspectLines names the suspects of each later step, and then each later chapter without one (C34 use 2, error 1; F37.f):
// "s3: F11 (rework); s6: C04 (check); not reached: chapter 8". A step of no chapter stands for itself, and a gate is no
// chapter.
func suspectLines(later []state.Step, rework, check map[string]bool, all []state.Item) string {
	var parts, unreached []string
	reached := map[int]bool{}
	var free []state.Step // the steps with no suspect, without the gates
	for _, s := range later {
		var r, c []string
		for _, it := range all {
			if s.Owned(it.Path) && rework[it.ID] {
				r = append(r, it.ID)
			}
			if s.Owned(it.Path) && check[it.ID] {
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
func gateLines(later []state.Step, c wstate.Request, rework, check map[string]bool, all []state.Item) string {
	var lines, delta, tools []string
	var changed, reached []state.Item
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
	for _, kind := range []string{"requirement", "interface", "budget", late.KindDecision} {
		if slices.ContainsFunc(slices.Concat(changed, reached), func(it state.Item) bool { return it.Kind == kind }) {
			touched = append(touched, kind)
		}
	}
	for _, s := range later {
		if !s.Gate {
			continue
		}
		switch size, why := late.SizeOf(s, changed, reached); size {
		case late.SizeFull:
			lines = append(lines, "gate "+s.ID+" "+strings.TrimSuffix(strings.TrimPrefix(why, "the "), "changed")+"changes: full review of gate "+s.ID)
		case late.SizeDelta:
			delta = append(delta, s.ID)
		default:
			tools = append(tools, s.ID)
		}
	}
	if len(delta) > 0 {
		lines = append(lines, "delta review: "+strings.Join(delta, ", ")+" ("+strings.Join(touched, ", ")+" touched); the checks alone where the text of its chapter stays as it is")
	}
	if len(tools) > 0 {
		lines = append(lines, "tools only: "+strings.Join(tools, ", "))
	}
	if len(lines) == 0 {
		return "no gate after " + c.Enters + ": no review"
	}
	return strings.Join(lines, "\n")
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
