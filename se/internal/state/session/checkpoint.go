package session

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/derived"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/io/releases"
	"se/internal/io/vcs/gitwords"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/resolve/spelling"
	"se/internal/state"
	"se/internal/state/late"
	"se/internal/vc/trail"
	wstate "se/internal/work/state"
)

// CommitStep is the end of a step, run by its step target `se <id>` (C02): it commits the changed files that are in
// the step's owned paths or are the element files outside every step (C02 use 3: AGENTS.md, .se/corrections.yaml,
// docs/decisions/), and only them. Any other changed file stays, and the answer names it. It adds the `SE-Step:`,
// `SE-Version:` and `SE-Inputs:` trailers (the hash of the step's inputs, C42). Only E2 commits, on the work branch. A
// step commits and never pushes, a gate step neither: the gate's bless pushes (DEC-U82, VC2.3). end says what it takes
// along: the yes of the person.
func CommitStep(x sio.IO, stepID string, end Ending) cli.Answer {
	run := "se " + quote.Word(stepID)
	model, step, refused := stepFor(x, stepID, run)
	if refused != nil {
		return *refused
	}
	if a := formFaults(x, step); a != nil { // before all: it writes in the files of the step
		return *a
	}
	changed, err := changes(x.VCS)
	if err != nil {
		return cli.Refuse(errid.VcNoRepository, err.Error(), "run "+run+" in a Git repository")
	}
	// a file of another step or of the person stays as it is, and the answer names it
	left := slices.DeleteFunc(slices.Clone(changed), func(p string) bool { return step.Owned(p) || elementOnly(model, p) })
	changed = slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(left, p) })
	if cause, remedy := derived.Home(x.Files, changed); cause != "" { // PS2.4
		return cli.Refuse(errid.DocDerived, cause, remedy+"; then run "+run)
	}
	if !slices.ContainsFunc(changed, step.Owned) {
		switch held, err := held(x.VCS, step); {
		case err != nil:
			return cannotRead("the output of step "+step.ID, err, run)
		case held:
			return cli.Refuse(errid.StateStepHeld, "nothing to commit: the output of step "+step.ID+" is committed already",
				`if it holds: se step done `+step.ID+` --reason "<why>"`)
		}
		return cli.Refuse(errid.StateStepEmpty, "step "+step.ID+" has no output; nothing committed", "write the step's output in "+Places(step))
	}
	if a := says(x, model, step); a != nil {
		return *a
	}
	if a := lead(x, step); a != nil {
		return *a
	}
	if a := yes(step, end); a != nil {
		return *a
	}
	ran, a := runTests(x, step)
	if a != nil {
		return *a
	}
	file, undo, err := decide(x, step, end)
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write what the person decided ("+err.Error()+")", "run "+run+" again")
	}
	page, err := list(x, model, step, left)
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+manifestPath+" ("+err.Error()+")", "run "+run+" again")
	}
	for _, p := range []string{file, page} { // what SE wrote now goes along
		if p != "" && !slices.Contains(changed, p) {
			changed, left = append(changed, p), slices.DeleteFunc(left, func(l string) bool { return l == p })
		}
	}
	ts, err := trailers(x, model, step)
	if err != nil {
		return cannotRead("the files of step "+step.ID, err, run)
	}
	ts = append(ts, ran...)
	for _, l := range end.Late {
		if l.Size != late.SizeTools {
			ts = append(ts, sio.Trailer{Key: wstate.TrailerReview, Value: l.Says()})
		}
	}
	id, err := x.VCS.Commit("step "+step.ID, ts, changed)
	if err != nil {
		if no := undo(); no != nil {
			return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+"), and "+file+" keeps the decision of it ("+no.Error()+")", "take its last row out, then run "+run+" again")
		}
		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run "+run+" again")
	}
	var stands []string
	for _, l := range end.Late {
		if l.Size != late.SizeTools {
			if wstate.HasFlow(x.Files) { // after names no step of SE there
				stands = append(stands, l.Step.ID+": "+l.Says())
			}
			continue
		}
		line, a := Carry(x, model, l)
		if a != nil {
			return *a
		}
		stands = append(stands, line)
	}
	n := fmt.Sprintf("%d files", len(changed))
	if len(changed) == 1 {
		n = "1 file"
	}
	done := cli.Result(strings.Join(append([]string{fmt.Sprintf("committed %.6s: step %s (%s)", id, step.ID, n) + notMine(model, left)}, append(stands, after(x)...)...), "\n"))
	if _, maybe, err := dropped(x, model, step); err == nil && len(maybe) > 0 { // the end stands: only a reader can say whether it belongs to it
		done = done.Warn(strings.Join(maybe, "; "), "take it out where it belongs to what went; leave it where it is another thing, or says why it went")
	}
	if open := wstate.Open(step.Holds, x.Files); len(open) > 0 { // the person sees the result: the agent cannot
		done = done.Warn("for the person to check: "+strings.Join(open, ", "),
			"tell the person what to do there, as its Seen says; then write the result that they give and run se "+step.ID+" again")
	}
	return done
}

// Carry writes that what was said of the gate stands for the text of now, which SE checked alone (F37.e), and gives the line
// that says so.
func Carry(x sio.IO, model []state.Step, l late.Gate) (string, *cli.Answer) {
	ts, err := trailers(x, model, l.Step)
	if err == nil {
		_, err = x.VCS.CommitEmpty(l.Step.ID+": "+l.Says(), append(ts, sio.Trailer{Key: wstate.TrailerReview, Value: l.Says()}))
	}
	if err != nil {
		a := cli.Fail(errid.VcGit, "cannot write that the checks were enough for "+l.Step.ID+" ("+err.Error()+")", "se "+l.Step.ID)
		return "", &a
	}
	return l.Step.ID + ": no new review, " + l.Why, nil
}

// notMine names the changed files that a checkpoint left, with what commits them: their own step, or git.
func notMine(model []state.Step, left []string) string {
	if len(left) == 0 {
		return ""
	}
	by := map[string][]string{}
	for _, p := range left {
		how := "git"
		if s, ok := state.Owner(model, p); ok {
			how = "se " + s.ID
		}
		by[how] = append(by[how], p)
	}
	var out []string
	for _, how := range slices.Sorted(maps.Keys(by)) {
		ps := by[how]
		if len(ps) > shownLeft {
			ps = append(slices.Clone(ps[:shownLeft]), fmt.Sprintf("%d more", len(ps)-shownLeft))
		}
		out = append(out, how+" commits "+strings.Join(ps, ", "))
	}
	return "; left as they are: " + strings.Join(out, "; ")
}

// says refuses the end of a step whose output does not say what the step must hold: the refusal names each thing that
// is missing. nil: the output says it.
func says(x sio.IO, model []state.Step, step state.Step) *cli.Answer {
	missing, err := wstate.Missing(step.Holds, x.Files)
	points, noPoints := wstate.PointFaults(step.Holds, x.Files)
	left, _, noGone := dropped(x, model, step)
	if err = cmp.Or(err, noPoints, noGone); err != nil {
		a := cannotRead("the output of step "+step.ID, err, "se "+step.ID)
		return &a
	}
	if missing = slices.Concat(missing, points, left); len(missing) == 0 {
		return nil
	}
	return notDone(errid.StateStepIncomplete, step, strings.Join(missing, "; "), "write what is missing")
}

// testLines is how many lines of a test run's output an answer shows.
const testLines = 12

// runTests runs the project's test command when the step asks for it: red must fail, and for the right reason; the
// build must pass. It gives the trailer that records the run, or the refusal.
func runTests(x sio.IO, step state.Step) (sio.Trailers, *cli.Answer) {
	refuse := func(cause, remedy string) (sio.Trailers, *cli.Answer) {
		return nil, notDone(errid.StateStepTests, step, cause, remedy)
	}
	want, command, err := wstate.TestCommand(step.Holds, x.Files)
	from := "" // the file that names the command
	if i := slices.IndexFunc(step.Holds, func(h msg.Hold) bool { return h.Tests != "" }); i >= 0 {
		from = step.Holds[i].Command
	}
	switch {
	case want == "" && err == nil:
		return nil, nil
	case err != nil:
		return refuse("the test command cannot be read ("+err.Error()+")", "check the file that names it")
	case command == "":
		return refuse("no test command is written down", `write the line "Test command: ..." in `+from)
	}
	r, err := x.Programs.Run("sh", []string{"-c", command}, "")
	if err != nil {
		return refuse("the test command did not start ("+err.Error()+")", "repair the command "+command)
	}
	out := strings.TrimSpace(r.Stdout + "\n" + r.Stderr)
	last := strings.Split(out, "\n")
	tail := " (its last lines: " + strings.Join(last[max(0, len(last)-testLines):], " | ") + ")" // a refusal is one line
	trailer := sio.Trailers{{Key: "SE-Tests", Value: fmt.Sprintf("%s, exit %d: %s", want, r.Exit, strings.Join(strings.Fields(command), " "))}}
	switch {
	case r.Exit == 126 || r.Exit == 127 || brokenShell.MatchString(out):
		return refuse("the test command itself does not run: "+command+tail, "repair the command in "+from)
	case noTests.MatchString(out) && !someTests.MatchString(out):
		return refuse("the test command runs no test: "+command+tail, "make the command find the tests")
	case want == "pass" && r.Exit != 0:
		return refuse("the tests fail: "+command+tail, "repair the code")
	case want == "fail" && r.Exit == 0:
		if st, err := ReadStatus(x); err == nil && st.Inputs[step.ID] != "" { // red before: the code is there now
			return append(trailer, sio.Trailer{Key: wstate.TrailerReason, Value: "the tests changed after the build and pass"}), nil
		}
		return refuse("the tests pass before the build, so they show nothing: "+command,
			"make each test check what the program does, with no code in place of the build")
	case want == "fail" && brokenTest.MatchString(out):
		return refuse("the tests fail for the wrong reason, an error in the test code itself: "+command+tail, "repair the test")
	}
	return trailer, nil
}

// What the output of the common test runners says when no test ran, when some did, and when the test code is broken.
var (
	noTests   = regexp.MustCompile(`(?i)\bran 0 tests|no tests? (ran|found|were run|to run)|collected 0 items|\[no test files\]|\b0 passing|^1\.\.0|# tests 0\b`)
	someTests = regexp.MustCompile(`(?i)\bran [1-9][0-9]* tests?|[1-9][0-9]* (passed|failed|passing|failing)|--- (FAIL|PASS)|# tests [1-9]|(?m:^ok\s+\S+\s+(\(cached\)|[0-9.]+s)\s*$)`)
	// the shell could not read the command line itself: that is no red test
	brokenShell = regexp.MustCompile(`(?m)^\S*\bsh: .*[Ss]yntax error`)
	brokenTest  = regexp.MustCompile(`SyntaxError|IndentationError|syntax error`)
)

// after gives what follows a checkpoint: the next step with what its output must hold, and the growth notice.
func after(x sio.IO) []string {
	st, err := ReadStatus(x)
	if err != nil {
		return nil
	}
	if st.Flow {
		if w := st.withYou(); w != "" {
			return []string{w}
		}
		return []string{wstate.FlowNext, wstate.FlowRole}
	}
	var out []string
	if g := Grown(x.Files, st); g != "" {
		out = append(out, g)
	}
	if st.Next == nil {
		return append(out, "every step is green: the work is done", shipLine+changeLine(st))
	}
	if w := st.Waits[st.Next.ID]; w != "" {
		return append(out, "next: "+st.Next.Label()+": "+w)
	}
	if ToForm(x.Files, *st.Next) {
		return append(out, "next: "+st.Next.Label()+": se "+st.Next.ID+" makes its file from the form "+st.Next.Form)
	}
	return append(append(out, "next: "+st.Next.Label()+": write "+Places(*st.Next)+", then se "+st.Next.ID+WithYou(*st.Next)), HoldLines(*st.Next)...)
}

// shipLine says how finished work leaves the machine.
const shipLine = "to bring it to the others: se push; to make a version of it, with the yes of the person: se release"

// changeLine says where a change of finished work comes in: at the first step it touches.
func changeLine(st Status) string {
	if len(st.Model) == 0 || len(st.Model[0].Owns) == 0 {
		return ""
	}
	return "; a change starts at the first step it touches: change " + Places(st.Model[0]) + ", then se " + st.Model[0].ID
}

// Places names the owned paths of a step for a reader: a long list, as that of the code, by its first path.
func Places(s state.Step) string {
	if len(s.Owns) <= 3 {
		return strings.Join(s.Owns, ", ")
	}
	return s.Owns[0] + " (and " + s.Owns[1] + " and the programs and project files of your language at the top)"
}

// HoldLines gives what the output of the step must hold, a line per thing.
func HoldLines(s state.Step) []string {
	var out []string
	for _, h := range s.Holds {
		out = append(out, "  "+h.In+" must have "+wstate.Asks(h))
		switch h.Tests {
		case "fail":
			out = append(out, "  se "+s.ID+" runs the test command; the tests must fail now, as the code is not there")
		case "pass":
			out = append(out, "  se "+s.ID+" runs the test command; every test must pass")
		}
	}
	return out
}

// shownLeft is how many files of one owner the answer of a checkpoint names.
const shownLeft = 5

// changes gives the changed files since HEAD, every file before the first commit. Git names a repository inside this one, or
// a linked working tree, by its folder: it is no file of this project.
func changes(g sio.VersionControl) ([]string, error) {
	read := func() ([]string, error) { return g.Changed("HEAD") }
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		read = g.Untracked
	}
	ps, err := read()
	return slices.DeleteFunc(ps, func(p string) bool { return strings.HasSuffix(p, "/") }), err
}

// trailers are the trailers of a checkpoint of the step s now (C02, C42): the hash of its inputs, and that of its output, by
// which a copy of the checkpoint in the message of a squash is known to be of the text there.
func trailers(x sio.IO, model []state.Step, s state.Step) (sio.Trailers, error) {
	f := wstate.InGit(x.VCS, x.Files)
	_, in, err := Inputs(f, model, s)
	if err != nil {
		return nil, err
	}
	out, err := wstate.OutputHash(s.Step, f)
	return sio.Trailers{{Key: trail.TrailerStep, Value: s.ID}, {Key: trail.TrailerVersion, Value: releases.This()}, {Key: trail.TrailerInputs, Value: in}, {Key: trail.TrailerOutput, Value: out}}, err
}

// stepFor is the start of a checkpoint of the step id (C02): in an SE project, on a work branch, a step of the
// process model. It gives the model and the step, or the answer to return; again names the command to type again.
func stepFor(x sio.IO, id, again string) ([]state.Step, state.Step, *cli.Answer) {
	refuse := func(a cli.Answer) ([]state.Step, state.Step, *cli.Answer) { return nil, state.Step{}, &a }
	if state.Mode(x) != "SE" {
		return refuse(state.Foreign(x, "SE does not commit here", "commit with git"))
	}
	u, ok, err := state.ReadUnderWay(x.Files)
	if err != nil {
		return refuse(cli.Fail(errid.StateRead, err.Error(), again))
	}
	if ok {
		cause, fix := u.Said()
		return refuse(cli.Refuse(errid.LandHalfWay, cause, fix+", then "+again))
	}
	if cause, fix, ok := OnDefault(x.VCS); ok {
		return refuse(cli.Refuse(errid.VcBranchDefault, cause, fix+", then "+again))
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return refuse(Unreadable(err, "check "+state.ModelPath))
	}
	step, ok := state.Find(model, id)
	if !ok {
		return refuse(NoStep(model, id))
	}
	return model, step, nil
}

// NoStep refuses an ID that is no step of the model.
func NoStep(model []state.Step, id string) cli.Answer {
	return cli.Refuse(errid.StateStepUnknown, "no step "+id+" in the process model", "use "+strings.Join(spelling.Closest(id, ids(model)), " or "))
}

// OnDefault gives the cause of the refusal of an E2 commit that is not on a work branch (C02 error 4): only E8
// writes the default branch, or the merge of the flow in a project that se-flow manages. A commit with no branch checked out, or with no default branch known, is refused as
// well, as se push refuses it. The one exception is the first commit of a new project, in a repository with no
// commits; with no repository the commit answers.
// The fix is the first half of the remedy.
func OnDefault(g sio.VersionControl) (cause, fix string, ok bool) {
	const work = "switch to a work branch (git checkout -b <name>)"
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) || gitwords.None(err) {
		return "", "", false // no commit yet, or no repository
	} else if err != nil {
		return "Git does not say what is checked out (" + gitwords.Line(err) + ")", "make git status work", true
	}
	cur, err := g.Branch()
	if err != nil {
		return "no branch is checked out (" + gitwords.Line(err) + ")", work, true
	}
	def, remote, err := g.DefaultBranch()
	switch {
	case err != nil:
		return gitwords.Line(err), state.NameDefault, true
	case remote == "" && cur == def:
		return "", "", false // no remote: nobody else works on it, so the default branch is the work branch
	case cur == def:
		by, to := "se push", work
		if flow, _ := state.Flow(g); flow { // the words of the refusal alone
			by, to = "the merge of the flow", state.ToCard
		}
		return def + " is the default branch; only " + by + " writes it", to, true
	}
	return "", "", false
}

// GateNotes is the folder of what a gate asks for: the notes that its preparation settles (PS5.3), one file per preparation, and what
// the person decided, one file per step.
const GateNotes = "docs/gates/"

// elementOnly says whether p is one of the element-owned files outside every step that the checkpoint of the step
// in which it changed commits (C02 use 3, CR-7 G8): AGENTS.md, .se/corrections.yaml, the template versions of the documents in .se/frozen/
// (PS2.3), the notes of a gate and what the person decided in docs/gates/, and docs/decisions/. Any other
// file outside the step's owned paths stays uncommitted, also one in a path an element owns (process/, .gitignore): it
// may be the person's own file. The project settings file is never one: the person set it, and commits it (C04).
func elementOnly(model []state.Step, p string) bool {
	mine := slices.Contains([]string{"AGENTS.md", ".gitignore", ".se/corrections.yaml", manifestPath}, p) ||
		slices.ContainsFunc([]string{"docs/decisions/", GateNotes, ".se/frozen/", wstate.ChangesDir + "/"}, func(dir string) bool { return strings.HasPrefix(p, dir) })
	_, owned := state.Owner(model, p)
	return mine && !owned
}

// StepCmd is `se step done <id> --reason <why>` (C42 error 4): it marks a step done whose trailer a squash or a rebase
// removed, with an empty checkpoint that carries the trailers and the reason. The step's output must be there. It gives no word of
// the person: it takes no gate, and a step with their yes only while its output is the one that they said yes to.
func StepCmd(x sio.IO, args []string) cli.Answer {
	if len(args) != 4 || args[0] != "done" || args[2] != "--reason" || strings.TrimSpace(args[3]) == "" {
		return cli.Refuse(errid.CliUsage, "se step takes done <id> --reason <why>", `se step done <id> --reason "<why>"`)
	}
	id, run := args[1], "se step done "+quote.Word(args[1])
	model, step, refused := stepFor(x, id, run+" --reason <why>")
	if refused != nil {
		return *refused
	}
	if step.Judged() {
		return cli.Refuse(errid.ProcessPersonOnly, "only the person passes "+id+"; nothing committed", "se "+id+": it says what the gate waits for")
	}
	if a := says(x, model, step); a != nil {
		return *a
	}
	if want, _, err := wstate.TestCommand(step.Holds, x.Files); err != nil || want == "pass" { // the word of a person makes no test green
		if _, no := runTests(x, step); no != nil {
			return *no
		}
	}
	held, err := held(x.VCS, step)
	if err != nil {
		return cannotRead("the output of step "+id, err, run)
	}
	if !held {
		return cli.Refuse(errid.StateStepEmpty, "step "+id+" has no committed output; nothing committed",
			"write the step's output in "+strings.Join(step.Owns, ", ")+" and commit it with se "+id)
	}
	if step.End == process.EndYes {
		ok, err := decidedThis(x, step)
		if err != nil {
			return cannotRead("what the person decided with step "+id, err, run)
		}
		if !ok {
			return *yes(step, Ending{})
		}
	}
	ts, err := trailers(x, model, step)
	if err != nil {
		return cannotRead("the files of step "+id, err, run)
	}
	c, err := x.VCS.CommitEmpty("step "+id+" (marked done)", append(ts, sio.Trailer{Key: wstate.TrailerReason, Value: args[3]}))
	if err != nil {
		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run "+run+" again")
	}
	return cli.Result(fmt.Sprintf("committed %.6s: step %s marked done (no files)", c, id))
}
