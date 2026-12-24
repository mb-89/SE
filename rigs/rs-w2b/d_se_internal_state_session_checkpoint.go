diff --git a/se/internal/state/checkpoint.go b/se/internal/state/session/checkpoint.go
similarity index 70%
rename from se/internal/state/checkpoint.go
rename to se/internal/state/session/checkpoint.go
index 58ed6ed29..91cae2595 100644
--- a/se/internal/state/checkpoint.go
+++ b/se/internal/state/session/checkpoint.go

-package state
+package session
 
 import (
+	"cmp"
 	"errors"
 	"fmt"
 	"maps"

 	sio "se/internal/io"
 	"se/internal/io/releases"
 	"se/internal/io/vcs/gitwords"
+	"se/internal/msg"
 	"se/internal/process"
 	"se/internal/resolve/spelling"
-	"se/internal/vc"
+	"se/internal/state"
+	"se/internal/vc/trail"
 	wstate "se/internal/work/state"
 )
 

 // the step's owned paths or are the element files outside every step (C02 use 3: AGENTS.md, .se/corrections.yaml,
 // docs/decisions/), and only them. Any other changed file stays, and the answer names it. It adds the `SE-Step:`,
 // `SE-Version:` and `SE-Inputs:` trailers (the hash of the step's inputs, C42). Only E2 commits, on the work branch. A
-// step commits and never pushes, a gate step neither: the gate's bless pushes (DEC-U82, VC2.3). with says what the
-// end takes along: the reviews of the gates that the step prepares, and the yes of the person.
-func CommitStep(x sio.IO, stepID string, with ...Ending) cli.Answer {
-	model, step, refused := stepFor(x, stepID, "se "+stepID)
+// step commits and never pushes, a gate step neither: the gate's bless pushes (DEC-U82, VC2.3). end says what it takes
+// along: the yes of the person.
+func CommitStep(x sio.IO, stepID string, end Ending) cli.Answer {
+	run := "se " + stepID
+	model, step, refused := stepFor(x, stepID, run)
 	if refused != nil {
 		return *refused
 	}
 	if a := formFaults(x, step); a != nil { // before all: it writes in the files of the step
 		return *a
 	}
-	var end Ending
-	if len(with) > 0 {
-		end = with[0]
-	}
 	changed, err := changes(x.VCS)
 	if err != nil {
-		return cli.Refuse(errid.VcNoRepository, err.Error(), "run se "+stepID+" in a Git repository")
-	}
-	var mine, left []string // a file of another step or of the person stays as it is, and the answer names it
-	for _, p := range changed {
-		if step.owned(p) || elementOnly(model, p) {
-			mine = append(mine, p)
-		} else {
-			left = append(left, p)
+		return cli.Refuse(errid.VcNoRepository, err.Error(), "run "+run+" in a Git repository")
 	}
-	}
-	changed = mine
+	// a file of another step or of the person stays as it is, and the answer names it
+	left := slices.DeleteFunc(slices.Clone(changed), func(p string) bool { return step.Owned(p) || elementOnly(model, p) })
+	changed = slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(left, p) })
 	if cause, remedy := derived.Home(x.Files, changed); cause != "" { // PS2.4
-		return cli.Refuse(errid.DocDerived, cause, remedy+"; then run se "+stepID)
+		return cli.Refuse(errid.DocDerived, cause, remedy+"; then run "+run)
 	}
-	if !slices.ContainsFunc(changed, step.owned) {
-		held, err := held(x.VCS, step)
-		switch {
+	if !slices.ContainsFunc(changed, step.Owned) {
+		switch held, err := held(x.VCS, step); {
 		case err != nil:
-			return cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
+			return cannotRead("the output of step "+step.ID, err, run)
 		case held:
 			return cli.Refuse(errid.StateStepHeld, "nothing to commit: the output of step "+step.ID+" is committed already",
 				`if it holds: se step done `+step.ID+` --reason "<why>"`)

 	}
 	file, undo, err := decide(x, step, end)
 	if err != nil {
-		return cli.Fail(errid.StateWrite, "cannot write what the person decided ("+err.Error()+")", "run se "+step.ID+" again")
-	}
-	if file != "" && !slices.Contains(changed, file) {
-		changed = append(changed, file)
+		return cli.Fail(errid.StateWrite, "cannot write what the person decided ("+err.Error()+")", "run "+run+" again")
 	}
 	page, err := list(x, model, step, left)
 	if err != nil {
-		return cli.Fail(errid.StateWrite, "cannot write "+manifestPath+" ("+err.Error()+")", "run se "+step.ID+" again")
+		return cli.Fail(errid.StateWrite, "cannot write "+manifestPath+" ("+err.Error()+")", "run "+run+" again")
+	}
+	for _, p := range []string{file, page} { // what SE wrote now goes along
+		if p != "" && !slices.Contains(changed, p) {
+			changed, left = append(changed, p), slices.DeleteFunc(left, func(l string) bool { return l == p })
 		}
-	if page != "" && !slices.Contains(changed, page) {
-		changed, left = append(changed, page), slices.DeleteFunc(left, func(p string) bool { return p == page })
 	}
 	ts, err := trailers(x, model, step)
 	if err != nil {
-		return cli.Fail(errid.StateRead, "cannot read the files of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
+		return cannotRead("the files of step "+step.ID, err, run)
 	}
-	ts = append(ts, ran...)
-	id, err := x.VCS.Commit("step "+step.ID, ts, changed)
+	id, err := x.VCS.Commit("step "+step.ID, append(ts, ran...), changed)
 	if err != nil {
 		if no := undo(); no != nil {
-			return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+"), and "+file+" keeps the decision of it ("+no.Error()+")", "take its last row out, then run se "+step.ID+" again")
+			return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+"), and "+file+" keeps the decision of it ("+no.Error()+")", "take its last row out, then run "+run+" again")
 		}
-		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run se "+step.ID+" again")
+		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run "+run+" again")
 	}
 	n := fmt.Sprintf("%d files", len(changed))
 	if len(changed) == 1 {

 }
 
 // notMine names the changed files that a checkpoint left, with what commits them: their own step, or git.
-func notMine(model []Step, left []string) string {
+func notMine(model []state.Step, left []string) string {
 	if len(left) == 0 {
 		return ""
 	}
 	by := map[string][]string{}
 	for _, p := range left {
 		how := "git"
-		if s, ok := Owner(model, p); ok {
+		if s, ok := state.Owner(model, p); ok {
 			how = "se " + s.ID
 		}
 		by[how] = append(by[how], p)

 
 // says refuses the end of a step whose output does not say what the step must hold: the refusal names each thing that
 // is missing. nil: the output says it.
-func says(x sio.IO, model []Step, step Step) *cli.Answer {
+func says(x sio.IO, model []state.Step, step state.Step) *cli.Answer {
 	missing, err := wstate.Missing(step.Holds, x.Files)
-	if err == nil {
-		var points []string
-		points, err = wstate.PointFaults(step.Holds, x.Files)
-		missing = append(missing, points...)
-	}
-	if err == nil {
-		var left []string
-		left, _, err = dropped(x, model, step)
-		missing = append(missing, left...)
-	}
-	if err != nil {
-		a := cli.Fail(errid.StateRead, "cannot read the output of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
+	points, noPoints := wstate.PointFaults(step.Holds, x.Files)
+	left, _, noGone := dropped(x, model, step)
+	if err = cmp.Or(err, noPoints, noGone); err != nil {
+		a := cannotRead("the output of step "+step.ID, err, "se "+step.ID)
 		return &a
 	}
-	if len(missing) == 0 {
+	if missing = slices.Concat(missing, points, left); len(missing) == 0 {
 		return nil
 	}
-	a := cli.Refuse(errid.StateStepIncomplete, "step "+step.ID+" is not done; nothing committed: "+strings.Join(missing, "; "),
-		"write what is missing, then se "+step.ID)
-
-	return &a
+	return notDone(errid.StateStepIncomplete, step, strings.Join(missing, "; "), "write what is missing")
 }
 
 // testLines is how many lines of a test run's output an answer shows.

 
 // runTests runs the project's test command when the step asks for it: red must fail, and for the right reason; the
 // build must pass. It gives the trailer that records the run, or the refusal.
-func runTests(x sio.IO, step Step) (sio.Trailers, *cli.Answer) {
+func runTests(x sio.IO, step state.Step) (sio.Trailers, *cli.Answer) {
 	refuse := func(cause, remedy string) (sio.Trailers, *cli.Answer) {
-		a := cli.Refuse(errid.StateStepTests, "step "+step.ID+" is not done; nothing committed: "+cause, remedy+", then se "+step.ID)
-		return nil, &a
+		return nil, notDone(errid.StateStepTests, step, cause, remedy)
 	}
 	want, command, err := wstate.TestCommand(step.Holds, x.Files)
+	from := "" // the file that names the command
+	if i := slices.IndexFunc(step.Holds, func(h msg.Hold) bool { return h.Tests != "" }); i >= 0 {
+		from = step.Holds[i].Command
+	}
 	switch {
 	case want == "" && err == nil:
 		return nil, nil
 	case err != nil:
 		return refuse("the test command cannot be read ("+err.Error()+")", "check the file that names it")
 	case command == "":
-		return refuse("no test command is written down", `write the line "Test command: ..." in `+commandFile(step))
+		return refuse("no test command is written down", `write the line "Test command: ..." in `+from)
 	}
 	r, err := x.Programs.Run("sh", []string{"-c", command}, "")
 	if err != nil {
 		return refuse("the test command did not start ("+err.Error()+")", "repair the command "+command)
 	}
 	out := strings.TrimSpace(r.Stdout + "\n" + r.Stderr)
-	tail := " (its last lines: " + strings.ReplaceAll(lastLines(out, testLines), "\n", " | ") + ")" // a refusal is one line
+	last := strings.Split(out, "\n")
+	tail := " (its last lines: " + strings.Join(last[max(0, len(last)-testLines):], " | ") + ")" // a refusal is one line
 	trailer := sio.Trailers{{Key: "SE-Tests", Value: fmt.Sprintf("%s, exit %d: %s", want, r.Exit, strings.Join(strings.Fields(command), " "))}}
 	switch {
 	case r.Exit == 126 || r.Exit == 127 || brokenShell.MatchString(out):
-		return refuse("the test command itself does not run: "+command+tail, "repair the command in "+commandFile(step))
+		return refuse("the test command itself does not run: "+command+tail, "repair the command in "+from)
 	case noTests.MatchString(out) && !someTests.MatchString(out):
 		return refuse("the test command runs no test: "+command+tail, "make the command find the tests")
 	case want == "pass" && r.Exit != 0:

 	brokenTest  = regexp.MustCompile(`SyntaxError|IndentationError|syntax error`)
 )
 
-// commandFile gives the file that names the test command of a step.
-func commandFile(step Step) string {
-	for _, h := range step.Holds {
-		if h.Tests != "" {
-			return h.Command
-		}
-	}
-	return ""
-}
-
-func lastLines(s string, n int) string {
-	ls := strings.Split(s, "\n")
-	return strings.Join(ls[max(0, len(ls)-n):], "\n")
-}
-
 // after gives what follows a checkpoint: the next step with what its output must hold, and the growth notice.
 func after(x sio.IO) []string {
 	st, err := ReadStatus(x)

 }
 
 // Places names the owned paths of a step for a reader: a long list, as that of the code, by its first path.
-func Places(s Step) string {
+func Places(s state.Step) string {
 	if len(s.Owns) <= 3 {
 		return strings.Join(s.Owns, ", ")
 	}

 }
 
 // HoldLines gives what the output of the step must hold, a line per thing.
-func HoldLines(s Step) []string {
+func HoldLines(s state.Step) []string {
 	var out []string
 	for _, h := range s.Holds {
 		out = append(out, "  "+h.In+" must have "+wstate.Asks(h))

 
 // trailers are the trailers of a checkpoint of the step s now (C02, C42): the hash of its inputs, and that of its output, by
 // which a copy of the checkpoint in the message of a squash is known to be of the text there.
-func trailers(x sio.IO, model []Step, s Step) (sio.Trailers, error) {
+func trailers(x sio.IO, model []state.Step, s state.Step) (sio.Trailers, error) {
 	f := wstate.InGit(x.VCS, x.Files)
 	_, in, err := Inputs(f, model, s)
 	if err != nil {
 		return nil, err
 	}
-	out, err := wstate.OutputHash(workStep(s), f)
-	return sio.Trailers{{Key: vc.TrailerStep, Value: s.ID}, {Key: vc.TrailerVersion, Value: releases.This()}, {Key: vc.TrailerInputs, Value: in}, {Key: vc.TrailerOutput, Value: out}}, err
+	out, err := wstate.OutputHash(s.Step, f)
+	return sio.Trailers{{Key: trail.TrailerStep, Value: s.ID}, {Key: trail.TrailerVersion, Value: releases.This()}, {Key: trail.TrailerInputs, Value: in}, {Key: trail.TrailerOutput, Value: out}}, err
 }
 
 // stepFor is the start of a checkpoint of the step id (C02): in an SE project, on a work branch, a step of the
 // process model. It gives the model and the step, or the answer to return; again names the command to type again.
-func stepFor(x sio.IO, id, again string) ([]Step, Step, *cli.Answer) {
-	refuse := func(a cli.Answer) ([]Step, Step, *cli.Answer) { return nil, Step{}, &a }
-	if Mode(x) != "SE" {
-		return refuse(Foreign(x, "SE does not commit here", "commit with git"))
+func stepFor(x sio.IO, id, again string) ([]state.Step, state.Step, *cli.Answer) {
+	refuse := func(a cli.Answer) ([]state.Step, state.Step, *cli.Answer) { return nil, state.Step{}, &a }
+	if state.Mode(x) != "SE" {
+		return refuse(state.Foreign(x, "SE does not commit here", "commit with git"))
 	}
-	u, ok, err := ReadUnderWay(x.Files)
+	u, ok, err := state.ReadUnderWay(x.Files)
 	if err != nil {
 		return refuse(cli.Fail(errid.StateRead, err.Error(), again))
 	}

 	if cause, fix, ok := OnDefault(x.VCS); ok {
 		return refuse(cli.Refuse(errid.VcBranchDefault, cause, fix+", then "+again))
 	}
-	model, err := Model(x.Files, x.VCS)
+	model, err := state.Model(x.Files, x.VCS)
 	if err != nil {
-		return refuse(unreadable(err, "check "+ModelPath))
+		return refuse(unreadable(err, "check "+state.ModelPath))
 	}
-	step, ok := findStep(model, id)
+	step, ok := state.Find(model, id)
 	if !ok {
-		return refuse(noStep(model, id))
+		return refuse(cli.Refuse(errid.StateStepUnknown, "no step "+id+" in the process model", "use "+strings.Join(spelling.Closest(id, ids(model)), " or ")))
 	}
 	return model, step, nil
 }
 
-// findStep gives the step id of the model, or false.
-func findStep(model []Step, id string) (Step, bool) {
-	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == id })
-	if i < 0 {
-		return Step{}, false
-	}
-	return model[i], true
-}
-
-// noStep is the refusal of a step id the process model does not have, with the closest ids.
-func noStep(model []Step, id string) cli.Answer {
-	return cli.Refuse(errid.StateStepUnknown, "no step "+id+" in the process model", "use "+strings.Join(spelling.Closest(id, ids(model)), " or "))
-}
-
-// NameDefault is the first half of the remedy where no default branch is known. Git's setting counts for a branch that is
-// here.
-const NameDefault = "name a branch that is here with git config init.defaultBranch <branch> (git fetch origin <branch>:<branch> brings one)"
-
 // OnDefault gives the cause of the refusal of an E2 commit that is not on a work branch (C02 error 4): only E8
 // writes the default branch, or the merge of the flow in a project that se-flow manages. A commit with no branch checked out, or with no default branch known, is refused as
 // well, as se push refuses it. The one exception is the first commit of a new project, in a repository with no

 	def, remote, err := g.DefaultBranch()
 	switch {
 	case err != nil:
-		return gitwords.Line(err), NameDefault, true
+		return gitwords.Line(err), state.NameDefault, true
 	case remote == "" && cur == def:
 		return "", "", false // no remote: nobody else works on it, so the default branch is the work branch
 	case cur == def:
 		by, to := "se push", work
-		if flow, _ := Flow(g); flow { // the words of the refusal alone
-			by, to = "the merge of the flow", ToCard
+		if flow, _ := state.Flow(g); flow { // the words of the refusal alone
+			by, to = "the merge of the flow", state.ToCard
 		}
 		return def + " is the default branch; only " + by + " writes it", to, true
 	}

 const GateNotes = "docs/gates/"
 
 // elementOnly says whether p is one of the element-owned files outside every step that the checkpoint of the step
-// in which it changed commits (C02 use 3, CR-7 G8): AGENTS.md, .se/corrections.yaml, .se/frozen/, docs/gates/ and docs/decisions/. Any other
+// in which it changed commits (C02 use 3, CR-7 G8): AGENTS.md, .se/corrections.yaml, the template versions of the documents in .se/frozen/
+// (PS2.3), the notes of a gate and what the person decided in docs/gates/, and docs/decisions/. Any other
 // file outside the step's owned paths stays uncommitted, also one in a path an element owns (process/, .gitignore): it
 // may be the person's own file. The project settings file is never one: the person set it, and commits it (C04).
-func elementOnly(model []Step, p string) bool {
-	if p != "AGENTS.md" && p != ".gitignore" && p != ".se/corrections.yaml" && p != manifestPath && !strings.HasPrefix(p, "docs/decisions/") &&
-		!strings.HasPrefix(p, GateNotes) && // the notes of a gate, and what the person decided
-		!strings.HasPrefix(p, ".se/frozen/") { // the template versions of the documents (PS2.3)
-		return false
-	}
-	return !slices.ContainsFunc(model, func(s Step) bool { return s.owned(p) })
+func elementOnly(model []state.Step, p string) bool {
+	mine := slices.Contains([]string{"AGENTS.md", ".gitignore", ".se/corrections.yaml", manifestPath}, p) ||
+		slices.ContainsFunc([]string{"docs/decisions/", GateNotes, ".se/frozen/"}, func(dir string) bool { return strings.HasPrefix(p, dir) })
+	_, owned := state.Owner(model, p)
+	return mine && !owned
 }
 
 // trailerReason holds why a person or an agent set something by hand.

 	if len(args) != 4 || args[0] != "done" || args[2] != "--reason" || strings.TrimSpace(args[3]) == "" {
 		return cli.Refuse(errid.CliUsage, "se step takes done <id> --reason <why>", `se step done <id> --reason "<why>"`)
 	}
-	id := args[1]
-	model, step, refused := stepFor(x, id, "se step done "+id+" --reason <why>")
+	id, run := args[1], "se step done "+args[1]
+	model, step, refused := stepFor(x, id, run+" --reason <why>")
 	if refused != nil {
 		return *refused
 	}

 	}
 	held, err := held(x.VCS, step)
 	if err != nil {
-		return cli.Fail(errid.StateRead, "cannot read the output of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
+		return cannotRead("the output of step "+id, err, run)
 	}
 	if !held {
 		return cli.Refuse(errid.StateStepEmpty, "step "+id+" has no committed output; nothing committed",

 	if step.End == process.EndYes {
 		ok, err := decidedThis(x, step)
 		if err != nil {
-			return cli.Fail(errid.StateRead, "cannot read what the person decided with step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
+			return cannotRead("what the person decided with step "+id, err, run)
 		}
 		if !ok {
 			return *yes(step, Ending{})

 	}
 	ts, err := trailers(x, model, step)
 	if err != nil {
-		return cli.Fail(errid.StateRead, "cannot read the files of step "+id+" ("+err.Error()+")", "run se step done "+id+" again")
+		return cannotRead("the files of step "+id, err, run)
 	}
 	c, err := x.VCS.CommitEmpty("step "+id+" (marked done)", append(ts, sio.Trailer{Key: trailerReason, Value: args[3]}))
 	if err != nil {
-		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run se step done "+id+" again")
+		return cli.Fail(errid.VcGit, "checkpoint commit failed ("+err.Error()+")", "run "+run+" again")
 	}
 	return cli.Result(fmt.Sprintf("committed %.6s: step %s marked done (no files)", c, id))
 }
