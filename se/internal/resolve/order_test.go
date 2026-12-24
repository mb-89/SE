package resolve

import (
	"slices"
	"testing"
)

// Each module asks the judge, which runs in a program of its own. So it sets no order: the checks of the project start after the
// settings and the items that they read, and do not look at the project twice.
func TestAPartOfItsOwnProgramSetsNoOrder(t *testing.T) {
	parts := BuiltinTable().Parts
	last := slices.Index(parts, "sentinel")
	for _, m := range []string{"items", "settings", "sedoc", "work"} {
		if at := slices.Index(parts, m); at < 0 || at > last {
			t.Errorf("the parts start in the order %q; want %s before sentinel", parts, m)
		}
	}
}
