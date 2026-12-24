// Package worktree is one look at the working tree: its files, its modules, its process and its last push, what the item index says of its IDs,
// and what is missing. The graph of the package trace comes from it.
package worktree

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"strings"

	"se/internal/atonce"
	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/items"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
	"se/internal/vc/idform"
	wstate "se/internal/work/state"
)

// Run is what one look at the project shares: the files it read, what the item index said of the IDs that they name, and what is missing.
// It lives for one look only, so none sees another's tree.
type Run struct {
	X       sio.IO
	Texts   map[string][]byte   // the files that the run holds, read once
	differs map[string][]string // the files that differ now from a commit (Since)
	settled *settled            // the last push; nil while nobody asked (LastPush)
	asked   map[string]bool     // the IDs that the index was asked for
	Known   map[string]bool     // those that the project holds
	Twice   map[string][]string // an ID in its normal form -> the items that name it, when they are two or more
	Kinds   map[string]bool     // the letters of the IDs that were asked for and that an ID of the project has (items.Letters)
	Index   error               // why the index did not answer; nil: it did
	Listed  []string            // the files of the project (tree)
	Also    []string            // files that the tree of now can lack: a run on the past has them (AsAt)
	Rests   Rests               // what the findings of the file in work rest on
	Missed  []Missed            // the rules that could not do their work on the file in work
	Broken  error               // an input that is there and cannot be read: the run gives no answer
	*Project
}

// Project is what every look needs of the project, each part read at its first use. The owner of the findings keeps it from run to run.
type Project struct {
	mode  string             // state.Mode; "" while nobody asked
	model []state.Step       // the process model; none when it does not load
	Fault state.ProcessFault // why it does not
	read  bool               // model is read
}

// Rests is what the findings of one file rest on, besides its own bytes and the project: a change of it alters them.
type Rests struct {
	IDs   []string // the IDs that the index was asked for
	Kinds []string // the letters of the IDs that no item has
	Twice string   // its own ID, in the normal form
	Links []string // the paths that it links to
	Suite string   // the I/O module that holds it
	None  bool     // whether the project holds any item
	Uses  bool     // the contract uses that the code serves
	Git   bool     // the history: the first commit of a file, or whether a file differs from HEAD
	Doors string   // the folder of the package whose doors its errors use; "" for none
}

// NewRun gives a run on x.
func NewRun(x sio.IO) *Run {
	x.Files = sio.Still(x.Files) // each rule on each file asks for the same documents
	return &Run{X: x, Texts: map[string][]byte{}, asked: map[string]bool{}, Known: map[string]bool{}, Kinds: map[string]bool{},
		Twice: map[string][]string{}, Project: &Project{}}
}

// Missed is an input that is missing, and the rules that did not check because of it.
type Missed struct {
	sio.NotChecked
	Rules []string
}

// Missing gives all with the rules that did not check for the missing input n: one entry for each input, and each rule once in it.
func Missing(all []Missed, n sio.NotChecked, rules ...string) []Missed {
	i := slices.IndexFunc(all, func(m Missed) bool { return m.Input == n.Input })
	if i < 0 {
		i, all = len(all), append(all, Missed{NotChecked: n})
	}
	for _, id := range rules {
		if !slices.Contains(all[i].Rules, id) {
			all[i].Rules = append(all[i].Rules, id)
		}
	}
	return all
}

// IsSE says whether the tree is an SE project: only there findings are kept (C13).
func (t *Run) IsSE() bool {
	if t.mode == "" {
		t.mode = state.Mode(t.X)
	}
	return t.mode == "SE"
}

// Steps gives the steps of the process model.
func (t *Run) Steps() []state.Step {
	if !t.Project.read {
		t.Project.read = true
		var err error
		if t.model, err = state.Model(t.X.Files, t.X.VCS); !errors.As(err, &t.Fault) {
			t.Miss("", err)
		}
	}
	if t.Fault.Path != "" { // with no steps, the rules on their outputs find nothing: that is no "nothing wrong"
		for _, rule := range []string{string(errid.StepHeading), string(errid.RequirementExample)} {
			t.leave(rule, sio.NotChecked{Input: "a process model that loads (" + t.Fault.Error() + ")", Remedy: t.Fault.Remedy})
		}
	}
	return t.model
}

// Needs gives the places where the process of the project keeps the requirements; none outside an SE project, which has no
// process.
func (t *Run) Needs() []string {
	if !t.IsSE() {
		return nil
	}
	return wstate.Needs(t.Outputs())
}

// Outputs gives what the outputs of the steps must hold.
func (t *Run) Outputs() []msg.Hold {
	var holds []msg.Hold
	for _, s := range t.Steps() {
		holds = append(holds, s.Holds...)
	}
	return holds
}

// Miss notes that rule did not check, for err: a missing input is told with the answer of the run, any other error
// stops the run. A nil error is no miss.
func (t *Run) Miss(rule string, err error) {
	var n sio.NotChecked
	switch {
	case err == nil:
		return
	case !errors.As(err, &n) || !n.Missing():
		t.Broken = cmp.Or(t.Broken, err)
		return
	}
	t.leave(rule, n)
}

// leave notes that rule did not check, for the missing input n.
func (t *Run) leave(rule string, n sio.NotChecked) {
	t.Missed = Missing(t.Missed, n, rule)
}

// Read gives the bytes of p: from the run when it read them, else from the files port.
func (t *Run) Read(p string) ([]byte, error) {
	if b, ok := t.Texts[p]; ok {
		return b, nil
	}
	return t.X.Files.Read(p)
}

// batch is the most IDs of one ask: the answer stays far under the largest message of the hub.
const batch = 5000

// Look asks the index for the IDs that it was not asked for yet.
func (t *Run) Look(ids []string) {
	var ask []string
	for _, id := range ids {
		if id != "" && !t.asked[id] {
			t.asked[id] = true
			ask = append(ask, id)
		}
	}
	for part := range slices.Chunk(ask, batch) {
		if t.Index != nil {
			return
		}
		got, err := items.AskIDs(t.X.Hub, sentinelname.ModuleName, part)
		if err != nil {
			t.Index = t.NoIndex(err)
			return
		}
		for _, id := range got.Known {
			t.Known[id] = true
		}
		for _, k := range got.Kinds {
			t.Kinds[k] = true
		}
		maps.Copy(t.Twice, got.Twice)
	}
}

// NoIndex is the missing input of a rule that asked the item index and got err.
func (t *Run) NoIndex(err error) error {
	if !t.IsSE() { // no program keeps an index there: to run it again gives the same
		return sio.NotChecked{Input: "the item index of an SE project", Remedy: state.NewRemedy(t.X.VCS)}
	}
	cause, _, _ := strings.Cut(err.Error(), "\n")
	var r *msg.Refusal
	if errors.As(err, &r) {
		cause = r.Cause
	}
	return sio.NotChecked{Input: "the item index (" + cause + ")", Remedy: store.RemedyOf(err), Later: true}
}

// Tree gives the paths of the project's files, read once per run.
func (t *Run) Tree() []string {
	if t.Listed == nil {
		ps, err := Tree(t.X.VCS)
		t.Miss("", err)
		if len(t.Also) > 0 { // one that came since does not read
			ps = slices.Compact(slices.Sorted(slices.Values(append(ps, t.Also...))))
		}
		t.Listed = ps
	}
	return slices.DeleteFunc(slices.Clone(t.Listed), items.Planted)
}

// settled is the last push as a run saw it: its commit, and why that can be too new.
type settled struct {
	id    string
	doubt error
}

// LastPush is the last push for this run: one question to Git, for nothing moves it inside a run.
func (t *Run) LastPush() (id string, doubt, err error) {
	if t.settled == nil {
		id, doubt, err := LastPush(t.X)
		if err != nil {
			return "", nil, err
		}
		t.settled = &settled{id, doubt}
	}
	return t.settled.id, t.settled.doubt, nil
}

// Since gives the files that differ now from the commit base: one question to Git in a run.
func (t *Run) Since(base string) ([]string, error) {
	if ps, ok := t.differs[base]; ok {
		return ps, nil
	}
	ps, err := t.X.VCS.Changed(base)
	if err == nil {
		t.differs = map[string][]string{base: ps}
	}
	return ps, err
}

// Tree gives the files of the working tree that Git tracks or would track: the files of HEAD and the files changed
// since, the untracked ones that are not ignored included (a deleted file is in it: its check removes its findings).
func Tree(g sio.VersionControl) ([]string, error) {
	changed, first, err := SinceHead(g)
	if err != nil || first {
		return changed, err
	}
	committed, err := g.Files("HEAD")
	if err != nil {
		return nil, err
	}
	return slices.Compact(slices.Sorted(slices.Values(append(committed, changed...)))), nil
}

// SinceHead gives the files changed since HEAD. In a repository with no commit yet, first is true and they are every
// file Git would track. A folder with no repository gives sio.NotChecked.
func SinceHead(g sio.VersionControl) (changed []string, first bool, err error) {
	if changed, err = g.Changed("HEAD"); err == nil {
		return changed, false, nil
	}
	_, none := g.Tip("HEAD")
	if first = errors.Is(none, sio.ErrNotFound); first {
		changed, none = g.Untracked()
		err = none
	}
	if errors.Is(none, gitwords.ErrNoRepo) {
		err = sio.NotChecked{Input: "the Git repository", Remedy: "git init makes this folder a repository"}
	}
	return changed, first, err
}

// Document gives the text of a document that the findings of the file in work rest on; "" for one that is not there.
func (t *Run) Document(p string) string {
	t.Rests.Links = append(t.Rests.Links, p)
	text, _ := t.Read(p)
	return string(text)
}

// Shaped says whether a document of the process traces the code file p (wstate.Traced), and where it can be named.
func (t *Run) Shaped(p string, b []byte) (doc string, ok bool) {
	return wstate.Traced(t.Outputs(), p, string(b), t.Document)
}

// Gone gives those of ids that name an item that is not there: they have the form of an ID, the index knows no such item,
// and no document of the process defines it. A part of an item without parts is the item (R1.a). With no index nothing is
// gone.
func (t *Run) Gone(ids []string) []string {
	var out []string
	for _, id := range ids {
		if idform.ItemForm(id) && !trace.ContractUse.MatchString(id) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	asks := trace.NamesOf(out)
	t.Rests.IDs = append(t.Rests.IDs, asks...)
	if t.Look(asks); t.Index != nil {
		return nil
	}
	return slices.DeleteFunc(out, func(id string) bool {
		w := trace.WholeIDs([]string{id})
		return slices.ContainsFunc(trace.TraceIDs([]string{id}), func(id string) bool { return t.Known[id] }) ||
			len(w) > 0 && t.Known[w[0]] && !t.Known[w[1]] || wstate.Defines(t.Outputs(), id, t.Document)
	})
}

// RunName is the request for the findings of the named files, or of every file, as they are now (contracts.cue).
const RunName = "checks/run"

// Graph gives the trace of the project from the owner of the findings, which has read each file. While none answers, or its
// first check of the tree still runs, this process reads the files: that is quicker than the check.
func (t *Run) Graph() *trace.Graph {
	if res, ok := AskOwner[nodesOfAll](t.X, "trace"); ok {
		return trace.NewGraph(res.Nodes)
	}
	var all []trace.Node
	of := map[string][]trace.Node{}
	ps := slices.DeleteFunc(slices.Clone(t.Tree()), func(p string) bool { return !trace.HasNodes(p) })
	needs, texts, nodes, errs := t.Needs(), make([][]byte, len(ps)), make([][]trace.Node, len(ps)), make([]error, len(ps))
	atonce.Each(len(ps), func(i int) {
		var b []byte
		if b, errs[i] = t.Read(ps[i]); errs[i] == nil {
			texts[i], nodes[i] = b, trace.NodesOf(ps[i], b, needs)
		}
	})
	for i, p := range ps {
		if !errors.Is(errs[i], sio.ErrNotFound) {
			t.Miss("", errs[i])
		}
		if texts[i] != nil {
			t.Texts[p], of[p] = texts[i], nodes[i]
		}
	}
	t.LookFor(of)
	for p, ns := range of {
		t.Marks(p, t.Texts[p], ns)
		all = append(all, ns...)
	}
	return trace.NewGraph(all)
}

// Marks notes in the nodes ns of the file p which of the things that they name are gone. Code that a document of the
// process names is needed, whatever its own line says.
func (t *Run) Marks(p string, b []byte, ns []trace.Node) {
	for i, n := range ns {
		if !trace.CanGo(n.Kind) {
			continue
		}
		gone := t.Gone(n.Names())
		if len(gone) > 0 && keep.IsCode(p) {
			if _, ok := t.Shaped(p, b); ok {
				continue
			}
		}
		ns[i].Gone = gone
	}
}

// LookFor asks the index at once for what the nodes of the files name, so that marks asks it nothing.
func (t *Run) LookFor(of map[string][]trace.Node) {
	var ids []string
	for _, ns := range of {
		for _, n := range ns {
			if trace.CanGo(n.Kind) {
				ids = append(ids, n.Names()...)
			}
		}
	}
	t.Look(trace.NamesOf(ids))
}

// AskOwner asks the owner of the findings for what it says of the project as a whole: its trace or its open looks, as what names it. T takes
// the part of the answer that the caller reads. ok is false while the owner does not know it, or where there is none.
func AskOwner[T interface{ Ready() bool }](x sio.IO, what string) (res T, ok bool) {
	if x.Hub == nil {
		return res, false
	}
	res, err := items.AskRecord[T](x.Hub, cli.ModuleName, "", RunName, map[string]any{what: true})
	return res, err == nil && res.Ready()
}

// Progress is the part of each answer of the owner that says how far it is.
type Progress struct {
	Due  int    `json:"due"`            // the files that the owner did not check yet: ask again
	Lost string `json:"lost,omitempty"` // why the first look of the owner at the project failed, for an ask with looks
}

// Ready says that the owner knows the answer.
func (d Progress) Ready() bool { return d.Due == 0 }

// nodesOfAll is the answer of the owner with the trace of the project.
type nodesOfAll struct {
	Progress
	Nodes []trace.Node `json:"nodes"`
}
