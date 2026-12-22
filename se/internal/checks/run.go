package checks

import (
	"cmp"
	"errors"
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/state"
	"se/internal/vc"
)

// checkRun is what the rules of one check run share: the files it read, what the item index said of the IDs that
// they name, and the findings it keeps. It lives for one run only, so no run sees another's tree. It reads the files
// of the run; what a rule needs of the rest of the project, it asks the item index (items/ids).
type checkRun struct {
	x     sio.IO
	bytes map[string][]byte   // the files of the run that name an ID, read once
	asked map[string]bool     // the IDs that the index was asked for
	known map[string]bool     // those that the project holds
	twice map[string][]string // an ID in its normal form -> the items that name it, when they are two or more
	index error               // why the index did not answer; nil: it did
	ages  map[string]int      // the first commit of each file, read once per run and only for an ID that two items name
	mods  []Module            // the elements with a manifest: a module for each folder of their code
	built bool                // mods is read
	kept  []keptFile          // the findings the run keeps, written once at its end (flush)
	// formats are the stored formats of the modules' owns: (MOD1.5, C41): path -> format, read once per run
	formats  map[string]string
	head     []string // the committed tree, read once per run
	headRead bool
	// ledger and changed are the taken IDs and the changed files for ids-002, read once per run
	ledger  map[string]bool
	changed map[string]bool
	idRead  bool
	// mods0 are the modules of modules.yaml and modsErr why there are none, read once per run
	mods0    []Module
	modsErr  error
	modsRead bool
	whole    bool // a check of the whole tree
	// tests are the tests of the project that name something, and hist the changes of both sides, read once and only for
	// the verdict per requirement (trc-002)
	tests     []ServingTest
	testsRead bool
	hist      *history
	missed    []Missed // the rules that could not do their work
	broken    error    // an input that is there and cannot be read: the run gives no answer
}

// Missed is an input that is missing, and the rules that did not check because of it.
type Missed struct {
	sio.NotChecked
	Rules []string
}

// newRun gives a run on x.
func newRun(x sio.IO) *checkRun {
	return &checkRun{x: x, bytes: map[string][]byte{}, asked: map[string]bool{}, known: map[string]bool{},
		twice: map[string][]string{}, formats: resolve.BuiltinTable().Formats}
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
	if b, ok := t.bytes[p]; ok {
		return b, nil
	}
	return t.x.Files.Read(p)
}

// gather reads those files of ps that name an ID and asks the index for all their IDs at once, so that a run of many
// files makes few asks.
func (t *checkRun) gather(ps []string) {
	var ids []string
	for _, p := range ps {
		md := path.Ext(p) == ".md"
		if !md && !isCode(p) || items.Planted(p) {
			continue
		}
		b, err := t.x.Files.Read(p)
		if err != nil {
			continue // checkFile tells it
		}
		t.bytes[p] = b
		if md {
			ids = append(ids, vc.ItemID(b))
		}
		_, to := tracesOf(p, b)
		ids = append(ids, traceIDs(to)...)
	}
	t.look(ids)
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
		known, twice, err := items.AskIDs(t.x.Hub, ModuleName, part)
		if err != nil && state.Mode(t.x) != "SE" { // no program keeps an index there: to run it again gives the same
			t.index = sio.NotChecked{Input: "the item index of an SE project", Remedy: state.NewRemedy(t.x.VCS)}
			return
		}
		if err != nil {
			cause, _, _ := strings.Cut(err.Error(), "\n")
			t.index = sio.NotChecked{Input: "the item index (" + cause + ")", Remedy: remedyOf(err)}
			return
		}
		for _, id := range known {
			t.known[id] = true
		}
		for id, ps := range twice {
			t.twice[id] = ps
		}
	}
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
	t.look(ids)
	if t.index != nil {
		t.miss(rule, t.index)
		return false, false
	}
	return slices.ContainsFunc(ids, func(id string) bool { return t.known[id] }), true
}

// same gives the items that name id, the oldest first by their first commit, when they are two or more; for rule.
func (t *checkRun) same(rule, id string) []string {
	t.look([]string{id})
	t.miss(rule, t.index)
	ps := t.twice[vc.NormalID(id)]
	if len(ps) > 1 && t.ages == nil {
		t.ages = vc.FirstCommits(t.x.VCS)
	}
	return vc.Oldest(t.ages, ps)
}

// modules gives the modules of modules.yaml, for rule; rule "" does its work without them, and only a file that does not
// read stops it.
func (t *checkRun) modules(rule string) []Module {
	if !t.modsRead {
		t.modsRead = true
		t.mods0, t.modsErr = Modules(t.x.Files)
	}
	if rule != "" || !errors.Is(t.modsErr, sio.ErrNotFound) {
		t.miss(rule, t.modsErr)
	}
	return slices.Clone(t.mods0)
}

// tree gives the paths of the project's files, read once per run.
func (t *checkRun) tree() []string {
	ps, err := Tree(headOnce{t.x.VCS, t})
	t.miss("", err)
	return slices.DeleteFunc(ps, items.Planted)
}

// serves gives the contract uses that the tree's code names in `serves:` lines. It reads every code file: only a
// check of the project's contracts asks it.
func (t *checkRun) serves() map[string]bool {
	served := map[string]bool{}
	for _, p := range t.tree() {
		if !isCode(p) {
			continue
		}
		b, err := t.read(p)
		if err != nil {
			continue
		}
		for _, l := range comments(b, "serves", "traces") {
			for _, id := range ids(l) {
				served[id] = true
			}
		}
	}
	return served
}

// serving gives the tests of the project that name something.
func (t *checkRun) serving() []ServingTest {
	if t.testsRead {
		return t.tests
	}
	t.testsRead = true
	for _, p := range t.tree() {
		if !IsTest(p) {
			continue
		}
		if b, err := t.read(p); err == nil && len(comments(b, "serves", "traces")) > 0 {
			t.tests = append(t.tests, testsIn(p, b)...)
		}
	}
	return t.tests
}

// pages gives the requirements of every page of the project, with their texts: the index knows only their IDs.
func (t *checkRun) pages() []Requirement {
	var out []Requirement
	for _, p := range t.tree() {
		if path.Ext(p) != ".md" {
			continue
		}
		if b, err := t.read(p); err == nil {
			out = append(out, items.Requirements(p, b)...)
		}
	}
	return out
}

// manifestName is the file name of an element's manifest (manifest/1).
const manifestName = "module.yaml"

// element gives the modules of the manifest at p: one for its own folder, and one for each folder of its code:, which
// counts from the folder that holds the module's own code folder. A file that is no manifest gives none.
func (t *checkRun) element(p string) []Module {
	b, err := t.x.Files.Read(p)
	if err != nil {
		return nil
	}
	m, err := resolve.Parse(p, b)
	if err != nil {
		return nil
	}
	dir := path.Dir(p)
	out := []Module{{Name: m.Element, Folder: dir}}
	for _, c := range m.Code {
		if root, ok := strings.CutSuffix(dir, c); ok {
			for _, c := range m.Code {
				out = append(out, Module{Name: m.Element, Folder: root + c})
			}
			break
		}
	}
	return out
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

// headOnce is the version control port that reads the committed tree once per run (CK1.6).
type headOnce struct {
	sio.VersionControl
	t *checkRun
}

func (h headOnce) Files(rev string) ([]string, error) {
	if rev != "HEAD" {
		return h.VersionControl.Files(rev)
	}
	if !h.t.headRead {
		h.t.headRead = true
		var err error
		if h.t.head, err = h.VersionControl.Files(rev); err != nil {
			h.t.headRead = false
			return nil, err
		}
	}
	return h.t.head, nil
}
