package app

import (
	"slices"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testsel"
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
		files: _go & {says: "the output", after: "ch7/design/", parts: [{name: "Code", says: "the code"}, {name: "Checks handed on", says: "the checks for later packages", none: true}, {name: "Test command", says: "the command", short: true}]}}, {in: "src/", tests: "pass", command: "ch7/build/"}]}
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
		write("ch7/build/"+w+".md", "## Code\n\nIt reads all lines, and its tests are green.\n\n## Checks handed on\n\n- W1: an empty file\n- W2: Code: an empty file\n- W4: an empty file\n\n## Test command\n\n`make test`\n")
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
	write("ch7/build/W1.md", "## Code\n\nIt reads all lines, and its tests are green.\n\n## Checks handed on\n\nnone\n\nTest command: `make test`\n")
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
	write("ch7/build/W1.md", "## Code\n\nIt reads all lines, the empty ones too, and its tests are green.\n\n## Checks handed on\n\nnone\n\nTest command: `make test`\n")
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

// withBare is byPackage where a package whose card says none for its files has no code.
func withBare() string {
	return strings.NewReplacer(`parts: [{name: "Does", says: "what it does"}]`, `parts: [{name: "Does", says: "what it does"}, {name: "Files", says: "its files", none: true}]`,
		`after: "ch7/design/", parts: [{name: "Code", says: "the code"}`, `after: "ch7/design/", bare: ["Files"], parts: [{name: "Code", says: "the code", bare: true}`,
		`{name: "Test command", says: "the command", short: true}`, `{name: "Test command", says: "the command", short: true, bare: true}`).Replace(byPackage)
}

// A package with no code, such as a spike, ends with its result, and no test runs. So nothing is known of the tests: the findings of the red ones stay
// open. What the trial wrote is no code of the project: it does not go in with no test asked for it, whoever committed it.
//
// serves: F57.a, F61.i
func TestAPackageWithNoCode(t *testing.T) {
	x, write := gates(t, nil, false)
	bare := withBare()
	write(fivesteps.Path, bare)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	x.Programs.(*programs.Fake).Teach("sh -c make test", sio.Result{Stdout: "Ran 2 tests"})
	card := func(w, files string) {
		write("ch6/cards/"+w+".md", "## Does\n\nIt reads each line of one file.\n\n## Files\n\n"+files+"\n")
	}
	card("W1", "none")
	card("W2", "src/reader.py")
	card("W3", "none")
	ends(t, x, "", "6.4", "committed")
	write("ch6/plan/plan.md", "## Streams\n\nFirst W1, a trial, then W2, and W3 last.\n\n## Backlog\n\nnone\n")
	ends(t, x, "", "6.7", "committed")
	through := func(w, code, command string) {
		t.Helper()
		write("ch7/design/"+w+".md", "## Change\n\nA reader for each line of the file.\n")
		ends(t, x, "", "7.1", "committed")
		write("ch7/build/"+w+".md", "## Code\n\n"+code+"\n\n## Checks handed on\n\nnone\n\nTest command: "+command+"\n")
	}
	merged := func(w string) {
		t.Helper()
		c, err := x.VCS.Head("")
		if err != nil {
			t.Fatal(err)
		}
		write("ch7/merge/"+w+".md", "## Merge\n\n"+c.ID+", with its result.\n\n## Handed forward\n\nnone\n")
		ends(t, x, "", "7.3", "committed")
	}
	red := checks.Finding{Rule: testsel.AffectedRule, Path: "src/reader_test.py", Severity: "error", Cause: "test_reader failed", Remedy: "fix it"}
	if err := checks.ReportFinding(x, red); err != nil {
		t.Fatal(err)
	}
	open := func() bool {
		t.Helper()
		fs, err := checks.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(fs.Findings, func(f api.Finding) bool { return f.Rule == red.Rule && f.Path == red.Path })
	}

	through("W1", "none", "none")
	write("src/trial.py", "print(1)\n")
	refuses(t, x, "", "7.2", "nothing committed: src/trial.py is there, and each package built so far says none for its files")
	if _, err := x.VCS.Commit("by plain Git", nil, []string{"src/trial.py"}); err != nil {
		t.Fatal(err)
	}
	refuses(t, x, "", "7.2", "src/trial.py is there")
	if err := x.Files.Remove("src/trial.py", ""); err != nil {
		t.Fatal(err)
	}
	ends(t, x, "", "7.2", "committed")
	if !open() {
		t.Error("no test ran, and the finding of a red test is closed")
	}
	got, err := testsel.HoldsCall(x, []byte(`{"tests": ["src/reader_test.py::test_reader"]}`))
	if err != nil || got.(map[string]string)["src/reader_test.py::test_reader"] != "" {
		t.Errorf("no test ran, and one holds: %v, %v", got, err)
	}
	merged("W1")

	through("W2", "It reads all lines, and its tests are green.", "`make test`")
	write("src/reader.py", "# reads each line of the file, also an empty file\n")
	ends(t, x, "", "7.2", "committed")
	if open() {
		t.Error("the tests ran and passed, and the finding is still open")
	}
	merged("W2")

	through("W3", "none", "`make test`")
	write("src/other.py", "# a trial that stayed\n")
	if code, out, warned := run(x, "", "7.2"); code != 0 || !strings.Contains(out, "committed") || !strings.Contains(warned, "src/other.py goes in with W3, whose card says none for its files") {
		t.Errorf("a trial beside a package with code: %d %q %q", code, out, warned)
	}
}

// Each package that is built has tests of its own, and the end of the build runs those of every one: no package answers for another, whatever stands in the
// file of the first one. A refusal names the file with the command.
//
// serves: F57.a, F61.i
func TestTheBuildRunsTheTestsOfEachPackage(t *testing.T) {
	for _, trial := range []bool{false, true} { // the first package has code, or is a trial with none
		x, write := gates(t, nil, false)
		write(fivesteps.Path, withBare())
		if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
			t.Fatal(err)
		}
		p := x.Programs.(*programs.Fake)
		p.Teach("sh -c make one", sio.Result{Stdout: "Ran 1 test"})
		p.Teach("sh -c make two", sio.Result{Exit: 1, Stdout: "FAILED src/two_test.py::test_two\n1 failed"})
		first, code, command := "src/one.py", "It reads all lines, and its tests are green.", "`make one`"
		if trial {
			first, code, command = "none", "none", "none"
		}
		write("ch6/cards/W1.md", "## Does\n\nIt reads each line of one file.\n\n## Files\n\n"+first+"\n")
		write("ch6/cards/W2.md", "## Does\n\nIt prints each line of one file.\n\n## Files\n\nsrc/two.py\n")
		ends(t, x, "", "6.4", "committed")
		write("ch6/plan/plan.md", "## Streams\n\nFirst W1, which reads, then W2.\n\n## Backlog\n\nnone\n")
		ends(t, x, "", "6.7", "committed")
		design := func(w string) {
			t.Helper()
			write("ch7/design/"+w+".md", "## Change\n\nIt works on each line of the file.\n")
			ends(t, x, "", "7.1", "committed")
		}
		build := func(w, code, command string) {
			write("ch7/build/"+w+".md", "## Code\n\n"+code+"\n\n## Checks handed on\n\nnone\n\nTest command: "+command+"\n")
		}
		design("W1")
		if !trial {
			write("src/one.py", "# reads each line of the file\n")
		}
		build("W1", code, command)
		ends(t, x, "", "7.2", "committed")
		c, err := x.VCS.Head("")
		if err != nil {
			t.Fatal(err)
		}
		write("ch7/merge/W1.md", "## Merge\n\n"+c.ID+", with its result.\n\n## Handed forward\n\nnone\n")
		ends(t, x, "", "7.3", "committed")

		design("W2")
		write("src/two.py", "# prints each line of the file\n")
		build("W2", "It prints all lines, and its tests are green.", "`make two`")
		refuses(t, x, "", "7.2", "the tests of ch7/build/W2.md fail: make two")
		build("W2", "It prints all lines, and its tests are green.", "none")
		refuses(t, x, "", "7.2", "ch7/build/W2.md")
		build("W2", "It prints all lines, and its tests are green.", "`make two`")
		p.Teach("sh -c make two", sio.Result{Stdout: "Ran 2 tests"})
		if !trial { // the tests of the first one run again too
			p.Teach("sh -c make one", sio.Result{Exit: 1, Stdout: "1 failed"})
			refuses(t, x, "", "7.2", "the tests of ch7/build/W1.md fail: make one")
			p.Teach("sh -c make one", sio.Result{Stdout: "Ran 1 test"})
		}
		ends(t, x, "", "7.2", "committed")
		if c, err = x.VCS.Head(""); err != nil || !strings.Contains(c.Trailers.Get("SE-Tests"), "make two") {
			t.Errorf("the commit does not name the tests that ran: %v, %v", c.Trailers, err)
		}
		if got, want := testsel.Command(x), map[bool]string{false: "(make one) && (make two)", true: "make two"}[trial]; got != want { // a push runs them all too
			t.Errorf("a push runs %q, want %q", got, want)
		}
	}
}

// A package counts as merged when main has the commit that its text names: main here, or as it was fetched last. A commit that stands on the branch of
// the package alone is none. Where nobody can tell what main is, the step ends, and SE says that it did not look.
//
// serves: F57.a
func TestAMergeIsACommitOfMain(t *testing.T) {
	x, write := gates(t, nil, false)
	g := x.VCS.(*vcs.Fake)
	write(fivesteps.Path, byPackage)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	if err := x.VCS.CheckoutNew("w1"); err != nil {
		t.Fatal(err)
	}
	x.Programs.(*programs.Fake).Teach("sh -c make test", sio.Result{Stdout: "Ran 2 tests"})
	write("ch6/cards/W1.md", "## Does\n\nIt reads each line of one file.\n")
	ends(t, x, "", "6.4", "committed")
	write("ch6/plan/plan.md", "## Streams\n\nFirst W1, which reads the file, and no other comes.\n\n## Backlog\n\nnone\n")
	ends(t, x, "", "6.7", "committed")
	write("ch7/design/W1.md", "## Change\n\nA reader for each line of the file.\n")
	ends(t, x, "", "7.1", "committed")
	write("src/reader.py", "# reads each line of the file\n")
	write("ch7/build/W1.md", "## Code\n\nIt reads all lines, and its tests are green.\n\n## Checks handed on\n\nnone\n\nTest command: `make test`\n")
	ends(t, x, "", "7.2", "committed")
	c, err := x.VCS.Head("")
	if err != nil {
		t.Fatal(err)
	}
	main, _, err := g.DefaultBranch()
	if at, berr := g.Branch(); err != nil || berr != nil || at == main {
		t.Fatalf("on %s, and main is %s: %v %v", at, main, err, berr)
	}
	write("ch7/merge/W1.md", "## Merge\n\n"+c.ID+", with ten tests.\n\n## Handed forward\n\nnone\n")
	refuses(t, x, "", "7.3", "ch7/merge/W1.md names no commit that "+main+" has ("+c.ID[:7])
	if err := g.AddRemote("origin", "/nowhere"); err != nil { // main may be further there, and nobody can look
		t.Fatal(err)
	}
	if code, out, errs := run(x, "", "7.3"); code != 0 || !strings.Contains(out, "committed") || !strings.Contains(errs, "SE cannot tell whether main has the commit that ch7/merge/W1.md names") {
		t.Errorf("a remote that does not answer: %d %q %q", code, out, errs)
	}
	far := g.InitBare("/nowhere") // it answers now, and somebody merged there
	if err := g.Push("origin", c.ID+":refs/heads/"+main); err != nil || far.Refs[main] != c.ID {
		t.Fatal(err)
	}
	write("ch7/merge/W1.md", "## Merge\n\n"+c.ID+", with ten tests that passed.\n\n## Handed forward\n\nnone\n")
	if code, out, errs := run(x, "", "7.3"); code != 0 || !strings.Contains(out, "committed") || strings.Contains(errs, "cannot tell") {
		t.Errorf("main of the remote has it: %d %q %q", code, out, errs)
	}
}
