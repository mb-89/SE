package app

import (
	"strings"
	"testing"

	"se/internal/state"
	"se/internal/testkit/fivesteps"
)

// byPackage is a process that goes through the packages of its plan, as chapter 7 does.
const byPackage = `package model
_stuck: {done: "ch7/merge/", last: "ch7/stuck/"}
uses: {
	"6.7": #Step & {owns: ["ch6/plan/"]}
	"7.1": #Step & {name: "Design input", inputs: ["6.7"], owns: ["ch7/design/"], holds: [{in: "ch7/design/"
		items: {prefix: "W", says: "the design input", labels: [{name: "Change", says: "the change"}]}, names: [_stuck & {prefix: "W", from: "ch6/plan/", one: true}]}]}
	"7.2": #Step & {name: "Build", inputs: ["7.1"], owns: ["ch7/build/"], holds: [{in: "ch7/build/", names: [_stuck & {prefix: "W", from: "ch7/design/"}]}]}
	"7.3": #Step & {name: "Merge", inputs: ["7.2"], owns: ["ch7/merge/"], holds: [{in: "ch7/merge/", names: [_stuck & {prefix: "W", from: "ch7/build/"}]}]}
	"7.4": #Step & {name: "When stuck", inputs: ["7.2", "7.3"], owns: ["ch7/stuck/"], holds: [{in: "ch7/stuck/", sections: [{name: "Parked", says: "the packages"}], skip: ["When nothing is stuck."]}]}
	"7.5": #Step & {inputs: ["7.1", "7.2", "7.3", "7.4"], owns: ["ch7/gate-prep/"]}
}
`

// Chapter 7 goes package by package, and SE needs no state of its own for it: the files say which one is next. One that is stuck waits while the others
// go on, and the chapter does not end without it.
//
// serves: F57.a, F57.e
func TestThePackagesGoOneAfterTheOther(t *testing.T) {
	x, write := gates(t, nil, false)
	write(fivesteps.Path, byPackage)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	next := func(when, want, says string) {
		t.Helper()
		st, err := state.ReadStatus(x)
		if err != nil {
			t.Fatal(err)
		}
		if st.Next == nil || st.Next.ID != want {
			t.Fatalf("%s: next is %+v, want %s; missing %v", when, st.Next, want, st.Missing)
		}
		if _, out, _ := run(x, "", want); says != "" && !strings.Contains(out, says) {
			t.Errorf("%s: se %s: %s", when, want, out)
		}
	}
	design := func(w string) {
		t.Helper()
		write("ch7/design/"+w+".md", "- "+w+": It reads the lines. Change: a reader for each line of the file.\n")
		ends(t, x, "", "7.1", "committed")
	}
	build := func(w string) {
		t.Helper()
		write("ch7/build/"+w+".md", w+" reads all lines, and its tests are green.\n")
		ends(t, x, "", "7.2", "committed")
	}
	merge := func(w string) {
		t.Helper()
		write("ch7/merge/"+w+".md", w+" is merged with the commit abc1234.\n")
		ends(t, x, "", "7.3", "committed")
	}
	write("ch6/plan/plan.md", "- W1: The reader of the lines.\n- W2: The page for the lines.\n- W3: Backlogged: nobody asks for it.\n- W4: The list of the lines.\n")
	ends(t, x, "", "6.7", "committed")
	next("the plan stands", "7.1", "")
	design("W1")
	next("W1 is designed", "7.2", "")
	build("W1")
	next("W1 is built", "7.3", "")
	merge("W1")
	next("W1 is merged", "7.1", "now: ch7/design/ does not name W2 of ch6/plan/")
	design("W2")
	next("W2 is designed", "7.2", "does not name W2 of ch7/design/")
	write("ch7/stuck/s.md", "## Parked\n\nW2 waits: which page do you want to see first?\n")
	ends(t, x, "", "7.4", "committed")
	next("W2 is stuck", "7.1", "does not name W4 of ch6/plan/")
	design("W4")
	build("W4")
	merge("W4")
	next("only W2 is left", "7.2", "does not name W2 of ch7/design/")
	build("W2")
	merge("W2")
	write("ch7/stuck/s.md", "Skipped: When nothing is stuck. Here: the person chose the page.\n")
	ends(t, x, "", "7.4", "committed")
	next("all are merged", "7.5", "")
}
