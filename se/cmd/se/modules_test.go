package main

import (
	"maps"
	"se/internal/hub/core"
	"slices"
	"testing"

	"se/internal/guard/program"
	"se/internal/module"
	"se/internal/resolve"
)

// MOD1.9.2 H2: `se modules` has the part of each module whose module.yaml says part: true, and no other.
func TestHostPartsAreTheModulesParts(t *testing.T) {
	table := resolve.BuiltinTable()
	for _, x := range []struct {
		what  string
		want  []string
		parts map[string]module.Part
	}{{"part", table.Parts, hostParts(core.Build{})}, {"guard", table.Guards, program.Parts(nil)}} {
		want := slices.Sorted(slices.Values(x.want))
		if got := slices.Sorted(maps.Keys(x.parts)); !slices.Equal(got, want) {
			t.Errorf("the program runs the parts of %v; the modules with %s: true are %v", got, x.what, want)
		}
	}
}
