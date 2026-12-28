package state

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/templates"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// Version is the SE version that the `SE-Version:` trailer records (F18).
const Version = releases.This

// CommitStep is the end of a step, run by its step target `se <id>` (C02): it commits the changed files that are in
// the step's owned paths or are the element files outside every step (C02 use 3: AGENTS.md, .se/corrections.yaml,
// docs/decisions/), and only them. Any other changed file stays, and the answer names it. It adds the `SE-Step:`,
// `SE-Version:` and `SE-Inputs:` trailers (the hash of the step's inputs, C42). Only E2 commits, on the work branch. A
// step commits and never pushes, a gate step neither: the gate's bless pushes (DEC-U82, VC2.3).
// A step whose output lacks something keeps its work all the same: the commit names the step as unfinished, with no SE-Step:,
// so the step stays not done, and the answer says what is missing (F51.a). A later run with all of it ends the step.
func CommitStep(x sio.IO, stepID string) cli.Answer {
	model, step, refused := stepFor(x, stepID, "se "+stepID)
	if refused != nil {
		return *refused
	}
	changed, err := changes(x.VCS)
	if err != nil {
		return cli.Refuse(errid.VcNoRepository, err.Error(), "run se "+stepID+" in a Git repository")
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
	var lacks []cli.Note                              // what keeps the step from its end
	derived, undo := templates.Home(x.Files, changed) // PS2.4: the push stops for it
	if !slices.ContainsFunc(changed, step.owned) {
		held, err := held(x.VCS, step)
		switch {
		case err != nil:
			return cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
		case !held:
			return cli.Refuse(errid.StateStepEmpty, "step "+step.ID+" has no output; nothing committed", "write the step's output in "+Places(step))
		case !unfinished(x.VCS, step.ID): // else its output is committed, and the step did not end yet
			return cli.Refuse(errid.StateStepHeld, "nothing to commit: the output of step "+step.ID+" is committed already",
				`if it holds: se step done `+step.ID+` --reason "<why>"`)
		}
	}
	for _, check := range []func(sio.IO, Step) *cli.Answer{says, lead} {
		switch a := check(x, step); {
		case a == nil:
		case a.Kind != cli.Refusal:
			return *a
		default:
			lacks = append(lacks, a.Note)
		}
	}
	var ran sio.Trailers
	if len(lacks) == 0 { // a run of the tests takes its time
		var a *cli.Answer
		if ran, a = runTests(x, step); a != nil && a.Kind != cli.Refusal {
			return *a
		} else if a != nil {
			lacks = append(lacks, a.Note)
		}
	}
	if len(lacks) > 0 && len(changed) == 0 { // nothing new to keep
		return cli.Answer{Kind: cli.Refusal, Note: lacks[0]}
	}
	_, hash, err := Inputs(wstate.InGit(x.VCS, x.Files), model, step)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the inputs of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
	}
	page, err := list(x, model, step, left)
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+manifestPath+" ("+err.Error()+")", "run se "+step.ID+" again")
	}
	if page != "" && !slices.Contains(changed, page) {
		changed, left = append(changed, page), slices.DeleteFunc(left, func(p string) bool { return p == page })
	}
	message, marks := "step "+step.ID, append(trailers(step.ID, hash), ran...)
	if len(lacks) > 0 {
		message, marks = "step "+step.ID+" (not done)", sio.Trailers{{Key: trailerOpen, Value: step.ID}, {Key: "SE-Version", Value: Version}}
	}
	var id string
	if len(changed) == 0 {
		id, err = x.VCS.CommitEmpty(message, marks)
	} else {
		id, err = x.VCS.Commit(message, marks, changed)
	}
	if err != nil {
		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run se "+step.ID+" again")
	}
	n := fmt.Sprintf("%d files", len(changed))
	if len(changed) == 1 {
		n = "1 file"
	}
	said := func(a cli.Answer) cli.Answer {
		if derived != "" {
			a = a.Warn(derived, undo+"; a push stops for it")
		}
		return warnDefault(x, a)
	}
	if len(lacks) > 0 {
		a := cli.Result(fmt.Sprintf("committed %.6s: the output of step %s (%s); the step is NOT done", id, step.ID, n) + notMine(model, left))
		for _, l := range lacks {
			a = a.Warn(l.Cause, l.Remedy)
		}
		return said(a)
	}
	done := said(cli.Result(strings.Join(append([]string{fmt.Sprintf("committed %.6s: step %s (%s)", id, step.ID, n) + notMine(model, left)}, after(x)...), "\n")))
	if open := wstate.Open(step.Holds, x.Files); len(open) > 0 { // the person sees the result: the agent cannot
		done = done.Warn("for the person to check: "+strings.Join(open, ", "),
			"tell the person what to do there, as its Seen says; then write the result that they give and run se "+step.ID+" again")
	}
	if step.Gate && x.Harness.Caller(x.Env).By == "agent" { // the verdict is the person's (F61.d)
		return done.Warn("an agent wrote the verdict of "+step.ID+": it is a proposal until the person has read it",
			"tell the person that "+strings.Join(step.Owns, ", ")+" waits for them")
	}
	return done
}

// trailerOpen names a step whose output is committed and lacks something.
const trailerOpen = "SE-Unfinished"

// unfinished says whether the last checkpoint of the step kept its output and did not end it.
func unfinished(g sio.VersionControl, id string) bool {
	log, err := g.Log("HEAD")
	if err != nil {
		return false
	}
	for _, c := range log {
		switch id {
		case c.Trailers.Get(trailerOpen):
			return true
		case c.Trailers.Get("SE-Step"):
			return false
		}
	}
	return false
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

// says gives the refusal of the end of a step whose output does not say what the step must hold: the refusal names each thing that
// is missing. nil: the output says it.
func says(x sio.IO, step Step) *cli.Answer {
	missing, err := wstate.Missing(step.Holds, x.Files)
	if err != nil {
		a := cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
		return &a
	}
	if len(missing) == 0 {
		return nil
	}
	a := cli.Refuse(errid.StateStepIncomplete, "step "+step.ID+" is not done: "+strings.Join(missing, "; "),
		"write what is missing, then se "+step.ID)

	return &a
}

// testLines is how many lines of a test run's output an answer shows.
const testLines = 12

// runTests runs the project's test command when the step asks for it: red must fail, and for the right reason; the
// build must pass. It gives the trailer that records the run, or the refusal.
func runTests(x sio.IO, step Step) (sio.Trailers, *cli.Answer) {
	refuse := func(cause, remedy string) (sio.Trailers, *cli.Answer) {
		a := cli.Refuse(errid.StateStepTests, "step "+step.ID+" is not done: "+cause, remedy+", then se "+step.ID)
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
			return append(trailer, sio.Trailer{Key: "SE-Reason", Value: "the tests changed after the build and pass"}), nil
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
		return []string{wstate.FlowNext, wstate.FlowRole}
	}
	var out []string
	if g := Grown(x.Files, st); g != "" {
		out = append(out, g)
	}
	if st.Next == nil {
		return append(out, "every step is green: the work is done"+changeLine(st))
	}
	return append(append(out, "next: "+st.Next.Label()+": write "+Places(*st.Next)+", then se "+st.Next.ID), HoldLines(*st.Next)...)
}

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

// trailers are the trailers of a checkpoint of the step id whose inputs have the hash (C02, C42).
func trailers(id, hash string) sio.Trailers {
	return sio.Trailers{{Key: "SE-Step", Value: id}, {Key: "SE-Version", Value: Version}, {Key: vc.TrailerInputs, Value: hash}}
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
	if cause, fix, ok := OnDefault(x); ok && !isDefault(x) { // a commit on no branch gets lost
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
	return cli.Refuse(errid.StateStepUnknown, "no step "+id+" in the process model", "use "+strings.Join(cli.Closest(id, ids(model)), " or "))
}

// NameDefault is the first half of the remedy where no default branch is known. Git's setting counts for a branch that is
// here.
const NameDefault = "name a branch that is here with git config init.defaultBranch <branch> (git fetch origin <branch>:<branch> brings one)"

// isDefault says whether the default branch, or the one that work lands in, is checked out: a checkpoint goes on there, and the answer warns (F51.a).
func isDefault(x sio.IO) bool {
	cur, err := x.VCS.Branch()
	to, no := Target(x, "")
	return err == nil && no == nil && !to.Own(cur)
}

// warnDefault gives the answer of a checkpoint, with the warning where it stands on the default branch.
func warnDefault(x sio.IO, a cli.Answer) cli.Answer {
	if cause, fix, ok := OnDefault(x); ok {
		return a.Warn(cause, fix+"; the commit comes along")
	}
	return a
}

// OnDefault gives the cause of the objection to an E2 commit that is not on a work branch (C02 error 4): only E8
// writes the default branch and the one that work lands in (Target), or the merge of the flow in a project that se-flow manages. On the default branch the commit goes on
// and the answer warns. With no branch checked out, or with no default branch known, it is refused, as se push refuses it. The one exception is the first commit of a new project, in a repository with no
// commits; with no repository the commit answers.
// The fix is the first half of the remedy.
func OnDefault(x sio.IO) (cause, fix string, ok bool) {
	g := x.VCS
	const work = "switch to a work branch (git checkout -b <name>)"
	if _, err := g.Head("HEAD"); err != nil {
		return "", "", false // no commit yet, or no repository
	}
	cur, err := g.Branch()
	if err != nil {
		return "no branch is checked out (" + vcs.Line(err) + ")", work, true
	}
	land, err := Target(x, "")
	switch {
	case err != nil:
		return vcs.Line(err), NameDefault, true
	case land.Remote == "" && cur == land.Default && cur == land.Branch:
		return "", "", false // no remote: nobody else works on it, so the default branch is the work branch
	case !land.Own(cur):
		by, to := IntoMain+cur, work
		if Flow(g) {
			by, to = "the merge of the flow or "+IntoMain+cur, ToCard
		}
		return land.Said(cur) + "; only " + by + " writes it", to, true
	}
	return "", "", false
}

// elementOnly says whether p is one of the element-owned files outside every step that the checkpoint of the step
// in which it changed commits (C02 use 3, CR-7 G8): AGENTS.md, .se/corrections.yaml, .se/frozen/ and docs/decisions/. Any other
// file outside the step's owned paths stays uncommitted, also one in a path an element owns (process/, .gitignore): it
// may be the person's own file. The project settings file is never one: only se config commits it (C04).
func elementOnly(model []Step, p string) bool {
	if p != "AGENTS.md" && p != ".gitignore" && p != ".se/corrections.yaml" && p != manifestPath && !strings.HasPrefix(p, "docs/decisions/") &&
		!strings.HasPrefix(p, ".se/frozen/") && // the template versions of the documents (PS2.3)
		!strings.HasPrefix(p, changesDir+"/") { // the change records of se change add (C34)
		return false
	}
	return !slices.ContainsFunc(model, func(s Step) bool { return s.owned(p) })
}

// Step is `se step done <id> --reason <why>` (C42 error 4): it marks a step done whose trailer a squash or a rebase
// removed, with an empty checkpoint that carries the trailers and the reason. The step's output must be there.
func StepCmd(x sio.IO, args []string) cli.Answer {
	if len(args) != 4 || args[0] != "done" || args[2] != "--reason" || strings.TrimSpace(args[3]) == "" {
		return cli.Refuse(errid.CliUsage, "se step takes done <id> --reason <why>", `se step done <id> --reason "<why>"`)
	}
	id := args[1]
	model, step, refused := stepFor(x, id, "se step done "+id+" --reason <why>")
	if refused != nil {
		return *refused
	}
	if a := says(x, step); a != nil {
		return *a
	}
	if unfinished(x.VCS, id) { // its last checkpoint said what is missing, such as a test that passes
		if a := lead(x, step); a != nil {
			return *a
		}
		if slices.ContainsFunc(step.Holds, func(h msg.Hold) bool { return h.Tests == "pass" }) { // a reason stands for no passing test
			if _, a := runTests(x, step); a != nil {
				return *a
			}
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
	_, hash, err := Inputs(wstate.InGit(x.VCS, x.Files), model, step)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the inputs of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
	}
	c, err := x.VCS.CommitEmpty("step "+id+" (marked done)", append(trailers(id, hash), sio.Trailer{Key: "SE-Reason", Value: args[3]}))
	if err != nil {
		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run se step done "+id+" again")
	}
	return warnDefault(x, cli.Result(fmt.Sprintf("committed %.6s: step %s marked done (no files)", c, id)))
}
