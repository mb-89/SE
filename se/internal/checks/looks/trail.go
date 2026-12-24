package looks

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"se/internal/atonce"
	"se/internal/checks/finds"
	"se/internal/checks/say"
	"se/internal/checks/trace"
	"se/internal/checks/worktree"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// Trail is what a run read of a project: its files, its process, and what the item index said of the IDs that they name. The graph of the
// trace and the open looks come from it.
type Trail struct {
	X       sio.IO
	base    *string             // the last push; nil while nobody asked (Base)
	differs map[string][]string // the files that differ now from a commit (Since)
	Texts   map[string][]byte   // the files that the run holds, read once
	asked   map[string]bool     // the IDs that the index was asked for
	Known   map[string]bool     // those that the project holds
	Twice   map[string][]string // an ID in its normal form -> the items that name it, when they are two or more
	Kinds   map[string]bool     // the letters of the IDs that were asked for and that an ID of the project has (items.Letters)
	Index   error               // why the index did not answer; nil: it did
	Rests   Rests               // what the findings of the file in work rest on
	Missed  []Missed            // the rules that could not do their work on the file in work
	Broken  error               // an input that is there and cannot be read: the run gives no answer
	Listed  []string            // the files of the project (tree)
	*Ground
}

// Ground is what the trail needs of the project as a whole, each part read at its first use.
type Ground struct {
	mode  string // state.Mode; "" while nobody asked
	chat  string // the chat of in
	in    *state.Layers
	model []state.Step       // the process model; none when it does not load
	Fault state.ProcessFault // why it does not
	read  bool               // model is read
}

// NewTrail gives a trail on x.
func NewTrail(x sio.IO) *Trail { return TrailOn(x, &Ground{}) }

func TrailOn(x sio.IO, g *Ground) *Trail {
	x.Files = sio.Still(x.Files) // each rule on each file asks for the same documents
	return &Trail{X: x, Texts: map[string][]byte{}, asked: map[string]bool{}, Known: map[string]bool{}, Kinds: map[string]bool{},
		Twice: map[string][]string{}, Ground: g}
}

// Missed is an input that is missing, and the rules that did not check because of it.
type Missed struct {
	sio.NotChecked
	Rules []string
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
	// Doors is the folder of the package whose doors its errors use; "" for none
	Doors string
}

// se says whether the tree is an SE project: only there findings are kept (C13).
func (t *Trail) IsSE() bool {
	if t.mode == "" {
		t.mode = state.Mode(t.X)
	}
	return t.mode == "SE"
}

// Layers gives the settings in force in the chat.
func (t *Trail) Layers(chat string) state.Layers {
	if t.in == nil || t.chat != chat {
		in := state.Read(t.X, finds.Settings(), chat)
		t.in, t.chat = &in, chat
	}
	return *t.in
}

// Steps gives the steps of the process model.
func (t *Trail) Steps() []state.Step {
	if !t.Ground.read {
		t.Ground.read = true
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
func (t *Trail) Needs() []string {
	if !t.IsSE() {
		return nil
	}
	return wstate.Needs(t.Outputs())
}

// Outputs gives what the outputs of the steps must hold.
func (t *Trail) Outputs() []msg.Hold {
	var holds []msg.Hold
	for _, s := range t.Steps() {
		holds = append(holds, s.Holds...)
	}
	return holds
}

// Miss notes that rule did not check, for err: a missing input is told with the answer of the run, any other error
// stops the run. A nil error is no miss.
func (t *Trail) Miss(rule string, err error) {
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
func (t *Trail) leave(rule string, n sio.NotChecked) { t.Missed = Leave(t.Missed, n, rule) }

// Leave adds to ms the rules that did not check for the missing input n: one entry for each input, with each rule once.
func Leave(ms []Missed, n sio.NotChecked, rules ...string) []Missed {
	i := slices.IndexFunc(ms, func(m Missed) bool { return m.Input == n.Input })
	if i < 0 {
		return append(ms, Missed{NotChecked: n, Rules: slices.Clone(rules)})
	}
	ms[i].Rules = say.Once(append(ms[i].Rules, rules...)...)
	return ms
}

// Read gives the bytes of p: from the run when it read them, else from the files port.
func (t *Trail) Read(p string) ([]byte, error) {
	if b, ok := t.Texts[p]; ok {
		return b, nil
	}
	return t.X.Files.Read(p)
}

// batch is the most IDs of one ask: the answer stays far under the largest message of the hub.
const batch = 5000

// Look asks the index for the IDs that it was not asked for yet.
func (t *Trail) Look(ids []string) {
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
		for id, ps := range got.Twice {
			t.Twice[id] = ps
		}
	}
}

// NoIndex is the missing input of a rule that asked the item index and got err.
func (t *Trail) NoIndex(err error) error {
	if !t.IsSE() { // no program keeps an index there: to run it again gives the same
		return sio.NotChecked{Input: "the item index of an SE project", Remedy: state.NewRemedy(t.X.VCS)}
	}
	cause, _, _ := strings.Cut(err.Error(), "\n")
	var r *msg.Refusal
	if errors.As(err, &r) {
		cause = r.Cause
	}
	return sio.NotChecked{Input: "the item index (" + cause + ")", Remedy: finds.RemedyOf(err), Later: true}
}

// Tree gives the paths of the project's files, read once per run.
func (t *Trail) Tree() []string {
	if t.Listed == nil {
		ps, err := worktree.Tree(t.X.VCS)
		t.Miss("", err)
		t.Listed = ps
	}
	return slices.DeleteFunc(slices.Clone(t.Listed), items.Planted)
}

// Base gives the last push (LastPush) as this run sees it: one question to Git in a run.
func (t *Trail) Base() (string, error) {
	if t.base == nil {
		id, _, err := LastPush(t.X)
		if err != nil {
			return "", err
		}
		t.base = &id
	}
	return *t.base, nil
}

// Since gives the files that differ now from the commit base: one question to Git in a run.
func (t *Trail) Since(base string) ([]string, error) {
	if ps, ok := t.differs[base]; ok {
		return ps, nil
	}
	ps, err := t.X.VCS.Changed(base)
	if err == nil {
		t.differs = map[string][]string{base: ps}
	}
	return ps, err
}

// Shaped says whether a document of the process traces the code file p (wstate.Traced), and where it can be named.
func (t *Trail) Shaped(p string, b []byte) (doc string, ok bool) {
	return wstate.Traced(t.Outputs(), p, string(b), t.Document)
}

// Document gives the text of a document that the findings of the file in work rest on; "" for one that is not there.
func (t *Trail) Document(p string) string {
	t.Rests.Links = append(t.Rests.Links, p)
	text, _ := t.Read(p)
	return string(text)
}

// Gone gives those of ids that name an item that is not there: they have the form of an ID, the index knows no such item,
// and no document of the process defines it. A part of an item without parts is the item (R1.a). With no index nothing is
// gone.
func (t *Trail) Gone(ids []string) []string {
	var out []string
	for _, id := range ids {
		if vc.ItemForm(id) && !trace.ContractUse.MatchString(id) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	asks := append(trace.TraceIDs(out), trace.WholeIDs(out)...)
	t.Rests.IDs = append(t.Rests.IDs, asks...)
	if t.Look(asks); t.Index != nil {
		return nil
	}
	return slices.DeleteFunc(out, func(id string) bool {
		if slices.ContainsFunc(trace.TraceIDs([]string{id}), func(id string) bool { return t.Known[id] }) {
			return true
		}
		if w := trace.WholeIDs([]string{id}); len(w) > 0 && t.Known[w[0]] && !t.Known[w[1]] {
			return true
		}
		return wstate.Defines(t.Outputs(), id, t.Document)
	})
}

// Marks notes in the nodes ns of the file p which of the things that they name are gone. Code that a document of the
// process names is needed, whatever its own line says.
func (t *Trail) Marks(p string, b []byte, ns []trace.Node) {
	for i, n := range ns {
		if !trace.CanGo(n.Kind) {
			continue
		}
		gone := t.Gone(n.Names())
		if len(gone) > 0 && trace.IsCode(p) {
			if _, ok := t.Shaped(p, b); ok {
				continue
			}
		}
		ns[i].Gone = gone
	}
}

// LookFor asks the index at once for what the nodes of the files name, so that marks asks it nothing.
func (t *Trail) LookFor(of map[string][]trace.Node) {
	var ids []string
	for _, ns := range of {
		for _, n := range ns {
			if trace.CanGo(n.Kind) {
				ids = append(ids, n.Names()...)
			}
		}
	}
	t.Look(append(trace.TraceIDs(ids), trace.WholeIDs(ids)...))
}

// Graph gives the trace of the project from the owner of the findings, which has read each file. While none answers, or its
// first check of the tree still runs, this process reads the files: that is quicker than the check.
func (t *Trail) Graph() *trace.Graph {
	if t.X.Hub != nil {
		if res, ok := AskOwner[Reply](t.X, "", map[string]any{"trace": true}); ok {
			return trace.NewGraph(res.Nodes)
		}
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
