package session

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/process"
	"se/internal/state"
	"se/internal/state/late"
	"se/internal/vc/trail"
)

// This file keeps the yes of the person that ends a step (F8.d). An agent brings the words, and SE writes who wrote them down and
// when. So a row is no act of the person: the issue of the gate lists each one, and the bless of the gate is the proof.

// Decision is one thing that the person decided with a step.
type Decision struct {
	What, Words string
	By, At      string // SE writes them: "session:<id>" or "terminal", and the time
}

// Ending is what the end of a step takes along.
type Ending struct {
	Late []late.Gate // the reviews of the gates that the step prepares, for a late change
	Said []Decision  // what the person decided, as the agent brings it
	Own  bool        // the person typed the command in a terminal of their own: that is their yes
}

const (
	decidedHead = "# Decided with the person\n\n| Decided | Their words | By | When |\n| --- | --- | --- | --- |\n"
	decidedRow  = "| "
)

// decidedPath is the file of the decisions of the step s, beside the notes of its gate: SE writes no file of an output.
func decidedPath(s state.Step) string { return GateNotes + "decided-" + s.ID + ".md" }

// Decided gives what the person decided with the step s, oldest first.
func Decided(x sio.IO, s state.Step) ([]Decision, error) {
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

// decidedThis says whether the person decided on the output of the step as it is committed now: it is what it was when the step ended
// with their yes.
func decidedThis(x sio.IO, s state.Step) (bool, error) {
	if ds, err := Decided(x, s); err != nil || len(ds) == 0 {
		return false, err
	}
	ends, err := sio.WithTrailer(x.VCS, "HEAD", trail.TrailerStep, 0)
	if err != nil {
		return false, err
	}
	i := slices.IndexFunc(ends, func(c sio.Commit) bool { return c.Trailers.Get(trail.TrailerStep) == s.ID })
	if i < 0 {
		return false, nil
	}
	since, err := x.VCS.Changed(ends[i].ID + "..HEAD")
	return err == nil && !slices.ContainsFunc(since, s.Owned), err
}

// yes checks the end of the step against who ends it: a step with the person needs their yes, and any other takes none.
func yes(s state.Step, with Ending) *cli.Answer {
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
func YesForm(s state.Step) string { return "se " + s.ID + ` --decided "<what>" --yes "<their words>"` }

// WithYou says how a step that the person ends is done, for the agent; "" for any other step.
func WithYou(s state.Step) string {
	if s.End != process.EndYes {
		return ""
	}
	return "; this step is done with the person: ask what you lack, show the output, and end it with their own words: " + YesForm(s)
}

// decide adds the decisions to the file of the step and gives its path; "" for a step that the person does not end. undo puts the
// file back when the commit fails.
func decide(x sio.IO, s state.Step, with Ending) (p string, undo func() error, err error) {
	undo = func() error { return nil }
	if s.End != process.EndYes {
		return "", undo, nil
	}
	p = decidedPath(s)
	was, err := x.Files.Read(p)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", undo, err
	}
	by, said := "session:"+x.Harness.Caller(x.Env).Chat, with.Said
	if len(said) == 0 {
		by, said = "terminal", []Decision{{What: "the output of the step", Words: "se " + s.ID}}
	}
	at := x.Clock.Now().UTC().Format(time.RFC3339)
	var rows []string
	for _, d := range said {
		row := []string{d.What, d.Words, by, at}
		for i, c := range row {
			row[i] = strings.ReplaceAll(strings.Join(strings.Fields(c), " "), "|", `\|`)
		}
		rows = append(rows, decidedRow+strings.Join(row, " | ")+" |")
	}
	now := withRows(was, rows)
	if err := keep.Replace(x.Files, p, process.ModuleName, was, now); err != nil {
		return "", undo, err
	}
	return p, func() error { // where another hand wrote since then, its text stays
		if was != nil {
			return keep.Replace(x.Files, p, process.ModuleName, now, was)
		}
		is, err := x.Files.Read(p)
		if err != nil || !bytes.Equal(is, now) {
			return err
		}
		return x.Files.Remove(p, process.ModuleName)
	}, nil
}

// withRows gives the page of the decisions with the rows behind the last one of its table. What a person wrote around it stays.
func withRows(page []byte, rows []string) []byte {
	text := string(page)
	if text == "" {
		text = decidedHead
	}
	eol := keep.EOL(text)
	lines := strings.SplitAfter(text, "\n")
	at := slices.IndexFunc(lines, func(l string) bool { return strings.HasSuffix(strings.TrimRight(l, "\r\n"), "| --- |") })
	if at < 0 { // the person took the table out
		lines, at = append(lines, eol, keep.Like(text, decidedHead)), len(lines)+1
	}
	for at++; at < len(lines) && strings.HasPrefix(lines[at], "|"); at++ {
	}
	if !strings.HasSuffix(lines[at-1], "\n") {
		lines[at-1] += eol
	}
	return []byte(strings.Join(lines[:at], "") + strings.Join(rows, eol) + eol + strings.Join(lines[at:], ""))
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
