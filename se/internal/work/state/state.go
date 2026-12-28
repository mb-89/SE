// Package state derives the state of each step of the process (WQ1.1, DEC-6c): green, unknown or out of date, from
// the checkpoints' SE-Inputs trailers and the files now. Nothing is stored (F4.f): every read derives it again. The
// Work queue owns the step states; Process steps gives only the static definitions.
package state

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/vc"
)

// The states of a step (C42).
const (
	Green     = "green"
	Unknown   = "unknown"
	OutOfDate = "out of date"
)

// Step is what the derivation needs of one step of the process: its static definition (PS1.1).
type Step struct {
	ID          string
	Name        string   // as the person reads it
	Inputs      []string // the ids of the steps it reads from
	Owns        []string // its owned paths: files, or folders that end in /
	DefHash     string   // the hash of its expanded definition (PS1.1); "" for a step with none
	Repeatable  bool
	Gate        bool // a gate closes a chapter: Gates gives its state
	RenamedFrom []string
	Holds       []msg.Hold // what its output must say: a step whose output does not say it is not green
	Each        *msg.Each  // it is done once for each item of a plan (Packages)
	Of, Item    string     // of such a step: the step of the process, and the item, as 7.1 and W3
	Parked      string     // why the item is parked; "" for not
	Card        string     // the text of the item in the plan and in its card: it reads these, and not those of the others
	FindsIn     []string   // where the other items hand something to this one
}

// Owned says whether one of the steps owns p. A step reads only files that a step owns, so another file changes no state.
func Owned(steps []Step, p string) bool {
	return slices.ContainsFunc(steps, func(s Step) bool { return s.ownerOf(p) != "" })
}

// ownerOf gives the owned path of the step that holds p, or "".
func (s Step) ownerOf(p string) string { return OwnerOf(s.Owns, p) }

// OwnerOf gives the path of owns that holds p, or "": p itself, a folder that ends in "/", or "*.<ext>", which holds each
// file with that ending at the top of the project.
func OwnerOf(owns []string, p string) string {
	for _, o := range owns {
		o, _ := PlaceOf(o)
		ext, atTop := strings.CutPrefix(o, "*")
		switch {
		case p == o, strings.HasSuffix(o, "/") && strings.HasPrefix(p, o),
			atTop && !strings.Contains(p, "/") && strings.HasSuffix(p, ext):
			return o
		}
	}
	return ""
}

// Git is what the derivation needs of version control: the checkpoints, the files of a commit and the changed paths. The
// Git door gives it (sio.VersionControl), and so does the Work module's reader of vc/read.
type Git interface {
	Trailed(ref, key string) (cs []sio.Commit, from []string, err error)
	Head(ref string) (sio.Commit, error)
	Tree
}

// Early is a step that is done before one of its inputs was ever done. An input that changed after its checkpoint is
// the normal way of a change.
type Early struct{ Step, Input string }

// States is the derived state of every step.
type States struct {
	Of        map[string]string // step id -> Green, Unknown or OutOfDate; a repeatable step that is not green has none
	Green     []string          // in model order
	Unknown   []string
	OutOfDate []string
	Done      []string            // steps with a checkpoint and no own change since, in model order
	Open      []string            // steps with changed owned files after their checkpoint, in model order
	Changed   map[string][]string // the changed owned files of each open step
	Inputs    map[string]string   // the SE-Inputs trailer of each step's latest checkpoint
	Missing   map[string][]string // what the output of a step with a checkpoint does not say
	Early     []Early
	Waits     map[string]string // what a step with a checkpoint waits for: the bless of its issue, a report or a repair (PS5.2)
	Blessed   map[string]Bless  // the bless that counts for each gate
	HandIn    []string          // the gates whose report is ready for the person, and the steps that ask for their word
	// Provisional gives for each step that is done, and for the next one, the gates that it stands on and that wait for the person. It is
	// derived like all else, so it goes with their yes.
	Provisional map[string][]string
	Gate        map[string]string // the state of each gate: GateNotReady, GateOpen or GatePassed
	Next        string            // the earliest out-of-date step that an agent can go on with, else a gate that waits for the person; "": the work is done
	Ready       []string          // the other steps of a plan that can begin beside Next
	Parked      map[string]string // the steps that wait for a parked item, each with the reason
	Strange     []string          // SE-Step trailers that name no step of the model, in the order of the log
}

// Read derives the states from the checkpoints on HEAD's history and the files now (C42). g nil reads no
// checkpoints: a foreign project, where SE starts from nothing (F13). An uncommitted edit counts as a change (W4).
// A read that fails gives no states: a step whose changes are not known is not green.
// A trailer that names no step is mapped through renamed_from; else it is not counted, and Strange names it.
func Read(steps []Step, g Git, f sio.Files) (States, error) {
	st := States{Of: map[string]string{}, Changed: map[string][]string{}, Inputs: map[string]string{},
		Missing: map[string][]string{}, Waits: map[string]string{}, Blessed: map[string]Bless{}, Provisional: map[string][]string{}, Parked: map[string]string{}}
	if g == nil {
		return st, st.derive(steps, f, map[string]bool{})
	}
	ids := map[string]string{} // trailer value -> step id
	byID := map[string]Step{}
	for _, s := range steps {
		for _, old := range s.RenamedFrom {
			ids[old] = s.ID
		}
	}
	for _, s := range steps {
		ids[s.ID], byID[s.ID] = s.ID, s
	}
	head, err := g.Head("HEAD")
	if errors.Is(err, sio.ErrNotFound) { // no commit yet: no step is done
		return st, st.derive(steps, f, map[string]bool{})
	}
	if err != nil {
		return st, fmt.Errorf("the head commit could not be read: %w", err)
	}
	marks, from, err := g.Trailed(head.ID, vc.TrailerStep)
	if err != nil {
		return st, fmt.Errorf("the checkpoints could not be read: %w", err)
	}
	tree, err := g.Changed(head.ID) // the files that differ from the head commit now
	if err != nil {
		return st, fmt.Errorf("the changes of the working tree could not be read: %w", err)
	}
	f = inGitAt(g, f, head.ID, tree)
	marks, others, err := copies(vc.Marks(marks), ids, byID, f)
	if err != nil {
		return st, err
	}
	checkpoint := map[string]string{} // step -> its newest checkpoint commit
	output := map[string]string{}     // step -> the hash of its output in that commit
	last := ""                        // the newest checkpoint commit of any step
	for _, c := range marks {
		t := c.Trailers.Get(vc.TrailerStep)
		id, ok := ids[t]
		switch {
		case !ok:
			if !slices.Contains(st.Strange, t) {
				st.Strange = append(st.Strange, t)
			}
			continue
		case checkpoint[id] == "":
			holds, err := Holds(g, c.ID, byID[id])
			if err != nil {
				return st, fmt.Errorf("the checkpoint of step %s could not be read: %w", id, err)
			}
			if holds {
				checkpoint[id], st.Inputs[id], output[id] = c.ID, c.Trailers.Get(vc.TrailerInputs), c.Trailers.Get(vc.TrailerOutput)
			}
		}
		if last == "" {
			last = c.ID
		}
	}
	if last == "" && len(from) > 0 {
		last = from[0]
	}
	since := map[string][]string{} // commit -> the files changed since it, uncommitted ones included
	done := map[string]bool{}
	of := map[string][]Step{} // commit -> the steps that are compared with it
	for _, s := range steps {
		cp := cmp.Or(checkpoint[s.ID], last)
		of[cp] = append(of[cp], s)
	}
	for _, s := range steps {
		cp, ok := cmp.Or(checkpoint[s.ID], last), checkpoint[s.ID] != ""
		if _, ok := since[cp]; !ok && cp != "" {
			if since[cp], err = sinceCommit(g, of[cp], cp, head.ID, tree); err != nil {
				return st, fmt.Errorf("the changes since the checkpoint %s could not be read: %w", cp, err)
			}
		}
		var mine []string
		for _, p := range since[cp] {
			if s.ownerOf(p) != "" && !InJunk(p) { // a test run writes them: they are no output
				mine = append(mine, p)
			}
		}
		if s.Parted() {
			if mine, err = partChanged(s, f, mine, ok, output[s.ID]); err != nil {
				return st, fmt.Errorf("the output of step %s could not be read: %w", s.ID, err)
			}
		}
		if len(mine) == 0 && !ok && others[s.ID] {
			mine = s.Owns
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
	for _, s := range steps {
		for _, in := range s.Inputs {
			if done[s.ID] && !done[in] && checkpoint[in] == "" && !repeatable(steps, in) {
				st.Early = append(st.Early, Early{s.ID, in})
			}
		}
	}
	if err := st.judge(steps, marks, ids, f, done); err != nil {
		return st, err
	}
	st.ask(steps, marks, ids, done)
	return st, st.derive(steps, f, done)
}

// partChanged gives mine, the changed files of a step whose output is a part of a file, as that part has it. The file changes with
// each part, and the checkpoint of another step can take it along: so the hash of the output counts, and for a step with no
// checkpoint whether the part says anything.
func partChanged(s Step, f sio.Files, mine []string, done bool, was string) ([]string, error) {
	if done && was == "" { // a checkpoint of another tool: the files are all there is
		return mine, nil
	}
	changed := false
	if done {
		now, err := OutputHash(s, f)
		if err != nil {
			return nil, err
		}
		changed = now != was
	} else {
		says, err := s.written(f)
		if err != nil {
			return nil, err
		}
		changed = says
	}
	if !changed {
		return nil, nil
	}
	if len(mine) == 0 {
		mine = s.Owns
	}
	return mine, nil
}

// fileOf gives the file or folder of an owned path, without the "/" at its end.
func fileOf(o string) string {
	file, _ := PlaceOf(o)
	return strings.TrimSuffix(file, "/")
}

// copies gives marks without two kinds. A bless that names no evidence counts for nothing. A copy of a checkpoint, in the
// message of a merge, whose output is not the one there now is of an older text: the branch changed it after that checkpoint,
// or the main branch had a newer one. others names the steps of those. One that a later checkpoint rests on stays (StandsOn).
func copies(marks []sio.Commit, ids map[string]string, byID map[string]Step, f sio.Files) (out []sio.Commit, others map[string]bool, err error) {
	now := map[string]string{} // step -> the hash of its output
	others = map[string]bool{}
	bases := map[string]bool{} // the commits from which the small reviews met so far were measured, each with its step
	for _, c := range marks {
		id, said := ids[c.Trailers.Get(vc.TrailerStep)], c.Trailers.Get(vc.TrailerOutput)
		if _, ok := BlessIn(c); ok && said == "" {
			continue
		}
		if id != "" && said != "" && c.Trailers.Get(vc.TrailerVersion) == "" { // SE writes its version, the flow tool does not
			if now[id] == "" {
				if now[id], err = OutputHash(byID[id], f); err != nil {
					return nil, nil, err
				}
			}
			if said != now[id] && !bases[id+" "+c.ID] {
				others[id] = true
				continue
			}
		}
		for _, on := range StandsOn(c) {
			bases[id+" "+on] = true
		}
		out = append(out, c)
	}
	return out, others, nil
}

// sinceCommit gives the files of the steps that differ from the commit cp now: those that differ between cp and head, and
// those of tree, which differ from head. Two commits compare fast and always the same, so the working tree is compared
// once for all checkpoints. A file of the steps that is in both may be as in cp again: Git compares the tree with cp then,
// for it knows the line ends, the filters and the modes.
func sinceCommit(g Git, steps []Step, cp, head string, tree []string) ([]string, error) {
	if cp == head {
		return tree, nil
	}
	between, err := g.Changed(cp + ".." + head)
	if err != nil {
		return nil, err
	}
	if slices.ContainsFunc(tree, func(p string) bool { return Owned(steps, p) && slices.Contains(between, p) }) {
		return g.Changed(cp)
	}
	out := slices.Concat(tree, between)
	slices.Sort(out)
	return slices.Compact(out), nil
}

// derive sets the state of each step and the next step (C42, F7). A step is out of date when it is not done, its
// output does not say what the step must hold, it waits for a bless, a report or a repair, its
// output changed after its checkpoint, or the hash of its inputs differs from its checkpoint's SE-Inputs (a step
// with neither inputs nor a definition hash has nothing to compare); else unknown when a step it reads from is not
// green; else green. A repeatable step never blocks the order: it counts as green for its readers and is never
// proposed.
func (st *States) derive(steps []Step, f sio.Files, done map[string]bool) error {
	green := map[string]bool{}
	// A gate, or another step, that waits for the person holds up no work: what reads from it goes on, and on names the gates that it stands on.
	on := map[string][]string{}
	holds := func(in string) bool { return green[in] || slices.Contains(on[in], in) || repeatable(steps, in) }
	for _, s := range steps {
		for _, in := range s.Inputs {
			for _, g := range on[in] {
				if !slices.Contains(on[s.ID], g) {
					on[s.ID] = append(on[s.ID], g)
				}
			}
		}
		if slices.Contains(st.HandIn, s.ID) && !slices.ContainsFunc(s.Inputs, func(in string) bool { return !holds(in) }) {
			on[s.ID] = append(on[s.ID], s.ID)
		}
		_, hash, err := InputHash(steps, s, f)
		if err != nil {
			return err
		}
		if done[s.ID] && !s.Repeatable {
			missing, err := Missing(s.Holds, f)
			if err != nil {
				return err
			}
			if len(missing) > 0 {
				st.Missing[s.ID] = missing
			}
		}
		// A step with no inputs and a checkpoint with no SE-Inputs (a checkpoint made by hand) has nothing to compare.
		compare := len(s.Inputs) > 0 || s.DefHash != "" && st.Inputs[s.ID] != ""
		switch {
		case !done[s.ID] || len(st.Changed[s.ID]) > 0 || len(st.Missing[s.ID]) > 0 || st.Waits[s.ID] != "" || compare && st.Inputs[s.ID] != hash:
			if !s.Repeatable {
				st.OutOfDate = append(st.OutOfDate, s.ID)
				st.Of[s.ID] = OutOfDate
			}
		case slices.ContainsFunc(s.Inputs, func(in string) bool { return !holds(in) }):
			if !s.Repeatable {
				st.Unknown = append(st.Unknown, s.ID)
				st.Of[s.ID] = Unknown
			}
		default:
			green[s.ID] = true
			st.Green = append(st.Green, s.ID)
			st.Of[s.ID] = Green
		}
	}
	idle := st.idle(steps, holds, green)
	st.Gate = st.Gates(steps)
	for _, s := range steps { // a bless is on what the preparation handed over: with that step not done there is none
		if i := slices.Index(st.HandIn, s.ID); i >= 0 && s.Gate && st.Gate[s.ID] != GateOpen {
			st.HandIn = slices.Delete(st.HandIn, i, i+1)
			for _, in := range s.Inputs {
				if !green[in] {
					st.Waits[s.ID] = in + " is not done"
				}
			}
		}
	}
	st.HandIn = slices.DeleteFunc(st.HandIn, func(id string) bool { return len(st.Missing[id]) > 0 && st.Waits[id] == WaitsForWord }) // nobody is asked about half an output
	if open := slices.DeleteFunc(slices.Clone(st.OutOfDate), func(id string) bool { return slices.Contains(st.HandIn, id) || idle[id] || st.Parked[id] != "" }); len(open) > 0 {
		st.Next = open[0]
		for _, s := range steps {
			if s.Item != "" && s.ID != st.Next && slices.Contains(open, s.ID) {
				st.Ready = append(st.Ready, s.ID)
			}
		}
	} else if len(st.HandIn) > 0 {
		st.Next = st.HandIn[0]
	} else if len(st.OutOfDate) > 0 {
		st.Next = st.OutOfDate[0]
	}
	for id, gates := range on {
		gates = slices.DeleteFunc(gates, func(g string) bool { return !slices.Contains(st.HandIn, g) || g == id })
		if len(gates) > 0 && (green[id] || slices.Contains(st.Done, id) || id == st.Next) {
			st.Provisional[id] = gates
		}
	}
	return nil
}

// ProvisionalLine is the mark of work behind the gates, and the other steps, handIn, which wait for the person, on one short line; "" for none. next
// is the step that comes next: a gate there says it itself.
func ProvisionalLine(handIn []string, next string) string {
	ids := slices.DeleteFunc(slices.Clone(handIn), func(id string) bool { return id == next })
	if len(ids) == 0 {
		return ""
	}
	it := ids[0] + " waits"
	if len(ids) > 1 {
		it = strings.Join(ids, ", ") + " wait"
	}
	on := "on a provisional gate: "
	if slices.ContainsFunc(ids, func(id string) bool { return !strings.HasPrefix(id, "gate") }) {
		on = "provisional: "
	}
	return on + it + " for the yes of the person; se " + ids[0] + " says how"
}

// StandsOn gives the steps that are done and stand on the gate, in model order: what the person's no puts in question.
func (st States) StandsOn(steps []Step, gate string) []string {
	var out []string
	for _, s := range steps {
		if s.ID != gate && slices.Contains(st.Provisional[s.ID], gate) && slices.Contains(st.Done, s.ID) {
			out = append(out, s.ID)
		}
	}
	return out
}

// The states of a gate (PS5.1).
const (
	GateNotReady = "not ready"
	GateOpen     = "open"
	GatePassed   = "passed"
)

// Gates gives the state of each gate, by its id: passed while the
// gate is green, open while every step it reads from is green, else not ready. The Work queue owns the gate states (PS5.1, DEC W8).
func (st States) Gates(steps []Step) map[string]string {
	out := map[string]string{}
	for _, s := range steps {
		switch {
		case !s.Gate:
		case st.Of[s.ID] == Green:
			out[s.ID] = GatePassed
		case slices.ContainsFunc(s.Inputs, func(in string) bool { return st.Of[in] != Green }):
			out[s.ID] = GateNotReady
		default:
			out[s.ID] = GateOpen
		}
	}
	return out
}

// repeatable says whether the step id is repeatable.
func repeatable(steps []Step, id string) bool {
	i := slices.IndexFunc(steps, func(s Step) bool { return s.ID == id })
	return i >= 0 && steps[i].Repeatable
}

// Holds says whether the commit holds an owned path of the step: a file, or a folder with a file (C42: a checkpoint counts
// when its owned paths existed in that commit).
func Holds(g Git, commit string, s Step) (bool, error) {
	for _, o := range s.Owns {
		if strings.HasPrefix(o, "*") {
			top, err := g.Files(commit + ":")
			if err != nil && !errors.Is(err, sio.ErrNotFound) {
				return false, err
			}
			if slices.ContainsFunc(top, func(p string) bool { return OwnerOf([]string{o}, p) != "" }) {
				return true, nil
			}
			continue
		}
		_, err := g.Files(commit + ":" + fileOf(o))
		if !errors.Is(err, sio.ErrNotFound) {
			return err == nil, err
		}
	}
	return false, nil
}

// InputHash gives the input paths of step s (the owned paths of its input steps, but for a gate, which gives an order and no content: its
// next report changes no later chapter) and the hash of its inputs, the
// value of SE-Inputs: the SHA-256 of the line "definition <def_hash>" when s has one (F43, W3), then one line per
// input file, "<path> sha256=<hex>" (a folder: each file below it) or "<path> missing". The files are read as they
// are now, uncommitted edits included. The test command that the step runs is a line too, where no input holds it. A text counts with LF: Git may write its lines with CRLF on one machine only.
// f is InGit in a repository: a file that Git ignores is no input.
func InputHash(steps []Step, s Step, f sio.Files) (paths []string, hash string, err error) {
	for _, in := range s.Inputs {
		for _, m := range steps {
			if m.ID == in && !m.Gate && !(s.Item != "" && slices.ContainsFunc(m.Owns, func(o string) bool { return o == s.Each.Plan || o == s.Each.Cards })) {
				paths = append(paths, m.Owns...)
			}
		}
	}
	lines, err := linesOf(paths, f)
	for _, h := range s.Holds { // the test command stands in the output of an earlier step, which need not be an input
		if err == nil && h.Tests != "" && OwnerOf(paths, strings.TrimSuffix(h.Command, "/")) == "" && !slices.Contains(paths, h.Command) {
			var text string
			text, err = textOf(f, h.Command)
			lines = append(lines, "test command "+commandIn(line(text, "Test command")))
		}
	}
	if err == nil {
		var finds []string
		if finds, err = s.Finds(f); err == nil {
			if s.Card != "" {
				lines = append(lines, "card "+sum([]byte(s.Card)))
			}
			for _, l := range finds {
				lines = append(lines, "find "+l)
			}
		}
	}
	if s.DefHash != "" {
		lines = append([]string{"definition " + s.DefHash}, lines...)
	}
	return paths, sum([]byte(strings.Join(lines, "\n"))), err
}

// OutputHash gives the hash of the output of the step s, the value of SE-Output, over the lines that InputHash has for them.
func OutputHash(s Step, f sio.Files) (string, error) {
	lines, err := linesOf(s.Owns, f)
	return sum([]byte(strings.Join(lines, "\n"))), err
}

// linesOf gives the lines of the files at paths.
func linesOf(paths []string, f sio.Files) (lines []string, err error) {
	for _, p := range paths {
		if strings.HasPrefix(p, "*") {
			names, err := f.List(".")
			if err != nil && !errors.Is(err, sio.ErrNotFound) {
				return nil, err
			}
			for _, n := range names {
				if OwnerOf([]string{p}, n) != "" {
					got, err := walk(f, n)
					if err != nil {
						return nil, err
					}
					lines = append(lines, got...)
				}
			}
			continue
		}
		if file, heading := PlaceOf(p); heading != "" {
			text, err := partText(f, file, heading)
			if err != nil {
				return nil, err
			}
			lines = append(lines, p+" sha256="+sum([]byte(strings.TrimSpace(text))))
			continue
		}
		got, err := walk(f, strings.TrimSuffix(p, "/"))
		if err != nil {
			return nil, err
		}
		lines = append(lines, got...)
	}
	return lines, nil
}

// walk gives the lines of the files at p (a folder: each file below it).
func walk(f sio.Files, p string) ([]string, error) {
	b, err := f.Read(p)
	if err == nil {
		if !bytes.Contains(b, []byte{0}) { // git takes a file with a NUL for no text, too
			b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
		}
		return []string{p + " sha256=" + sum(b)}, nil
	}
	names, lerr := f.List(p)
	switch {
	case errors.Is(lerr, sio.ErrNotFound) && errors.Is(err, sio.ErrNotFound):
		return []string{p + " missing"}, nil
	case lerr != nil && errors.Is(err, sio.ErrNotFound):
		return nil, lerr
	case lerr != nil:
		return nil, err
	}
	var out []string
	for _, n := range names {
		if slices.Contains(Junk(), path.Base(n)) { // a test run writes them: they are no input
			continue
		}
		got, err := walk(f, p+"/"+n)
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}
	return out, nil
}

// sum is the SHA-256 of data in hex.
func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
