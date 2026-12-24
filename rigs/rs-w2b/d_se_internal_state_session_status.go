diff --git a/se/internal/state/status.go b/se/internal/state/session/status.go
similarity index 53%
rename from se/internal/state/status.go
rename to se/internal/state/session/status.go
index 3708528b9..38ea849a2 100644
--- a/se/internal/state/status.go
+++ b/se/internal/state/session/status.go

-package state
+package session
 
 import (
 	"encoding/json"

 	"se/internal/io/releases"
 	"se/internal/msg"
 	"se/internal/process"
-	"se/internal/vc"
+	"se/internal/state"
+	"se/internal/vc/trail"
 	wstate "se/internal/work/state"
 )
 
 // unknownRule is the rule of the warning finding of a trailer that names a step the model does not know (C42).
 const unknownRule = string(errid.TrailerStep)
 
-// Status is the project state (C03): read from the `SE-Step:` trailers of HEAD's history (DEC3) and the process
-// model (C42). There is no state file. Each step is green, unknown or out of date (C42); a repeatable step is
-// listed only when green.
+// Status is the project state (C03): what the Work queue derives of each step (wstate.States), from the `SE-Step:` trailers of HEAD's
+// history (DEC3) and the process model (C42). There is no state file.
 type Status struct {
-	Model     []Step
-	Done      []string // steps with a checkpoint, in model order
-	Green     []string // in model order
-	OutOfDate []string
-	Unknown   []string
-	Open      []string            // steps with changed owned files after their checkpoint, in model order
-	Changed   map[string][]string // the changed owned files of each open step
-	Inputs    map[string]string   // the SE-Inputs trailer of each step's latest checkpoint (C42)
-	Early     []string            // "5.3 done before its input 5.2"
-	Missing   map[string][]string // what the output of a step does not say (the holds of the step)
-	Waits     map[string]string   // what a step waits for: the bless of its issue, a report or a repair (PS5.2)
-	HandIn    []string            // the gates whose report is ready for the person
-	Blessed   map[string]wstate.Bless
-	Gate      map[string]string // the state of each gate
+	wstate.States
+	Model  []state.Step
 	Size   string        // the size of the installed process: small or full
-	Next      *Step             // the earliest out-of-date step; nil: the work is done
+	Next   *state.Step   // the earliest out-of-date step; nil: the work is done, or the flow has it
 	Local  string        // "not pushed: ..." when the branch is not on its remote (C26 error 1), or a push ended half way
 	Behind string        // what the remote's default branch had more at the last fetch; "" for nothing
 	Flow   bool          // se-flow manages the project: it has the next step (wstate.HasFlow)
 	Found  []api.Finding // the finding of the unknown steps, to keep or to close (C42 error 1)
 }
 
-// ReadStatus reads the project state. A foreign project has no state: SE starts from nothing there (F13). The
-// Work queue derives the states (WQ1.1, se/internal/work/state); a trailer that names a step the model does not know
-// is not counted, and Found holds the warning finding that names it. It writes nothing.
+// ReadStatus reads the project state. A foreign project has no state: SE starts from nothing there (F13). A trailer that names a step
+// the model does not know is not counted, and Found holds the warning finding that names it. It writes nothing.
 func ReadStatus(x sio.IO) (Status, error) {
-	model, err := Model(x.Files, x.VCS)
-	if err != nil {
-		return Status{}, err
-	}
-	st := Status{Model: model, Changed: map[string][]string{}, Inputs: map[string]string{}}
+	var st Status
 	var g sio.VersionControl
-	if Mode(x) == "SE" {
+	if state.Mode(x) == "SE" {
 		g, st.Flow = x.VCS, wstate.HasFlow(x.Files)
 	}
-	ws, err := wstate.Read(workSteps(model), g, x.Files)
-	if err != nil {
+	var err error
+	if st.Model, st.States, err = state.States(x, g); err != nil {
 		return st, err
 	}
-	st.Done, st.Green, st.OutOfDate, st.Unknown, st.Open = ws.Done, ws.Green, ws.OutOfDate, ws.Unknown, ws.Open
-	st.Changed, st.Inputs = ws.Changed, ws.Inputs
-	if i := slices.IndexFunc(model, func(s Step) bool { return s.ID == ws.Next }); ws.Next != "" && i >= 0 && !st.Flow {
-		st.Next = &st.Model[i]
+	if next, ok := state.Find(st.Model, st.States.Next); ok && !st.Flow {
+		st.Next = &next
 	}
-	st.Missing, st.Waits, st.HandIn, st.Blessed, st.Gate = ws.Missing, ws.Waits, ws.HandIn, ws.Blessed, ws.Gate
 	st.Size = process.SizeOf(x.Files, x.VCS)
-	for _, e := range ws.Early {
-		st.Early = append(st.Early, e.Step+" done before its input "+e.Input+`; if its output still holds: se step done `+e.Step+` --reason "<why>"`)
-	}
 	if g == nil {
 		return st, nil
 	}

 		if err != nil {
 			return st, err
 		}
-		for _, s := range model {
-			if mine := slices.DeleteFunc(slices.Clone(ps), func(p string) bool { return !s.owned(p) }); len(mine) > 0 {
+		for _, s := range st.Model {
+			if mine := slices.DeleteFunc(slices.Clone(ps), func(p string) bool { return !s.Owned(p) }); len(mine) > 0 {
 				st.Open, st.Changed[s.ID] = append(st.Open, s.ID), mine
 			}
 		}
 	}
 	st.Local = unpushed(x.VCS)
 	if !st.Flow { // a card's branch joins the newest state when it is handed in
-		if st.Behind, err = vc.Behind(x.VCS); err != nil {
+		if st.Behind, err = trail.Behind(x.VCS); err != nil {
 			return st, err
 		}
 	}
-	if u, ok, err := ReadUnderWay(x.Files); err != nil {
+	if u, ok, err := state.ReadUnderWay(x.Files); err != nil {
 		st.Local = err.Error() + "; remedy: se push says how to go on"
 	} else if ok {
 		cause, fix := u.Said()
 		st.Local = cause + "; remedy: " + fix
 	}
-	st.Found = append([]api.Finding{unknownFinding(ws.Strange)}, outputFindings(st)...)
+	st.Found = append([]api.Finding{unknownFinding(st.Strange)}, outputFindings(st)...)
 	return st, nil
 }
 
-// workSteps gives the steps as the Work queue's derivation takes them.
-func workSteps(model []Step) []wstate.Step {
-	out := make([]wstate.Step, len(model))
-	for i, s := range model {
-		out[i] = workStep(s)
-	}
-	return out
-}
-
-func workStep(s Step) wstate.Step {
-	return wstate.Step{ID: s.ID, Inputs: s.Inputs, Owns: s.Owns, DefHash: s.DefHash, Repeatable: s.Repeatable,
-		RenamedFrom: s.RenamedFrom, Holds: s.Holds, Gate: s.Gate}
-}
-
 // Inputs gives the inputs of step s and the hash that its checkpoint records as SE-Inputs (WQ1.1: the Work queue's
 // InputHash, which covers the step's definition hash too).
-func Inputs(f sio.Files, model []Step, s Step) (paths []string, hash string, err error) {
-	return wstate.InputHash(workSteps(model), workStep(s), f)
+func Inputs(f sio.Files, model []state.Step, s state.Step) (paths []string, hash string, err error) {
+	return wstate.InputHash(state.Work(model), s.Step, f)
 }
 
 // held says whether HEAD holds an owned path of the step (C42).
-func held(g sio.VersionControl, s Step) (bool, error) {
+func held(g sio.VersionControl, s state.Step) (bool, error) {
 	c, err := g.Head("HEAD")
 	if errors.Is(err, sio.ErrNotFound) { // no commit yet
 		return false, nil

 	if err != nil {
 		return false, err
 	}
-	return wstate.Holds(g, c.ID, workStep(s))
+	return wstate.Holds(g, c.ID, s.Step)
 }
 
 // unpushed says "not pushed" when a remote exists and the branch's commit is not the one the remote has, or that Git does not say it.

 	return fmt.Sprintf("not pushed: %s does not have the branch %s as it is here", remote, branch)
 }
 
-// Is says whether the step id is in the state ("green", "unknown" or "out of date").
-func (st Status) Is(id, state string) bool {
-	return slices.Contains(map[string][]string{"green": st.Green, "unknown": st.Unknown, "out of date": st.OutOfDate}[state], id)
-}
+// Is says whether the step id is in the state (wstate.Green, Unknown or OutOfDate).
+func (st Status) Is(id, is string) bool { return st.Of[id] == is }
 
 // unknownFinding is the one warning finding that names the unknown steps, or with none the one that closes it (C05).
 func unknownFinding(unknown []string) api.Finding {
 	if len(unknown) == 0 {
-		return api.Closed(unknownRule, ModelPath)
+		return api.Closed(unknownRule, state.ModelPath)
 	}
-	return api.Finding{Rule: unknownRule, Path: ModelPath, Severity: "warning",
+	return api.Finding{Rule: unknownRule, Path: state.ModelPath, Severity: "warning",
 		Cause: "SE-Step trailers name steps the process model does not know: " + strings.Join(unknown, ", ") +
 			"; those commits are not counted",
-		Remedy: "add each id to renamed_from of its step in " + ModelPath + ", or mark the step with se step done <id> --reason <why>"}
+		Remedy: "add each id to renamed_from of its step in " + state.ModelPath + ", or mark the step with se step done <id> --reason <why>"}
 }
 
 // OutputRule is the rule of the finding of a step whose output does not say what the step must hold (F61.i).

 			continue
 		}
 		at := s.Holds[0].In
-		if slices.ContainsFunc(s.Inputs, func(in string) bool { return st.Is(in, "out of date") || st.Is(in, "unknown") }) {
+		waits := slices.ContainsFunc(s.Inputs, func(in string) bool { return st.Of[in] == wstate.OutOfDate || st.Of[in] == wstate.Unknown })
+		switch m := st.Missing[s.ID]; {
+		case waits || len(m) == 0 && st.Of[s.ID] == wstate.Green:
 			out = append(out, api.Closed(OutputRule, at))
-			continue
-		}
-		if len(st.Missing[s.ID]) == 0 {
-			if slices.Contains(st.Green, s.ID) {
-				out = append(out, api.Closed(OutputRule, at))
-			}
-			continue
-		}
+		case len(m) > 0:
 			out = append(out, api.Finding{Rule: OutputRule, Path: at, Severity: "error",
-			Cause:  "step " + s.ID + " is not done: " + strings.Join(st.Missing[s.ID], "; "),
-			Remedy: "write what is missing, then se " + s.ID})
+				Cause: "step " + s.ID + " is not done: " + strings.Join(m, "; "), Remedy: "write what is missing, then se " + s.ID})
+		}
 	}
 	return out
 }

 
 // Grown gives the one sentence that proposes the full process to a project that grew past the small one, or "".
 func Grown(f sio.Files, st Status) string {
-	if st.Size != process.Small || !slices.ContainsFunc(st.Model, func(s Step) bool { return s.ID == "need" }) {
+	if st.Size != process.Small || !slices.ContainsFunc(st.Model, func(s state.Step) bool { return s.ID == "need" }) {
 		return ""
 	}
 	why := ""

 // a crash). In a project that se-flow manages the lines of the flow come first, and no step of SE is next.
 func (st Status) Lines() []string {
 	var parts []string
+	late := "out of date"
 	if len(st.Done) == 0 {
-		parts = append(parts, "no steps done")
+		parts, late = []string{"no steps done"}, "to do"
 	}
-	for _, p := range []struct {
-		name string
-		ids  []string
-	}{{"green", st.Green}, {map[bool]string{true: "to do", false: "out of date"}[len(st.Done) == 0], st.OutOfDate}, {"unknown", st.Unknown}} {
-		if len(p.ids) > 0 {
-			parts = append(parts, p.name+": "+st.ranges(p.ids))
+	for _, p := range [][2]string{{"green", st.ranges(st.Green)}, {late, st.ranges(st.OutOfDate)}, {"unknown", st.ranges(st.Unknown)}} {
+		if p[1] != "" {
+			parts = append(parts, p[0]+": "+p[1])
 		}
 	}
 	if len(st.Open) > 0 {
 		parts = append(parts, "open: "+strings.Join(st.Open, ", "))
 	}
 	var lines []string
-	switch {
-	case st.Flow:
-		lines = []string{wstate.FlowNext, wstate.FlowRole, strings.Join(parts, "; ")}
-		if w := st.withYou(); w != "" {
-			lines = append(lines, w)
-		}
-	case st.Next != nil:
-		next := "next: " + st.Next.Label()
+	if st.Flow {
+		lines = append(lines, wstate.FlowNext, wstate.FlowRole, strings.Join(parts, "; "), st.withYou())
+	} else {
+		next := "next: none, the work is done" + changeLine(st)
+		if st.Next != nil {
+			next = "next: " + st.Next.Label()
 			if w := st.Waits[st.Next.ID]; w != "" {
 				next += ": " + w
 			}
-		lines = append([]string{strings.Join(append(parts, next), "; ")}, st.Early...)
-	default:
-		lines = append([]string{strings.Join(append(parts, "next: none, the work is done"+changeLine(st)), "; ")}, st.Early...)
 		}
-	if st.Behind != "" {
-		lines = append(lines, st.Behind)
+		lines = append(lines, strings.Join(append(parts, next), "; "))
+		for _, e := range st.Early {
+			lines = append(lines, e.Step+" done before its input "+e.Input+`; if its output still holds: se step done `+e.Step+` --reason "<why>"`)
 		}
-	if st.Local != "" {
-		lines = append(lines, st.Local)
 	}
+	lines = slices.DeleteFunc(append(lines, st.Behind, st.Local), func(l string) bool { return l == "" })
 	for _, s := range st.Model {
 		if m := st.Missing[s.ID]; len(m) > 0 {
 			lines = append(lines, s.ID+" has an output that is not enough: "+strings.Join(m, "; "))

 	if len(st.OutOfDate) == 0 || st.Size != process.Full { // Next is nil in a project of the flow
 		return ""
 	}
-	next, _ := findStep(st.Model, st.OutOfDate[0])
+	next, _ := state.Find(st.Model, st.OutOfDate[0])
 	if next.End != process.EndYes {
 		return ""
 	}

 // ranges joins the steps ids; a run of two or more steps next to each other in the model, in one chapter (the id
 // before its last "."), is shown as "first-last".
 func (st Status) ranges(ids []string) string {
-	chapter := func(id string) string {
-		if i := strings.LastIndex(id, "."); i > 0 {
-			return id[:i]
-		}
-		return ""
-	}
+	chapter := func(id string) string { return id[:max(0, strings.LastIndex(id, "."))] }
 	var out []string
-	for i := 0; i < len(st.Model); {
-		s := st.Model[i]
-		if !slices.Contains(ids, s.ID) {
-			i++
-			continue
-		}
-		j := i
-		for j+1 < len(st.Model) && slices.Contains(ids, st.Model[j+1].ID) && chapter(s.ID) != "" &&
-			chapter(st.Model[j+1].ID) == chapter(s.ID) {
-			j++
-		}
-		if j > i {
-			out = append(out, s.ID+"-"+st.Model[j].ID)
-		} else {
-			out = append(out, s.ID)
+	first := ""
+	for i, s := range st.Model {
+		switch {
+		case !slices.Contains(ids, s.ID):
+		case i > 0 && slices.Contains(ids, st.Model[i-1].ID) && chapter(s.ID) != "" && chapter(s.ID) == chapter(st.Model[i-1].ID):
+			out[len(out)-1] = first + "-" + s.ID
+		default:
+			first = s.ID
+			out = append(out, first)
 		}
-		i = j + 1
 	}
 	return strings.Join(out, ", ")
 }

 	if len(args) > 1 || len(args) == 1 && args[0] != "--json" {
 		return cli.Refuse(errid.CliUsage, "se state takes no arguments but --json", "se state")
 	}
-	if len(args) == 0 && Theirs(x) { // no next step: it would steer the agent away from the project's own rules (F13)
+	if len(args) == 0 && state.Theirs(x) { // no next step: it would steer the agent away from the project's own rules (F13)
 		return cli.Result(msg.NoMarker + ". Follow its own rules; SE keeps no steps here and refuses nothing\n" +
 			"se check --all gives advice; " + mayJoin)
 	}
 	st, err := ReadStatus(x)
 	if err != nil {
-		return unreadable(err, "check "+ModelPath)
+		return unreadable(err, "check "+state.ModelPath)
 	}
 	var a cli.Answer
 	if len(args) == 1 {
 		// one open step is a string, more than one a list (C03, CR-6 E8)
-		v := map[string]any{"done": st.Green, "open": strings.Join(st.Open, ""), "next": "", "se_version": releases.This()}
+		v := map[string]any{"done": append([]string{}, st.Green...), "open": strings.Join(st.Open, ""), "next": "", "se_version": releases.This()}
 		if len(st.Open) > 1 {
 			v["open"] = st.Open
 		}
-		if st.Green == nil {
-			v["done"] = []string{}
-		}
 		if st.Next != nil {
 			v["next"] = st.Next.ID
 		}
