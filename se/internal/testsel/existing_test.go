package testsel

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
)

// The tests of a project that was there before SE may need what this machine lacks, or a runner that SE does not know. The
// answer names the real reason, and a way that helps.
func TestWhyTheProjectsTestsDoNotRun(t *testing.T) {
	const command = `se config set tests.command "<command>"`
	t.Run("an import is missing", func(t *testing.T) {
		x, write, _ := feeWorld(t)
		write("fee.py", "def fee(h): return 20\n")
		p := x.Programs.(*programs.Fake)
		p.TeachProgram("pytest", func([]string, string) sio.Result {
			return sio.Result{Exit: 2, Stdout: "==== ERRORS ====\ntests/test_fee.py:1: in <module>\n    import flask\n" +
				"E   ModuleNotFoundError: No module named 'flask'\n!!! Interrupted: 1 error during collection !!!\n1 error in 0.15s\n"}
		})
		a := Test(x, []string{"--all"}, nil)
		if len(a.Warnings) == 0 || !strings.Contains(a.Warnings[0].Cause, "No module named 'flask'") || strings.Contains(a.Warnings[0].Remedy, "RUNME") {
			t.Errorf("%+v; want the missing module, and no RUNME", a)
		}
	})
	t.Run("another runner than jest", func(t *testing.T) {
		x, write, _ := feeWorld(t)
		x.Programs.(*programs.Fake).Missing("jest")
		write("web/test/routes.js", "require('node:test')\n")
		a := Test(x, []string{"--all"}, nil)
		i := 0
		for i < len(a.Warnings) && a.Warnings[i].Cause != "javascript tests not run: jest is not installed" {
			i++
		}
		if i == len(a.Warnings) || !strings.Contains(a.Warnings[i].Remedy, command) {
			t.Errorf("%+v; want a warning on jest with the test command as its remedy", a)
		}
	})
	t.Run("jest is there and does not start", func(t *testing.T) {
		x, write, _ := feeWorld(t)
		dir := t.TempDir()
		for name, text := range map[string]string{"jest": "#!/no/such/node\n", "jest.cmd": "@node jest.js %*\r\n"} { // Windows takes the batch file
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		x.Programs = programs.Real{Dir: dir, Env: []string{"PATH=" + dir}}
		write("web/a.test.js", "test('a', () => {});\n")
		o, err := Select(x, "HEAD", []string{"web/a.test.js"}, "HEAD")
		if err != nil || len(o.Stopped) > 0 || len(o.Notes) != 1 {
			t.Fatalf("%+v, %v; want one warning, and nothing that stops a push", o, err)
		}
		if n := o.Notes[0]; !strings.HasPrefix(n.Cause, "javascript tests not run: jest ") || !strings.Contains(n.Remedy, command) {
			t.Errorf("%+v; want a warning that names jest, with the test command as its remedy", n)
		}
		if why := o.Unproven([]string{"web/a.test.js"}); !strings.HasPrefix(why, "the tests did not run: jest does not start: ") && !strings.HasPrefix(why, "the tests did not run: jest is the batch file ") {
			t.Errorf("a push says %q; want the name of the tool", why)
		}
	})
	t.Run("a language with no runner", func(t *testing.T) {
		if n := noRunner([]string{"rust"}); !strings.Contains(n[0].Remedy, command) {
			t.Errorf("%+v", n)
		}
	})
}

// Before the first commit se test says so, and not with the words of Git.
func TestNoCommitToCompareWith(t *testing.T) {
	x, _, _ := feeWorld(t)
	g := vcs.NewFake(x.Files.(*files.Fake))
	g.Init("main")
	x.VCS = g
	if a := Test(x, nil, nil); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "has no commit yet") || a.Note.Remedy != "make the first commit, then se test" {
		t.Errorf("%+v", a)
	}
	x.VCS = vcs.NewFake(x.Files.(*files.Fake))
	if a := Test(x, nil, nil); a.Kind != cli.Refusal || strings.Contains(a.Note.Cause, "has no commit yet") {
		t.Errorf("in no repository: %+v", a)
	}
}

// A test that only waits for its run is no fault to repair: its remedy is the run.
func TestRemedyOfATestThatWaits(t *testing.T) {
	fs := findings([]Result{{ID: "a_test.go::TestA", Result: "pending"}, {ID: "a_test.go::TestB", Result: "fail"}})
	fs = slices.DeleteFunc(fs, func(f api.Finding) bool { return f.Severity == "" })
	if len(fs) != 2 || fs[0].Remedy != "se test" || fs[1].Remedy != "fix it, then se test" {
		t.Errorf("%+v", fs)
	}
}

// What a push says of its tests: a run of none does not read like one that passed.
func TestWhatAPushSaysOfItsTests(t *testing.T) {
	for _, c := range []struct {
		o    Outcome
		want string
	}{
		{Outcome{Results: Results{Selected: 3, Passed: 2}}, "2 of 3 selected tests pass"},
		{Outcome{}, "no test ran"},
		{Outcome{Left: map[string]string{"a": ReasonPassed}}, "no test ran: each passed before on the same inputs"},
		{Outcome{Results: Results{Selected: 1, Passed: 1}, SuiteOnly: []string{"b"}}, "1 of 1 selected tests pass, 1 suite-only test left for the release suite"},
	} {
		if got := c.o.Said(); got != c.want {
			t.Errorf("%q; want %q", got, c.want)
		}
	}
}
