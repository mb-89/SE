package guidance

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/state"
)

const (
	// ledgerPath is the load ledger (C41, ledger/1): the guidance loaded in each chat, with why and source.
	ledgerPath   = ".se/load-ledger"
	ledgerFormat = "ledger/1"
	ledgerHead   = "# format: " + ledgerFormat
)

// entry is one note in the load ledger: the chat ("" for the person's calls), the step, the kind and name of the
// note, why it was loaded and where it came from. One line each, the fields split by tabs.
type entry struct{ chat, step, kind, name, why, source string }

func (e entry) line() string {
	f := []string{e.chat, e.step, e.kind, e.name, e.why, e.source}
	for i := range f {
		f[i] = strings.Join(strings.Fields(f[i]), " ") // no tab or line break in a field
	}
	return strings.Join(f, "\t")
}

// ledger reads the load ledger: the entries of every chat. No ledger: none.
func ledger(b []byte) ([]entry, error) {
	if b == nil {
		return nil, nil
	}
	ls := strings.Split(strings.TrimRight(keep.LF(string(b)), "\n"), "\n")
	format, _ := strings.CutPrefix(ls[0], "# format: ")
	if err := api.Format(ledgerPath, strings.TrimSpace(format), ledgerFormat); err != nil {
		return nil, err
	}
	var out []entry
	for i, l := range ls[1:] {
		f := strings.Split(l, "\t")
		if len(f) != 6 {
			return nil, api.Unreadable{Path: ledgerPath, Format: ledgerFormat, Cause: fmt.Sprintf("line %d: %q", i+2, l)}
		}
		out = append(out, entry{f[0], f[1], f[2], f[3], f[4], f[5]})
	}
	return out, nil
}

// load puts the notes of a step into the caller's chat's part of the ledger, in place of what was there: the
// ledger says what is loaded for this step (C27).
func load(x sio.IO, step string, notes []entry) error {
	chat := x.Harness.Caller(x.Env).Chat
	return x.Files.Update(ledgerPath, owner, func(old []byte) ([]byte, error) {
		kept, err := ledger(old)
		if err != nil {
			return nil, err
		}
		lines := []string{ledgerHead}
		for _, e := range kept {
			if e.chat != chat {
				lines = append(lines, e.line())
			}
		}
		for _, e := range notes {
			e.chat = chat
			lines = append(lines, e.line())
		}
		return []byte(strings.Join(lines, "\n") + "\n"), nil
	})
}

// Explain is `se explain` (C27): the guidance loaded for this step in the caller's chat, from the load ledger:
// "loaded for this step: skill interfaces (why: ..., source: ...), rule chk-029 (...)". Where the harness sent no
// load event and the chat has none in the ledger, the guidance of the open step's context (C15). No step open: a
// refusal (C27 error 1). With a step it says what that one has. A step model is named as the way of the step: the agent gets
// it with the step context, and se <step> -h shows it.
func Explain(x sio.IO, args ...string) cli.Answer {
	if len(args) > 1 {
		return cli.Refuse(errid.CliUsage, "se explain takes one step", "se explain "+args[0])
	}
	if len(args) == 1 {
		return explainStep(x, args[0])
	}
	b, err := x.Files.Read(ledgerPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail(errid.StateRead, "cannot read "+ledgerPath+" ("+err.Error()+")", "check the file and run se explain again")
	}
	all, err := ledger(b)
	if id, cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, remedy)
	}
	chat := x.Harness.Caller(x.Env).Chat
	var loaded []entry
	next := "" // the one step whose guidance is asked for, when the chat loaded none
	for _, e := range all {
		if e.chat == chat {
			loaded = append(loaded, e)
		}
	}
	if len(loaded) == 0 {
		st, _ := state.ReadStatus(x) // a state it cannot read has no open step
		steps := st.Open
		if len(steps) == 0 && st.Next != nil { // se <step> opens nothing: the step SE names as next is the one at work
			steps = []string{st.Next.ID}
		}
		if len(steps) == 1 {
			next = steps[0]
		}
		for _, step := range steps {
			ns, _, err := notes(x, step)
			if err != nil {
				return cli.Fail(errid.GuidanceBroken, "cannot read the installed guidance ("+err.Error()+")", "RUNME setup repair")
			}
			loaded = append(loaded, ns...)
		}
	}
	if next != "" {
		return said(x, next, loaded)
	}
	if len(loaded) == 0 {
		return cli.Refuse(errid.GuidanceNoStep, "no step open; explain works once a step starts", "start the next step (se <step>), then run se explain")
	}
	return cli.Result("loaded for this step: " + strings.Join(named(loaded), ", "))
}

// explainStep says what the step has, whatever the chat loaded.
func explainStep(x sio.IO, step string) cli.Answer {
	model, _ := state.Model(x.Files, x.VCS) // a model that does not load has no step
	if !slices.ContainsFunc(model, func(s state.Step) bool { return s.ID == step }) {
		ids := make([]string, len(model))
		for i, s := range model {
			ids[i] = s.ID
		}
		return cli.Refuse(errid.GuidanceNoStep, "no step "+step+" in the process", "name a step, such as "+strings.Join(cli.Closest(step, ids), " or "))
	}
	ns, _, err := notes(x, step)
	if err != nil {
		return cli.Fail(errid.GuidanceBroken, "cannot read the installed guidance ("+err.Error()+")", "RUNME setup repair")
	}
	return said(x, step, ns)
}

// said names the notes ns of the step, and its way when it has one.
func said(x sio.IO, step string, ns []entry) cli.Answer {
	parts := named(ns)
	model, _ := state.Model(x.Files, x.VCS)
	if i := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == step }); i >= 0 && len(model[i].Model) > 0 {
		parts = append(parts, "the way of "+step+" (why: the process says how it is done; se "+step+" -h shows it)")
	}
	if len(parts) == 0 {
		return cli.Result("loaded for this step: nothing for " + step + "; follow the answer of se " + step)
	}
	return cli.Result("loaded for this step: " + strings.Join(parts, ", "))
}

// named gives the notes, each with why it was loaded and its source.
func named(ns []entry) []string {
	out := make([]string, len(ns))
	for i, e := range ns {
		out[i] = fmt.Sprintf("%s %s (why: %s, source: %s)", e.kind, e.name, e.why, e.source)
	}
	return out
}
