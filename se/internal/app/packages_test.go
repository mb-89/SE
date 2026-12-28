package app

import (
	"strings"
	"testing"

	"se/internal/state"
	"se/internal/testkit/fivesteps"
)

// byPackage is a process that goes through the packages of its plan, as chapter 7 does.
const byPackage = `package model
_go: {prefix: "W", from: "ch6/plan/", mark: "Stream", own: true, done: {in: "ch7/merge/", mark: "Merge"}, last: "ch7/stuck/#Parked"}
uses: {
	"6.7": #Step & {owns: ["ch6/plan/"]}
	"7.1": #Step & {name: "Design input", inputs: ["6.7"], owns: ["ch7/design/"], holds: [{in: "ch7/design/"
		items: {prefix: "W", mark: "Change", says: "the design input", labels: [{name: "Change", says: "the change"}]}, names: [_go & {one: true}]}]}
	"7.2": #Step & {name: "Build", inputs: ["7.1"], owns: ["ch7/build/"], holds: [{in: "ch7/build/"
		items: {prefix: "W", mark: "Code", says: "the output", labels: [{name: "Code", says: "the code"}, {name: "Checks handed on", says: "the checks for later packages"}]}, names: [_go & {after: {in: "ch7/design/", mark: "Change"}}]}]}
	"7.3": #Step & {name: "Merge", inputs: ["7.2"], owns: ["ch7/merge/"], holds: [{in: "ch7/merge/"
		items: {prefix: "W", mark: "Merge", says: "the merge", labels: [{name: "Merge", says: "the commit", commit: true}, {name: "Handed forward", says: "the findings"}]}, names: [_go & {after: {in: "ch7/build/", mark: "Code"}}]}]}
	"7.4": #Step & {name: "When stuck", inputs: ["7.2", "7.3"], owns: ["ch7/stuck/"], holds: [{in: "ch7/stuck/", sections: [{name: "Parked", says: "the packages"}], skip: ["When nothing is stuck."]}]}
	"7.5": #Step & {inputs: ["7.1", "7.2", "7.3", "7.4"], owns: ["ch7/gate-prep/"]}
}
`

// Chapter 7 goes package by package, and SE needs no state of its own for it: the files say which one is next. One that is stuck waits while the others
// go on, and the chapter does not end without it. A package counts where it has an item of its own: each output here names the other packages too, and
// that answers nothing.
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
		write("ch7/design/"+w+".md", "- "+w+": It reads the lines. Change: a reader for each line of the file, which the others need:\nW1, W2 and W4.\n")
		ends(t, x, "", "7.1", "committed")
	}
	build := func(w string) {
		t.Helper()
		write("ch7/build/"+w+".md", "- "+w+": It reads all lines. Code: src/"+w+".py, and its tests are green.\n  Checks handed on:\n  - W1: an empty file\n  - W2: an empty file\n  - W4: an empty file\n")
		ends(t, x, "", "7.2", "committed")
	}
	merge := func(w string) {
		t.Helper()
		write("ch7/merge/"+w+".md", "- "+w+": It is on main. Merge: not merged yet, it waits. Handed forward: an empty line.\n")
		refuses(t, x, "", "7.3", `"Merge:" names no commit`)
		write("ch7/merge/"+w+".md", "- "+w+": It is on main. Merge: 0123456789ab, with ten tests. Handed forward: an empty line.\n")
		refuses(t, x, "", "7.3", "names the commit 0123456789ab, and Git does not know it here")
		c, err := x.VCS.Head("")
		if err != nil {
			t.Fatal(err)
		}
		at := c.ID
		write("ch7/merge/"+w+".md", "- "+w+": It is on main. Merge: "+at+", with ten tests on the merged result. Handed forward:\n- W1, W2 and W4 get an empty line at the end.\n")
		ends(t, x, "", "7.3", "committed")
	}
	write("ch6/plan/plan.md", "- W1: The reader of the lines. Stream: a.\n- W2: The page for the lines. Stream: a.\n- W3: Backlogged: nobody asks for it. Stream: a.\n- W4: The list of the lines. Stream: b.\n")
	ends(t, x, "", "6.7", "committed")
	next("the plan stands", "7.1", "")
	design("W1")
	next("W1 is designed", "7.2", "")
	build("W1")
	next("W1 is built", "7.3", "")
	merge("W1")
	next("W1 is merged", "7.1", "now: ch7/design/ has no item W2 of ch6/plan/")
	design("W2")
	next("W2 is designed", "7.2", "ch7/build/ has no item W2 of ch6/plan/")
	write("ch7/stuck/s.md", "## Tried\n\nThe reader of W4 has no answer for it.\n\n## Parked\n\nW2 waits: which page do you want to see first?\n")
	ends(t, x, "", "7.4", "committed")
	next("W2 is stuck", "7.1", "ch7/design/ has no item W4 of ch6/plan/")
	design("W4")
	build("W4")
	merge("W4")
	next("only W2 is left", "7.2", "ch7/build/ has no item W2 of ch6/plan/")
	build("W2")
	merge("W2")
	write("ch7/stuck/s.md", "Skipped: When nothing is stuck. Here: the person chose the page.\n")
	ends(t, x, "", "7.4", "committed")
	next("all are merged", "7.5", "")

	write("ch6/plan/plan.md", "- W1: The reader of the lines. Stream: a.\n- W2: Backlogged: the page comes next year. Stream: a.\n- W3: Backlogged: Stream: a. Waits for: W1.\n- W4: The list of the lines. Stream: b.\n")
	ends(t, x, "", "6.7", "committed")
	next("W3 is put away with no reason", "7.1", "now: ch6/plan/ puts W3 into the backlog with no reason")
}
