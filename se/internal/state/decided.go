package state

import (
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
	seen string     // the text and the inputs that they saw (seenOf)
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

// seenOf names what the person sees: the output of the step as it is now, and its inputs.
func seenOf(x sio.IO, model []Step, s Step) (string, error) {
	f := wstate.InGit(x.VCS, x.Files)
	_, in, err := Inputs(f, model, s)
	if err != nil {
		return "", err
	}
	_, out, err := Inputs(noList{f}, model, Step{Inputs: []string{s.ID}})
	sum := sha256.Sum256([]byte(out + "\n" + in))
	return hex.EncodeToString(sum[:8]), err
}

// noList is the files without the list of the documents, which SE writes at the end of a step.
type noList struct{ sio.Files }

func (n noList) List(p string) ([]string, error) {
	names, err := n.Files.List(p)
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return path.Join(p, path.Base(name)) == manifestPath }), err
}

// atHead is the files of the project with its process as the last commit has it.
type atHead struct {
	sio.Files
	g sio.VersionControl
}

func (h atHead) Read(p string) ([]byte, error) {
	if !strings.HasPrefix(p, processDir+"/") {
		return h.Files.Read(p)
	}
	return h.g.Show("HEAD", p)
}

func (h atHead) List(p string) ([]string, error) {
	if strings.TrimSuffix(p, "/") != processDir {
		return h.Files.List(p)
	}
	all, err := h.g.Files("HEAD")
	var out []string
	for _, f := range all {
		if path.Dir(f) == processDir {
			out = append(out, path.Base(f))
		}
	}
	return out, err
}

// strict gives the step as the person ends it when the process of the last commit says so: an edit of the process that no commit
// has takes no step away from them.
func strict(x sio.IO, s Step) Step {
	changed, err := changes(x.VCS)
	if err != nil || !slices.ContainsFunc(changed, func(p string) bool { return strings.HasPrefix(p, processDir+"/") }) {
		return s
	}
	if was, err := Model(atHead{x.Files, x.VCS}, x.VCS); err == nil {
		if old, ok := findStep(was, s.ID); ok && old.End == process.EndYes {
			s.End = process.EndYes
		}
	}
	return s
}

// yes checks the end of the step against who ends it: a step with the person needs their own words, and any other takes none.
// SE looks for the words in the session (settings.Words), and puts the person's message in the place of the agent's copy.
func yes(x sio.IO, model []Step, s Step, with *Ending) *cli.Answer {
	refuse := func(cause, remedy string) *cli.Answer {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" waits for the yes of the person; nothing committed: "+cause, remedy)
		return &a
	}
	if s.End != process.EndYes {
		if len(with.Said) > 0 {
			a := cli.Refuse(errid.CliUsage, "step "+s.ID+" does not end with a yes in the chat; nothing committed", "se "+s.ID)
			return &a
		}
		return nil
	}
	var err error
	if with.seen, err = seenOf(x, model, s); err != nil {
		a := cli.Fail(errid.StateRead, "cannot read the files of step "+s.ID+" ("+err.Error()+")", "run se "+s.ID+" again")
		return &a
	}
	if with.Own {
		return nil
	}
	named := ""
	if len(with.Said) > 0 {
		named = with.Said[0].Words
		if slices.ContainsFunc(with.Said, func(d Decision) bool { return d.Words != named }) {
			return refuse("the decisions name different words", "give the whole newest message of the person after each --yes")
		}
	}
	const own = "the person types se %s in a terminal of their own"
	said, err := process.Word(x, s.ID, s.Label(), with.seen, named)
	switch {
	case err != nil:
		return refuse(err.Error(), fmt.Sprintf(own, s.ID))
	case said.NeedsPerson:
		cause := strings.Join(said.Lines, "; ")
		remedy := "show them the text, name what they decide, and end your message with this question, word for word: " + said.Text +
			" When they answered and mean yes: " + YesForm(s)
		if cause == settings.Unheard {
			remedy += ". Does SE say so again after their answer? Then " + fmt.Sprintf(own, s.ID)
		}
		return refuse(cause, remedy)
	case len(said.Lines) > 0:
		return refuse(strings.Join(said.Lines, "; "), YesForm(s)+": "+said.Text)
	}
	with.Said = slices.Clone(with.Said)
	for i := range with.Said {
		with.Said[i].Words = said.Text
	}
	return nil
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
	return "; this step is done with the person: ask what you lack, show the output, and end it with their own words; se " + s.ID + " gives the question to ask, and for a text that is committed already: se step done " + s.ID + ` --reason "<why>"`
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
		row := []string{what, words, by, at, with.seen}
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

// Held says whether the output of the step is committed.
func Held(x sio.IO, s Step) bool {
	ok, err := held(x.VCS, s)
	return ok && err == nil
}
