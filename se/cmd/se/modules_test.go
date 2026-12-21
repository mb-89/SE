package main

import (
	"testing"

	"se/internal/resolve"
)

// MOD1.9.2 H2: the resident runs the part of each module whose module.yaml says part: true.
func TestResidentRunsTheModulesParts(t *testing.T) {
	ran := map[string]bool{}
	for _, p := range parts(nil) {
		if ran[p.Name] {
			t.Errorf("two parts are named %s", p.Name)
		}
		ran[p.Name] = true
	}
	for _, m := range resolve.BuiltinTable().Parts {
		if !ran[m] {
			t.Errorf("no part of the module %s runs", m)
		}
	}
}
