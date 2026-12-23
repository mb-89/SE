package main

import (
	"maps"
	"slices"
	"testing"

	"se/internal/hub/core"
	"se/internal/resolve"
)

// MOD1.9.2 H2: `se modules` has the part of each module whose module.yaml says part: true, each part that runs apart, and no other.
func TestHostPartsAreTheModulesParts(t *testing.T) {
	table := resolve.BuiltinTable()
	want := slices.Clone(table.Parts)
	for _, x := range table.Apart {
		want = append(want, x.Name)
	}
	slices.Sort(want)
	if got := slices.Sorted(maps.Keys(hostParts(core.Build{}, nil))); !slices.Equal(got, want) {
		t.Errorf("se modules runs the parts of %v; the modules with part: true are %v", got, want)
	}
}
