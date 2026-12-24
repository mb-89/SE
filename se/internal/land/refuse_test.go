package land

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/checks/store"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/testsel"
	"se/internal/testsel/part"
)

// What a person loses when a push or a release goes on where it must stop. se test --mutate found that no test saw
// these stops: the code could leave each one out.

// Each push to dev carries the next number in its trailer: the retro counts the pushes by it. A trailer that is no
// number does not count.
func TestPushDevNumbersEachPush(t *testing.T) {
	x, tree, g := world(t)
	for want := 1; want <= 3; want++ {
		_ = tree.Seed("notes/a.md", []byte("A note "+strconv.Itoa(want)+".\n"))
		if _, err := g.Commit("work", sio.Trailers{{Key: "SE-Push-Dev", Value: "many"}}, []string{"notes/a.md"}); err != nil {
			t.Fatal(err)
		}
		if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
			t.Fatalf("push %d: %+v", want, a)
		}
		log, _ := g.Log("main")
		if got := log[0].Trailers.Get("SE-Push-Dev"); got != strconv.Itoa(want) {
			t.Errorf("push %d has the number %q", want, got)
		}
	}
}

// refusedDev runs a push to dev that must be refused with the cause, and leave the dev branch and the branch of the call.
func refusedDev(t *testing.T, x sio.IO, cause, remedy string) {
	t.Helper()
	before, _ := x.VCS.Log("main")
	on, _ := x.VCS.Branch()
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, cause) || !strings.Contains(a.Note.Remedy, remedy) {
		t.Errorf("got %+v; want the refusal %q with %q", a, cause, remedy)
	}
	if after, _ := x.VCS.Log("main"); after[0].ID != before[0].ID {
		t.Error("main moved")
	}
	if now, _ := x.VCS.Branch(); now != on {
		t.Errorf("on %s after the refusal, not on %s", now, on)
	}
}

// A push from the dev branch itself, or with no new commit, has nothing to push: it says so and makes no empty merge.
func TestPushDevWithNothingToPush(t *testing.T) {
	x, _, g := world(t)
	_ = g.Checkout("main")
	refusedDev(t, x, "on main: no work branch to push", "on the work branch")
	if err := g.CheckoutNew("idle"); err != nil {
		t.Fatal(err)
	}
	refusedDev(t, x, "nothing to push: idle has no commit that main lacks", "commit the work on idle")
}

// Two sides that changed one file: the push names the file, merges nothing and gives the work branch back.
func TestPushDevConflict(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	_ = tree.Seed("notes/a.md", []byte("Another note.\n"))
	if _, err := g.Commit("a note on main", nil, []string{"notes/a.md"}); err != nil {
		t.Fatal(err)
	}
	_ = g.Checkout("work")
	refusedDev(t, x, "merge conflict with main in notes/a.md", "merge main into work")
	if b, _ := tree.Read("notes/a.md"); string(b) != "A note.\n" {
		t.Errorf("notes/a.md is %q; want the text of the work branch", b)
	}
}

// pyWorld is world with a Python test on the work branch; pytest answers result ("PASSED" or "FAILED") for it.
func pyWorld(t *testing.T, x sio.IO, commit func(p, s string), result *string) sio.IO {
	t.Helper()
	p := programs.NewFake()
	p.TeachProgram("pytest", func([]string, string) sio.Result {
		if *result == "STOPPED" {
			return sio.Result{Exit: 4, Stderr: "ImportError while loading conftest\n"}
		}
		exit := map[bool]int{true: 1}[*result == "FAILED"]
		return sio.Result{Exit: exit, Stdout: *result + " test_a.py::test_a - assert 1 == 2\n1 test in 0.03s\n"}
	})
	x.Programs, x.Clock = p, clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	commit("modules.yaml", "format: modules/1\nmodule:\n  - {name: app, folder: app}\n")
	commit("test_a.py", "# traces: app\ndef test_a(): pass\n")
	return x
}

// A test that fails on the merged tree stops the push to dev and is named; once it passes, the same push goes through.
// serves: C13
func TestPushDevStopsAtAFailedTest(t *testing.T) {
	x, tree, g := world(t)
	result := "STOPPED" // no test ran: nobody knows whether they pass
	x = pyWorld(t, x, func(p, s string) {
		_ = tree.Seed(p, []byte(s))
		if _, err := g.Commit(p, nil, []string{p}); err != nil {
			t.Fatal(err)
		}
	}, &result)
	refusedDev(t, x, "python tests not run: pytest stopped with exit 4: ImportError while loading conftest (on the merged tree)",
		"make se test run them, or name the command that runs them")
	result = "FAILED"
	refusedDev(t, x, "1 of 1 selected tests fail on the merged tree (test_a.py::test_a)", "make the tests pass")
	result = "PASSED"
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.Contains(a.Result, "1 of 1 selected tests pass") {
		t.Errorf("with the test repaired: %+v", a)
	}
	_ = tree.Seed("test_a.py", []byte("# traces: app\ndef test_a(): assert True\n"))
	if _, err := g.Commit("more", nil, []string{"test_a.py"}); err != nil {
		t.Fatal(err)
	}
	x.Programs.(*programs.Fake).Missing("pytest") // a machine without the tool pushes, and says it
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "the tests did not run: pytest is not installed") {
		t.Errorf("with no pytest: %+v", a)
	}
}

// A package that go stopped at its time limit stops the push too: no test failed, and nobody knows whether they pass.
func TestPushDevStopsAtAPackageOverItsTime(t *testing.T) {
	x, tree, g := world(t)
	for p, s := range map[string]string{"go.mod": "module m\n\ngo 1.24\n", "a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n"} {
		_ = tree.Seed(p, []byte(s))
	}
	if _, err := g.CommitAll("a test", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if !slices.Contains(args, "test") {
			return sio.Result{Stdout: `{"ImportPath": "m/a", "Dir": "a", "TestGoFiles": ["a_test.go"]}` + "\n"}
		}
		return sio.Result{Exit: 1, Stdout: `{"Action":"output","Package":"m/a","Test":"TestA","Output":"panic: test timed out after 10m0s\n"}
{"Action":"fail","Package":"m/a"}
`}
	})
	x.Programs, x.Clock = p, clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	refusedDev(t, x, "the package a was stopped after 10m; 1 test had not finished: TestA (on the merged tree)", "run them again when the machine is less busy")
}

// A test that a change reached and that has no pass since stops the push to dev (chk-003, F26.b). A test that gave two
// results on the same files is a note: it stops nothing (chk-004, F26.c).
func TestPushDevStopsAtATestWithNoPass(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("a/a_test.go", []byte("package a\n"))
	if _, err := g.Commit("a test", nil, []string{"a/a_test.go"}); err != nil {
		t.Fatal(err)
	}
	x.Programs.(*programs.Fake).Missing("go")
	x.Clock = clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	of := func(rule, severity, cause string) api.Finding {
		return api.Finding{Rule: rule, Path: "a/a_test.go", Line: 1, Severity: severity, Cause: cause, Remedy: "se test"}
	}
	given(t, x, of(testsel.FlakyRule, "info", "TestA gave a pass and a fail on the same inputs"),
		of(testsel.AffectedRule, "error", "TestA has no pass since a change it builds from"))
	refusedDev(t, x, "error chk-003 in a/a_test.go:1: TestA has no pass since a change it builds from", "se test")
	given(t, x, api.Closed(testsel.AffectedRule, "a/a_test.go"))
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Errorf("with the note alone: %+v", a)
	}
}

// The push runs the tests itself, so a test that passes in this very push does not stop it, whatever was open of it
// before: an agent edits a test, commits and pushes, with no se test between. The findings are closed after the push.
func TestATestThatPassesInThePushDoesNotStopIt(t *testing.T) {
	waits := []api.Finding{
		{Rule: testsel.AffectedRule, Path: "test_a.py", Line: 2, Severity: "error", Cause: "test_a has no pass since a change it builds from", Remedy: "se test"},
		{Rule: testsel.TestRule, Path: "test_a.py", Line: 2, Severity: "error", Cause: "test_a failed", Remedy: "fix it, then se test"},
		{Rule: testsel.FlakyRule, Path: "test_a.py", Line: 2, Severity: "info", Cause: "test_a gave a pass and a fail on the same inputs", Remedy: "find why"},
	}
	start := func(t *testing.T, result string) (sio.IO, *vcs.Fake) {
		x, tree, g := world(t)
		x = pyWorld(t, x, func(p, s string) {
			_ = tree.Seed(p, []byte(s))
			if _, err := g.Commit(p, nil, []string{p}); err != nil {
				t.Fatal(err)
			}
		}, &result)
		given(t, x, waits...)
		return x, g
	}
	open := func(t *testing.T, x sio.IO) int {
		o, err := store.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		return len(slices.DeleteFunc(o.Findings, func(f api.Finding) bool { return f.Path != "test_a.py" }))
	}
	t.Run("it passes", func(t *testing.T) {
		x, _ := start(t, "PASSED")
		if a := Push(x, schema(), "", verify); a.Kind != cli.Done || open(t, x) != 0 {
			t.Errorf("%+v, %d open; want the push done and nothing open", a, open(t, x))
		}
	})
	t.Run("it fails", func(t *testing.T) {
		x, _ := start(t, "FAILED")
		if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || open(t, x) == 0 {
			t.Errorf("%+v, %d open; want a refusal, and the failure open", a, open(t, x))
		}
	})
	t.Run("it does not run", func(t *testing.T) {
		x, _ := start(t, "STOPPED")
		if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || open(t, x) != len(waits) {
			t.Errorf("%+v, %d open; want a refusal, and all of it open", a, open(t, x))
		}
	})
	t.Run("the test command of the project passes", func(t *testing.T) {
		x, g := start(t, "STOPPED")
		_ = x.Files.(*files.Fake).Seed("se.yaml", []byte("components: {se: {config: {sentinel: {tests.command: make check}}}}\n"))
		if _, err := g.Commit("command", nil, []string{"se.yaml"}); err != nil {
			t.Fatal(err)
		}
		x.Programs.(*programs.Fake).TeachProgram("sh", func([]string, string) sio.Result { return sio.Result{Stdout: "1 test\n"} })
		if a := Push(x, schema(), "", verify); a.Kind != cli.Done || open(t, x) != 1 {
			t.Errorf("%+v, %d open; want the push done, and only the note open", a, open(t, x))
		}
	})
}

// A release stops before it checks anything when tracked files are not committed: the release would lack them.
func TestReleaseStopsAtUncommittedChanges(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, "notes/a.txt", "feat: a")
	_ = tree.Seed("notes/a.txt", []byte("changed\n"))
	rel := mustLog(t, g, "release")
	a, out := release(x, "y\n")
	if a.Kind != cli.Refusal || a.Note.Cause != "uncommitted changes in 1 files (notes/a.txt)" || out != "" {
		t.Errorf("got %+v, said %q", a, out)
	}
	if tags, _ := g.Tags(); len(tags) != 0 || mustLog(t, g, "release") != rel {
		t.Errorf("tags %v, or the release branch moved", tags)
	}
}

// Story 5, played: a release takes what the default branch holds. The work of the branch of the call that is not there
// stops it; from the default branch the person releases without that work. What a step wrote and nobody committed is named.
// serves: F15.e
func TestReleaseStopsWhenTheWorkIsNotOnMain(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	_ = tree.Seed("se.yaml", []byte("project: {name: a}\n"))
	if _, err := g.CommitAll("an SE project", false); err != nil {
		t.Fatal(err)
	}
	commit(t, tree, g, "notes/a.txt", "feat: a")
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	commit(t, tree, g, "notes/b.txt", "feat: b")
	a, out := release(x, "y\n")
	if a.Kind != cli.Refusal || a.Note.Cause != "1 commit of work is not on main, so the release would lack them" ||
		!strings.HasPrefix(a.Note.Remedy, "se push, then se release") || out != "" {
		t.Errorf("work that is not on main: %+v, said %q", a, out)
	}
	if tags, _ := g.Tags(); len(tags) != 0 {
		t.Errorf("tags %v", tags)
	}
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/need.md", []byte("# Need\n"))
	if a, out = release(x, "y\n"); !strings.HasPrefix(a.Result, "tagged v0.1.0") ||
		!strings.Contains(out, "not in it, for no step has ended with it: docs/need.md\nPush and tag?") {
		t.Errorf("from main, with a step that nobody ended: %+v, said %q", a, out)
	}
}

// Stories 3 and 5, played: a push runs the test command that a step of the process names, once the code is there. Without the
// setting tests.command it said "no test ran" and took code whose own tests fail.
// serves: F29.b
func TestPushRunsTheTestCommandOfTheProcess(t *testing.T) {
	x, tree, g := world(t)
	x.Clock = clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	p := programs.NewFake()
	runs := 0
	p.TeachProgram("sh", func(args []string, _ string) sio.Result {
		if strings.HasSuffix(args[1], "\nmake check") {
			runs++
		}
		return sio.Result{Exit: 1, Stdout: "1 failed\n"}
	})
	x.Programs = p
	push := func(f, s string) cli.Answer {
		_ = tree.Seed(f, []byte(s))
		if _, err := g.CommitAll("work", false); err != nil {
			t.Fatal(err)
		}
		return Push(x, schema(), "", verify)
	}
	_ = tree.Seed("se.yaml", []byte("project: {name: a}\n"))
	if a := push("docs/shape.md", "# Shape\n\nTest command: make check\n"); a.Kind != cli.Done || runs != 0 {
		t.Fatalf("with no code yet: %+v, %d runs", a, runs)
	}
	if err := g.CheckoutNew("work2"); err != nil {
		t.Fatal(err)
	}
	if a := push("src/a.txt", "the code\n"); a.Kind != cli.Refusal || runs != 1 || !strings.Contains(a.Note.Cause, "make check ended with exit 1") {
		t.Errorf("a red command: %+v, %d runs", a, runs)
	}
}

// A failed test of the release suite gives no question, no push and no tag.
func TestReleaseStopsAtAFailedTest(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	result := "FAILED"
	x = pyWorld(t, x, func(p, s string) {
		_ = tree.Seed(p, []byte(s))
		if _, err := g.Commit("feat: "+p, nil, []string{p}); err != nil {
			t.Fatal(err)
		}
	}, &result)
	a, out := release(x, "y\n")
	if a.Kind != cli.Refusal || a.Note.Cause != "the release suite failed: 1 of 1 tests (test_a.py::test_a)" ||
		strings.Contains(out, "Push and tag?") {
		t.Errorf("got %+v, said %q", a, out)
	}
	if tags, _ := g.Tags(); len(tags) != 0 {
		t.Errorf("tags %v", tags)
	}
}

// The remote gets one commit on the release branch and the tag on it, which hold the main of here and what the release branch of the
// remote had from another machine. main at the remote stays. The record and the message of the tag say what the person read, and who said yes.
//
// serves: F15.e
func TestWhatTheRemoteGetsOfARelease(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	result := "PASSED"
	x = pyWorld(t, x, func(p, s string) { put(t, tree, g, p, s) }, &result)
	x.Hub = indexHub(t, tree, g)
	put(t, tree, g, "raid/R7.md", "---\nid: R7\ntemplate: se-std/item/raid\ntype: risk\nprobability: 2\nimpact: 5\ntripwire: wet\nstate: open\n---\n\nIt rains\n")
	b := far(t, g)
	mustDo(t, g.Push("origin", "release"))
	(&clone{x, tree, g, b}).elsewhere(t, "release", "hotfix.txt")
	hotfix, main := b.Refs["release"], b.Refs["main"]
	commit(t, tree, g, "notes/a.txt", "feat: a")
	m := &messages{Fake: g}
	x.VCS = m
	a, out := release(x, "y\n")
	tip := b.Refs["release"]
	if a.Kind != cli.Done || len(a.Warnings) > 0 || a.Result != "pushed release "+tip[:6]+"; tagged v0.1.0 on release" {
		t.Fatalf("%+v\n%s", a, out)
	}
	if b.Tags["v0.1.0"] != tip || b.Refs["main"] != main || len(b.Refs) != 2 || len(b.Tags) != 1 || mustLog(t, g, "release") != tip || fmt.Sprint(g.Branch()) != "main<nil>" {
		t.Errorf("the remote has %v and %v; release here is at %s", b.Refs, b.Tags, mustLog(t, g, "release"))
	}
	if in, err := holds(g, tip, hotfix); !in || err != nil {
		t.Errorf("the release branch of the other machine is not in it: %v", err)
	}
	log, _ := g.Log(hotfix + ".." + tip)
	if _, err := g.Show(tip, "notes/a.txt"); err != nil || log[0].Message != "release 0.1.0" || !slices.Equal(log[0].Files, []string{".se/releases/0.1.0.yaml"}) {
		t.Errorf("%v; the last commit is %+v; want the record alone", err, log[0])
	}
	rec, err := g.Show(tip, ".se/releases/0.1.0.yaml")
	for _, want := range []string{"version: 0.1.0\nbranch: release", "tests: 1 run, 0 reused (passed on the same files)", "high risks: R7 It rains (P2 I5; tripwire: wet)", "yes: a person in a terminal"} {
		if err != nil || !strings.Contains(string(rec), want) || !strings.Contains(m.tags[0], want+"\n") && !strings.HasPrefix(want, "version") {
			t.Errorf("no %q in the record or the tag: %v\n%s\n%s", want, err, rec, m.tags[0])
		}
	}
}

// The report never says that all checks pass while a finding is open, and it names each push that ran under chat
// settings: the person decides on the release by it.
func TestReportSaysWhatIsOpen(t *testing.T) {
	since := []sio.Commit{{Trailers: sio.Trailers{{Key: "SE-Push-Dev", Value: "4"}, {Key: "SE-Chat-Setting", Value: "rule.chk-031.level=off"}}},
		{Trailers: sio.Trailers{{Key: "SE-Push-Dev", Value: "3"}}}, {}}
	f := func(rule, severity string) store.Finding { return store.Finding{Rule: rule, Severity: severity} }
	for _, c := range []struct {
		open []store.Finding
		want string
	}{
		{nil, "passes: all checks"},
		{[]store.Finding{f("chk-031", "warning")}, "checks: 1 open finding: chk-031 (warning)"},
		{[]store.Finding{f("chk-029", "error"), f("chk-031", "warning")}, "checks: 2 open findings: chk-029 (error), chk-031 (warning)"},
	} {
		got := report("1.2.0", "minor", "release", "main", since, "", nil, nil, c.open)
		want := []string{"1.2.0 (minor) on release: 2 pushes to main", c.want, "project settings off default: none",
			"chat settings: ignored, checks run again with project settings",
			"pushes to main under chat settings since the last tag: 1 (push 4: rule.chk-031.level=off)", "high risks: none"}
		if !slices.Equal(got, want) {
			t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	o := testsel.Outcome{SuiteOnly: []string{"m/a.TestBig"}, Skips: "1 test skipped itself: real git"}
	o.Tests = []testsel.Result{{ID: "m/a.TestBig", Result: "fail"}}
	got := strings.Join(report("1.2.0", "minor", "release", "main", nil, part.Told(o).Result, nil, nil, nil), "\n")
	if !strings.Contains(got, "\nsuite-only test failed: m/a.TestBig; overhaul due: run se retro\n1 test skipped itself: real git\n") {
		t.Errorf("the suite: %s", got)
	}
}

// Two version tags on one commit: the higher number counts, not the later letter (0.10 comes after 0.9).
func TestLastTagOrdersByNumber(t *testing.T) {
	for _, tags := range [][]sio.Tag{{{Name: "v0.9.0", ID: "c1"}, {Name: "v0.10.0", ID: "c1"}}, {{Name: "v0.10.0", ID: "c1"}, {Name: "v0.9.0", ID: "c1"}}} {
		if last, _ := lastTag(tags, []sio.Commit{{ID: "c1"}}); last != "v0.10.0" {
			t.Errorf("%v: %s", tags, last)
		}
	}
}

// The test command of the project, in any language: a push runs it on the merged tree, and it stops the push while it
// fails or cannot run, together with every other open error. The same code does not run twice. With no command the push
// says so once.
func TestPushRunsTheTestCommandOfTheProject(t *testing.T) {
	x, tree, g := world(t)
	x.Clock = clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	p := programs.NewFake()
	runs, result := 0, sio.Result{Exit: 1, Stdout: "2 tests\n1 failed: total\n"}
	p.TeachProgram("sh", func(args []string, _ string) sio.Result {
		if !strings.HasSuffix(args[1], "\nmake check") || !strings.HasPrefix(args[1], "unset SE_WORKSPACE SE_WORKSPACE_TOKEN\n") {
			t.Errorf("ran %q", args)
		}
		runs++
		return result
	})
	x.Programs = p
	work := func(files map[string]string) {
		for f, s := range files {
			_ = tree.Seed(f, []byte(s))
		}
		if _, err := g.CommitAll("work", false); err != nil {
			t.Fatal(err)
		}
	}
	work(map[string]string{"src/a.rs": "// traces: app\nfn a() {}\n", "modules.yaml": "format: modules/1\nmodule:\n  - {name: app, folder: app}\n"})
	a := Push(x, schema(), "", verify)
	const why = "the tests did not run: SE has no test runner for rust" // in each push: else it looks as if they passed
	if n := slices.IndexFunc(a.Warnings, func(n cli.Note) bool { return n.Cause == why }); a.Kind != cli.Done || n < 0 ||
		a.Warnings[n].Remedy != testsel.SetCommand || runs != 0 || !strings.Contains(a.Result, ", no test ran, ") {
		t.Fatalf("no command: %+v, %d runs", a, runs)
	}
	if err := g.CheckoutNew("work2"); err != nil {
		t.Fatal(err)
	}
	work(map[string]string{"src/a.rs": "// traces: app\nfn a() { c() }\n"})
	if a = Push(x, schema(), "", verify); a.Kind != cli.Done || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return n.Cause == why }) {
		t.Errorf("the next push does not say it: %+v", a)
	}
	if err := g.CheckoutNew("work3"); err != nil {
		t.Fatal(err)
	}
	work(map[string]string{"src/a.rs": "// traces: app\nfn a() { b() }\n", "docs/handover.md": "Next.\n",
		"se.yaml": "components: {se: {config: {sentinel: {tests.command: make check}}}}\n"})
	a = Push(x, schema(), "", verify)
	if a.Kind != cli.Refusal || len(a.Each) != 2 || !strings.HasPrefix(a.Each[1].Cause, "the project's tests fail: make check ended with exit 1: 1 failed: total") {
		t.Errorf("it fails: %+v", a)
	}
	result = sio.Result{Exit: 127, Stderr: "sh: make: not found\n"}
	a = Push(x, schema(), "", verify)
	if a.Kind != cli.Refusal || len(a.Each) != 2 || !strings.HasPrefix(a.Each[1].Cause, "the project's tests cannot run: make check: sh: make: not found") {
		t.Errorf("it cannot run: %+v", a)
	}
	result, runs = sio.Result{Stdout: "2 tests\n"}, 0
	if a = Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "handover") || runs != 1 {
		t.Errorf("it passes: %+v, %d runs", a, runs)
	}
	tree.Delete("docs/handover.md")
	work(map[string]string{"a.md": "a page\n"})
	a = Push(x, schema(), "", verify)
	if a.Kind != cli.Done || !strings.Contains(a.Result, "the project's tests passed on this code before (make check)") || runs != 1 {
		t.Errorf("the same code again: %+v, %d runs", a, runs)
	}
	// the pass counts for the test of a requirement, on the files of the merge
	if err := g.CheckoutNew("work4"); err != nil {
		t.Fatal(err)
	}
	work(map[string]string{"docs/requirements.md": "- R1: it adds\n", "tests/a_test.rs": "// serves: R1\nfn t() {}\n"})
	if a = Push(x, schema(), "", verify); a.Kind != cli.Done || runs != 2 {
		t.Fatalf("with a test of a requirement: %+v, %d runs", a, runs)
	}
	if got, err := testsel.HoldsCall(x, []byte(`{"tests": ["tests/a_test.rs"]}`)); err != nil || got.(map[string]string)["tests/a_test.rs"] != "pass" {
		t.Errorf("the pass of the test: %v %v", got, err)
	}
}

// A push runs the checks of the project's own list that its change touches, those that se test leaves to it too, and stops for a red one.
func TestPushRunsTheChecksOfTheList(t *testing.T) {
	x, tree, g := world(t)
	x.Clock = clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	p, exit := programs.NewFake(), 1
	p.TeachProgram("sh", func(args []string, _ string) sio.Result {
		if strings.HasSuffix(args[1], "\nmake lint") {
			return sio.Result{Exit: exit, Stdout: "a.txt: a tab\n"}
		}
		return sio.Result{}
	})
	x.Programs = p
	_ = tree.Seed(testsel.ListPath, []byte("format: checks/1\nchecks:\n  - {name: lint, run: make lint, touches: [src/], with: push}\n  - {name: walks, run: make walks, touches: [src/]}\n"))
	_ = tree.Seed("src/a.txt", []byte("the\tcode\n"))
	if _, err := g.CommitAll("work", false); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "the check lint of "+testsel.ListPath+" is red: exit 1: a.txt: a tab") {
		t.Errorf("a red check: %+v", a)
	}
	exit = 0
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.Contains(a.Result, "checks passed: lint; not run, and the job of the host runs them: walks") {
		t.Errorf("a green one: %+v", a)
	}
}
