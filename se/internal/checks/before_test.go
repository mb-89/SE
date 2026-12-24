package checks

import (
	"slices"
	"testing"

	"se/internal/resolve"
)

// The person can set a rule of the checks to block only where it can look at a text before it is written: the doors in the manifest
// name the same rules as the code.
func TestTheDoorsAreThoseOfTheRulesThatLookBefore(t *testing.T) {
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	var said, byHand []string
	for _, m := range ms { // the sentinel itself judges what a command does better, at any level: no check looks there
		for _, c := range m.Commands {
			if c.ByHand != nil {
				byHand = append(byHand, c.ByHand.RefusedBy...)
			}
		}
	}
	for _, m := range ms {
		for _, r := range m.Rules {
			if slices.Contains(byHand, r.Name) {
				continue
			}
			if r.Level != resolve.LevelBlock && len(r.Match)+len(r.Writes) == 0 && slices.Contains(r.Doors, "write") {
				said = append(said, r.ID)
			}
		}
	}
	var is []string
	for _, r := range fileRules(nil) {
		if r.before() {
			is = append(is, r.ids()...)
		}
	}
	slices.Sort(is)
	slices.Sort(said)
	if !slices.Equal(is, said) {
		t.Errorf("the manifests give the door write to %v; the code looks before a write with %v", said, is)
	}
}
