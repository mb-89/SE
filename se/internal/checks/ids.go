package checks

import (
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/vc"
)

// duplicateID is ids-001 (VC2.5 U5): two Markdown files of the tree hold one ID. Two machines or branches that
// never met can draw one ID; the check finds it when their work meets. The finding is on the newer file, by its
// first commit: that one gets a new ID. The duplicates are found once per run, on the tree index (CK1.6).
func duplicateID(x sio.IO, t *treeIndex, p string, _ []byte) []Finding {
	for _, d := range t.duplicates(x) {
		if slices.Contains(d.Rename, p) {
			return []Finding{{Cause: d.ID + " is the ID of " + d.Keep + " too",
				Remedy: "give " + p + " a new ID from the ID service (" + strings.SplitN(d.ID, "-", 2)[0] +
					"), and change the links to it"}}
		}
	}
	return nil
}

// duplicates gives the IDs that two files of the tree hold, found once per run (CK1.6): vc.Duplicates reads the
// whole tree and the history.
func (t *treeIndex) duplicates(x sio.IO) []vc.Duplicate {
	if !t.dupsRead {
		t.dupsRead = true
		t.build()
		var err error
		t.dups, err = vc.Duplicates(indexed{x.Files, t}, headOnce{x.VCS, t}) // each file read once per run (CK1.6)
		t.miss("ids-001", err)
	}
	return t.dups
}

// indexed is the files port that reads through the tree index: a file the index read is not read again.
type indexed struct {
	sio.Files
	t *treeIndex
}

func (f indexed) Read(p string) ([]byte, error) { return f.t.read(p) }

// notTaken is ids-002 (VC2.6 I5): an item ID of a known prefix that the ID service did not give on this machine.
// It checks the files changed since HEAD only: a committed file was checked when it changed, and another machine's
// IDs are in its own ledger. With no ledger (se id never ran here), nothing is checked.
func notTaken(x sio.IO, t *treeIndex, p string, b []byte) []Finding {
	ledger, changed := t.idState(x)
	if ledger == nil || !changed[p] {
		return nil
	}
	id := vc.ItemID(b)
	if id == "" || ledger[vc.NormalID(id)] || !vc.TakenPrefix(x.Files, id) {
		return nil
	}
	pre, _, _ := strings.Cut(id, "-")
	return []Finding{{Cause: id + " was not taken from the ID service on this machine",
		Remedy: "take an ID with se id " + pre + ", and give it to " + p}}
}

// idState gives the ledger of taken IDs (nil when there is none) and the files changed since HEAD, read once per
// run (CK1.6).
func (t *treeIndex) idState(x sio.IO) (map[string]bool, map[string]bool) {
	if !t.idRead {
		t.idRead = true
		t.ledger, _ = vc.Taken(x.Files)
		ch, err := x.VCS.Changed("HEAD")
		t.miss("ids-002", err)
		t.changed = map[string]bool{}
		for _, p := range ch {
			t.changed[p] = true
		}
	}
	return t.ledger, t.changed
}
