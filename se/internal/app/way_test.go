package app

import (
	"strings"
	"testing"

	"se/internal/testkit/fivesteps"
)

// twoSteps is a process whose second step says how it is done.
const twoSteps = `package model
uses: {
	a: #Step & {name: "Look", owns: ["a/"], holds: [{in: "a/", sections: [{name: "Seen", says: "what you saw"}]}]}
	b: #Step & {name: "Think", inputs: ["a"], owns: ["b/"], holds: [{in: "b/", sections: [{name: "Thought", says: "what you think"}]}]
		model: {suppliers: ["step a"], inputs: ["what you saw"], process: ["1. Read it.", "2. Sleep on it."], outputs: ["a thought"],
			customers: ["you"], enablers: ["a bed"], why: ["Haste misleads."]}
	}
}
`

// A step that was done, and whose input alone changed, is not asked for anew: the answer says to read its output again, and
// gives both ways on. A name that nothing has is told at the end of the step, and stops nothing.
func TestAStepWhoseInputChanged(t *testing.T) {
	const process = `package model
uses: {
	a: #Step & {name: "Look", owns: ["a/"], holds: [{in: "a/", items: {prefix: "V", says: "a value"}}]}
	b: #Step & {name: "Think", inputs: ["a"], owns: ["b/"], holds: [{in: "b/", names: [{prefix: "V", from: "a/"}]}]}
}
`
	x, tree := worldWith(t, true, false)
	_ = tree.Seed(fivesteps.Path, []byte(process))
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	end := func(step, text string) (string, string) {
		t.Helper()
		_ = tree.Seed(step+"/x.md", []byte(text))
		code, out, errs := run(x, "", step)
		if code != 0 {
			t.Fatalf("se %s: %d %q %q", step, code, out, errs)
		}
		return out, errs
	}
	if out, _ := end("a", "- V1: It is fast enough.\n"); !strings.Contains(out, "next: b Think: write b/, then se b") {
		t.Errorf("b was never done: %q", out)
	}
	if _, errs := end("b", "It answers V1, and V9 as well.\n"); !strings.Contains(errs, "b/ names V9, and a/ has V1") {
		t.Errorf("a name that nothing has: %q", errs)
	}
	if out, _ := end("a", "- V1: It is fast enough for you.\n"); !strings.Contains(out, `next: b Think: what it rests on changed, so read b/ again. Does it still hold? Then se step done b --reason "<why>"; else change it, then se b`) {
		t.Errorf("only the input of b changed: %q", out)
	}
}

// A story has a number before its name, so that others can cite it. One with none ends the step all the same, and SE says how it
// is done.
func TestAStoryWithNoNumberIsNoFault(t *testing.T) {
	x, tree := worldWith(t, true, false)
	_ = tree.Seed(fivesteps.Path, []byte(`package model
uses: a: #Step & {name: "Stories", owns: ["a/"], holds: [{in: "a/", named: {says: "one story", number: "Story", labels: [{name: "Want", says: "one want"}]}}]}
`))
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	const want = "\n\nWant: As an owner, I want a dry boat.\n"
	_ = tree.Seed("a/x.md", []byte("# The rain"+want))
	if code, out, errs := run(x, "", "a"); code != 0 || !strings.Contains(errs, `no number: "The rain" of a/`) || !strings.Contains(errs, "write the number before the name") {
		t.Errorf("no number: %d %q %q", code, out, errs)
	}
	_ = tree.Seed("a/x.md", []byte("# Story 7: the rain"+want))
	if code, out, errs := run(x, "", "a"); code != 0 || strings.Contains(errs, "no number") {
		t.Errorf("Story 7: %d %q %q", code, out, errs)
	}
}

// An agent that goes through several steps in one turn gets the way of each: the answer that ends a step names the next
// one with its output and its command, and says how it is done. A person at the terminal gets no such page unasked, and
// se <step>, also with -h, gives it to both.
func TestAnAgentGetsTheWayOfEachStep(t *testing.T) {
	const do, how, last = "b Think: write b/, then se b", "How b is done:", "why: Haste misleads."
	for _, by := range []string{"agent", "person"} {
		x, tree := worldWith(t, true, false)
		_ = tree.Seed(fivesteps.Path, []byte(twoSteps))
		if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
			t.Fatal(err)
		}
		if by == "agent" {
			x.Env["SE_CHAT"] = "c1"
		}
		if code, out, errs := run(x, "", "a"); code != 0 || strings.Contains(out, "How a") {
			t.Errorf("%s, a step that says no way: %d %q %q", by, code, out, errs)
		}
		_ = tree.Seed("a/look.md", []byte("# Look\n\n## Seen\n\nA door that stands open.\n"))
		code, out, errs := run(x, "", "a")
		if code != 0 || !strings.Contains(out, "next: "+do) || !strings.Contains(out, `b/ must have a heading "Thought"`) {
			t.Errorf("%s, the end of a: %d %q %q", by, code, out, errs)
		}
		if strings.Contains(out, how) != (by == "agent") || strings.Contains(out, last) != (by == "agent") {
			t.Errorf("%s, the way of b with the end of a: %q", by, out)
		}
		for _, args := range [][]string{{"b"}, {"b", "-h"}} {
			if code, out, errs := run(x, "", args...); code != 0 || !strings.Contains(out, how) || !strings.Contains(out, "process: 1. Read it.; 2. Sleep on it.") ||
				!strings.Contains(out, `b/ must have a heading "Thought"`) {
				t.Errorf("%s, se %v: %d %q %q", by, args, code, out, errs)
			}
		}
		if code, out, errs := run(x, "", "explain"); code != 0 || !strings.Contains(out, "the way of b") {
			t.Errorf("%s, se explain: %d %q %q", by, code, out, errs)
		}
		if code, out, errs := run(x, "", "explain", "a"); code != 0 || !strings.Contains(out, "nothing for a") {
			t.Errorf("%s, se explain a: %d %q %q", by, code, out, errs)
		}
		if code, _, errs := run(x, "", "explain", "z"); code != 2 || !strings.Contains(errs, "no step z") {
			t.Errorf("%s, se explain z: %d %q", by, code, errs)
		}
	}
}
