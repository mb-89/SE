package state

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/process"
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
//
// It calls each of ask once it takes the output and its tests, before anything is written: what the person decides in the step is for an
// output that ends it. An answer of ask ends the step here, with nothing committed; nil goes on.
func CommitStep(x sio.IO, stepID string, ask ...func() *cli.Answer) cli.Answer {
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
	if cause, remedy := templates.Home(x.Files, changed); cause != "" { // PS2.4
		return cli.Refuse(errid.DocDerived, cause, remedy+"; then run se "+stepID)
	}
	taken := false // its part of a file is in Git already: the checkpoint of another step took the file along
	if workStep(step).Parted() && !slices.ContainsFunc(changed, step.owned) {
		text, err := wstate.Text(x.Files, step.Owns[0])
		if err != nil {
			return cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
		}
		taken = strings.TrimSpace(text) != ""
	}
	if !taken && !slices.ContainsFunc(changed, step.owned) {
		held, err := held(x.VCS, step)
		switch {
		case err != nil:
			return cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
		case held && workStep(step).Judged(): // no other command ends a gate, so this end takes the report that Git has already
		case held:
			return cli.Refuse(errid.StateStepHeld, "nothing to commit: the output of step "+step.ID+" is committed already",
				`if it holds: se step done `+step.ID+` --reason "<why>"`)
		default:
			return cli.Refuse(errid.StateStepEmpty, "step "+step.ID+" has no output; nothing committed", "write the step's output in "+Places(step))
		}
	}
	if a := says(x, step); a != nil {
		return *a
	}
	if a := lead(x, step); a != nil {
		return *a
	}
	if a := unknownCommit(x, step); a != nil {
		return *a
	}
	unsure, a := offMain(x, step)
	if a != nil {
		return *a
	}
	ran, unseen, a := runTests(x, step, false)
	if a != nil {
		return *a
	}
	for _, q := range ask {
		if a := q(); a != nil {
			return *a
		}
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
	commit := func() (string, error) { return x.VCS.Commit("step "+step.ID, ts, changed) }
	if len(changed) == 0 {
		commit = func() (string, error) { return x.VCS.CommitEmpty("step "+step.ID, ts) }
	}
	id, err := commit()
	if err != nil {
		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run se "+step.ID+" again")
	}
	n := fmt.Sprintf("%d files", len(changed))
	if len(changed) == 1 {
		n = "1 file"
	}
	done := cli.Result(strings.Join(append([]string{fmt.Sprintf("committed %.6s: step %s (%s)", id, step.ID, n) + notMine(model, left)}, after(x)...), "\n"))
	done = warnUnseen(done, unseen)
	if unsure != "" {
		done = done.Warn(unsure, "look yourself, with git branch -a --contains <commit>")
	}
	if strange, err := wstate.Strange(step.Holds, x.Files); err == nil && len(strange) > 0 {
		done = done.Warn("names that nothing has: "+strings.Join(strange, "; "), "write the name that you mean, or add the item to the step that defines it; then se "+step.ID+" again")
	}
	if none, err := wstate.Unnumbered(step.Holds, x.Files); err == nil && len(none) > 0 {
		done = done.Warn("no number: "+strings.Join(none, "; "), "write the number before the name, as step "+step.ID+" asks, so that others can cite it; then se "+step.ID+" again")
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
func says(x sio.IO, step Step) *cli.Answer {
	missing, err := wstate.Missing(step.Holds, x.Files)
	if err == nil {
		var points []string
		points, err = wstate.ReportFaults(step.Holds, x.Files)
		missing = append(missing, points...)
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

// NoTestSeen stands in the trailer SE-Tests of a step whose test command showed no sign of a test.
const NoTestSeen = "no test seen"

// testLines is how many lines of a test run's output an answer shows.
const testLines = 12

// codeOfNone refuses the end of a step at which no test runs because no item so far has code, when code changed all the same: it would go in with no
// test asked for it.
func codeOfNone(x sio.IO, step Step) *cli.Answer {
	_, headings, every, ok, err := wstate.NoCode(step.Holds, x.Files)
	if err != nil {
		a := cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
		return &a
	}
	if !ok || !every {
		return nil
	}
	code, err := CodeChanged(x, step)
	if err != nil {
		a := cli.Fail(errid.StateRead, "cannot read the state ("+err.Error()+")", "se state, then se "+step.ID)
		return &a
	}
	if len(code) == 0 {
		return nil
	}
	of := strings.ToLower(strings.Join(headings, " and its "))
	a := cli.Refuse(errid.StateStepTests, "step "+step.ID+" is not done; nothing committed: "+strings.Join(code, ", ")+" is there, and each package built so far says none for its "+of,
		"take out what was only tried, or say on the card of the package what it has, and then its tests run; then se "+step.ID)
	return &a
}

// CodeChanged gives the files of code of the step that changed since its last end and are there: all that it owns but its own texts and other pages.
func CodeChanged(x sio.IO, step Step) ([]string, error) {
	in, _, _, ok, err := wstate.NoCode(step.Holds, x.Files)
	if err != nil || !ok {
		return nil, err
	}
	st, err := ReadStatus(x)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(st.Changed[step.ID]), func(p string) bool {
		_, err := x.Files.Read(p)
		return err != nil || strings.HasPrefix(p, in) || strings.HasSuffix(p, ".md") || p == "LICENSE"
	}), nil
}

// unknownCommit refuses the end of a step whose output names a commit that Git does not have here.
func unknownCommit(x sio.IO, step Step) *cli.Answer {
	cs, err := wstate.Commits(step.Holds, x.Files)
	if err != nil {
		a := cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
		return &a
	}
	for _, p := range slices.Sorted(maps.Keys(cs)) {
		if !slices.ContainsFunc(cs[p], func(id string) bool { _, err := x.VCS.Head(id); return err == nil }) {
			a := cli.Refuse(errid.StateStepIncomplete, "step "+step.ID+" is not done; nothing committed: "+p+" names no commit that Git knows here ("+strings.Join(cs[p], ", ")+")",
				"fetch the branch that has it, or name the commit as git log shows it; then se "+step.ID)
			return &a
		}
	}
	return nil
}

// offMain refuses the end of a step whose output names a commit as merged that main does not have: main here, or that of the remote, which it fetches
// when the ones that are here lack it. unsure says that nobody can tell, and why.
func offMain(x sio.IO, step Step) (unsure string, a *cli.Answer) {
	cs, err := wstate.Commits(step.Holds, x.Files)
	if err != nil || len(cs) == 0 {
		return "", nil // unknownCommit says why
	}
	to, err := Target(x, "")
	if err != nil {
		return "SE cannot tell what main is (" + err.Error() + "), so it did not look whether the packages are merged", nil
	}
	has := map[string]bool{}
	read := func(ref string) bool {
		log, err := x.VCS.Log(ref)
		for _, c := range log {
			has[c.ID] = true
		}
		return err == nil
	}
	known := read("refs/heads/" + to.Branch)
	far := "refs/remotes/" + to.Remote + "/" + to.Branch
	if to.Remote != "" {
		known = read(far) || known
	}
	lacks := func() (out []string) {
		for _, p := range slices.Sorted(maps.Keys(cs)) {
			if !slices.ContainsFunc(cs[p], func(id string) bool { c, err := x.VCS.Head(id); return err == nil && has[c.ID] }) {
				out = append(out, p)
			}
		}
		return out
	}
	left := lacks()
	if len(left) > 0 && to.Remote != "" {
		if err := x.VCS.Fetch(to.Remote, to.Branch); err != nil && !errors.Is(err, sio.ErrNotFound) {
			return "SE cannot tell whether " + to.Branch + " has the commit that " + strings.Join(left, ", ") + " names: it is not in " + to.Branch + " here, and " + to.Remote + " cannot be read (" + vcs.Line(err) + ")", nil
		}
		known = read(far) || known
		left = lacks()
	}
	switch {
	case len(left) == 0:
		return "", nil
	case !known:
		return "SE cannot tell whether the packages are merged: the history of " + to.Branch + " cannot be read here", nil
	}
	no := cli.Refuse(errid.StateStepIncomplete, "step "+step.ID+" is not done; nothing committed: "+left[0]+" names no commit that "+to.Branch+" has ("+strings.Join(cs[left[0]], ", ")+")",
		"merge the package into "+to.Branch+", and name the commit there that brings it; then se "+step.ID)
	return "", &no
}

// runTests runs the project's test command when the step asks for it: red must fail, and for the right reason; the
// build must pass. It gives the trailer that records the run, or the refusal. unseen is the end of the output when SE saw no
// sign in it that a test ran, as with a tool that it does not know. held says that the step was done before: tests that pass
// are then no fault of red, for the code is there.
func runTests(x sio.IO, step Step, held bool) (ran sio.Trailers, unseen string, a *cli.Answer) {
	refuse := func(cause, remedy string) (sio.Trailers, string, *cli.Answer) {
		a := cli.Refuse(errid.StateStepTests, "step "+step.ID+" is not done; nothing committed: "+cause, remedy+", then se "+step.ID)
		return nil, "", &a
	}
	want, runs, err := wstate.TestRuns(step.Holds, x.Files)
	switch {
	case err == nil && len(runs) == 0:
		return nil, "", codeOfNone(x, step)
	case err != nil:
		return refuse("the test command cannot be read ("+err.Error()+")", "check the file that names it")
	}
	var commands []string
	for _, r := range runs { // before one runs: a command that is not there is quick to see
		if r.Command == "" {
			return refuse("no test command is written down in "+r.File, `write the line "Test command: ..." in `+r.File)
		}
	}
	said := ""
	for _, r := range runs {
		if slices.Contains(commands, strings.Join(strings.Fields(r.Command), " ")) {
			continue
		}
		commands = append(commands, strings.Join(strings.Fields(r.Command), " "))
		exit, none, cause, remedy := runOne(x, want, r)
		if cause != "" {
			return refuse(cause, remedy)
		}
		said = fmt.Sprintf("%s, exit %d", want, exit)
		if none != "" {
			unseen = strings.TrimPrefix(unseen+"; "+none, "; ")
		}
		if want == "fail" && exit == 0 {
			if st, err := ReadStatus(x); !held && (err != nil || st.Inputs[step.ID] == "") { // else red before: the code is there now
				return refuse("the tests pass before the build, so they show nothing: "+r.Command,
					"make each test check what the program does, with no code in place of the build")
			}
			if !held {
				ran = append(ran, sio.Trailer{Key: trailerReason, Value: "the tests changed after the build and pass"})
			}
		}
	}
	if unseen != "" {
		said += ", " + NoTestSeen
	}
	return append(sio.Trailers{{Key: "SE-Tests", Value: said + ": " + strings.Join(commands, "; ")}}, ran...), unseen, nil
}

// runOne runs one test command, which must do want. It gives the exit, the end of the output when SE saw no sign of a test in it, and why the step
// cannot end, with what to do.
func runOne(x sio.IO, want string, run wstate.Run) (exit int, unseen, cause, remedy string) {
	command := run.Command
	r, err := x.Programs.Run("sh", []string{"-c", command}, "")
	if err != nil {
		return 0, "", "the test command did not start (" + err.Error() + ")", "repair the command " + command + " in " + run.File
	}
	of := ""
	if run.Item {
		of = " of " + run.File
	}
	out := strings.TrimSpace(r.Stdout + "\n" + r.Stderr)
	tail := " (its last lines: " + strings.ReplaceAll(lastLines(out, testLines), "\n", " | ") + ")" // a refusal is one line
	switch {
	case r.Exit == 126 || r.Exit == 127 || brokenShell.MatchString(out):
		return 0, "", "the test command itself does not run: " + command + tail, "repair the command in " + run.File
	case r.Exit != 0 && wrongCall.MatchString(out) && !someTests.MatchString(out):
		return 0, "", "the test command is called wrongly, so no test ran: " + command + tail, "repair the command in " + run.File
	case noTests.MatchString(out) && !someTests.MatchString(out):
		return 0, "", "the test command" + of + " runs no test: " + command + tail, "make the command find the tests"
	case want == "pass" && r.Exit != 0:
		return 0, "", "the tests" + of + " fail: " + command + tail, "repair the code"
	case want == "fail" && r.Exit != 0 && brokenTest.MatchString(out):
		return 0, "", "the tests fail for the wrong reason, an error in the test code itself: " + command + tail, "repair the test"
	}
	if !someTests.MatchString(out) && !missingCode.MatchString(out) {
		unseen = command + ": exit " + strconv.Itoa(r.Exit) + tail
	}
	return r.Exit, unseen, "", ""
}

// warnUnseen says to the end of a step that SE saw no test in the output of the test command.
func warnUnseen(a cli.Answer, unseen string) cli.Answer {
	if unseen == "" {
		return a
	}
	return a.Warn("SE saw no test in the output of the test command: "+unseen,
		"read the output yourself: did a test run, and does it say what the step needs? If not, repair the command and end the step again")
}

// What the output of the common test runners says when no test ran, when some did, when the code that they test is not there,
// when the command was called wrongly, and when the test code is broken. Another tool gives none of these signs: SE says then
// that it saw no test, and goes on.
var (
	noTests     = regexp.MustCompile(`(?i)\bran 0 tests|no tests? (ran|found|were run|to run)|collected 0 items|\[no test files\]|\b0 passing|^1\.\.0|# tests 0\b`)
	someTests   = regexp.MustCompile(`(?i)\bran [1-9][0-9]* tests?|[1-9][0-9]* (passed|failed|passing|failing)|--- (FAIL|PASS)|# tests [1-9]|(?m:^ok\s+\S+\s+(\(cached\)|[0-9.]+s)\s*$)`)
	missingCode = regexp.MustCompile(`ModuleNotFoundError|ImportError|Cannot find (module|name|package)|cannot find (symbol|package|crate|module)|undefined: |undefined reference|unresolved import|\[build failed\]|could not compile|[Ee]rrors? during collection`)
	wrongCall   = regexp.MustCompile(`(?im)^usage: |unrecognized (arguments?|option)|(unknown|invalid|illegal) (option|flag|shorthand)|expected one argument|flag provided but not defined|No rule to make target|missing script`)
	// the shell could not read the command line itself: that is no red test
	brokenShell = regexp.MustCompile(`(?m)^\S*\bsh: .*[Ss]yntax error`)
	brokenTest  = regexp.MustCompile(`SyntaxError|IndentationError|syntax error`)
)

func lastLines(s string, n int) string {
	ls := strings.Split(s, "\n")
	return strings.Join(ls[max(0, len(ls)-n):], "\n")
}

// after gives what follows a checkpoint: the next step with what its output must hold, for an agent also how it is done, and
// the growth notice.
func after(x sio.IO) []string {
	st, err := ReadStatus(x)
	if err != nil {
		return nil
	}
	if st.Flow {
		out := []string{wstate.FlowNext, wstate.FlowRole}
		if st.Behind != nil {
			out = append(out, wstate.FlowStep(st.Behind.Label(), st.Waits[st.Behind.ID]))
		}
		return out
	}
	var out []string
	if st.Next == nil {
		return append(out, "every step is green: the work is done"+changeLine(st))
	}
	if w := st.Waits[st.Next.ID]; w != "" {
		return append(out, "next: "+st.Next.Label()+": "+w)
	}
	do := st.Next.Do()
	if s := st.Next; len(s.Owns) > 0 && !s.Gate && slices.Contains(st.Done, s.ID) && len(st.Changed[s.ID]) == 0 && len(st.Missing[s.ID]) == 0 {
		do = wstate.Again(s.ID, s.Name, s.Owns, s.Holds)
	}
	do[0] = "next: " + do[0]
	out = append(out, do...)
	if x.Caller().By == "agent" { // it can go on in the same turn, and no hook tells it the way then
		out = append(out, Way(x, *st.Next)...)
	}
	return out
}

// changeLine says where a change of finished work comes in: at the first step it touches.
func changeLine(st Status) string {
	if len(st.Model) == 0 || len(st.Model[0].Owns) == 0 {
		return ""
	}
	return "; a change starts at the first step it touches: change " + Places(st.Model[0]) + ", then se " + st.Model[0].ID
}

// Places names the owned paths of the step for a reader.
func Places(s Step) string { return wstate.Places(s.Owns) }

// Do gives what to do for the step: its output, its command and what the output must hold.
func (s Step) Do() []string { return wstate.Do(s.ID, s.Name, s.Owns, s.Holds) }

// Way gives how the step is done: its step model, then the notes that the step loads; for a step with no step model, the notes
// alone. None: the process says no way.
func Way(x sio.IO, s Step) []string {
	out := msg.WayLines(s.Model)
	if r, _ := process.ProjectGuidance(x.Files, x.VCS); r != nil {
		u, _ := r.Use(s.ID)
		for _, n := range u.Notes {
			if n.Text != "" {
				out = append(append(out, n.Name+":"), strings.Split(strings.TrimRight(n.Text, "\n"), "\n")...)
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	if len(s.Model) == 0 { // it has cards of methods, and no way of its own
		return append([]string{"The cards for " + s.ID + ":"}, out...)
	}
	return append([]string{"How " + s.ID + " is done:"}, out...)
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
	return slices.DeleteFunc(ps, func(p string) bool { return strings.HasSuffix(p, "/") || wstate.InJunk(p) }), err
}

// uncommitted gives a file of the output of the step that is in no commit as it is now, "" for none. Of a file that several steps share only the
// part of this step counts.
func uncommitted(x sio.IO, s Step) (string, error) {
	ps, err := changes(x.VCS)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(ps, s.owned)
	if i < 0 {
		return "", nil
	}
	if !workStep(s).Parted() {
		return ps[i], nil
	}
	there, err := wstate.AtCommit(x.VCS, "HEAD")
	if err != nil {
		return "", err
	}
	had, err := wstate.OutputHash(workStep(s), there)
	if err != nil {
		return "", err
	}
	if now, err := wstate.OutputHash(workStep(s), wstate.InGit(x.VCS, x.Files)); err != nil || now == had {
		return "", err
	}
	return ps[i], nil
}

// inMessage finds a trailer line anywhere in the message of a commit, also behind the blanks that git merge --squash puts before it, or the ">" of SE.
var inMessage = regexp.MustCompile(`(?m)^[ \t>]*([A-Za-z]+(?:-[A-Za-z]+)*): (.+?)\r?$`)

// CanHaveYes says whether the person can have said yes to an output of the step before: asks says whether a text of it asks them. Two things tell it.
// Each end of the step in the history: a squash holds the ends of many steps and only its own text, so an end that was of another text counts too. Git
// takes only the last lines of a message for trailers, and a squash of GitHub has each end below the one before, so the whole message is read.
// And each commit of the output whose text asks them, for its end can be lost. All that cannot be read counts as well.
func CanHaveYes(x sio.IO, s Step, asks func(there sio.Files) (bool, error)) bool {
	log, err := x.VCS.Log("HEAD")
	if errors.Is(err, sio.ErrNotFound) { // no commit yet
		return false
	}
	return err != nil || slices.ContainsFunc(log, func(c sio.Commit) bool {
		var all sio.Trailers
		for _, m := range inMessage.FindAllStringSubmatch(c.Message, -1) {
			all = append(all, sio.Trailer{Key: m[1], Value: strings.TrimSpace(m[2])})
		}
		ends := slices.DeleteFunc(vc.Marks([]sio.Commit{{Trailers: all}, {Trailers: c.Trailers}}), func(e sio.Commit) bool {
			id := e.Trailers.Get(vc.TrailerStep)
			return id != s.ID && !slices.Contains(s.RenamedFrom, id)
		})
		if len(ends) == 0 && !slices.ContainsFunc(c.Files, s.owned) {
			return false
		}
		there, err := wstate.AtCommit(x.VCS, c.ID)
		if err != nil {
			return true
		}
		text, err := wstate.OutputHash(workStep(s), there)
		if err != nil || slices.ContainsFunc(ends, func(e sio.Commit) bool { return e.Trailers.Get(vc.TrailerOutput) != text }) {
			return true
		}
		if wstate.Files(there, s.Owns[0]) == 0 { // the commit took it away
			return false
		}
		asked, err := asks(there)
		return err != nil || asked
	})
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
	return sio.Trailers{{Key: vc.TrailerStep, Value: s.ID}, {Key: vc.TrailerVersion, Value: Version}, {Key: vc.TrailerInputs, Value: in}, {Key: vc.TrailerOutput, Value: out}}, err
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
	if cause, fix, ok := OnDefault(x); ok {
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

// OnDefault gives the cause of the refusal of an E2 commit that is not on a work branch (C02 error 4): only E8
// writes the default branch and the one that work lands in (Target), or the merge of the flow in a project that se-flow manages. A commit with no branch checked out, or with no default branch known, is refused as
// well, as se push refuses it. The one exception is the first commit of a new project, in a repository with no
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
			by, to = "the merge of the flow", ToCard
		}
		return land.Said(cur) + "; only " + by + " writes it", to, true
	}
	return "", "", false
}

// RaidPath is the RAID register: the steps ask for entries in it, so the step in which it changed commits it.
const RaidPath = "docs/raid.md"

// raidEntry is the file of an entry, in a register that has one for each.
var raidEntry = regexp.MustCompile(`^raid/[A-Z]+[0-9]+\.md$`)

// GateNotes is the folder of the notes that the preparation of a gate settles (PS5.3), one file per preparation.
const GateNotes = "docs/gates/"

// elementOnly says whether p is one of the element-owned files outside every step that the checkpoint of the step
// in which it changed commits (C02 use 3, CR-7 G8): AGENTS.md, .se/corrections.yaml, .se/frozen/, docs/gates/, docs/decisions/ and the RAID register. Any other
// file outside the step's owned paths stays uncommitted, also one in a path an element owns (process/, .gitignore): it
// may be the person's own file. The project settings file is never one: only se config commits it (C04).
func elementOnly(model []Step, p string) bool {
	if p != "AGENTS.md" && p != RaidPath && !raidEntry.MatchString(p) && p != ".gitignore" && p != ".se/corrections.yaml" && p != manifestPath && !strings.HasPrefix(p, "docs/decisions/") &&
		!strings.HasPrefix(p, GateNotes) && // the notes that the preparation of a gate settles (PS5.3)
		!strings.HasPrefix(p, ".se/frozen/") && // the template versions of the documents (PS2.3)
		!strings.HasPrefix(p, changesDir+"/") { // the change records of se change add (C34)
		return false
	}
	return !slices.ContainsFunc(model, func(s Step) bool { return s.owned(p) })
}

// trailerReason holds why a person or an agent set something by hand.
const trailerReason = "SE-Reason"

// StepCmd is `se step done <id> --reason <why>` (C42 error 4): it marks a step done whose trailer a squash or a rebase
// removed, with an empty checkpoint that carries the trailers and the reason. The step's output must be there, and the
// tests that the step asks for run again. It gives no word of the person: it takes no gate.
func StepCmd(x sio.IO, args []string, ask ...func() *cli.Answer) cli.Answer {
	if len(args) != 4 || args[0] != "done" || args[2] != "--reason" || strings.TrimSpace(args[3]) == "" {
		return cli.Refuse(errid.CliUsage, "se step takes done <id> --reason <why>", `se step done <id> --reason "<why>"`)
	}
	id := args[1]
	model, step, refused := stepFor(x, id, "se step done "+id+" --reason <why>")
	if refused != nil {
		return *refused
	}
	if workStep(step).Judged() {
		return cli.Refuse(errid.ProcessPersonOnly, "only the person passes "+id+"; nothing committed", "se "+id+": it says what the gate waits for")
	}
	if a := says(x, step); a != nil {
		return *a
	}
	held, err := held(x.VCS, step)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the output of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
	}
	if !held {
		return cli.Refuse(errid.StateStepEmpty, "step "+id+" has no committed output; nothing committed",
			"write the step's output in "+strings.Join(step.Owns, ", ")+" and commit it with se "+id)
	}
	if p, err := uncommitted(x, step); err != nil {
		return cli.Fail(errid.StateRead, "cannot read the output of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
	} else if p != "" {
		return cli.Refuse(errid.StateStepEmpty, "step "+id+" has an output that is in no commit: "+p+"; nothing committed", "se "+id+" commits it and ends the step")
	}
	ran, unseen, a := runTests(x, step, true)
	if a != nil {
		return *a
	}
	for _, q := range ask {
		if a := q(); a != nil {
			return *a
		}
	}
	ts, err := trailers(x, model, step)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the files of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
	}
	c, err := x.VCS.CommitEmpty("step "+id+" (marked done)", append(append(ts, ran...), sio.Trailer{Key: trailerReason, Value: args[3]}))
	if err != nil {
		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run se step done "+id+" again")
	}
	return warnUnseen(cli.Result(fmt.Sprintf("committed %.6s: step %s marked done (no files)", c, id)), unseen)
}
