package checks

import (
	"cmp"
	"errors"
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/vc"
)

// treeIndex is what the tree rules read of the whole tree, made once per check run (CK1.6): the tree's paths, the
// bytes of its Markdown and code files, the IDs a trace can name and the contract uses the code serves. It lives for
// one run only, so no run sees another's tree.
type treeIndex struct {
	x      sio.IO
	built  bool
	bytes  map[string][]byte // the Markdown and code files of the tree, read once
	ids    map[string]bool   // the IDs of the tree's items and the names of its modules
	served map[string]bool   // the contract uses that a comment line of a code file names
	mods   []Module          // the elements with a manifest: a module for each folder of their code
	kept   []keptFile        // the findings the run keeps, written once at its end (flush)
	// formats are the stored formats of the modules' owns: (MOD1.5, C41): path -> format, read once per run
	formats map[string]string
	// dups are the IDs that two files hold (VC2.5 ids-001), found once per run
	dups     []vc.Duplicate
	dupsRead bool
	head     []string // the committed tree, read once per run
	// ledger and changed are the taken IDs and the changed files for ids-002, read once per run
	ledger   map[string]bool
	changed  map[string]bool
	idRead   bool
	headRead bool
	// mods0 are the modules of modules.yaml and modsErr why there are none, read once per run
	mods0    []Module
	modsErr  error
	modsRead bool
	// reqs and tests are the requirements and the tests of the tree, and verdicts what each requirement stands at (trc-002)
	reqs     []Requirement
	tests    []ServingTest
	verdicts *reqVerdicts
	missed   []Missed // the rules that could not do their work
	broken   error    // an input that is there and cannot be read: the run gives no answer
}

// Missed is an input that is missing, and the rules that did not check because of it.
type Missed struct {
	sio.NotChecked
	Rules []string
}

// miss notes that rule did not check, for err: a missing input is told with the answer of the run, any other error
// stops the run. A nil error is no miss.
func (t *treeIndex) miss(rule string, err error) {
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

// modules gives the modules of modules.yaml, for rule; rule "" does its work without them, and only a file that does not
// read stops it.
func (t *treeIndex) modules(rule string) []Module {
	if !t.modsRead {
		t.modsRead = true
		t.mods0, t.modsErr = Modules(t.x.Files)
	}
	if rule != "" || !errors.Is(t.modsErr, sio.ErrNotFound) {
		t.miss(rule, t.modsErr)
	}
	return slices.Clone(t.mods0)
}

// keptFile is one keep of the run: the findings of path p by the rules ids (nil: every rule).
type keptFile struct {
	p      string
	ids    []string
	shaped []msg.Finding
}

// newTreeIndex gives the index of the run on x; build reads the tree now, else at the first need.
func newTreeIndex(x sio.IO, build bool) *treeIndex {
	t := &treeIndex{x: x, formats: resolve.BuiltinTable().Formats}
	if build {
		t.build()
	}
	return t
}

// build reads the tree once: each Markdown and code file, its item ID and its `serves:` lines, and the modules.
func (t *treeIndex) build() {
	if t.built {
		return
	}
	t.built = true
	t.bytes, t.ids, t.served = map[string][]byte{}, map[string]bool{}, map[string]bool{}
	tree, err := Tree(headOnce{t.x.VCS, t})
	t.miss("", err)
	for _, p := range tree {
		if planted(p) {
			continue
		}
		if path.Base(p) == manifestName {
			t.mods = append(t.mods, t.element(p)...)
		}
		md := path.Ext(p) == ".md"
		if !md && !isCode(p) {
			continue
		}
		b, err := t.x.Files.Read(p)
		if err != nil {
			continue
		}
		t.bytes[p] = b
		if it, ok := itemOf(b); md && ok {
			t.ids[it.id] = true
		}
		if md {
			for _, m := range partID.FindAllSubmatch(b, -1) {
				t.ids[string(m[1])] = true
			}
			for _, r := range requirementsIn(p, b) {
				t.ids[r.ID], t.reqs = true, append(t.reqs, r)
			}
		}
		if !md {
			named := comments(b, "serves", "traces")
			for _, l := range named {
				for _, id := range ids(l) {
					t.served[id] = true
				}
			}
			if len(named) > 0 { // only a test that names something is part of the trace
				t.tests = append(t.tests, testsIn(p, b)...)
			}
		}
	}
	for _, m := range t.modules("") {
		t.ids[m.Name] = true
	}
}

// manifestName is the file name of an element's manifest (manifest/1).
const manifestName = "module.yaml"

// element gives the modules of the manifest at p: one for its own folder, and one for each folder of its code:, which
// counts from the folder that holds the module's own code folder. A file that is no manifest gives none.
func (t *treeIndex) element(p string) []Module {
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

// elements gives the modules of the tree's manifests.
func (t *treeIndex) elements() []Module {
	t.build()
	return t.mods
}

// read gives the bytes of p: from the index when it holds them, else from the files port.
func (t *treeIndex) read(p string) ([]byte, error) {
	if b, ok := t.bytes[p]; ok {
		return b, nil
	}
	return t.x.Files.Read(p)
}

// known gives the IDs a trace can name: the tree's items and its modules.
func (t *treeIndex) known() map[string]bool {
	t.build()
	return t.ids
}

// serves gives the contract uses that the tree's code names in `serves:` lines.
func (t *treeIndex) serves() map[string]bool {
	t.build()
	return t.served
}

// keep notes the findings of path p by the rules ids for the run's one write of the set (flush). One write per file
// made a run quadratic: each read, checked and wrote the whole set (CK1.6).
func (t *treeIndex) keep(p string, ids []string, found []Finding) error {
	shaped, err := ShapeAll(found)
	if err != nil {
		return err
	}
	t.kept = append(t.kept, keptFile{p: p, ids: ids, shaped: shaped})
	return nil
}

// flush writes the run's findings, in the order the run kept them, with one write per set. A run of the whole tree
// writes an empty set too: only then is "no findings" known.
func (t *treeIndex) flush(whole bool) error {
	if len(t.kept) == 0 && !whole {
		return nil
	}
	ks := t.kept
	t.kept = nil
	return keepAll(t.x, ks, whole)
}

// headOnce is the version control port that reads the committed tree once per run (CK1.6): the index and
// ids-001 share it.
type headOnce struct {
	sio.VersionControl
	t *treeIndex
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
