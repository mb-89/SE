package app

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/learn/notes"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/state"
	"se/internal/testsel"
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
// person. An agent may give each answer: it wrote most notes, and SE writes down whose answer it is. done deletes the notes that have their answer, once the step is committed: before that a refusal would lose them.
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
			`write each into a section "Points from earlier chapters", with its state and where one sees it`)
	}
	files, err := filesOf(x, append(state.ChapterSteps(model, g), s))
	if err != nil {
		return refuse("the files of the chapter cannot be read ("+err.Error()+")", "check the folders of its steps")
	}
	if cause, remedy := wrong(x, files); cause != "" { // a trace error fails the gate
		return refuse("SE's checks of the chapter find: "+cause, remedy)
	}
	open, bad, settle, err := learn.OpenNotes(x)
	if err != nil {
		return refuse("the open notes cannot be read ("+err.Error()+")", "se status starts SE")
	}
	if len(bad) > 0 {
		was := same
		same = func(a cli.Answer) cli.Answer {
			return was(a).Warn(count(len(bad), "note")+" cannot be read and waits for the next retro: "+strings.Join(bad, ", "), "the next retro names it again; nothing else to do now")
		}
	}
	r, file, err := settled(x, s.ID)
	if err != nil {
		return refuse(notesPath(s.ID)+" cannot be read: "+why(err), "write it as SE drafted it")
	}
	var blank, texts []string
	var now notes.Report // the entries of the open notes: those of an earlier preparation stand in the file and count no more
	var list []*msg.Note
	var ids []string
	for _, n := range open {
		list = append(list, &msg.Note{ID: n.ID, Session: n.Session})
		i := slices.IndexFunc(r.Entries, func(e notes.Entry) bool { return e.Note == n.ID })
		if i < 0 {
			blank = append(blank, n.ID)
			continue
		}
		now.Entries, ids = append(now.Entries, r.Entries[i]), append(ids, n.ID)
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
	if len(blank) > 0 {
		fill := "fill " + notesPath(s.ID) + ": your own word on each note that you know"
		if ownTerminal(x, t) { // a note is private: an agent gets its name only, as from se retro
			for _, n := range open {
				if slices.Contains(blank, n.ID) {
					texts = append(texts, n.ID+": "+strings.Join(strings.Fields(n.Text), " "))
				}
			}
			return refuse(count(len(blank), "note")+" open before "+g.ID+": "+strings.Join(texts, "; "), fill)
		}
		return refuse(count(len(blank), "note")+" open before "+g.ID+": "+strings.Join(blank, "; "),
			fill+`; one that you do not know is no "dropped": ask the person`)
	}
	if fs := notes.CheckWith(now, list, notes.AtGate()); len(fs) > 0 {
		var causes []string
		for _, f := range fs {
			causes = append(causes, f.Cause)
		}
		return refuse("the notes before "+g.ID+": "+strings.Join(causes, "; "), "fill "+notesPath(s.ID))
	}
	asks := questions(r)
	if lack := slices.DeleteFunc(slices.Clone(asks), func(id string) bool { return hasName(text, id) }); len(lack) > 0 {
		return refuse(state.Places(s)+" does not hand over the open questions "+strings.Join(lack, ", "), "name each there")
	}
	if len(file) > 0 && len(ids) > 0 {
		if err := x.Files.Write(notesPath(s.ID), notes.Signed(file, ids, whoAnswers(x, t)), process.ModuleName); err != nil {
			return refuse("cannot write "+notesPath(s.ID)+" ("+err.Error()+")", "check the folder")
		}
	}
	return func(a cli.Answer) cli.Answer {
		if a = same(a); a.Kind != cli.Done {
			return a
		}
		if len(open) == 0 {
			return a
		}
		if err := keepSettled(x, g, open, now, whoAnswers(x, t)); err != nil { // the store deletes each text for good
			return a.Warn("the notes stay open: cannot keep what they said ("+err.Error()+")", "se "+s.ID+" names them again at the next preparation")
		}
		if err := settle(open); err != nil {
			return a.Warn("cannot close the settled notes ("+err.Error()+")", "se "+s.ID+" names them again at the next preparation")
		}
		a.Result += "\n" + count(len(open), "note") + " settled, " + count(len(asks), "open question") + " for " + g.ID +
			"; what they said stays on this machine, in " + settledPath
		return a
	}, nil
}

// settledPath keeps what each settled note said, with its answer, on this machine only: a note is private.
const settledPath = ".se/settled/notes.md"

// whoAnswers says whose answer to the notes this is: "terminal" for a person in a terminal of their own, else the agent and its session.
func whoAnswers(x sio.IO, t cli.Term) string {
	if ownTerminal(x, t) {
		return "terminal"
	}
	return strings.TrimSpace("agent " + x.Harness.Caller(x.Env).Chat)
}

// filesOf gives the files of the steps.
func filesOf(x sio.IO, steps []state.Step) ([]string, error) {
	var out []string
	for _, s := range steps {
		owns, err := there(x.Files, s.Owns)
		if err != nil {
			return nil, err
		}
		for _, p := range owns {
			out = append(out, wstate.FilesBelow(x.Files, p)...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// keepSettled adds the text of each note to settledPath, with its answer, who gave it and when.
func keepSettled(x sio.IO, g state.Step, open []notes.Open, r notes.Report, by string) error {
	b, err := x.Files.Read(settledPath)
	if errors.Is(err, sio.ErrNotFound) {
		b, err = []byte("# What the settled notes said\n\nOnly on this machine. The newest is the last.\n"), nil
	}
	if err != nil {
		return err
	}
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
			s, asked := model[i], false // whether the person has to say yes: a done step has it to this text already
			if !s.Gate {                // the end of a gate is refused below
				st, err := state.ReadStatus(x)
				if err != nil {
					return cli.Fail(errid.StateRead, "cannot read the state ("+err.Error()+")", "se state, then se step done "+s.ID+" again")
				}
				if a := behind(st, s, model); a != nil {
					return *a
				}
				asked = !slices.Contains(st.Done, s.ID)
			}
			var refused *cli.Answer
			if done, refused = prepared(x, model[i], model, t); refused != nil {
				return *refused
			}
			waits := false
			a := state.StepCmd(x, args, func() *cli.Answer {
				if !asked {
					return nil
				}
				a := askHere(x, s, t, "se step done "+s.ID+` --reason "`+args[3]+`"`)
				waits = a != nil
				return a
			})
			if waits {
				return a
			}
			a = done(passed(x, model[i], a))
			if st, err := state.ReadStatus(x); err == nil {
				a = withLate(st, model[i], a)
			}
			return a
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
	if strings.HasSuffix(what, "x") {
		what += "e"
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
			if _, l := became(text, g.ID+" "+p.ID); l == "" {
				out = append(out, g.ID+" "+p.ID)
			}
		}
	}
	return out, nil
}

// unsettled refuses the end of a gate whose report leaves something behind that nobody would ask for again: an open question of the
// notes with no row in the table, and a point for a chapter that is no later one or has no gate.
func unsettled(x sio.IO, g state.Step, model []state.Step) *cli.Answer {
	if !g.Gate {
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
			return refuse(p.ID+" of "+state.Places(g)+" goes to "+p.Where+", which is no later chapter with a gate, so nobody would ask for it again", "name a later chapter that has a gate, an issue or backlog")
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
			if !slices.ContainsFunc(points, func(p wstate.Point) bool {
				return hasName(p.Words(), id)
			}) {
				lack = append(lack, id)
			}
		}
	}
	if len(lack) > 0 {
		return refuse(state.Places(g)+" has no row in its table \"Open points\" for the open questions "+strings.Join(lack, ", "),
			`write a row for each with the name of its note, and where it goes: an issue, a later chapter or backlog`)
	}
	return nil
}

// stillOpen gives the points of earlier gates for the chapter of g that its preparation leaves open and that have no row among points:
// their old place is this gate, so they need a new one.
func stillOpen(x sio.IO, g state.Step, model []state.Step, points []wstate.Point) ([]string, error) {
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
		return w == "done" || w == "dropped" || slices.ContainsFunc(points, func(p wstate.Point) bool { return namesAll(p.Words(), name) })
	}), err
}

// namesAll says whether the text has each word of the name.
func namesAll(text, name string) bool {
	return !slices.ContainsFunc(strings.Fields(name), func(w string) bool { return !hasName(text, w) })
}

// wrong runs the checks on the files, the trace of what they hold too, and gives the first errors, or "".
func wrong(x sio.IO, files []string) (cause, remedy string) {
	res, err := checks.Paths(x, x.Harness.Caller(x.Env).Chat, files)
	if err != nil {
		return "the checks did not run (" + err.Error() + ")", "se check"
	}
	var causes, remedies []string
	for _, f := range res.Found {
		if f.Severity == "error" || f.Severity == "critical" {
			causes, remedies = append(causes, fmt.Sprintf("%s in %s: %s", f.Rule, f.Path, f.Cause)), append(remedies, f.Remedy)
		}
	}
	return testsel.Brief(causes), testsel.Brief(slices.Compact(remedies))
}
