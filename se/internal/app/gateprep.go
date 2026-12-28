package app

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/learn/notes"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// This file settles at a gate what somebody noted (PS5.3): the open notes and the points of earlier gates before the
// review, the open questions with its report. The texts of the notes stay on this machine.

// gateOf gives the gate that the step prepares, or false.
func gateOf(model []state.Step, s state.Step) (state.Step, bool) {
	i := slices.IndexFunc(model, func(g state.Step) bool { return g.Gate && slices.Contains(g.Inputs, s.ID) && chapterOf(g) != "" })
	if i < 0 {
		return state.Step{}, false
	}
	return model[i], true
}

var gateID = regexp.MustCompile(`^gate-([0-9]+)$`)

// chapterOf gives the number of the chapter that the gate closes, or "" for a step that closes none.
func chapterOf(g state.Step) string {
	if m := gateID.FindStringSubmatch(g.ID); m != nil {
		return m[1]
	}
	return ""
}

// chapterNumber gives the number of the chapter that the gate closes, 0 for a step that closes none.
func chapterNumber(g state.Step) int {
	n, _ := strconv.Atoi(chapterOf(g))
	return n
}

// notesPath is the report of the notes that the preparation prep settles.
func notesPath(prep string) string { return state.GateNotes + "notes-" + prep + ".md" }

// settled gives the report of the notes at the preparation prep, with its file; an empty one when there is none.
func settled(x sio.IO, prep string) (r notes.Report, file []byte, err error) {
	b, err := x.Files.Read(notesPath(prep))
	if errors.Is(err, sio.ErrNotFound) {
		return notes.Report{At: prep}, nil, nil
	}
	if err != nil {
		return notes.Report{}, nil, err
	}
	r, err = notes.Parse(string(b))
	r.At = prep
	return r, b, err
}

// questions gives the notes of the report that stay an open question.
func questions(r notes.Report) []string {
	var out []string
	for _, e := range r.Entries {
		if e.Disposition == notes.OpenPoint {
			out = append(out, e.Note)
		}
	}
	return out
}

// prepared checks the end of the step s when it prepares a gate: each open note has its answer (F61.g), and each point of an
// earlier gate for this chapter its state (F61.e). It names all that is missing at once, and shows the text of a note only to a
// person. done deletes the notes that have their answer, once the step is committed: before that a refusal would lose them.
func prepared(x sio.IO, s state.Step, model []state.Step, t cli.Term) (done func(cli.Answer) cli.Answer, refused *cli.Answer) {
	same := func(a cli.Answer) cli.Answer { return a }
	g, ok := gateOf(model, s)
	if !ok || state.Mode(x) != "SE" {
		return same, nil
	}
	refuse := func(cause, remedy string) (func(cli.Answer) cli.Answer, *cli.Answer) {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: "+cause, remedy+", then se "+s.ID)
		return nil, &a
	}
	text, err := outputOf(x, s)
	if err != nil {
		return refuse("its output cannot be read ("+err.Error()+")", "check "+state.Places(s))
	}
	unseen, a := followed(x, s, g, model, text)
	if a != nil {
		return nil, a
	}
	if unseen != nil {
		same = func(a cli.Answer) cli.Answer { return a.Warn(unseen.Cause, unseen.Remedy) }
	}
	if lack, err := earlier(x, model, chapterOf(g), text); err != nil {
		return refuse("the reports of the earlier gates cannot be read ("+err.Error()+")", "check their folders")
	} else if len(lack) > 0 {
		return refuse(state.Places(s)+" says nothing of these points for chapter "+chapterOf(g)+": "+strings.Join(lack, "; "),
			`write each into a section "Points from earlier chapters", with done, dropped or open and where one sees it`)
	}
	last, reviewed, err := state.LastSaid(x, g)
	if err != nil {
		return refuse("the last review of "+g.ID+" cannot be read ("+err.Error()+")", "se state")
	}
	var open []notes.Open
	settle := func() error { return nil }
	if !reviewed || last.Word == wstate.Failed { // after another word the repair is no new preparation: a note that came since is for the next gate
		open, settle, err = learn.OpenNotes(x)
	}
	if err != nil {
		return refuse("the open notes cannot be read ("+err.Error()+")", "se status starts SE")
	}
	r, file, err := settled(x, s.ID)
	if err != nil {
		return refuse(notesPath(s.ID)+" cannot be read: "+why(err), "write it as SE drafted it")
	}
	var blank, texts []string
	var now notes.Report // the entries of the open notes: those of an earlier preparation stand in the file and count no more
	var list []*msg.Note
	for _, n := range open {
		list = append(list, &msg.Note{ID: n.ID, Session: n.Session})
		i := slices.IndexFunc(r.Entries, func(e notes.Entry) bool { return e.Note == n.ID })
		if i < 0 {
			blank = append(blank, n.ID)
			continue
		}
		now.Entries = append(now.Entries, r.Entries[i])
	}
	if len(blank) > 0 {
		b, err := r.With(file, blank)
		if err == nil {
			err = x.Files.Write(notesPath(s.ID), b, process.ModuleName)
		}
		if err != nil {
			return refuse("cannot write "+notesPath(s.ID)+" ("+err.Error()+")", "check the folder")
		}
	}
	unread, err := unreadNotes(x, open)
	if err != nil {
		return refuse(shownPath+" cannot be read ("+err.Error()+")", "check the folder")
	}
	show := slices.DeleteFunc(slices.Clone(open), func(n notes.Open) bool { // what has no answer yet, or is dropped with nobody having read it
		i := slices.IndexFunc(now.Entries, func(e notes.Entry) bool { return e.Note == n.ID })
		return !slices.Contains(blank, n.ID) && (!unread[n.ID] || now.Entries[i].Disposition != "" && now.Entries[i].Disposition != dropped)
	})
	switch {
	case len(show) > 0 && ownTerminal(x, t): // a note is private: an agent gets its name only, as from se retro
		for _, n := range show {
			texts = append(texts, n.ID+": "+strings.Join(strings.Fields(n.Text), " "))
		}
		if err := readNow(x, show); err != nil {
			return refuse("cannot write "+shownPath+" ("+err.Error()+")", "check the folder")
		}
		return refuse(count(len(show), "note")+" open before "+g.ID+": "+strings.Join(texts, "; "), "fill "+notesPath(s.ID))
	case len(blank) > 0:
		return refuse(count(len(blank), "note")+" open before "+g.ID+": "+strings.Join(blank, "; "),
			"the person types se "+s.ID+" in a terminal of their own and reads the texts there; fill "+notesPath(s.ID)+" with them")
	}
	for _, e := range now.Entries {
		if e.Disposition == dropped && unread[e.Note] {
			texts = append(texts, e.Note)
		}
	}
	if len(texts) > 0 {
		return refuse(strings.Join(texts, ", ")+" is dropped, and nobody read its text", "the person types se "+s.ID+" in a terminal of their own and reads it there; then drop it, or give it another answer")
	}
	if fs := notes.Check(now, list); len(fs) > 0 {
		var causes []string
		for _, f := range fs {
			causes = append(causes, f.Cause)
		}
		return refuse("the notes before "+g.ID+": "+strings.Join(causes, "; "), "fill "+notesPath(s.ID))
	}
	asks := questions(r)
	if lack := slices.DeleteFunc(slices.Clone(asks), func(id string) bool { return hasName(text, id) }); len(lack) > 0 {
		return refuse(state.Places(s)+" does not hand over the open questions "+strings.Join(lack, ", "), "name each in the section Handover")
	}
	if len(open) == 0 {
		return same, nil
	}
	return func(a cli.Answer) cli.Answer {
		if a = same(a); a.Kind != cli.Done {
			return a
		}
		if err := keepSettled(x, g, open, now); err != nil { // the store deletes each text for good
			return a.Warn("the notes stay open: cannot keep what they said ("+err.Error()+")", "se "+s.ID+" names them again at the next preparation")
		}
		if err := settle(); err != nil {
			return a.Warn("cannot close the settled notes ("+err.Error()+")", "se "+s.ID+" names them again at the next preparation")
		}
		a.Result += "\n" + count(len(open), "note") + " settled, " + count(len(asks), "open question") + " for " + g.ID +
			"; what they said stays on this machine, in " + settledPath
		return a
	}, nil
}

// The notes that a gate preparation settled, on this machine only, for a note is private: which of them a person has read, and
// what each said, with its answer.
const (
	shownPath   = ".se/settled/read.txt"
	settledPath = ".se/settled/notes.md"
)

// dropped is the disposition of a note that nobody does anything with (notes.Dispositions).
const dropped = "dropped"

// unreadNotes gives those of the notes whose text no person has read in a terminal.
func unreadNotes(x sio.IO, open []notes.Open) (map[string]bool, error) {
	b, err := x.Files.Read(shownPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	out := map[string]bool{}
	for _, n := range open {
		out[n.ID] = !slices.Contains(strings.Fields(string(b)), n.ID)
	}
	return out, nil
}

// readNow keeps that a person gets the texts of the notes to read.
func readNow(x sio.IO, shown []notes.Open) error {
	b, err := x.Files.Read(shownPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return err
	}
	for _, n := range shown {
		if !slices.Contains(strings.Fields(string(b)), n.ID) {
			b = append(b, n.ID+"\n"...)
		}
	}
	return x.Files.Write(shownPath, b, process.ModuleName)
}

// keepSettled adds the text of each note to settledPath, with its answer, who gave it and when.
func keepSettled(x sio.IO, g state.Step, open []notes.Open, r notes.Report) error {
	b, err := x.Files.Read(settledPath)
	if errors.Is(err, sio.ErrNotFound) {
		b, err = []byte("# What the settled notes said\n\nOnly on this machine. The newest is the last.\n"), nil
	}
	if err != nil {
		return err
	}
	c := x.Harness.Caller(x.Env)
	by := strings.TrimSpace(c.Said() + " " + c.Chat)
	for _, n := range open {
		i := slices.IndexFunc(r.Entries, func(e notes.Entry) bool { return e.Note == n.ID })
		if i < 0 {
			continue
		}
		e := r.Entries[i]
		b = fmt.Appendf(b, "\n## %s\n\n%s\n\n- answer: %s\n- by: %s, before %s, %s\n", n.ID, strings.TrimSpace(n.Text), e.Disposition, by, g.ID, x.Clock.Now().UTC().Format("2006-01-02 15:04"))
		if why := strings.TrimSpace(e.Fields["reason"]); why != "" {
			b = append(b, "- why: "+why+"\n"...)
		}
	}
	return x.Files.Write(settledPath, b, process.ModuleName)
}

// stepDone is se step done: the preparation of a gate still needs its open notes settled.
func stepDone(x sio.IO, args []string, t cli.Term) cli.Answer {
	done := func(a cli.Answer) cli.Answer { return a }
	if len(args) == 4 && args[0] == "done" && state.Mode(x) == "SE" {
		model, err := state.Model(x.Files, x.VCS) // one that does not load is refused below
		if i := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == args[1] }); err == nil && i >= 0 {
			var refused *cli.Answer
			if done, refused = prepared(x, model[i], model, t); refused != nil {
				return *refused
			}
		}
	}
	return done(state.StepCmd(x, args))
}

// why gives the cause of an error in words.
func why(err error) string {
	var r *msg.Refusal
	if errors.As(err, &r) {
		return r.Cause
	}
	return err.Error()
}

// count gives "1 note" or "3 notes".
func count(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

// stateWord is what became of a point.
var stateWord = regexp.MustCompile(`(?i)\b(done|dropped|open)\b`)

// hasName says whether a text has the name of the note id as a word.
func hasName(text, id string) bool { return wordAt(text, id) >= 0 }

// earlier gives the points that the reports of the other gates send to the chapter and that text does not name with their
// state on one line: "gate-5 OP2: ...".
func earlier(x sio.IO, model []state.Step, chapter, text string) ([]string, error) {
	var out []string
	for _, g := range model {
		if !g.Gate || chapterOf(g) == "" || chapterOf(g) == chapter {
			continue
		}
		report, err := outputOf(x, g)
		if err != nil {
			return nil, err
		}
		ps, _ := wstate.Points(report)
		for _, p := range ps {
			if p.Chapter() != chapter {
				continue
			}
			if w, _ := became(text, g.ID+" "+p.ID); w == "" {
				out = append(out, g.ID+" "+p.ID)
			}
		}
	}
	return out, nil
}

// unsettled refuses the end of a gate whose report leaves something behind that nobody would ask for again: an open question of the
// notes with no row in the table, and a point for a chapter that is no later one or has no gate.
func unsettled(x sio.IO, g state.Step, model []state.Step) *cli.Answer {
	if p, _, _ := wstate.Proposal(g.Holds, x.Files); !g.Gate || p.Word == wstate.Failed {
		return nil
	}
	refuse := func(cause, remedy string) *cli.Answer {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+g.ID+" is not done; nothing committed: "+cause, remedy+", then se "+g.ID)
		return &a
	}
	report, err := outputOf(x, g)
	if err != nil {
		return refuse("its report cannot be read ("+err.Error()+")", "check "+state.Places(g))
	}
	points, _ := wstate.Points(report)
	for _, p := range points {
		later := func(o state.Step) bool { return chapterOf(o) == p.Chapter() && chapterNumber(o) > chapterNumber(g) }
		if p.Chapter() != "" && chapterNumber(g) > 0 && !slices.ContainsFunc(model, later) {
			return refuse(p.ID+" of "+state.Places(g)+" goes to "+p.Disposition+", which is no later chapter with a gate, so nobody would ask for it again", "name a later chapter that has a gate, an issue or backlog")
		}
	}
	if lack, err := stillOpen(x, g, model, points); err != nil {
		return refuse("the points of the earlier gates cannot be read ("+err.Error()+")", "check their folders")
	} else if len(lack) > 0 {
		return refuse(state.Places(g)+" has no row in its table \"Open points\" for these points, which the preparation leaves open: "+strings.Join(lack, ", "),
			"write a row for each with its name, and a new place to go")
	}
	var lack []string
	for _, in := range g.Inputs {
		r, _, err := settled(x, in)
		if err != nil {
			return refuse(notesPath(in)+" cannot be read: "+why(err), "write it as SE drafted it")
		}
		for _, id := range questions(r) {
			if !slices.ContainsFunc(points, func(p msg.OpenPoint) bool {
				return hasName(cells(p), id)
			}) {
				lack = append(lack, id)
			}
		}
	}
	if len(lack) > 0 {
		return refuse(state.Places(g)+" has no row in its table \"Open points\" for the open questions "+strings.Join(lack, ", "),
			`write a row for each with the name of its note, and an issue, a later chapter or backlog as its Disposition; ask the person where one says person`)
	}
	return nil
}

// cells gives the texts of a point on one line.
func cells(p msg.OpenPoint) string {
	return strings.Join([]string{p.Point, p.Problem, p.WhyNot, p.Proposal}, " | ")
}

// stillOpen gives the points of earlier gates for the chapter of g that its preparation leaves open and that have no row among points:
// their old place is this gate, so they need a new one.
func stillOpen(x sio.IO, g state.Step, model []state.Step, points []msg.OpenPoint) ([]string, error) {
	prep := ""
	for _, s := range model {
		if slices.Contains(g.Inputs, s.ID) {
			text, err := outputOf(x, s)
			if err != nil {
				return nil, err
			}
			prep += text + "\n"
		}
	}
	all, err := earlier(x, model, chapterOf(g), "")
	return slices.DeleteFunc(all, func(name string) bool {
		w, _ := became(prep, name)
		return w != "open" || slices.ContainsFunc(points, func(p msg.OpenPoint) bool { return namesAll(cells(p), name) })
	}), err
}

// namesAll says whether the text has each word of the name.
func namesAll(text, name string) bool {
	return !slices.ContainsFunc(strings.Fields(name), func(w string) bool { return !hasName(text, w) })
}
