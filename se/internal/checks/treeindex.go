package checks

import (
	"path"
	"se/internal/resolve"
	"slices"

	sio "se/internal/io"
	"se/internal/msg"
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
	served map[string]bool   // the contract uses that a `serves:` comment of a code file names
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
	tree, _ := Tree(headOnce{t.x.VCS, t})
	for _, p := range tree {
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
		if !md {
			for _, l := range comments(b, "serves") {
				for _, id := range ids(l) {
					t.served[id] = true
				}
			}
		}
	}
	ms, _ := Modules(t.x.Files)
	for _, m := range ms {
		t.ids[m.Name] = true
	}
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

// flush writes the run's findings to the set, in the order the run kept them, with one write.
func (t *treeIndex) flush() error {
	if len(t.kept) == 0 {
		return nil
	}
	ks := t.kept
	t.kept = nil
	return change(t.x, func(set []msg.Finding) ([]msg.Finding, bool, error) {
		out := set
		for _, k := range ks {
			out = replace(out, k.p, k.ids, k.shaped)
		}
		return out, !slices.EqualFunc(set, out, same), nil
	})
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
