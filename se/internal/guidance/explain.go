package guidance

import (
	"errors"
	"fmt"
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
// refusal (C27 error 1).
func Explain(x sio.IO) cli.Answer {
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
	if len(loaded) == 0 && next != "" {
		return cli.Result("loaded for this step: nothing for " + next + "; follow the answer of se " + next)
	}
	if len(loaded) == 0 {
		return cli.Refuse(errid.GuidanceNoStep, "no step open; explain works once a step starts", "start the next step (se <step>), then run se explain")
	}
	parts := make([]string, len(loaded))
	for i, e := range loaded {
		parts[i] = fmt.Sprintf("%s %s (why: %s, source: %s)", e.kind, e.name, e.why, e.source)
	}
	return cli.Result("loaded for this step: " + strings.Join(parts, ", "))
}
