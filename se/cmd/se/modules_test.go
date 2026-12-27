package main

import (
	"slices"
	"testing"

	"maps"

	"se/internal/resolve"
)

// MOD1.9.2 H2: `se modules` has the part of each module whose module.yaml says part: true, and no other.
func TestHostPartsAreTheModulesParts(t *testing.T) {
	want := slices.Sorted(slices.Values(resolve.BuiltinTable().Parts))
	if got := slices.Sorted(maps.Keys(hostParts())); !slices.Equal(got, want) {
		t.Errorf("se modules runs the parts of %v; the modules with part: true are %v", got, want)
	}
}

// A module with nothing that answers has no part in the module host, and is one of the plan.
func TestAnUnbuiltModuleHasNoPart(t *testing.T) {
	x := resolve.BuiltinTable()
	if len(x.Unbuilt) == 0 {
		t.Error("no module.yaml says unbuilt: true; agent, benchmark and programs answer nothing yet")
	}
	for _, m := range x.Unbuilt {
		if slices.Contains(x.Parts, m) {
			t.Errorf("%s has a part, and its module.yaml says that nothing answers", m)
		}
	}
}
