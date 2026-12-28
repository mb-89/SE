package app

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
)

// byPackage is a process that goes through the packages of its plan, as chapter 7 does.
const byPackage = `package model
_go: {prefix: "W", of: "ch6/cards/", done: "ch7/merge/", later: "ch6/plan/#Backlog", order: "ch6/plan/#Streams", last: "ch7/stuck/#Parked"}
uses: {
	"6.4": #Step & {owns: ["ch6/cards/"], holds: [{in: "ch6/cards/", files: {prefix: "W", says: "the package", parts: [{name: "Does", says: "what it does"}]}}]}
	"6.7": #Step & {inputs: ["6.4"], owns: ["ch6/plan/"], holds: [{in: "ch6/plan/", sections: [{name: "Streams", says: "the order"}, {name: "Backlog", says: "what is not done now", none: true}]
		names: [{prefix: "W", from: "ch6/cards/", files: true, below: "Streams", later: "Backlog"}]}]}
	"7.1": #Step & {name: "Design input", inputs: ["6.7"], owns: ["ch7/design/"], holds: [{in: "ch7/design/", files: _go & {says: "the design input", one: true, parts: [{name: "Change", says: "the change"}]}}]}
	"7.2": #Step & {name: "Build", inputs: ["7.1"], owns: ["ch7/build/", "src/"], holds: [{in: "ch7/build/"
		files: _go & {says: "the output", after: "ch7/design/", parts: [{name: "Code", says: "the code"}, {name: "Checks handed on", says: "the checks for later packages", none: true}]}
		lines: [{name: "Test command", says: "the command"}]}, {in: "src/", tests: "pass", command: "ch7/build/"}]}
	"7.3": #Step & {name: "Merge", inputs: ["7.2"], owns: ["ch7/merge/"], holds: [{in: "ch7/merge/"
		files: _go & {says: "the merge", after: "ch7/build/", parts: [{name: "Merge", says: "the commit", commit: true}, {name: "Handed forward", says: "the findings", none: true}]}}]}
	"7.4": #Step & {name: "When stuck", inputs: ["7.2", "7.3"], owns: ["ch7/stuck/"], holds: [{in: "ch7/stuck/", sections: [{name: "Parked", says: "the packages"}], skip: ["When nothing is stuck."]}]}
	"7.5": #Step & {inputs: ["7.1", "7.2", "7.3", "7.4"], owns: ["ch7/gate-prep/"]}
}
`

// Chapter 7 goes package by package, and SE needs no state of its own for it: a package is a file with its number, and the folders say which one is
// next. One that is stuck waits while the others go on, and the chapter does not end without it. Each output here names the other packages too, and
// that answers nothing.
//
// serves: F57.a, F57.e
func TestThePackagesGoOneAfterTheOther(t *testing.T) {
	x, write := gates(t, nil, false)
	write(fivesteps.Path, byPackage)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	x.Programs.(*programs.Fake).Teach("sh -c make test", sio.Result{Stdout: "Ran 2 tests"})
	next := func(when, want, says string) {
		t.Helper()
		st, err := state.ReadStatus(x)
		if err != nil {
			t.Fatal(err)
		}
		if st.Next == nil || st.Next.ID != want {
			t.Fatalf("%s: next is %+v, want %s; missing %v", when, st.Next, want, st.Missing)
		}
		if _, out, _ := run(x, "", want); !strings.Contains(out, says) {
			t.Errorf("%s: se %s: %s", when, want, out)
		}
	}
	design := func(w string) {
		t.Helper()
		write("ch7/design/"+w+".md", "## Change\n\nA reader for each line of the file, which the others need:\nW1: W2 and W4 wait for it.\n- W2: Change: the page\n")
		ends(t, x, "", "7.1", "committed")
	}
	build := func(w string) {
		t.Helper()
		write("src/"+w+".py", "# reads each line of the file, also an empty file\n")
		write("ch7/build/run.md", "Test command: `make test`\n")
		write("ch7/build/"+w+".md", "## Code\n\nIt reads all lines, and its tests are green.\n\n## Checks handed on\n\n- W1: an empty file\n- W2: Code: an empty file\n- W4: an empty file\n")
		ends(t, x, "", "7.2", "committed")
	}
	merge := func(w string) {
		t.Helper()
		const rest = "\n\n## Handed forward\n\nW1, W2 and W4 get an empty line at the end.\n"
		write("ch7/merge/"+w+".md", "## Merge\n\nNot merged yet, it waits."+rest)
		refuses(t, x, "", "7.3", "ch7/merge/"+w+`.md names no commit below "Merge"`)
		write("ch7/merge/"+w+".md", "## Merge\n\n0123456789ab, on 20261228, with a defaced page."+rest)
		refuses(t, x, "", "7.3", "ch7/merge/"+w+".md names no commit that Git knows here (0123456789ab, 20261228, defaced)")
		c, err := x.VCS.Head("")
		if err != nil {
			t.Fatal(err)
		}
		write("ch7/merge/"+w+".md", "## Merge\n\nOn 20261228 with "+c.ID+", and ten tests."+rest)
		ends(t, x, "", "7.3", "committed")
	}
	for _, w := range []string{"W1", "W2", "W3", "W4"} {
		write("ch6/cards/"+w+".md", "## Does\n\nIt reads each line of one file.\n")
	}
	ends(t, x, "", "6.4", "committed")
	write("ch6/plan/plan.md", "## Streams\n\nFirst W1, then W2.\n\n## Order\n\nW4 comes last.\n\n## Backlog\n\n- W3: nobody asks for it.\n")
	refuses(t, x, "", "6.7", `ch6/plan/ does not name W4 of ch6/cards/ below "Streams", and puts it into no backlog below "Backlog"`)
	write("ch6/plan/plan.md", "---\nstate: backlogged\n---\n\n## Streams\n\nFirst W1, then W2, and W4 last.\n\n## Backlog\n\n- W3: nobody asks for it.\n")
	ends(t, x, "", "6.7", "committed")
	next("the plan stands", "7.1", "")
	design("W1")
	next("W1 is designed", "7.2", "")
	build("W1")
	next("W1 is built", "7.3", "")
	merge("W1")
	next("W1 is merged", "7.1", "now: ch7/design/ has no file for the next one, W2.md: the design input; also open: W4")
	design("W2")
	next("W2 is designed", "7.2", "now: ch7/build/ has no file W2.md")
	write("ch7/stuck/s.md", "## Tried\n\nThe reader of W4 has no answer for it.\n\n## Parked\n\nW2 waits: which page do you want to see first?\n")
	ends(t, x, "", "7.4", "committed")
	next("W2 is stuck", "7.1", "now: ch7/design/ has no file for the next one, W4.md")
	design("W4")
	build("W4")
	merge("W4")
	next("only W2 is left", "7.2", "now: ch7/build/ has no file W2.md")
	build("W2")
	merge("W2")
	write("ch7/stuck/s.md", "Skipped: When nothing is stuck. Here: the person chose the page.\n")
	ends(t, x, "", "7.4", "committed")
	next("all are merged", "7.5", "")
}

// The tests of a package stand beside its code, and the step that built it goes on to the next one: the tests of chapter 6 stay done. One that lies
// among them opens their step, is not committed, and SE says where it belongs.
//
// serves: F57.a
func TestTheTestsOfAPackageStandBesideItsCode(t *testing.T) {
	x, write := gates(t, nil, false)
	write(fivesteps.Path, strings.Replace(byPackage, `	"7.1": #Step`, `	"6.8": #Step & {name: "Red", inputs: ["6.7"], owns: ["ch6/red/", "tests/"], holds: [{in: "ch6/red/", lines: [{name: "Test command", says: "the command"}]}, {in: "tests/", tests: "fail", command: "ch6/red/"}]}
	"7.1": #Step`, 1))
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	x.Programs.(*programs.Fake).Teach("sh -c make red", sio.Result{Exit: 1, Stdout: "FAILED tests/whole_test.py::test_all - assert 1 == 2\n1 failed"})
	x.Programs.(*programs.Fake).Teach("sh -c make test", sio.Result{Stdout: "Ran 2 tests"})
	states := func(when, next string, red bool) {
		t.Helper()
		st, err := state.ReadStatus(x)
		if err != nil {
			t.Fatal(err)
		}
		if st.Next == nil || st.Next.ID != next || slices.Contains(st.Done, "6.8") == red {
			t.Fatalf("%s: next is %+v, want %s; done %v, changed %v", when, st.Next, next, st.Done, st.Changed)
		}
	}
	write("ch6/cards/W1.md", "## Does\n\nIt reads each line of one file.\n")
	ends(t, x, "", "6.4", "committed")
	write("ch6/plan/plan.md", "## Streams\n\nFirst W1, which reads the file, and no other comes.\n\n## Backlog\n\nnone\n")
	ends(t, x, "", "6.7", "committed")
	write("ch6/red/red.md", "Test command: `make red`\n")
	write("tests/whole_test.py", "def test_all():\n    assert read() == 2\n")
	ends(t, x, "", "6.8", "committed")
	write("ch7/design/W1.md", "## Change\n\nA reader for each line of the file.\n")
	ends(t, x, "", "7.1", "committed")
	write("src/reader.py", "# reads each line of the file, also an empty file\n")
	write("ch7/build/run.md", "Test command: `make test`\n")
	write("ch7/build/W1.md", "## Code\n\nIt reads all lines, and its tests are green.\n\n## Checks handed on\n\nnone\n")
	const text = "def test_reader():\n    assert lines() == 2\n"
	write("tests/reader_test.py", text)
	_, out, warned := run(x, "", "7.2")
	out += warned
	for _, want := range []string{"committed", "tests/reader_test.py is in the place of step 6.8", "a test of a package stands beside its code, in src/"} {
		if !strings.Contains(out, want) {
			t.Errorf("se 7.2 does not say %q: %s", want, out)
		}
	}
	states("a test of the package lies in tests/", "6.8", true)
	if _, err := x.VCS.Commit("a test, by plain Git", nil, []string{"tests/reader_test.py"}); err != nil {
		t.Fatal(err)
	}
	write("ch7/build/W1.md", "## Code\n\nIt reads all lines, the empty ones too, and its tests are green.\n\n## Checks handed on\n\nnone\n")
	if _, out, warned := run(x, "", "7.2"); !strings.Contains(out+warned, "tests/reader_test.py is in the place of step 6.8") {
		t.Errorf("a test there that Git has already: %s%s", out, warned)
	}
	if err := x.Files.Remove("tests/reader_test.py", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.Commit("it goes", nil, []string{"tests/reader_test.py"}); err != nil {
		t.Fatal(err)
	}
	write("src/reader_test.py", text)
	ends(t, x, "", "7.2", "committed")
	states("it stands beside the code", "7.3", false)
}
