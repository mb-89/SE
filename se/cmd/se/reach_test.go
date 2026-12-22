package main

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// unlinked are the product packages that no program links, each with what connects it. The list only shrinks: a new
// package reaches a program in the change that adds it.
func unlinked() map[string]string {
	return map[string]string{
		"se/internal/agent/notes":  "no card connects it",
		"se/internal/help":         "the hub answers help/ask with it: mb-89/SE#2785, OP1",
		"se/internal/io/watch":     "the hub watches files with it: no card connects it",
		"se/internal/items":        "the hub runs it: mb-89/SE#2655",
		"se/internal/items/values": "with items: mb-89/SE#2655",
		"se/internal/learn/notes":  "the hub answers note/add with it: mb-89/SE#2785, OP1",
		"se/internal/pages/review": "the pages of the hub: mb-89/SE#2785, OP1",
		"se/internal/pages/save":   "the pages of the hub: mb-89/SE#2785, OP1",
		"se/internal/pages/view":   "the pages of the hub: mb-89/SE#2785, OP1",
		"se/internal/private":      "no card connects it",
		"se/internal/process/vale": "no card connects it",
		"se/internal/templates":    "no card connects it",
		"se/internal/vc/worktree":  "no card connects it: se-flow makes the worktrees",
		"se/process/templates":     "se/internal/templates reads them",
		"se/internal/work/push":    "no card connects it: se-flow pushes the work",
	}
}

// testOnly says whether the package is code that only tests run.
func testOnly(p string) bool {
	return p == "se/tests" || p == "se/internal/msg/kit" || slices.ContainsFunc([]string{"se/tests/", "se/internal/testkit/"},
		func(dir string) bool { return strings.HasPrefix(p, dir) }) ||
		slices.Contains([]string{"se/internal/checks/boundary", "se/internal/checks/designinput", "se/internal/checks/trace"}, p) // the rules on SE's own code and records
}

// A part that no program reaches is not done: its own tests pass, and SE cannot use it.
func TestEachPackageReachesAProgram(t *testing.T) {
	list := func(args ...string) []string {
		c := exec.Command("go", append([]string{"list"}, args...)...)
		c.Dir = "../.."
		out, err := c.Output()
		if err != nil {
			t.Fatalf("go list %s: %v", strings.Join(args, " "), err)
		}
		return strings.Fields(string(out))
	}
	linked, open := list("-deps", "./cmd/...", "./tools/..."), unlinked()
	for _, p := range list("./...") {
		reached := slices.Contains(linked, p)
		if _, listed := open[p]; listed && reached {
			t.Errorf("a program links %s now: take it off the list", p)
		} else if !listed && !reached && !testOnly(p) {
			t.Errorf("no program links %s; connect it to a command, the hub or a page in the same change", p)
		}
		delete(open, p)
	}
	for p := range open {
		t.Errorf("%s is gone: take it off the list", p)
	}
}
