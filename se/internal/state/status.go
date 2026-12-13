package state

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
)

// unknownRule is the rule of the warning finding of a trailer that names a step the model does not know (C42).
const unknownRule = "se-005"

// Status is the project state (C03): read from the `SE-Step:` trailers of HEAD's history (DEC3) and the process
// model (C42). There is no state file. Each step is green, unknown or out of date (C42); a repeatable step is
// listed only when green.
type Status struct {
	Model     []Step
	Done      []string // steps with a checkpoint, in model order
	Green     []string // in model order
	OutOfDate []string
	Unknown   []string
	Open      []string            // steps with changed owned files after their checkpoint, in model order
	Changed   map[string][]string // the changed owned files of each open step
	Inputs    map[string]string   // the SE-Inputs trailer of each step's latest checkpoint (C42)
	Early     []string            // "5.3 done before its input 5.2"
	Next      *Step               // the earliest out-of-date step; nil: the work is done
	Local     string              // "not pushed: ..." when the branch is not on its remote (C26 error 1)
	Found     []api.Finding       // the finding of the unknown steps, to keep or to close (C42 error 1)
}

// ReadStatus reads the project state. A foreign project has no state: SE starts from nothing there (F13). A trailer
// that names a step the model does not know is mapped through renamed_from; else it is not counted, and Found
// holds the warning finding that names it. It writes nothing.
func ReadStatus(x sio.IO) (Status, error) {
	model, err := Model(x.Files)
	if err != nil {
		return Status{}, err
	}
	st := Status{Model: model, Changed: map[string][]string{}, Inputs: map[string]string{}}
	if Mode(x) != "SE" {
		return st, st.states(x.Files, map[string]bool{})
	}
	ids := map[string]string{} // trailer value -> step id
	steps := map[string]Step{}
	for _, s := range model {
		for _, old := range s.RenamedFrom {
			ids[old] = s.ID
		}
	}
	for _, s := range model {
		ids[s.ID], steps[s.ID] = s.ID, s
	}
	log, _ := x.Git.Log("HEAD")       // no commits: no steps done (C03 error 1)
	checkpoint := map[string]string{} // step -> its newest checkpoint commit
	last := ""                        // the newest checkpoint commit of any step
	var unknown []string
	for i, c := range log {
		t := c.Trailers.Get("SE-Step")
		id, ok := ids[t]
		switch {
		case t == "":
			continue
		case !ok:
			if !slices.Contains(unknown, t) {
				unknown = append(unknown, t)
			}
			continue
		case checkpoint[id] == "" && holds(x.Git, log[i:], steps[id]):
			checkpoint[id], st.Inputs[id] = c.ID, c.Trailers.Get(inputsTrailer)
		}
		if last == "" {
			last = c.ID
		}
	}
	if last == "" && len(log) > 0 {
		last = log[len(log)-1].ID
	}
	since := map[string][]string{} // commit -> the files changed since it, uncommitted ones included
	changed := func(id string) []string {
		if _, ok := since[id]; !ok && id != "" {
			since[id], _ = x.Git.Changed(id)
		}
		return since[id]
	}
	done := map[string]bool{}
	for _, s := range model {
		cp, ok := checkpoint[s.ID]
		if !ok {
			cp = last
		}
		var mine []string
		for _, p := range changed(cp) {
			if s.owned(p) {
				mine = append(mine, p)
			}
		}
		switch {
		case len(mine) > 0:
			st.Open = append(st.Open, s.ID)
			st.Changed[s.ID] = mine
		case ok:
			st.Done = append(st.Done, s.ID)
			done[s.ID] = true
		}
	}
	for _, s := range model {
		for _, in := range s.Inputs {
			if done[s.ID] && !ready(model, done, in) {
				st.Early = append(st.Early, s.ID+" done before its input "+in+`; if its output still holds: se step done `+s.ID+` --reason "<why>"`)
			}
		}
	}
	st.Local = unpushed(x.Git, log)
	st.Found = []api.Finding{unknownFinding(unknown)}
	return st, st.states(x.Files, done)
}

// states sets the state of each step (C42) and the next step, the earliest out-of-date one (C03, F7). A step is
// out of date when it is not done, its output changed after its checkpoint, or the hash of its inputs differs from
// its checkpoint's SE-Inputs (a step with no inputs has nothing to compare); else unknown when a step it reads from is not green; else green. A repeatable step
// never blocks the order: it counts as green for the steps that read it, and is never proposed.
func (st *Status) states(f sio.Files, done map[string]bool) error {
	green := map[string]bool{}
	for i, s := range st.Model {
		_, hash, err := Inputs(f, st.Model, s)
		if err != nil {
			return err
		}
		switch {
		case !done[s.ID] || len(st.Changed[s.ID]) > 0 || len(s.Inputs) > 0 && st.Inputs[s.ID] != hash:
			if !s.Repeatable {
				st.OutOfDate = append(st.OutOfDate, s.ID)
				if st.Next == nil {
					st.Next = &st.Model[i]
				}
			}
		case slices.ContainsFunc(s.Inputs, func(in string) bool { return !green[in] && !repeatable(st.Model, in) }):
			if !s.Repeatable {
				st.Unknown = append(st.Unknown, s.ID)
			}
		default:
			green[s.ID] = true
			st.Green = append(st.Green, s.ID)
		}
	}
	return nil
}

// repeatable says whether the step id is repeatable.
func repeatable(model []Step, id string) bool {
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == id })
	return i >= 0 && model[i].Repeatable
}

// holds says whether the commit log[0] holds an owned path of the step (C42: a checkpoint counts when its owned
// paths existed in that commit). log is the commit and its ancestors: an owned folder holds a file one of them
// changed, when the commit has it.
func holds(g sio.VersionControl, log []sio.Commit, s Step) bool {
	seen := map[string]bool{}
	has := func(p string) bool {
		if seen[p] {
			return false
		}
		seen[p] = true
		_, err := g.Show(log[0].ID, p)
		return err == nil
	}
	for _, o := range s.Owns {
		if !strings.HasSuffix(o, "/") && has(o) {
			return true
		}
	}
	for _, c := range log {
		for _, p := range c.Files {
			if strings.HasSuffix(s.ownerOf(p), "/") && has(p) {
				return true
			}
		}
	}
	return false
}

// unpushed says "not pushed" when a remote exists and the branch's commit is not the one the remote has.
func unpushed(g sio.VersionControl, log []sio.Commit) string {
	branch, err := g.Branch()
	_, remote, _ := g.DefaultBranch()
	if err != nil || remote == "" || len(log) == 0 {
		return ""
	}
	if far, err := g.Log(remote + "/" + branch); err == nil && far[0].ID == log[0].ID {
		return ""
	}
	return fmt.Sprintf("not pushed: the last checkpoints of %s are not on %s", branch, remote)
}

// ready says whether the input step in is done; a repeatable step never blocks the order.
func ready(model []Step, done map[string]bool, in string) bool {
	return done[in] || repeatable(model, in)
}

// Is says whether the step id is in the state ("green", "unknown" or "out of date").
func (st Status) Is(id, state string) bool {
	return slices.Contains(map[string][]string{"green": st.Green, "unknown": st.Unknown, "out of date": st.OutOfDate}[state], id)
}

// unknownFinding is the one warning finding that names the unknown steps, or with none the one that closes it (C05).
func unknownFinding(unknown []string) api.Finding {
	if len(unknown) == 0 {
		return api.Closed(unknownRule, modelPath)
	}
	return api.Finding{Rule: unknownRule, Path: modelPath, Severity: "warning",
		Cause: "SE-Step trailers name steps the process model does not know: " + strings.Join(unknown, ", ") +
			"; those commits are not counted",
		Remedy: "add each id to renamed_from of its step in " + modelPath + ", or mark the step with se step done <id> --reason <why>"}
}

// Lines gives the state as text (C03): "green: 4.1-4.4, 6.1; out of date: 6.2; unknown: 6.3; open: 6.2; next: 6.2
// Designs", then the steps done before an input, then the changed files of each open step (the resume point after
// a crash).
func (st Status) Lines() []string {
	var parts []string
	if len(st.Done) == 0 {
		parts = append(parts, "no steps done")
	}
	for _, p := range []struct {
		name string
		ids  []string
	}{{"green", st.Green}, {"out of date", st.OutOfDate}, {"unknown", st.Unknown}} {
		if len(p.ids) > 0 {
			parts = append(parts, p.name+": "+st.ranges(p.ids))
		}
	}
	if len(st.Open) > 0 {
		parts = append(parts, "open: "+strings.Join(st.Open, ", "))
	}
	next := "next: none, the work is done"
	if st.Next != nil {
		next = "next: " + st.Next.Label()
	}
	lines := append([]string{strings.Join(append(parts, next), "; ")}, st.Early...)
	if st.Local != "" {
		lines = append(lines, st.Local)
	}
	for _, id := range st.Open {
		lines = append(lines, fmt.Sprintf("%s changed after its last checkpoint: %s", id, strings.Join(st.Changed[id], ", ")))
	}
	return lines
}

// ranges joins the steps ids; a run of two or more steps next to each other in the model, in one chapter (the id
// before its last "."), is shown as "first-last".
func (st Status) ranges(ids []string) string {
	chapter := func(id string) string {
		if i := strings.LastIndex(id, "."); i > 0 {
			return id[:i]
		}
		return ""
	}
	var out []string
	for i := 0; i < len(st.Model); {
		s := st.Model[i]
		if !slices.Contains(ids, s.ID) {
			i++
			continue
		}
		j := i
		for j+1 < len(st.Model) && slices.Contains(ids, st.Model[j+1].ID) && chapter(s.ID) != "" &&
			chapter(st.Model[j+1].ID) == chapter(s.ID) {
			j++
		}
		if j > i {
			out = append(out, s.ID+"-"+st.Model[j].ID)
		} else {
			out = append(out, s.ID)
		}
		i = j + 1
	}
	return strings.Join(out, ", ")
}

// State is `se state` (C03); with --json the state as JSON. SE's own failures (E6's open critical findings, such
// as "op-log not written since <time>", C06 error 1) come as warnings.
func State(x sio.IO, args []string, failures []cli.Note) cli.Answer {
	if len(args) > 1 || len(args) == 1 && args[0] != "--json" {
		return cli.Refuse("se state takes no arguments but --json", "se state")
	}
	st, err := ReadStatus(x)
	if err != nil {
		return unreadable(err, "check "+modelPath)
	}
	var a cli.Answer
	if len(args) == 1 {
		// one open step is a string, more than one a list (C03, CR-6 E8)
		v := map[string]any{"done": st.Green, "open": strings.Join(st.Open, ""), "next": "", "se_version": Version}
		if len(st.Open) > 1 {
			v["open"] = st.Open
		}
		if st.Green == nil {
			v["done"] = []string{}
		}
		if st.Next != nil {
			v["next"] = st.Next.ID
		}
		b, _ := json.Marshal(v)
		a = cli.Result(string(b))
	} else {
		a = cli.Result(strings.Join(st.Lines(), "\n"))
	}
	for _, n := range failures {
		a = a.Warn(n.Cause, n.Remedy)
	}
	return a.Report(st.Found...)
}
