package app

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/learn/notes"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// This file settles at a gate what somebody noted (PS5.3): the open notes and the points of earlier gates before the
// review, the open points and the backlog with the verdict. The texts of the notes stay on this machine.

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

// outputOf gives the text of what the step wrote.
func outputOf(x sio.IO, s state.Step) (string, error) {
	var out []string
	for _, p := range s.Owns {
		t, err := wstate.Text(x.Files, p)
		if err != nil {
			return "", err
		}
		out = append(out, t)
	}
	return strings.Join(out, "\n"), nil
}

// notesPath is the report of the notes that the preparation prep settles.
func notesPath(prep string) string { return state.GateNotes + "notes-" + prep + ".md" }

// settled gives the report of the notes at the preparation prep; an empty one when there is none.
func settled(x sio.IO, prep string) (notes.Report, error) {
	b, err := x.Files.Read(notesPath(prep))
	if errors.Is(err, sio.ErrNotFound) {
		return notes.Report{At: prep}, nil
	}
	if err != nil {
		return notes.Report{}, err
	}
	r, err := notes.Parse(string(b))
	r.At = prep
	return r, err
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
// earlier gate for this chapter its state (F61.e). It names all that is missing at once, and shows
// the text of a note only to a person. done deletes the notes that have
// their answer, once the step is committed: before that a refusal would lose them.
func prepared(x sio.IO, s state.Step, model []state.Step, t cli.Term) (done func(cli.Answer) cli.Answer, refused *cli.Answer) {
	same := func(a cli.Answer) cli.Answer { return a }
	g, ok := gateOf(model, s)
	if !ok || state.Mode(x) != "SE" {
		return same, nil
	}
	refuse := func(cause, remedy string) (func(cli.Answer) cli.Answer, *cli.Answer) {
		a := cli.Refuse("step "+s.ID+" is not done; nothing committed: "+cause, remedy+", then se "+s.ID)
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
	open, settle, err := learn.OpenNotes(x)
	if err != nil {
		return refuse("the open notes cannot be read ("+err.Error()+")", "se status starts SE")
	}
	r, err := settled(x, s.ID)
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
			r.Entries, blank = append(r.Entries, notes.Entry{Note: n.ID}), append(blank, n.ID)
			continue
		}
		now.Entries = append(now.Entries, r.Entries[i])
	}
	if len(blank) > 0 {
		if err := x.Files.Write(notesPath(s.ID), []byte(r.Render()), process.ModuleName); err != nil {
			return refuse("cannot write "+notesPath(s.ID)+" ("+err.Error()+")", "check the folder")
		}
		remedy := "the person types se " + s.ID + " in a terminal of their own and reads the texts there; fill " + notesPath(s.ID) + " with them"
		for _, n := range open {
			switch {
			case !slices.Contains(blank, n.ID):
			case ownTerminal(x, t): // a note is private: an agent gets its name only, as from se retro
				texts, remedy = append(texts, n.ID+": "+strings.Join(strings.Fields(n.Text), " ")), "fill "+notesPath(s.ID)
			default:
				texts = append(texts, n.ID)
			}
		}
		return refuse(count(len(blank), "note")+" open before "+g.ID+": "+strings.Join(texts, "; "), remedy)
	}
	if fs := notes.Check(now, list); len(fs) > 0 {
		var causes []string
		for _, f := range fs {
			causes = append(causes, f.Cause)
		}
		return refuse("the notes before "+g.ID+": "+strings.Join(causes, "; "), "fill "+notesPath(s.ID))
	}
	asks := questions(r)
	if lack := slices.DeleteFunc(slices.Clone(asks), func(id string) bool { return strings.Contains(text, id) }); len(lack) > 0 {
		return refuse(state.Places(s)+" does not hand over the open questions "+strings.Join(lack, ", "), "name each in the section Handover")
	}
	if len(open) == 0 {
		return same, nil
	}
	return func(a cli.Answer) cli.Answer {
		if a = same(a); a.Kind != cli.Done {
			return a
		}
		if err := settle(); err != nil {
			return a.Warn("cannot close the settled notes ("+err.Error()+")", "se "+s.ID+" names them again at the next preparation")
		}
		a.Result += "\n" + count(len(open), "note") + " settled, " + count(len(asks), "open question") + " for " + g.ID
		return a
	}, nil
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
			named := regexp.MustCompile(`\b` + g.ID + `\b.*\b` + p.ID + `\b`)
			if !slices.ContainsFunc(strings.Split(text, "\n"), func(l string) bool { return named.MatchString(l) && stateWord.MatchString(l) }) {
				out = append(out, g.ID+" "+p.ID)
			}
		}
	}
	return out, nil
}

// backlogged gives the items of the project that are in the backlog.
func backlogged(x sio.IO) ([]state.Item, error) {
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	dirs := []string{"docs"}
	for _, s := range model {
		dirs = append(dirs, s.Owns...)
	}
	all, err := checks.Backlog(wstate.InGit(x.VCS, x.Files), dirs)
	seen := map[string]bool{}
	return slices.DeleteFunc(all, func(it state.Item) bool {
		if seen[it.Path] {
			return true
		}
		seen[it.Path] = true
		return false
	}), err
}

// unsettled refuses a verdict that lets the gate g pass while something has no answer: an open point of the report with no
// place to go, an open question of the notes that the report does not name, or a backlogged item (F53.d).
func unsettled(x sio.IO, g state.Step, backlog []wstate.Answer) *cli.Answer {
	refuse := func(cause, remedy string) *cli.Answer { a := cli.Refuse(cause, remedy); return &a }
	report, err := outputOf(x, g)
	if err != nil {
		return refuse("the report of "+g.ID+" cannot be read ("+err.Error()+")", "check "+state.Places(g))
	}
	var lack []string
	ps, _ := wstate.Points(report)
	for _, p := range ps {
		if !p.Settled() {
			lack = append(lack, p.ID)
		}
	}
	for _, in := range g.Inputs {
		r, err := settled(x, in)
		if err != nil {
			return refuse(notesPath(in)+" cannot be read: "+why(err), "write it as SE drafted it")
		}
		for _, id := range questions(r) {
			if !strings.Contains(report, id) {
				lack = append(lack, id)
			}
		}
	}
	if len(lack) > 0 {
		return refuse(g.ID+" cannot pass: these open points have no place to go: "+strings.Join(lack, ", "),
			`write each into the table "Open points" of the report, with the name of its note, and an issue, a later chapter or backlog as its Disposition; ask the person where one says person`)
	}
	items, err := backlogged(x)
	if err != nil {
		return refuse("the backlogged items cannot be read ("+err.Error()+")", "check the files that the cause names")
	}
	var left []string
	for _, it := range items {
		if !slices.ContainsFunc(backlog, func(a wstate.Answer) bool { return a.Path == it.Path }) {
			left = append(left, it.ID)
		}
	}
	if len(left) > 0 {
		return refuse("an item has no answer: "+strings.Join(left, ", "), "say for each backlogged item whether you keep it there or work on it: se with the name of the gate asks for each, in a terminal of your own")
	}
	return nil
}
