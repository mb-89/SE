package state

import (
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
	"se/internal/io/releases"
	"se/internal/io/vcs/gitwords"
	"se/internal/process"
	"se/internal/resolve/spelling"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// CommitStep is the end of a step, run by its step target `se <id>` (C02): it commits the changed files that are in
// the step's owned paths or are the element files outside every step (C02 use 3: AGENTS.md, .se/corrections.yaml,
// docs/decisions/), and only them. Any other changed file stays, and the answer names it. It adds the `SE-Step:`,
// `SE-Version:` and `SE-Inputs:` trailers (the hash of the step's inputs, C42). Only E2 commits, on the work branch. A
// step commits and never pushes, a gate step neither: the gate's bless pushes (DEC-U82, VC2.3). with says what the
// end takes along: the reviews of the gates that the step prepares, and the yes of the person.
func CommitStep(x sio.IO, stepID string, with ...Ending) cli.Answer {
	model, step, refused := stepFor(x, stepID, "se "+sio.Word(stepID))
	if refused != nil {
		return *refused
	}
	if a := formFaults(x, step); a != nil { // before all: it writes in the files of the step
		return *a
	}
	var end Ending
	if len(with) > 0 {
		end = with[0]
	}
	late := end.Late
	changed, err := changes(x.VCS)
	if err != nil {
		return cli.Refuse(errid.VcNoRepository, err.Error(), "run se "+sio.Word(stepID)+" in a Git repository")
	}
	var mine, left []string // a file of another step or of the person stays as it is, and the answer names it
	for _, p := range changed {
		if step.owned(p) || elementOnly(model, p) {
			mine = append(mine, p)
		} else {
			left = append(left, p)
		}
	}
	changed = mine
	if cause, remedy := derived.Home(x.Files, changed); cause != "" { // PS2.4
		return cli.Refuse(errid.DocDerived, cause, remedy+"; then run se "+sio.Word(stepID))
	}
	if !slices.ContainsFunc(changed, step.owned) {
		held, err := held(x.VCS, step)
		switch {
		case err != nil:
			return cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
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
		return cli.Fail(errid.StateWrite, "cannot write what the person decided ("+err.Error()+")", "run se "+step.ID+" again")
	}
	if file != "" && !slices.Contains(changed, file) {
		changed = append(changed, file)
	}
	page, err := list(x, model, step, left)
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+manifestPath+" ("+err.Error()+")", "run se "+step.ID+" again")
	}
	if page != "" && !slices.Contains(changed, page) {
		changed, left = append(changed, page), slices.DeleteFunc(left, func(p string) bool { return p == page })
	}
	ts, err := trailers(x, model, step)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the files of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
	}
	ts = append(ts, ran...)
	for _, l := range late {
		if l.Size != SizeTools {
			ts = append(ts, sio.Trailer{Key: wstate.TrailerReview, Value: l.Says()})
		}
	}
	id, err := x.VCS.Commit("step "+step.ID, ts, changed)
	if err != nil {
		if no := undo(); no != nil {
			return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+"), and "+file+" keeps the decision of it ("+no.Error()+")", "take its last row out, then run se "+step.ID+" again")
		}
		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run se "+step.ID+" again")
	}
	var stands []string
	for _, l := range late {
		if l.Size != SizeTools {
			if wstate.HasFlow(x.Files) { // after names no step of SE there
				stands = append(stands, l.Gate.ID+": "+l.Says())
			}
			continue
		}
		line, a := l.Carry(x, model)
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

// notMine names the changed files that a checkpoint left, with what commits them: their own step, or git.
func notMine(model []Step, left []string) string {
	if len(left) == 0 {
		return ""
	}
	by := map[string][]string{}
	for _, p := range left {
		how := "git"
		if s, ok := Owner(model, p); ok {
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
func says(x sio.IO, model []Step, step Step) *cli.Answer {
	missing, err := wstate.Missing(step.Holds, x.Files)
	if err == nil {
		var points []string
		points, err = wstate.PointFaults(step.Holds, x.Files)
		missing = append(missing, points...)
	}
	if err == nil {
		var left []string
		left, _, err = dropped(x, model, step)
		missing = append(missing, left...)
	}
	if err != nil {
		a := cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
		return &a
	}
	if len(missing) == 0 {
		return nil
	}
	a := cli.Refuse(errid.StateStepIncomplete, "step "+step.ID+" is not done; nothing committed: "+strings.Join(missing, "; "),
		"write what is missing, then se "+step.ID)

	return &a
}

// testLines is how many lines of a test run's output an answer shows.
const testLines = 12

// runTests runs the project's test command when the step asks for it: red must fail, and for the right reason; the
// build must pass. It gives the trailer that records the run, or the refusal.
func runTests(x sio.IO, step Step) (sio.Trailers, *cli.Answer) {
	refuse := func(cause, remedy string) (sio.Trailers, *cli.Answer) {
		a := cli.Refuse(errid.StateStepTests, "step "+step.ID+" is not done; nothing committed: "+cause, remedy+", then se "+step.ID)
		return nil, &a
	}
	want, command, err := wstate.TestCommand(step.Holds, x.Files)
	switch {
	case want == "" && err == nil:
		return nil, nil
	case err != nil:
		return refuse("the test command cannot be read ("+err.Error()+")", "check the file that names it")
	case command == "":
		return refuse("no test command is written down", `write the line "Test command: ..." in `+commandFile(step))
	}
	r, err := x.Programs.Run("sh", []string{"-c", command}, "")
	if err != nil {
		return refuse("the test command did not start ("+err.Error()+")", "repair the command "+command)
	}
	out := strings.TrimSpace(r.Stdout + "\n" + r.Stderr)
	tail := " (its last lines: " + strings.ReplaceAll(lastLines(out, testLines), "\n", " | ") + ")" // a refusal is one line
	trailer := sio.Trailers{{Key: "SE-Tests", Value: fmt.Sprintf("%s, exit %d: %s", want, r.Exit, strings.Join(strings.Fields(command), " "))}}
	switch {
	case r.Exit == 126 || r.Exit == 127 || brokenShell.MatchString(out):
		return refuse("the test command itself does not run: "+command+tail, "repair the command in "+commandFile(step))
	case noTests.MatchString(out) && !someTests.MatchString(out):
		return refuse("the test command runs no test: "+command+tail, "make the command find the tests")
	case want == "pass" && r.Exit != 0:
		return refuse("the tests fail: "+command+tail, "repair the code")
	case want == "fail" && r.Exit == 0:
		if st, err := ReadStatus(x); err == nil && st.Inputs[step.ID] != "" { // red before: the code is there now
			return append(trailer, sio.Trailer{Key: trailerReason, Value: "the tests changed after the build and pass"}), nil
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

// commandFile gives the file that names the test command of a step.
func commandFile(step Step) string {
	for _, h := range step.Holds {
		if h.Tests != "" {
			return h.Command
		}
	}
	return ""
}

func lastLines(s string, n int) string {
	ls := strings.Split(s, "\n")
	return strings.Join(ls[max(0, len(ls)-n):], "\n")
}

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
func Places(s Step) string {
	if len(s.Owns) <= 3 {
		return strings.Join(s.Owns, ", ")
	}
	return s.Owns[0] + " (and " + s.Owns[1] + " and the programs and project files of your language at the top)"
}

// HoldLines gives what the output of the step must hold, a line per thing.
func HoldLines(s Step) []string {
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
func trailers(x sio.IO, model []Step, s Step) (sio.Trailers, error) {
	f := wstate.InGit(x.VCS, x.Files)
	_, in, err := Inputs(f, model, s)
	if err != nil {
		return nil, err
	}
	out, err := wstate.OutputHash(workStep(s), f)
	return sio.Trailers{{Key: vc.TrailerStep, Value: s.ID}, {Key: vc.TrailerVersion, Value: releases.This()}, {Key: vc.TrailerInputs, Value: in}, {Key: vc.TrailerOutput, Value: out}}, err
}

// stepFor is the start of a checkpoint of the step id (C02): in an SE project, on a work branch, a step of the
// process model. It gives the model and the step, or the answer to return; again names the command to type again.
func stepFor(x sio.IO, id, again string) ([]Step, Step, *cli.Answer) {
	refuse := func(a cli.Answer) ([]Step, Step, *cli.Answer) { return nil, Step{}, &a }
	if Mode(x) != "SE" {
		return refuse(Foreign(x, "SE does not commit here", "commit with git"))
	}
	u, ok, err := ReadUnderWay(x.Files)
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
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return refuse(unreadable(err, "check "+ModelPath))
	}
	step, ok := findStep(model, id)
	if !ok {
		return refuse(noStep(model, id))
	}
	return model, step, nil
}

// findStep gives the step id of the model, or false.
func findStep(model []Step, id string) (Step, bool) {
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == id })
	if i < 0 {
		return Step{}, false
	}
	return model[i], true
}

// noStep is the refusal of a step id the process model does not have, with the closest ids.
func noStep(model []Step, id string) cli.Answer {
	return cli.Refuse(errid.StateStepUnknown, "no step "+id+" in the process model", "use "+strings.Join(spelling.Closest(id, ids(model)), " or "))
}

// NameDefault is the first half of the remedy where no default branch is known. Git's setting counts for a branch that is
// here.
const NameDefault = "name a branch that is here with git config init.defaultBranch <branch> (git fetch origin <branch>:<branch> brings one)"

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
		return gitwords.Line(err), NameDefault, true
	case remote == "" && cur == def:
		return "", "", false // no remote: nobody else works on it, so the default branch is the work branch
	case cur == def:
		by, to := "se push", work
		if flow, _ := Flow(g); flow { // the words of the refusal alone
			by, to = "the merge of the flow", ToCard
		}
		return def + " is the default branch; only " + by + " writes it", to, true
	}
	return "", "", false
}

// GateNotes is the folder of what a gate asks for: the notes that its preparation settles (PS5.3), one file per preparation, and what
// the person decided, one file per step.
const GateNotes = "docs/gates/"

// elementOnly says whether p is one of the element-owned files outside every step that the checkpoint of the step
// in which it changed commits (C02 use 3, CR-7 G8): AGENTS.md, .se/corrections.yaml, .se/frozen/, docs/gates/ and docs/decisions/. Any other
// file outside the step's owned paths stays uncommitted, also one in a path an element owns (process/, .gitignore): it
// may be the person's own file. The project settings file is never one: the person set it, and commits it (C04).
func elementOnly(model []Step, p string) bool {
	if p != "AGENTS.md" && p != ".gitignore" && p != ".se/corrections.yaml" && p != manifestPath && !strings.HasPrefix(p, "docs/decisions/") &&
		!strings.HasPrefix(p, GateNotes) && // the notes of a gate, and what the person decided
		!strings.HasPrefix(p, ".se/frozen/") && // the template versions of the documents (PS2.3)
		!strings.HasPrefix(p, wstate.ChangesDir+"/") { // the change records of se change add (C34)
		return false
	}
	return !slices.ContainsFunc(model, func(s Step) bool { return s.owned(p) })
}

// trailerReason holds why a person or an agent set something by hand.
const trailerReason = "SE-Reason"

// StepCmd is `se step done <id> --reason <why>` (C42 error 4): it marks a step done whose trailer a squash or a rebase
// removed, with an empty checkpoint that carries the trailers and the reason. The step's output must be there. It gives no word of
// the person: it takes no gate, and a step with their yes only while its output is the one that they said yes to.
func StepCmd(x sio.IO, args []string) cli.Answer {
	if len(args) != 4 || args[0] != "done" || args[2] != "--reason" || strings.TrimSpace(args[3]) == "" {
		return cli.Refuse(errid.CliUsage, "se step takes done <id> --reason <why>", `se step done <id> --reason "<why>"`)
	}
	id := args[1]
	model, step, refused := stepFor(x, id, "se step done "+sio.Word(id)+" --reason <why>")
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
		return cli.Fail(errid.StateRead, "cannot read the output of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
	}
	if !held {
		return cli.Refuse(errid.StateStepEmpty, "step "+id+" has no committed output; nothing committed",
			"write the step's output in "+strings.Join(step.Owns, ", ")+" and commit it with se "+id)
	}
	if step.End == process.EndYes {
		ok, err := decidedThis(x, step)
		if err != nil {
			return cli.Fail(errid.StateRead, "cannot read what the person decided with step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
		}
		if !ok {
			return *yes(step, Ending{})
		}
	}
	ts, err := trailers(x, model, step)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the files of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
	}
	c, err := x.VCS.CommitEmpty("step "+id+" (marked done)", append(ts, sio.Trailer{Key: trailerReason, Value: args[3]}))
	if err != nil {
		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run se step done "+id+" again")
	}
	return cli.Result(fmt.Sprintf("committed %.6s: step %s marked done (no files)", c, id))
}
