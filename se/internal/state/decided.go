package state

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/process"
	"se/internal/settings"
	wstate "se/internal/work/state"
)

// This file keeps the yes of the person that ends a step (F8.d). SE finds the words in the session itself: an agent only
// names them. Whether they mean a yes, the agent decides. So the row keeps them, and the person can read it before they pass the gate.

// Decision is one thing that the person decided with a step.
type Decision struct {
	What, Words string
	By, At      string // SE writes them: "session:<id>" or "terminal", and the time
	Seen        string // the text and the inputs that they saw, as a hash (seenOf)
}

// Ending is what the end of a step takes along.
type Ending struct {
	Said []Decision // what the person decided, as the agent brings it
	Own  bool       // the person typed the command in a terminal of their own: that is their yes
}

const (
	decidedHead = "# Decided with the person\n\n| Decided | Their words | By | When | Of the text |\n| --- | --- | --- | --- | --- |\n"
	decidedRow  = "| "
)

// decidedPath is the file of the decisions of the step s, beside the notes of its gate: SE writes no file of an output.
func decidedPath(s Step) string { return wstate.DecidedFiles + s.ID + ".md" }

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
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if !strings.HasPrefix(l, decidedRow) {
			continue
		}
		cs := strings.Split(strings.ReplaceAll(strings.Trim(strings.TrimSpace(l), "|"), `\|`, "\x00"), "|")
		for i, c := range cs {
			cs[i] = strings.TrimSpace(strings.ReplaceAll(c, "\x00", "|"))
		}
		if len(cs) != 5 {
			continue
		}
		if _, err := time.Parse(time.RFC3339, cs[3]); err == nil { // else it is the head
			out = append(out, Decision{cs[0], cs[1], cs[2], cs[3], cs[4]})
		}
	}
	return out, nil
}

// decidedThis says whether the newest answer of the person is one to this text of the step with these inputs (seen). A squash, a
// merge or a commit by hand can take the mark of the step away or bring another text, so no commit is asked.
func decidedThis(x sio.IO, s Step, seen string) (bool, error) {
	ds, err := Decided(x, s)
	return len(ds) > 0 && ds[len(ds)-1].Seen == seen, err
}

// seenOf names what the person saw: the output of the step in f, and its inputs by their hash.
func seenOf(f sio.Files, s Step, inputs string) (string, error) {
	output, err := outputHash(f, s)
	sum := sha256.Sum256([]byte(output + "\n" + inputs))
	return hex.EncodeToString(sum[:8]), err
}

// yes checks the end of the step against who ends it: a step with the person needs their own words, and any other takes none.
// SE looks for the words in the session (settings.Words), and puts the person's message in the place of the agent's copy.
func yes(x sio.IO, s Step, with *Ending) *cli.Answer {
	switch {
	case s.End != process.EndYes && len(with.Said) > 0:
		a := cli.Refuse(errid.CliUsage, "step "+s.ID+" does not end with a yes in the chat; nothing committed", "se "+s.ID)
		return &a
	case s.End != process.EndYes, with.Own:
		return nil
	}
	named := ""
	if len(with.Said) > 0 {
		named = with.Said[0].Words
		if slices.ContainsFunc(with.Said, func(d Decision) bool { return d.Words != named }) {
			a := cli.Refuse(errid.CliUsage, "the decisions name different words; nothing committed", "give each --yes the whole newest message of the person")
			return &a
		}
	}
	cause := "step " + s.ID + " waits for the yes of the person; nothing committed"
	own := "the person types se " + s.ID + " in a terminal of their own"
	said, err := word(x, s, named)
	switch {
	case err != nil:
		a := cli.Refuse(errid.StateStepIncomplete, cause+" ("+err.Error()+")", own)
		return &a
	case said.NeedsPerson:
		if len(said.Lines) > 0 {
			cause += ": " + strings.Join(said.Lines, "; ")
		}
		a := cli.Refuse(errid.StateStepIncomplete, cause, "show them the output and name what they decide; end your message with the question below, word for word, and end your turn. "+
			"When they answered and mean yes: "+YesForm(s)+". Where SE sees no session, "+own+". The setting "+process.WithKey+" says which steps are done so. The question: "+said.Text)
		return &a
	}
	with.Said = slices.Clone(with.Said)
	for i := range with.Said {
		with.Said[i].Words = said.Text
	}
	return nil
}

// word asks the daemon for the words of the person that end the step with its output of now.
func word(x sio.IO, s Step, named string) (*msg.Answer, error) {
	if x.Hub == nil {
		return nil, errors.New("SE's server does not run, so nobody heard the person")
	}
	p, err := x.Hub.Port(process.ModuleName)
	if err != nil {
		return nil, err
	}
	output, err := outputHash(x.Files, s)
	if err != nil {
		return nil, err
	}
	args := map[string]any{"step": s.ID, "label": s.Label(), "output": output}
	if named != "" {
		args["words"] = named
	}
	got, err := p.Call(settings.WordName, &msg.Request{Kind: settings.WordName, Args: args, Actor: "agent", Session: x.Harness.Caller(x.Env).Chat})
	if err != nil {
		return nil, err
	}
	if len(got) == 1 {
		if a, ok := got[0].(*msg.Answer); ok {
			return a, nil
		}
	}
	return nil, errors.New("SE's server gave no answer")
}

// outputHash gives the hash of the files of the step as they are on the disk.
func outputHash(f sio.Files, s Step) (string, error) {
	h := sha256.New()
	var walk func(p string) error
	walk = func(p string) error {
		b, err := f.Read(p)
		if err == nil {
			b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) // Git on Windows can write other line ends
			fmt.Fprintf(h, "%s %d\n%s", p, len(b), b)
			return nil
		}
		names, lerr := f.List(p)
		if errors.Is(err, sio.ErrNotFound) && len(names) == 0 {
			return nil
		}
		if lerr != nil {
			return err
		}
		for _, n := range slices.Sorted(slices.Values(names)) {
			if err := walk(p + "/" + path.Base(n)); err != nil {
				return err
			}
		}
		return nil
	}
	for _, p := range s.Owns {
		if err := walk(strings.TrimSuffix(p, "/")); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// YesForm is the command that ends a step with the yes of the person.
func YesForm(s Step) string {
	return "se " + s.ID + ` --decided "<what>" --yes "<their whole message>"`
}

// WithYou says how a step that the person ends is done, for the agent; "" for any other step.
func WithYou(s Step) string {
	if s.End != process.EndYes {
		return ""
	}
	return "; this step is done with the person: ask what you lack, show the output, and end it with their own words; se " + s.ID + " gives the question to ask"
}

// privateList gives the check that takes tokens, addresses and the person's own private words out of what they said.
func privateList(x sio.IO) (*private.List, error) {
	read := func(p string) ([]byte, error) {
		b, err := x.Files.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			return nil, fs.ErrNotExist
		}
		return b, err
	}
	at := ""
	if b, err := x.Files.Read(settings.ProjectFile); err == nil {
		es, _ := settings.ParseProject(b)
		at, _ = es[private.KeyList].Value.(string)
	}
	return private.Load(private.Config{List: at}, x.Home, read)
}

// decide adds the decisions to the file of the step and gives its path; "" for a step that the person does not end. undo puts the
// file back when the commit fails.
func decide(x sio.IO, s Step, with Ending, inputs string) (p string, undo func(), err error) {
	undo = func() {}
	if s.End != process.EndYes {
		return "", undo, nil
	}
	p = decidedPath(s)
	was, err := x.Files.Read(p)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", undo, err
	}
	seen, err := seenOf(x.Files, s, inputs)
	if err != nil {
		return "", undo, err
	}
	clean, err := privateList(x)
	if err != nil {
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
		what, _ := clean.Scrub(d.What) // the file goes into the repository
		words, _ := clean.Scrub(d.Words)
		row := []string{what, words, by, at, seen}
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
