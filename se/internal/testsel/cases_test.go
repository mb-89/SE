package testsel

import (
	"fmt"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
)

// A Go test that runs the cases of a table keeps the result of each: a case that passed counts as passed, one that failed
// as failed, and one that was skipped as not run. A pass that holds for the inputs of the Go test holds for its cases too,
// but not for one that changed since.
// serves: F29.b, F31.b
func TestACaseKeepsItsResult(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	x.Calls = sio.Calls{"E7.seen": SeenCall, "E7.holds": HoldsCall}
	table := func(more string) {
		_ = tree.Seed("tests/cases.yaml", []byte(`[
 {"id": "one", "serves": ["R1"], "status": "ready"},
 {"id": "two/b", "serves": ["R2"], "status": "ready"`+more+`},
 {"id": "three", "serves": ["R3"], "status": "ready"},
 {"id": "four", "serves": ["R4"], "status": "ready"}
]`))
	}
	table("")
	_ = tree.Seed("reqs.md", []byte("- R1: a\n- R2: b\n- R3: c\n- R4: d\n"))
	// TestA and TestB run the same table, and each skips what the other runs
	ran := func(a, b string) {
		var out strings.Builder
		for _, l := range strings.Split(a+"\n"+b, "\n") {
			pkg, rest, _ := strings.Cut(l, " ")
			test, res, _ := strings.Cut(rest, " ")
			fmt.Fprintf(&out, "{\"Action\":%q,\"Package\":%q,\"Test\":%q}\n", res, pkg, test)
		}
		p.TeachProgram("go", func(args []string, _ string) sio.Result {
			if args[0] == "list" {
				return sio.Result{Stdout: goList}
			}
			return sio.Result{Stdout: out.String()}
		})
		x.Clock.(*clock.Fake).Advance(time.Minute)
	}
	ran("m/a TestA/one pass\nm/a TestA/two/b skip\nm/a TestA/three skip\nm/a TestA/four pass\nm/a TestA/other pass\nm/a TestA pass\nm/a TestA2 pass",
		"m/b TestB/one skip\nm/b TestB/two/b pass\nm/b TestB/three skip\nm/b TestB/four pass\nm/b TestB pass")
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 fine, R2 fine, R3 not run, R4 fine" {
		t.Fatalf("after the run: %s", got)
	}
	for _, r := range runs(x.Files)[0].Tests {
		if _, ok := r.Cases["other"]; ok {
			t.Errorf("a sub-test that is no case is kept: %+v", r)
		}
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n")) // b builds from c, a does not
	if got := reqStates(t, x); got != "R1 fine, R2 not run, R3 not run, R4 fine" {
		t.Errorf("after a change of c: %s", got)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n"))
	table(`, "text": "changed"`)
	if got := reqStates(t, x); got != "R1 fine, R2 not run, R3 not run, R4 fine" {
		t.Errorf("after a change of a case: %s", got)
	}
	ran("m/a TestA/one pass\nm/a TestA/four pass\nm/a TestA pass\nm/a TestA2 pass", "m/b TestB/two/b pass\nm/b TestB/four fail\nm/b TestB fail")
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 fine, R2 fine, R3 not run, R4 test failed" {
		t.Errorf("one fail wins: %s", got)
	}
}
