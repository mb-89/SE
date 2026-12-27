package testsel

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/programs"
)

// first gives the first line of the answer.
func first(a cli.Answer) string {
	l, _, _ := strings.Cut(a.Result, "\n")
	return l
}

// noTestmon teaches pytest as a machine with no pytest-testmon has it.
func noTestmon(x sio.IO) {
	x.Programs.(*programs.Fake).TeachProgram("pytest", func(args []string, _ string) sio.Result {
		if args[0] == "--testmon" {
			return sio.Result{Exit: 4, Stderr: "ERROR: usage: pytest\npytest: error: unrecognized arguments: --testmon\n"}
		}
		return sio.Result{Stdout: feeRun}
	})
}

// A run that ran nothing while the project has tests says so in its first line, with the reason; it never reads as a
// pass. Tests that passed before on the same inputs are no such run.
func TestARunThatRanNothingSaysSo(t *testing.T) {
	for _, c := range []struct {
		name, want string
		args       []string
		world      func(x sio.IO, write func(p, text string), out *string)
	}{
		{"no plugin", "0 selected (changed: 1 file); python tests not run", nil,
			func(x sio.IO, write func(p, text string), _ *string) {
				noTestmon(x)
				write("fee.py", "def fee(h): return 20\n")
			}},
		{"no runner", "0 selected (changed: 1 file); python tests not run", []string{"--all"},
			func(x sio.IO, write func(p, text string), _ *string) {
				x.Programs.(*programs.Fake).Missing("pytest")
				write("fee.py", "def fee(h): return 20\n")
			}},
		{"no adapter", "2 selected of 2 (changed: 2 files); 2 passed in 0 s; rust tests not run", []string{"--all"},
			func(_ sio.IO, write func(p, text string), _ *string) {
				write("fee.py", "def fee(h): return 20\n")
				write("tests/fee.rs", "#[test]\nfn a() {}\n")
			}},
		{"a language with no test", "2 selected of 2 (changed: 2 files); 2 passed in 0 s; rust tests not run", []string{"--all"},
			func(_ sio.IO, write func(p, text string), _ *string) {
				write("fee.py", "def fee(h): return 20\n")
				write("lib/fee.rs", "fn a() {}\n")
			}},
		{"no file changed", "NO TEST RAN: no file changed since HEAD, and se test takes what a change touches; se test <test file> runs the tests of a file; 0 selected (changed: 0 files)", nil,
			func(sio.IO, func(p, text string), *string) {}},
		{"the runner finds none", "0 selected (asked: tests/test_fee.py; changed: 0 files); python tests not run", []string{"tests/test_fee.py"},
			func(_ sio.IO, _ func(p, text string), out *string) { *out = "no tests ran in 0.00s\n" }},
		{"all skipped", "NO TEST RAN: each test skipped itself; 0 selected of 1 (changed: 1 file)", []string{"--all"},
			func(_ sio.IO, write func(p, text string), out *string) {
				write("fee.py", "def fee(h): return 20\n")
				*out = "SKIPPED [1] tests/test_fee.py:3: no net\n1 skipped in 0.01s\n"
			}},
		{"no touched test", "NO TEST RAN: the change touches no test; 0 selected (changed: 1 file)", nil,
			func(_ sio.IO, write func(p, text string), _ *string) { write("README.md", "# Fees\n") }},
	} {
		x, write, out := feeWorld(t)
		c.world(x, write, out)
		if got := first(Test(x, c.args, nil)); got != c.want {
			t.Errorf("%s\n got  %s\n want %s", c.name, got, c.want)
		}
	}
	x, _, p, _ := goWorld(t)
	p.TeachProgram("go", goPasses(new([]string), nil))
	touchAll(t, x)
	Test(x, []string{"--all"}, nil)
	if got := first(Test(x, []string{"--all"}, nil)); got != "0 selected of 3 (changed: 1 file): each passed before on the same inputs" {
		t.Errorf("passed before: %s", got)
	}
	x, _, out := feeWorld(t)
	*out = "no tests ran in 0.00s\n"
	if err := x.Files.Remove("tests/test_fee.py", ""); err != nil {
		t.Fatal(err)
	}
	if got := first(Test(x, nil, nil)); got != "0 selected (changed: 1 file)" {
		t.Errorf("no test in the project: %s", got)
	}
}

// The exit code (tests.exit): a failed test gives 1. on gives also 5 for tests that did not run, and 0 only when
// the tests passed, now or before on the same inputs; off, the default, gives 0 there.
func TestExitCodes(t *testing.T) {
	for _, on := range []bool{false, true} {
		run := func(world func(x sio.IO, write func(p, text string), out *string), args ...string) int {
			t.Helper()
			x, write, out := feeWorld(t)
			if on {
				write("se.yaml", "components: {se: {config: {checks: {tests.exit: \"on\"}}}}\n")
			}
			world(x, write, out)
			var o, e strings.Builder
			return Test(x, args, nil).Write("test", &o, &e)
		}
		for _, c := range []struct {
			name string
			want int
			got  int
		}{
			{"passed", 0, run(func(_ sio.IO, write func(p, text string), _ *string) { write("fee.py", "x = 1\n") }, "--all")},
			{"failed", 1, run(func(_ sio.IO, write func(p, text string), out *string) {
				write("fee.py", "x = 1\n")
				*out = "FAILED tests/test_fee.py::test_max - x\n1 failed in 0.01s\n"
			}, "--all")},
			{"no plugin", 5, run(func(x sio.IO, write func(p, text string), _ *string) {
				noTestmon(x)
				write("fee.py", "x = 1\n")
			})},
			{"nothing changed", 5, run(func(x sio.IO, write func(p, text string), _ *string) {
				_, _ = x.VCS.Commit("all", nil, []string{"."})
			})},
			{"no runner and a failure", 1, run(func(_ sio.IO, write func(p, text string), out *string) {
				write("fee.py", "x = 1\n")
				write("tests/fee.rs", "#[test]\nfn a() {}\n")
				*out = "FAILED tests/test_fee.py::test_max - x\n1 failed in 0.01s\n"
			}, "--all")},
		} {
			if want := map[bool]int{false: c.want % exitNotRun, true: c.want}[on]; c.got != want {
				t.Errorf("tests.exit on %v, %s: exit %d; want %d", on, c.name, c.got, want)
			}
		}
	}
}
