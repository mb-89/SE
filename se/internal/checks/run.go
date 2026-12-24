package checks

import (
	"bytes"
	"cmp"
	"errors"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/checks/errshape"
	"se/internal/errid"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// checkRun is what the rules of one check run share: the files it read, what the item index said of the IDs that
// they name, and the findings it keeps. It lives for one run only, so no run sees another's tree. It reads the files
// of the run; what a rule needs of the rest of the project, it asks the item index (items/ids).
type checkRun struct {
	differs map[string][]string // the files that differ now from a commit (since)
	doubt   error               // why nobody knows the last push (past)
	x       sio.IO
	texts   map[string][]byte   // the files that the run holds, read once
	asked   map[string]bool     // the IDs that the index was asked for
	known   map[string]bool     // those that the project holds
	twice   map[string][]string // an ID in its normal form -> the items that name it, when they are two or more
	kinds   map[string]bool     // the letters of the IDs that were asked for and that an ID of the project has (items.Letters)
	index   error               // why the index did not answer; nil: it did
	ages    map[string]int      // the first commit of each file, read once per run and only for an ID that two items name
	kept    []keptFile          // the findings the run keeps, written once at its end (flush)
	stale   map[string]bool     // the I/O modules that were asked for, by name: whether the suite of each is stale
	*project
	rests rests // what the findings of the file in work rest on
	// ledger and changed are the taken IDs and the changed files for chk-026, read once per run
	ledger  map[string]bool
	changed map[string]bool
	idRead  bool
	missed  []Missed                                // the rules that could not do their work on the file in work
	broken  error                                   // an input that is there and cannot be read: the run gives no answer
	was     map[string]*checkRun                    // the project at a commit of its past, by the commit (past)
	before  *before                                 // the files of the commit that this run is on; nil: those of now
	headID  string                                  // the head commit, once past asked for it
	listed  []string                                // the files of the project (tree)
	refs    issueRefsOf                             // what issuerefs found in the last file
	levels  func(rule, given string) (string, bool) // of the settings, read once (level)
	early   map[string]*early                       // what the texts alone say, by the file (ahead)
	costs   *costs                                  // what each rule costs; nil: nobody asked (se check --cost)
}

// issueRefsOf is what issuerefs found in the text of one file, for the two rules that read it.
type issueRefsOf struct {
	path  string
	text  []byte
	found []msg.Finding
}

// project is what every file of a run needs of the project, each part read at its first use. The owner of the findings
// keeps it from run to run, until a file that it is read from changes (restsOn).
type project struct {
	languages []string // that the project names (languages.go); nil: not read
	mode      string   // state.Mode; "" while nobody asked
	chat      string   // the chat of in
	in        *state.Layers
	formats   map[string]string                              // the stored formats of the modules' owns: (MOD1.5, C41): path -> format
	mods      []Module                                       // the elements with a manifest: a module for each folder of their code
	errs      map[string]bool                                // the constants (errid) of the errors that the manifests register, read with mods
	built     bool                                           // mods and errs are read
	doors     map[string]map[string]map[string]errshape.Door // what err.shape asked of the Go files: folder -> file -> its doors
	// pushed is the commit up to which the project is settled, as seen from the commit pushedAt; "" where nobody knows it
	pushed   string
	pushedAt string
	// mods0 are the modules of modules.yaml, and modsErr says why there are none
	mods0    []Module
	modsErr  error
	modsRead bool
	model    []state.Step       // the process model; none when it does not load
	fault    state.ProcessFault // why it does not
	read     bool               // model is read
	some     *bool              // whether the project holds an item; nil while nobody asked
	whole    bool               // the run may read every file: a check of the tree, or the owner of the findings
}

// rests is what the findings of one file rest on, besides its own bytes and the project: a change of it alters them.
type rests struct {
	IDs   []string // the IDs that the index was asked for
	Kinds []string // the letters of the IDs that no item has
	Twice string   // its own ID, in the normal form
	Links []string // the paths that it links to
	Texts []string // the documents whose text they rest on
	Suite string   // the I/O module that holds it
	None  bool     // whether the project holds any item
	Uses  bool     // the contract uses that the code serves
	Git   bool     // the history: the first commit of a file, or whether a file differs from HEAD
	// Doors is the folder of the package whose doors its errors use; "" for none
	Doors string
}

// Missed is an input that is missing, and the rules that did not check because of it.
type Missed struct {
	sio.NotChecked
	Rules []string
}

// newRun gives a run on x.
func newRun(x sio.IO) *checkRun {
	x.Files = sio.Still(x.Files) // each rule on each file asks for the same documents
	return &checkRun{x: x, texts: map[string][]byte{}, asked: map[string]bool{}, known: map[string]bool{}, kinds: map[string]bool{},
		twice: map[string][]string{}, stale: map[string]bool{}, was: map[string]*checkRun{}, project: newProject()}
}

func newProject() *project {
	return &project{formats: resolve.BuiltinTable().Formats,
		errs: map[string]bool{}, doors: map[string]map[string]map[string]errshape.Door{}}
}

// se says whether the tree is an SE project: only there findings are kept (C13).
func (t *checkRun) se() bool {
	if t.mode == "" {
		t.mode = state.Mode(t.x)
	}
	return t.mode == "SE"
}

// layers gives the settings in force in the chat.
func (t *checkRun) layers(chat string) state.Layers {
	if t.in == nil || t.chat != chat {
		in := state.Read(t.x, Settings(), chat)
		t.in, t.chat = &in, chat
	}
	return *t.in
}

// steps gives the steps of the process model.
func (t *checkRun) steps() []state.Step {
	if !t.project.read {
		t.project.read = true
		var err error
		if t.model, err = state.Model(t.x.Files, t.x.VCS); !errors.As(err, &t.fault) {
			t.miss("", err)
		}
	}
	if t.fault.Path != "" { // with no steps, the rules on their outputs find nothing: that is no "nothing wrong"
		for _, rule := range []string{string(errid.StepHeading), ExampleRule} {
			t.leave(rule, sio.NotChecked{Input: "a process model that loads (" + t.fault.Error() + ")", Remedy: t.fault.Remedy})
		}
	}
	return t.model
}

// needs gives the places where the process of the project keeps the requirements; none outside an SE project, which has no
// process.
func (t *checkRun) needs() []string {
	if !t.se() {
		return nil
	}
	return wstate.Needs(t.outputs())
}

// outputs gives what the outputs of the steps must hold.
func (t *checkRun) outputs() []msg.Hold {
	var holds []msg.Hold
	for _, s := range t.steps() {
		holds = append(holds, s.Holds...)
	}
	return holds
}

// miss notes that rule did not check, for err: a missing input is told with the answer of the run, any other error
// stops the run. A nil error is no miss.
func (t *checkRun) miss(rule string, err error) {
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
func (t *checkRun) leave(rule string, n sio.NotChecked) {
	i := slices.IndexFunc(t.missed, func(m Missed) bool { return m.Input == n.Input })
	if i < 0 {
		i, t.missed = len(t.missed), append(t.missed, Missed{NotChecked: n})
	}
	if !slices.Contains(t.missed[i].Rules, rule) {
		t.missed[i].Rules = append(t.missed[i].Rules, rule)
	}
}

// read gives the bytes of p: from the run when it read them, else from the files port.
func (t *checkRun) read(p string) ([]byte, error) {
	if b, ok := t.texts[p]; ok {
		return b, nil
	}
	return t.x.Files.Read(p)
}

// gather reads those files of ps that name an ID and asks the index for all their IDs at once, so that a run of many
// files makes few asks. Then it reads them ahead.
func (t *checkRun) gather(ps []string) {
	var ids []string
	for _, p := range ps {
		md := path.Ext(p) == ".md"
		if !md && !isCode(p) || items.Planted(p) {
			continue
		}
		b, err := t.read(p)
		if err != nil {
			continue // checkFile tells it
		}
		t.texts[p] = b
		if md {
			ids = append(ids, vc.ItemID(b))
		}
		_, to := tracesOf(p, b)
		ids = append(append(ids, traceIDs(to)...), wholeIDs(to)...)
	}
	t.look(ids)
	if t.early == nil && t.costs == nil && len(ps) > 1 { // se check --cost asks for the time of each rule
		t.early = t.ahead(ps, t.needs())
	}
}

// batch is the most IDs of one ask: the answer stays far under the largest message of the hub.
const batch = 5000

// look asks the index for the IDs that it was not asked for yet.
func (t *checkRun) look(ids []string) {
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
func (t *checkRun) noIndex(err error) error {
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

// didNot says whether rule did not check the file of now, for an input was not there.
func (t *checkRun) didNot(rule string) bool {
	return slices.ContainsFunc(t.missed, func(m Missed) bool { return slices.Contains(m.Rules, rule) })
}

// remedyOf gives the remedy of a refusal of the hub.
func remedyOf(err error) string {
	var r *msg.Refusal
	if errors.As(err, &r) && r.Remedy != "" {
		return r.Remedy
	}
	return "run the command again; if it fails again, check that the hub runs"
}

// holds says whether the project holds one of ids, for rule. ok is false when the index does not say: the rule then
// did not check.
func (t *checkRun) holds(rule string, ids []string) (one, ok bool) {
	t.rests.IDs = append(t.rests.IDs, ids...)
	t.look(ids)
	if t.index != nil {
		t.miss(rule, t.index)
		return false, false
	}
	return slices.ContainsFunc(ids, func(id string) bool { return t.known[id] }), true
}

// anItem says whether the project holds an item to trace to, for rule. ok is false when the index does not say: the rule then
// did not check. A folder that is no SE project has no index, and counts as one that has some.
func (t *checkRun) anItem(rule string) (some, ok bool) {
	t.rests.None = true
	if !t.se() {
		return true, true
	}
	if t.some == nil {
		if t.index == nil {
			n, err := items.AskItems(t.x.Hub, sentinelname.ModuleName)
			if err == nil {
				some = n > 0
				t.some = &some
				return some, true
			}
			t.index = t.noIndex(err)
		}
		t.miss(rule, t.index)
		return false, false
	}
	return *t.some, true
}

// same gives the items that name id, when they are two or more, for rule. The one that
// had it at the last push comes first: it keeps the ID.
func (t *checkRun) same(rule, id string) []string {
	t.rests.Twice = vc.NormalID(id)
	t.look([]string{id})
	t.miss(rule, t.index)
	ps := t.twice[vc.NormalID(id)]
	if t.before != nil { // the index is that of today
		ps = slices.DeleteFunc(slices.Clone(ps), func(p string) bool {
			b, err := t.x.Files.Read(p)
			return err != nil || vc.NormalID(vc.ItemID(b)) != vc.NormalID(id)
		})
	}
	if len(ps) < 2 || t.before != nil {
		return ps
	}
	t.rests.Git = true
	was, err := t.past()
	if err == nil && was == nil {
		err = t.doubt
	}
	t.miss(rule, err)
	if was == nil {
		return ps
	}
	ps = slices.Clone(ps)
	old := func(p string) bool {
		b, err := was.x.Files.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			t.miss(rule, err)
		}
		return err == nil && vc.NormalID(vc.ItemID(b)) == vc.NormalID(id)
	}
	slices.SortStableFunc(ps, func(a, b string) int {
		switch x, y := old(a), old(b); {
		case x && !y:
			return -1
		case y && !x:
			return 1
		}
		return 0
	})
	return ps
}

// modules gives the modules of modules.yaml, for rule; rule "" does its work without them, and only a file that does not
// read stops it. A project whose modules have a manifest each needs no list beside them: nothing is missing there.
func (t *checkRun) modules(rule string) []Module {
	if !t.modsRead {
		t.modsRead = true
		t.mods0, t.modsErr = Modules(t.x.Files)
	}
	if none := errors.Is(t.modsErr, sio.ErrNotFound); !none || rule != "" && !(t.whole && len(t.elements()) > 0) {
		t.miss(rule, t.modsErr)
	}
	return slices.Clone(t.mods0)
}

// tree gives the paths of the project's files, read once per run.
func (t *checkRun) tree() []string {
	if t.listed == nil {
		ps, err := Tree(t.x.VCS)
		t.miss("", err)
		if t.before != nil { // a file that came since does not read
			ps = slices.Compact(slices.Sorted(slices.Values(append(ps, t.before.changed...))))
		}
		t.listed = ps
	}
	return slices.DeleteFunc(slices.Clone(t.listed), items.Planted)
}

// serves gives the contract uses that the tree's code names in `serves:` lines. It reads every code file: only a
// check of the project's contracts asks it.
func (t *checkRun) serves() map[string]bool {
	t.rests.Uses = true
	served := map[string]bool{}
	for _, p := range t.tree() {
		if !isCode(p) {
			continue
		}
		b, err := t.read(p)
		if err != nil {
			continue
		}
		for _, id := range servedBy(b) {
			served[id] = true
		}
	}
	return served
}

// servedBy gives the contract uses that the code b names in `serves:` lines.
func servedBy(b []byte) []string {
	if low := bytes.ToLower(b); !bytes.Contains(low, []byte("serves:")) && !bytes.Contains(low, []byte("traces:")) { // the search of a line costs more
		return nil
	}
	var out []string
	for _, l := range comments(b, "serves", "traces") {
		out = append(out, ids(l)...)
	}
	return out
}

// manifestName is the file name of an element's manifest (manifest/1).
const manifestName = "module.yaml"

// element gives the modules of the manifest at p: one for its own folder, and one for each folder of its code:, which
// counts from the folder that holds the module's own code folder. It notes the errors that the manifest declares. A file that is no
// manifest gives none. It reads these fields only: a manifest of a newer SE, with a key that this SE does not know, still
// owns its code, or each file of the module would be a finding that is not true.
func (t *checkRun) element(p string) []Module {
	b, err := t.x.Files.Read(p)
	if err != nil {
		return nil
	}
	mods, errs := elementOf(p, b)
	for _, name := range errs {
		t.errs[name] = true
	}
	return mods
}

// elementOf is all that the checks take from the text b of the manifest at p: its modules, and the constants of its errors.
func elementOf(p string, b []byte) (mods []Module, errs []string) {
	var m struct {
		Template, Element string
		Code              []string
		Rules             []struct{ Name string }
	}
	if yaml.Unmarshal(b, &m) != nil || m.Element == "" || !strings.HasPrefix(m.Template, "manifest/") {
		return nil, nil
	}
	for _, e := range m.Rules {
		errs = append(errs, register.Name(e.Name))
	}
	dir := path.Dir(p)
	mods = []Module{{Name: m.Element, Folder: dir}}
	for _, c := range m.Code {
		if root, ok := strings.CutSuffix(dir, c); ok {
			for _, c := range m.Code {
				mods = append(mods, Module{Name: m.Element, Folder: root + c})
			}
			break
		}
	}
	return mods, errs
}

// elements gives the modules of the tree's manifests, read once per run.
func (t *checkRun) elements() []Module {
	if !t.built {
		t.built = true
		for _, p := range t.tree() {
			if path.Base(p) == manifestName {
				t.mods = append(t.mods, t.element(p)...)
			}
		}
	}
	return t.mods
}

// keptFile is one keep of the run: the findings of path p by the rules ids (nil: every rule).
type keptFile struct {
	p      string
	ids    []string
	shaped []msg.Finding
}

// keep notes the findings of path p by the rules ids for the run's one write of the set (flush). One write per file
// made a run quadratic: each read, checked and wrote the whole set (CK1.6).
func (t *checkRun) keep(p string, ids []string, found []Finding) error {
	shaped, err := ShapeAll(found)
	if err != nil {
		return err
	}
	t.kept = append(t.kept, keptFile{p: p, ids: ids, shaped: shaped})
	return nil
}

// flush writes the run's findings, in the order the run kept them, with one write per set. A run of the whole tree
// writes an empty set too: only then is "no findings" known.
func (t *checkRun) flush(whole bool) error {
	if len(t.kept) == 0 && !whole {
		return nil
	}
	ks := t.kept
	t.kept = nil
	return keepAll(t.x, ks, whole)
}

// since gives the files that differ now from the commit base: one question to Git in a run.
func (t *checkRun) since(base string) ([]string, error) {
	if ps, ok := t.differs[base]; ok {
		return ps, nil
	}
	ps, err := t.x.VCS.Changed(base)
	if err == nil {
		t.differs = map[string][]string{base: ps}
	}
	return ps, err
}
