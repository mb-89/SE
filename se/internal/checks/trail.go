package checks

import (
	"cmp"
	"errors"
	"se/internal/atonce"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
	"slices"
	"strings"
)

// trail is what a run read of a project: its files, its process, and what the item index said of the IDs that they name. The graph of the
// trace and the open looks come from it.
type trail struct {
	x       sio.IO
	differs map[string][]string // the files that differ now from a commit (since)
	texts   map[string][]byte   // the files that the run holds, read once
	asked   map[string]bool     // the IDs that the index was asked for
	known   map[string]bool     // those that the project holds
	twice   map[string][]string // an ID in its normal form -> the items that name it, when they are two or more
	kinds   map[string]bool     // the letters of the IDs that were asked for and that an ID of the project has (items.Letters)
	index   error               // why the index did not answer; nil: it did
	rests   rests               // what the findings of the file in work rest on
	missed  []Missed            // the rules that could not do their work on the file in work
	broken  error               // an input that is there and cannot be read: the run gives no answer
	listed  []string            // the files of the project (tree)
	*ground
}

// ground is what the trail needs of the project as a whole, each part read at its first use.
type ground struct {
	mode  string // state.Mode; "" while nobody asked
	chat  string // the chat of in
	in    *state.Layers
	model []state.Step       // the process model; none when it does not load
	fault state.ProcessFault // why it does not
	read  bool               // model is read
}

// newTrail gives a trail on x.
func newTrail(x sio.IO) *trail { return trailOn(x, &ground{}) }

func trailOn(x sio.IO, g *ground) *trail {
	x.Files = sio.Still(x.Files) // each rule on each file asks for the same documents
	return &trail{x: x, texts: map[string][]byte{}, asked: map[string]bool{}, known: map[string]bool{}, kinds: map[string]bool{},
		twice: map[string][]string{}, ground: g}
}

// Missed is an input that is missing, and the rules that did not check because of it.
type Missed struct {
	sio.NotChecked
	Rules []string
}

// rests is what the findings of one file rest on, besides its own bytes and the project: a change of it alters them.
type rests struct {
	ids   []string // the IDs that the index was asked for
	kinds []string // the letters of the IDs that no item has
	twice string   // its own ID, in the normal form
	links []string // the paths that it links to
	suite string   // the I/O module that holds it
	none  bool     // whether the project holds any item
	uses  bool     // the contract uses that the code serves
	git   bool     // the history: the first commit of a file, or whether a file differs from HEAD
	// doors is the folder of the package whose doors its errors use; "" for none
	doors string
}

// se says whether the tree is an SE project: only there findings are kept (C13).
func (t *trail) se() bool {
	if t.mode == "" {
		t.mode = state.Mode(t.x)
	}
	return t.mode == "SE"
}

// layers gives the settings in force in the chat.
func (t *trail) layers(chat string) state.Layers {
	if t.in == nil || t.chat != chat {
		in := state.Read(t.x, Settings(), chat)
		t.in, t.chat = &in, chat
	}
	return *t.in
}

// steps gives the steps of the process model.
func (t *trail) steps() []state.Step {
	if !t.ground.read {
		t.ground.read = true
		var err error
		if t.model, err = state.Model(t.x.Files, t.x.VCS); !errors.As(err, &t.fault) {
			t.miss("", err)
		}
	}
	if t.fault.Path != "" { // with no steps, the rules on their outputs find nothing: that is no "nothing wrong"
		for _, rule := range []string{string(errid.StepHeading), string(errid.RequirementExample)} {
			t.leave(rule, sio.NotChecked{Input: "a process model that loads (" + t.fault.Error() + ")", Remedy: t.fault.Remedy})
		}
	}
	return t.model
}

// needs gives the places where the process of the project keeps the requirements; none outside an SE project, which has no
// process.
func (t *trail) needs() []string {
	if !t.se() {
		return nil
	}
	return wstate.Needs(t.outputs())
}

// outputs gives what the outputs of the steps must hold.
func (t *trail) outputs() []msg.Hold {
	var holds []msg.Hold
	for _, s := range t.steps() {
		holds = append(holds, s.Holds...)
	}
	return holds
}

// miss notes that rule did not check, for err: a missing input is told with the answer of the run, any other error
// stops the run. A nil error is no miss.
func (t *trail) miss(rule string, err error) {
	var n sio.NotChecked
	switch {
	case err == nil:
		return
	case !errors.As(err, &n) || !n.Missing():
		t.broken = cmp.Or(t.broken, err)
		return
	}
	t.leave(rule, n)
}

// leave notes that rule did not check, for the missing input n.
func (t *trail) leave(rule string, n sio.NotChecked) {
	i := slices.IndexFunc(t.missed, func(m Missed) bool { return m.Input == n.Input })
	if i < 0 {
		i, t.missed = len(t.missed), append(t.missed, Missed{NotChecked: n})
	}
	if !slices.Contains(t.missed[i].Rules, rule) {
		t.missed[i].Rules = append(t.missed[i].Rules, rule)
	}
}

// read gives the bytes of p: from the run when it read them, else from the files port.
func (t *trail) read(p string) ([]byte, error) {
	if b, ok := t.texts[p]; ok {
		return b, nil
	}
	return t.x.Files.Read(p)
}

// batch is the most IDs of one ask: the answer stays far under the largest message of the hub.
const batch = 5000

// look asks the index for the IDs that it was not asked for yet.
func (t *trail) look(ids []string) {
	var ask []string
	for _, id := range ids {
		if id != "" && !t.asked[id] {
			t.asked[id] = true
			ask = append(ask, id)
		}
	}
	for part := range slices.Chunk(ask, batch) {
		if t.index != nil {
			return
		}
		got, err := items.AskIDs(t.x.Hub, sentinelname.ModuleName, part)
		if err != nil {
			t.index = t.noIndex(err)
			return
		}
		for _, id := range got.Known {
			t.known[id] = true
		}
		for _, k := range got.Kinds {
			t.kinds[k] = true
		}
		for id, ps := range got.Twice {
			t.twice[id] = ps
		}
	}
}

// noIndex is the missing input of a rule that asked the item index and got err.
func (t *trail) noIndex(err error) error {
	if !t.se() { // no program keeps an index there: to run it again gives the same
		return sio.NotChecked{Input: "the item index of an SE project", Remedy: state.NewRemedy(t.x.VCS)}
	}
	cause, _, _ := strings.Cut(err.Error(), "\n")
	var r *msg.Refusal
	if errors.As(err, &r) {
		cause = r.Cause
	}
	return sio.NotChecked{Input: "the item index (" + cause + ")", Remedy: remedyOf(err), Later: true}
}

// tree gives the paths of the project's files, read once per run.
func (t *trail) tree() []string {
	if t.listed == nil {
		ps, err := Tree(t.x.VCS)
		t.miss("", err)
		t.listed = ps
	}
	return slices.DeleteFunc(slices.Clone(t.listed), items.Planted)
}

// since gives the files that differ now from the commit base: one question to Git in a run.
func (t *trail) since(base string) ([]string, error) {
	if ps, ok := t.differs[base]; ok {
		return ps, nil
	}
	ps, err := t.x.VCS.Changed(base)
	if err == nil {
		t.differs = map[string][]string{base: ps}
	}
	return ps, err
}

// shaped says whether a document of the process traces the code file p (wstate.Traced), and where it can be named.
func (t *trail) shaped(p string, b []byte) (doc string, ok bool) {
	return wstate.Traced(t.outputs(), p, string(b), t.document)
}

// document gives the text of a document that the findings of the file in work rest on; "" for one that is not there.
func (t *trail) document(p string) string {
	t.rests.links = append(t.rests.links, p)
	text, _ := t.read(p)
	return string(text)
}

// gone gives those of ids that name an item that is not there: they have the form of an ID, the index knows no such item,
// and no document of the process defines it. A part of an item without parts is the item (R1.a). With no index nothing is
// gone.
func (t *trail) gone(ids []string) []string {
	var out []string
	for _, id := range ids {
		if vc.ItemForm(id) && !contractUse.MatchString(id) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	asks := append(traceIDs(out), wholeIDs(out)...)
	t.rests.ids = append(t.rests.ids, asks...)
	if t.look(asks); t.index != nil {
		return nil
	}
	return slices.DeleteFunc(out, func(id string) bool {
		if slices.ContainsFunc(traceIDs([]string{id}), func(id string) bool { return t.known[id] }) {
			return true
		}
		if w := wholeIDs([]string{id}); len(w) > 0 && t.known[w[0]] && !t.known[w[1]] {
			return true
		}
		return wstate.Defines(t.outputs(), id, t.document)
	})
}

// marks notes in the nodes ns of the file p which of the things that they name are gone. Code that a document of the
// process names is needed, whatever its own line says.
func (t *trail) marks(p string, b []byte, ns []Node) {
	for i, n := range ns {
		if !canGo(n.Kind) {
			continue
		}
		gone := t.gone(n.names())
		if len(gone) > 0 && isCode(p) {
			if _, ok := t.shaped(p, b); ok {
				continue
			}
		}
		ns[i].Gone = gone
	}
}

// lookFor asks the index at once for what the nodes of the files name, so that marks asks it nothing.
func (t *trail) lookFor(of map[string][]Node) {
	var ids []string
	for _, ns := range of {
		for _, n := range ns {
			if canGo(n.Kind) {
				ids = append(ids, n.names()...)
			}
		}
	}
	t.look(append(traceIDs(ids), wholeIDs(ids)...))
}

// graph gives the trace of the project from the owner of the findings, which has read each file. While none answers, or its
// first check of the tree still runs, this process reads the files: that is quicker than the check.
func (t *trail) graph() *graph {
	if t.x.Hub != nil {
		if res, ok := askOwner[Reply](t.x, "", map[string]any{"trace": true}); ok {
			return newGraph(res.Nodes)
		}
	}
	var all []Node
	of := map[string][]Node{}
	ps := slices.DeleteFunc(slices.Clone(t.tree()), func(p string) bool { return !hasNodes(p) })
	needs, texts, nodes, errs := t.needs(), make([][]byte, len(ps)), make([][]Node, len(ps)), make([]error, len(ps))
	atonce.Each(len(ps), func(i int) {
		var b []byte
		if b, errs[i] = t.read(ps[i]); errs[i] == nil {
			texts[i], nodes[i] = b, nodesOf(ps[i], b, needs)
		}
	})
	for i, p := range ps {
		if !errors.Is(errs[i], sio.ErrNotFound) {
			t.miss("", errs[i])
		}
		if texts[i] != nil {
			t.texts[p], of[p] = texts[i], nodes[i]
		}
	}
	t.lookFor(of)
	for p, ns := range of {
		t.marks(p, t.texts[p], ns)
		all = append(all, ns...)
	}
	return newGraph(all)
}
