// Package trace holds the trace of a project: its files, its modules, its items and its tests, and how they rest on each other. It says what a
// change touches, what to look at again, and what each requirement stands at. It judges no single file: that is the package checks.
package trace

import (
	"cmp"
	"errors"
	"maps"
	"se/internal/checks/store"
	"se/internal/cli"
	"se/internal/io/vcs/gitwords"
	"se/internal/items"
	"se/internal/sentinel/sentinelname"
	"se/internal/vc"
	wstate "se/internal/work/state"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state"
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
		if vc.ItemForm(id) && !contractUse.MatchString(id) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	asks := NamesOf(out)
	t.Rests.IDs = append(t.Rests.IDs, asks...)
	if t.Look(asks); t.Index != nil {
		return nil
	}
	return slices.DeleteFunc(out, func(id string) bool {
		w := wholeIDs([]string{id})
		return slices.ContainsFunc(TraceIDs([]string{id}), func(id string) bool { return t.Known[id] }) ||
			len(w) > 0 && t.Known[w[0]] && !t.Known[w[1]] || wstate.Defines(t.Outputs(), id, t.Document)
	})
}

// RunName is the request for the findings of the named files, or of every file, as they are now (contracts.cue).
const RunName = "checks/run"

// Told is what the owner of the findings says of the project as a whole.
type Told struct {
	Due   int    `json:"due"`             // the files that the owner did not check yet: ask again
	Lost  string `json:"lost,omitempty"`  // why the first look of the owner at the project failed, for an ask with looks
	Nodes []Node `json:"nodes,omitempty"` // the trace of the project, for an ask with trace
	Looks []Look `json:"looks,omitempty"` // its open looks, for an ask with looks
}

// AskOwner asks the owner of the findings for its trace or its open looks, as what says. ok is false while it does not know them, or where
// there is none.
func AskOwner(x sio.IO, what string) (Told, bool) {
	if x.Hub == nil {
		return Told{}, false
	}
	res, err := items.AskRecord[Told](x.Hub, cli.ModuleName, "", RunName, map[string]any{what: true})
	return res, err == nil && res.Due == 0
}

// LineOf is the line of the first s in b, or 0.
func LineOf(b []byte, s string) int {
	i := strings.Index(string(b), s)
	if i < 0 {
		return 0
	}
	return strings.Count(string(b[:i]), "\n") + 1
}

// CodePath is the path of the one finding for all code of a project with no item.
const CodePath = "the code"

// NoItemHas is in the cause of chk-028 for a file that serves something, and names what nobody has beside it.
const NoItemHas = ", and no item has the ID"

// Publish writes the trace on the hub: what each node rests on, the open looks as its suspects, as its orphans
// what nothing needs any more, and as bare the files that trace to nothing, as their open findings say. The status counts them (S).
func Publish(x sio.IO, g *Graph, open []Look) error {
	p, err := store.PortOf(x)
	if p == nil || err != nil {
		return err
	}
	bare, err := store.OpenAt(x, string(errid.TraceNothing))
	if err != nil {
		return err
	}
	tr := Message(g, open)
	for _, f := range bare.Findings {
		tr.Bare = append(tr.Bare, f.Path)
	}
	tr.Bare = slices.Compact(slices.Sorted(slices.Values(tr.Bare)))
	return p.Write(TraceName, tr)
}

// Message gives the trace as it stands on the hub: what each node rests on, the open looks as its suspects, and what nothing
// needs any more as its orphans.
func Message(g *Graph, open []Look) *msg.Trace {
	tr := &msg.Trace{Type: "trace", V: msg.Version("trace"), Links: map[string][]string{}, Orphans: []string{},
		Suspects: map[string][]string{}, Clipped: append([]string{}, g.clipped...)}
	for _, u := range NotNeeded(g) {
		tr.Orphans = append(tr.Orphans, u.Node.ID)
	}
	for i, n := range g.Nodes {
		for _, e := range g.above[i] {
			tr.Links[n.ID] = append(tr.Links[n.ID], g.Nodes[e.to].ID)
		}
	}
	for _, l := range open {
		tr.Suspects[l.On.ID] = append(tr.Suspects[l.On.ID], l.At.ID)
	}
	return tr
}

// TraceName is the value on the hub that holds the trace of the project.
const TraceName = "trace/current"

// SetOfAll gives ps as a set.
func SetOfAll(ps []string) map[string]bool {
	out := make(map[string]bool, len(ps))
	for _, p := range ps {
		out[p] = true
	}
	return out
}
