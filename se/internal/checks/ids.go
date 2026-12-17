package checks

import (
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/vc"
)

// duplicateID is ids-001 (VC2.5 U5): two Markdown files of the tree hold one ID. Two machines or branches that
// never met can draw one ID; the check finds it when their work meets. The finding is on the newer file, by its
// first commit: that one gets a new ID.
func duplicateID(x sio.IO, p string, _ []byte) []Finding {
	ds, err := vc.Duplicates(x.Files, x.Git)
	if err != nil {
		return nil
	}
	for _, d := range ds {
		if slices.Contains(d.Rename, p) {
			return []Finding{{Cause: d.ID + " is the ID of " + d.Keep + " too",
				Remedy: "give " + p + " a new ID from the ID service (" + strings.SplitN(d.ID, "-", 2)[0] +
					"), and change the links to it"}}
		}
	}
	return nil
}
