package state

import (
	"errors"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/process"
)

// This file keeps the yes of the person that ends a step (F8.d). An agent brings the words, and SE writes who wrote them down and
// when. So a row is no proof that the person said it. The person reads the rows before they pass the gate.

// Decision is one thing that the person decided with a step.
type Decision struct {
	What, Words string
	By, At      string // SE writes them: "session:<id>" or "terminal", and the time
}

// Ending is what the end of a step takes along.
type Ending struct {
	Said []Decision // what the person decided, as the agent brings it
	Own  bool       // the person typed the command in a terminal of their own: that is their yes
}

const (
	decidedHead = "# Decided with the person\n\n| Decided | Their words | By | When |\n| --- | --- | --- | --- |\n"
	decidedRow  = "| "
)

// decidedPath is the file of the decisions of the step s, beside the notes of its gate: SE writes no file of an output.
func decidedPath(s Step) string { return GateNotes + "decided-" + s.ID + ".md" }

// Decided gives what the person decided with the step s, oldest first.
func Decided(x sio.IO, s Step) ([]Decision, error) {
	b, err := x.Files.Read(decidedPath(s))
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Decision
	_, rows, _ := strings.Cut(strings.ReplaceAll(string(b), "\r\n", "\n"), "| --- |\n")
	for _, l := range strings.Split(rows, "\n") {
		if !strings.HasPrefix(l, decidedRow) {
			continue
		}
		cs := strings.Split(strings.ReplaceAll(strings.Trim(strings.TrimSpace(l), "|"), `\|`, "\x00"), "|")
		for i, c := range cs {
			cs[i] = strings.TrimSpace(strings.ReplaceAll(c, "\x00", "|"))
		}
		if len(cs) == 4 {
			out = append(out, Decision{cs[0], cs[1], cs[2], cs[3]})
		}
	}
	return out, nil
}

// decidedThis says whether the person decided on the output of the step as it is committed now: no commit after the one with their
// newest decision changed it.
func decidedThis(x sio.IO, s Step) (bool, error) {
	if ds, err := Decided(x, s); err != nil || len(ds) == 0 {
		return false, err
	}
	log, err := x.VCS.Log("HEAD")
	if err != nil {
		return false, err
	}
	for _, c := range log {
		if slices.Contains(c.Files, decidedPath(s)) {
			return true, nil
		}
		if slices.ContainsFunc(c.Files, s.owned) {
			return false, nil
		}
	}
	return false, nil
}

// yes checks the end of the step against who ends it: a step with the person needs their yes, and any other takes none.
func yes(s Step, with Ending) *cli.Answer {
	switch {
	case s.End != process.EndYes && len(with.Said) > 0:
		a := cli.Refuse(errid.CliUsage, "step "+s.ID+" does not end with a yes in the chat; nothing committed", "se "+s.ID)
		return &a
	case s.End != process.EndYes, with.Own, len(with.Said) > 0:
		return nil
	}
	a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" waits for the yes of the person; nothing committed",
		"show them the output and name what they decide; then "+YesForm(s))
	return &a
}

// YesForm is the command that ends a step with the yes of the person.
func YesForm(s Step) string { return "se " + s.ID + ` --decided "<what>" --yes "<their words>"` }

// WithYou says how a step that the person ends is done, for the agent; "" for any other step.
func WithYou(s Step) string {
	if s.End != process.EndYes {
		return ""
	}
	return "; this step is done with the person: ask what you lack, show the output, and end it with their own words: " + YesForm(s)
}

// decide adds the decisions to the file of the step and gives its path; "" for a step that the person does not end. undo puts the
// file back when the commit fails.
func decide(x sio.IO, s Step, with Ending) (p string, undo func(), err error) {
	undo = func() {}
	if s.End != process.EndYes {
		return "", undo, nil
	}
	p = decidedPath(s)
	was, err := x.Files.Read(p)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", undo, err
	}
	by, said := "session:"+x.Harness.Caller(x.Env).Chat, with.Said
	if with.Own {
		by = "terminal"
	}
	if len(said) == 0 {
		said = []Decision{{What: "the output of the step", Words: "se " + s.ID}}
	}
	text := string(was)
	if text == "" {
		text = decidedHead
	}
	at := x.Clock.Now().UTC().Format(time.RFC3339)
	for _, d := range said {
		row := []string{d.What, d.Words, by, at}
		for i, c := range row {
			row[i] = strings.ReplaceAll(strings.Join(strings.Fields(c), " "), "|", `\|`)
		}
		text = strings.TrimRight(text, "\n") + "\n" + decidedRow + strings.Join(row, " | ") + " |\n"
	}
	if err := x.Files.Write(p, []byte(text), process.ModuleName); err != nil {
		return "", undo, err
	}
	return p, func() {
		if was == nil {
			_ = x.Files.Remove(p, process.ModuleName)
			return
		}
		_ = x.Files.Write(p, was, process.ModuleName)
	}, nil
}

// Said reads the pairs --decided "<what>" --yes "<their words>"; false for any other form.
func Said(args []string) ([]Decision, bool) {
	var out []Decision
	for ; len(args) >= 4 && args[0] == "--decided" && args[2] == "--yes"; args = args[4:] {
		if slices.ContainsFunc([]string{args[1], args[3]}, func(s string) bool { return strings.TrimSpace(s) == "" }) {
			return nil, false
		}
		out = append(out, Decision{What: args[1], Words: args[3]})
	}
	return out, len(args) == 0
}
