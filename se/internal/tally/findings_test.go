// serves: F10.a

package tally

import (
	"slices"
	"testing"

	"se/internal/resolve"
)

// Each writer of findings that a module declares either writes at the start of a workspace, as each case of
// TestCountsAreUnknownUntilEachWriterWrote of work/state does, or is one that no count waits for. A writer in neither list would
// leave a "?" in the status for ever.
func TestEachWriterOfFindingsIsWaitedForOrNot(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	known := append(silent(), "findings/hub", "findings/sentinel", "findings/process", "findings/settings")
	n := 0
	for _, m := range ms {
		for _, p := range m.Ports {
			if p.Port != "out finding" {
				continue
			}
			for _, name := range p.Name {
				if n++; !slices.Contains(known, name) {
					t.Errorf("%s writes %s: see that it writes at the start of a workspace and add it here, or add it to silent", m.Element, name)
				}
			}
		}
	}
	if n != len(known) {
		t.Errorf("%d writers of findings, and %d are listed: %v", n, len(known), known)
	}
}
