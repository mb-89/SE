package checks

import (
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/vc/idform"
)

// duplicateID is chk-025 (VC2.5 U5): two Markdown files of the project hold one ID. Two machines or branches that
// never met can draw one ID; the check finds it when their work meets. The finding is on the newer file, by its
// first commit: that one gets a new ID. The item index says which files hold it.
func duplicateID(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
	id := idform.ItemID(b)
	if id == "" {
		return nil
	}
	ps := t.same(string(errid.IdTwice), id)
	if len(ps) < 2 || ps[0] == p || !slices.Contains(ps, p) {
		return nil
	}
	id = idform.NormalID(id)
	return []Finding{{Cause: id + " is the ID of " + ps[0] + " too",
		Remedy: "give " + p + " a new ID from the ID service (" + strings.SplitN(id, "-", 2)[0] +
			"), and change the links to it"}}
}

// notTaken is chk-026 (VC2.6 I5): an item ID of a known prefix that the ID service did not give on this machine.
// It checks the files changed since HEAD only: a committed file was checked when it changed, and another machine's
// IDs are in its own ledger. With no ledger (se id never ran here), nothing is checked.
func notTaken(x sio.IO, t *checkRun, p string, b []byte) []Finding {
	ledger, changed := t.idState(x)
	if ledger == nil || !changed[p] {
		return nil
	}
	t.rests.git = true // a commit ends it
	id := idform.ItemID(b)
	if id == "" || ledger[idform.NormalID(id)] {
		return nil
	}
	if ours, err := idform.TakenPrefix(x.Files, id); !ours {
		t.miss(string(errid.IdByHand), err)
		return nil
	}
	pre, _, _ := strings.Cut(id, "-")
	return []Finding{{Cause: id + " was not taken from the ID service on this machine",
		Remedy: "take an ID with se id " + pre + ", and give it to " + p}}
}

// idState gives the ledger of taken IDs (nil when there is none) and the files changed since HEAD, read once per
// run (CK1.6).
func (t *checkRun) idState(x sio.IO) (map[string]bool, map[string]bool) {
	if !t.idRead {
		t.idRead = true
		var err error
		if t.ledger, err = idform.Taken(x.Files); t.ledger == nil {
			t.miss(string(errid.IdByHand), err)
			return nil, nil // nothing to check against, so Git is not asked what changed
		}
		ch, _, err := sinceHead(x.VCS)
		t.miss(string(errid.IdByHand), err)
		t.changed = map[string]bool{}
		for _, p := range ch {
			t.changed[p] = true
		}
	}
	return t.ledger, t.changed
}
