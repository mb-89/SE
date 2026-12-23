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
	if got := slices.Sorted(maps.Keys(hostParts(nil, ""))); !slices.Equal(got, want) {
		t.Errorf("se modules runs the parts of %v; the modules with part: true are %v", got, want)
	}
}
