package app

import (
	"slices"
	"strings"
	"testing"

	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
)

// byPackage is a process whose steps 7.1 to 7.3 are done once for each package of the plan.
const byPackage = `package model
_e: {prefix: "W", plan: "ch6/plan.md", cards: "ch6/cards.md", stuck: "ch7/<W>/stuck.md"}
uses: {
	"6.7": #Step & {owns: ["ch6/plan.md", "ch6/cards.md"]}
	"7.1": #Step & {name: "Design input", inputs: ["6.7"], owns: ["ch7/<W>/design-input.md"], each: _e & {needs: "Waits for", after: "7.3", finds: "ch7/<W>/merge.md"}
		holds: [{in: "ch7/<W>/design-input.md", sections: [{name: "Change", says: "the change"}], person: ["the design input"]}]}
	"7.2": #Step & {name: "Build", inputs: ["7.1"], owns: ["ch7/<W>/output.md", "<files>"], each: _e & {blessed: true}}
	"7.3": #Step & {name: "Output and merge", inputs: ["7.2"], owns: ["ch7/<W>/merge.md"], each: _e}
	"7.4": #Step & {name: "When stuck", inputs: ["7.3"], owns: ["ch7/<W>/stuck.md"], each: _e & {parks: true}}
	"7.5": #Step & {inputs: ["7.1", "7.2", "7.3", "7.4"], owns: ["ch7/gate-prep/"]}
}
`

// Chapter 7 goes package by package: each has its own steps and its own state. The design front goes on while an input waits for the person, and
// nothing is built before their word. What a package finds goes into the design input of a later one, which is then out of date.
//
// serves: F57.a, F57.e, F56.b
func TestThePackagesGoOneAfterTheOther(t *testing.T) {
	x, write := gates(t, nil, false)
	write(fivesteps.Path, byPackage)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	p := x.Programs.(*programs.Fake)
	p.Headless = true
	x.Harness = harness.NewFake(nil)
	at := func(when, next string, ready ...string) state.Status {
		t.Helper()
		st, err := state.ReadStatus(x)
		if err != nil {
			t.Fatal(err)
		}
		if st.Next == nil || st.Next.ID != next || !slices.Equal(st.Ready, ready) {
			t.Fatalf("%s: next %+v, ready %v, waits %v; want %s, %v", when, st.Next, st.Ready, st.Waits, next, ready)
		}
		return st
	}
	at("no plan", "6.7")
	write("ch6/cards.md", "- W1: The reader. Kind: package. Trivial: no. Files: `src/read.py`.\n- W2: The probe. Kind: spike. Trivial: no. Files: src/probe.py\n- W3: The page. Kind: package. Trivial: no. Files: src/page.py\n- W4: Backlogged: no time.\n")
	write("ch6/plan.md", "- W1: Stream: a. Waits for: nothing.\n- W2: Stream: b. Waits for: nothing.\n- W3: Stream: a. Waits for: W1.\n- W4: Stream: a. Waits for: nothing.\n")
	ends(t, x, "", "6.7", "committed")
	at("the plan stands", "7.1.W1", "7.1.W2")
	write("ch7/W1/design-input.md", "## Change\n\nThe reader takes each line.\n")
	ends(t, x, "", "7.1.W1", "the person decides here")
	at("the input of W1 waits for the word", "7.1.W2")
	write("ch7/W1/output.md", "It reads all lines.\n")
	refuses(t, x, "", "7.2.W1", "waits for 7.1.W1")
	write("ch7/W2/design-input.md", "## Change\n\nThe probe asks the rig once.\n")
	refuses(t, x, "", "7.1.W2", "Blessed by")
	write("ch7/W2/design-input.md", "## Change\n\nThe probe asks the rig once.\n\nBlessed by: a second agent\n")
	ends(t, x, "", "7.1.W2", "committed") // a spike: an agent blesses its input
	at("the spike is ready", "7.2.W2")
	p.Headless = false
	ends(t, x, "y\n", "7.1.W1", "7.1.W1 is blessed by")
	at("W1 is ready", "7.2.W1", "7.2.W2")
	write("src/read.py", "print(1)\n")
	ends(t, x, "", "7.2.W1", "committed")
	write("ch7/W1/merge.md", "It is on main.\n")
	ends(t, x, "", "7.3.W1", "committed")
	at("W1 is merged", "7.2.W2", "7.1.W3")
	write("ch7/W3/design-input.md", "## Change\n\nThe page shows each line.\n")
	ends(t, x, "y\n", "7.1.W3", "7.1.W3 is blessed by")
	write("ch7/W2/output.md", "The rig answers in a second.\n")
	write("src/probe.py", "print(2)\n")
	ends(t, x, "", "7.2.W2", "committed")
	if st := at("before the find", "7.3.W2", "7.2.W3"); !st.Is("7.1.W3", "green") {
		t.Errorf("7.1.W3: %+v", st)
	}
	write("ch7/W2/merge.md", "It is on main.\n\n- for W3: the rig answers with two lines\n")
	ends(t, x, "", "7.3.W2", "committed")
	if st := at("a find for W3", "7.1.W3"); st.Is("7.1.W3", "green") || !st.Is("7.1.W1", "green") {
		t.Errorf("the find reached the wrong package: %+v", st.OutOfDate)
	}
	if _, out, _ := run(x, "", "7.1.W3"); !strings.Contains(out, "the rig answers with two lines (ch7/W2/merge.md)") {
		t.Errorf("se 7.1.W3 does not show what was handed on: %q", out)
	}
}

// A package that is stuck is parked with what waits for it, and the work goes on with the next one. With an answer it is back.
//
// serves: F56.a
func TestAStuckPackageIsParked(t *testing.T) {
	x, write := gates(t, nil, false)
	write(fivesteps.Path, byPackage)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	write("ch6/cards.md", "- W1: The reader. Trivial: yes.\n- W2: The page. Trivial: yes.\n- W3: The bell. Trivial: yes.\n")
	write("ch6/plan.md", "- W1: Waits for: nothing.\n- W2: Waits for: W1.\n- W3: Waits for: nothing.\n")
	ends(t, x, "", "6.7", "committed")
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	if ids, err := state.Trivial(x, model, model[0]); err != nil || !slices.Equal(ids, []string{"W1", "W2", "W3"}) {
		t.Errorf("the trivial packages of the plan: %v %v", ids, err)
	}
	write("ch7/W1/stuck.md", "The rig does not answer as assumed.\n")
	ends(t, x, "", "7.4.W1", "committed")
	done := func(w string) {
		write("ch7/"+w+"/design-input.md", "## Change\n\nIt does the thing for "+w+" well.\n")
		ends(t, x, "", "7.1."+w, "committed")
		write("ch7/"+w+"/output.md", "It works for "+w+" now.\n")
		ends(t, x, "", "7.2."+w, "committed")
		write("ch7/"+w+"/merge.md", "It is on main for "+w+".\n")
		ends(t, x, "", "7.3."+w, "committed")
	}
	done("W3") // trivial: the word on the plan covers it
	st, err := state.ReadStatus(x)
	if err != nil || st.Next == nil || st.Next.ID != "7.5" || !strings.Contains(st.Parked["7.1.W1"], "no answer yet") {
		t.Fatalf("the rest is done: %+v %v, parked %v, waits %v", st.Next, err, st.Parked, st.Waits)
	}
	refuses(t, x, "", "7.1.W1", "parked: ch7/W1/stuck.md has no answer yet")
	write("ch7/W1/stuck.md", "The rig does not answer as assumed.\n\n## Answer\n\nTake the other rig instead.\n")
	ends(t, x, "", "7.4.W1", "committed")
	done("W1")
	done("W2")
	if st, err = state.ReadStatus(x); err != nil || st.Next == nil || st.Next.ID != "7.5" || len(st.Parked) > 0 {
		t.Errorf("all is done: %+v %v, parked %v", st.Next, err, st.Parked)
	}
}
