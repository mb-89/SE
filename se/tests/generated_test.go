package tests

import (
	"strings"
	"testing"

	"se/tests/runner"
)

// TestGeneratedCases: the suite loads the cases generated from the stories and the integration tests (AT1.2). The
// memory world runs each pending one red in TestRedRun (AT1.3), so no case runs red twice.
func TestGeneratedCases(t *testing.T) {
	gen := generated(t)
	its := 0
	for _, c := range gen {
		if strings.HasPrefix(c.ID, "IT") {
			its++
		}
	}
	if len(gen) == 0 || its == 0 {
		t.Fatalf("the suite loads %d generated cases, %d of them integration tests; want both", len(gen), its)
	}
}

// setupSteps are the setup steps the worlds know (memory_test.go, real_test.go; README.md, "Setup steps").
var setupSteps = map[string]bool{"repo": true, "se_project": true, "file": true, "commit": true, "sandbox": true,
	"env": true, "chat": true, "transcript": true, "fake": true, "sh": true, "sh_test": true, "go": true,
	"home_file": true, "os": true, "missing": true, "terminal": true, "git_identity": true, "releases": true}

// unknownSteps lists each setup step of the cases that no world knows, as "<case id>: <step>".
func unknownSteps(cases []Case) []string {
	var out []string
	for _, c := range cases {
		for _, st := range c.Setup {
			for k := range st {
				if !setupSteps[k] {
					out = append(out, c.ID+": "+k)
				}
			}
		}
	}
	return out
}

// se: reads cases/*.json cases/i2/*.json

// TestSetupStepNames: a wrong setup step name is an error before the case runs, also in a case with a todo, which
// never runs (AT1.1 finding: ch7/lint.py does not check the setup steps).
func TestSetupStepNames(t *testing.T) {
	planted := []Case{{ID: "X.1", Setup: []map[string]any{{"sandbox": map[string]any{}}, {"sandbx": map[string]any{}}}}}
	if got := unknownSteps(planted); len(got) != 1 || got[0] != "X.1: sandbx" {
		t.Errorf("a planted wrong step: %v; want [X.1: sandbx]", got)
	}
	if got := unknownSteps(load(t, runner.Mode{Wave: -1})); len(got) > 0 {
		t.Errorf("setup steps no world knows: %v", got)
	}
}
