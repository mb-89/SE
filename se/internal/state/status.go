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
// model (C42). There is no state file.
type Status struct {
	Model   []Step
	Done    []string            // steps done, in model order
	Open    []string            // steps with changed owned files after their checkpoint, in model order
	Changed map[string][]string // the changed owned files of each open step
	Inputs  map[string]string   // the SE-Inputs trailer of each step's latest checkpoint (C42)
	Early   []string            // "5.3 done before its input 5.2"
	Next    *Step               // nil: nothing is ready
	Local   string              // "not pushed: ..." when the branch is not on its remote (C26 error 1)
	Found   []api.Finding       // the finding of the unknown steps, to keep or to close (C42 error 1)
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
	if Mode(x.Files) != "SE" {
		st.next(map[string]bool{})
		return st, nil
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
				st.Early = append(st.Early, s.ID+" done before its input "+in)
			}
		}
	}
	st.next(done)
	st.Local = unpushed(x.Git, log)
	st.Found = []api.Finding{unknownFinding(unknown)}
	return st, nil
}

// holds says whether the commit log[0] holds an owned path of the step (C42: a checkpoint counts when its owned
// paths existed in that commit). log is the commit and its ancestors: an owned folder holds a file one of them
// changed, when the commit has it.
func holds(g sio.Git, log []sio.Commit, s Step) bool {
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
func unpushed(g sio.Git, log []sio.Commit) string {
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
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == in })
	return done[in] || i >= 0 && model[i].Repeatable
}

// Waiting gives the input steps of s that are not done; a repeatable step never waits.
func (st Status) Waiting(s Step) []string {
	done := map[string]bool{}
	for _, id := range st.Done {
		done[id] = true
	}
	var out []string
	for _, in := range s.Inputs {
		if !ready(st.Model, done, in) {
			out = append(out, in)
		}
	}
	return out
}

// UpToDate says whether step s is up to date (C42 use 5, CR-8 H1): its latest checkpoint carries SE-Inputs equal
// to hash, the hash of its inputs now, and its input steps are done. A step with no checkpoint never is.
func (st Status) UpToDate(s Step, hash string) bool {
	return hash != "" && st.Inputs[s.ID] == hash && len(st.Waiting(s)) == 0
}

// next sets the next step: the earliest step not done whose inputs are done. A repeatable step is never proposed.
func (st *Status) next(done map[string]bool) {
	st.Next = nil
	for i, s := range st.Model {
		if done[s.ID] || s.Repeatable {
			continue
		}
		if !slices.ContainsFunc(s.Inputs, func(in string) bool { return !ready(st.Model, done, in) }) {
			st.Next = &st.Model[i]
			return
		}
	}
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

// Lines gives the state as text: "done: kickoff, 6.1-6.3; open: 6.4; next: 6.4 Interfaces", then the steps done
// before an input, then the changed files of each open step (the resume point after a crash).
func (st Status) Lines() []string {
	parts := []string{"no steps done"}
	if len(st.Done) > 0 {
		parts[0] = "done: " + st.ranges()
	}
	if len(st.Open) > 0 {
		parts = append(parts, "open: "+strings.Join(st.Open, ", "))
	}
	next := "next: done (no step is ready)"
	if st.Next != nil {
		next = "next: " + st.Next.ID + " " + st.Next.Name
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

// ranges joins the done steps; a run of two or more steps next to each other in the model, in one chapter (the id
// before its last "."), is shown as "first-last".
func (st Status) ranges() string {
	chapter := func(id string) string {
		if i := strings.LastIndex(id, "."); i > 0 {
			return id[:i]
		}
		return ""
	}
	var out []string
	for i := 0; i < len(st.Model); {
		s := st.Model[i]
		if !slices.Contains(st.Done, s.ID) {
			i++
			continue
		}
		j := i
		for j+1 < len(st.Model) && slices.Contains(st.Done, st.Model[j+1].ID) && chapter(s.ID) != "" &&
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
		v := map[string]any{"done": st.Done, "open": strings.Join(st.Open, ""), "next": "", "se_version": Version}
		if len(st.Open) > 1 {
			v["open"] = st.Open
		}
		if st.Done == nil {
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
