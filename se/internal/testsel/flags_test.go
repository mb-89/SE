package testsel

import (
	"encoding/json"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
)

// flaggedGo teaches go in the world to answer a test run with the events, and keeps the runs.
func flaggedGo(p *programs.Fake, ran *[]string, out sio.Result) {
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if args[0] == "test" {
			*ran = append(*ran, strings.Join(args, " "))
			return out
		}
		return sio.Result{Exit: 2, Stderr: "unexpected: go " + strings.Join(args, " ")}
	})
	p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: goList})
}

const aPasses = `{"Action":"output","Package":"m/a","Test":"TestA","Output":"    a_test.go:5: seen\n"}
{"Action":"pass","Package":"m/a","Test":"TestA/one"}
{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"output","Package":"m/a","Output":"coverage: 80.0% of statements\n"}
{"Action":"pass","Package":"m/a"}
`

// The flags after -- reach the runner as they are, and a run that they change proves nothing: SE keeps no pass of it, and says so. A
// run with -v or -count is the same run, so its pass counts.
// serves: F29.a
func TestFlagsReachTheRunner(t *testing.T) {
	for _, c := range []struct {
		args, run string
		proves    bool
	}{
		{"a/a_test.go::TestA", "test -json -count=1 -run ^(TestA)$ m/a", true},
		{"a TestA", "test -json -count=1 -run ^(TestA)$ m/a", true},
		{"a/a_test.go::TestA -v", "test -json -count=1 -run ^(TestA)$ m/a -v", true},
		{"a TestA -- -count=3 -v", "test -json -count=1 -run ^(TestA)$ m/a -count=3 -v", true},
		{"a TestA -- -race -cpuprofile cpu.out", "test -json -count=1 -run ^(TestA)$ m/a -race -cpuprofile cpu.out", false},
		{"a TestA -- -cover -args -deep", "test -json -count=1 -run ^(TestA)$ m/a -cover -args -deep", false},
		{"a TestA/one", "test -json -count=1 -run ^TestA$/one m/a", false},
		{"a/a_test.go::TestA/one", "test -json -count=1 -run ^TestA$/one m/a", false},
	} {
		x, _, p, _ := goWorld(t)
		var ran []string
		flaggedGo(p, &ran, sio.Result{Stdout: aPasses})
		a := Test(x, strings.Fields(c.args), nil)
		if len(ran) != 1 || ran[0] != c.run || !strings.Contains(a.Result, "1 passed") {
			t.Errorf("se test %s ran %q; want %q\n%+v", c.args, ran, c.run, a)
		}
		if kept := len(passed(x.Files)) > 0; kept != c.proves || strings.Contains(a.Result, "no pass is kept") == c.proves {
			t.Errorf("se test %s: a pass is kept: %v; want %v\n%s", c.args, kept, c.proves, a.Result)
		}
		if shows := strings.Contains(a.Result, "a_test.go:5: seen"); shows != (!c.proves || strings.Contains(c.args, "-v")) {
			t.Errorf("se test %s shows what the test printed: %v\n%s", c.args, shows, a.Result)
		}
	}
}

// One of three runs fails: the test fails. A case that no test has, a name that no test has and a flag without its test are said.
// serves: F29.a
func TestAFlaggedRunTellsWhatFailed(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var ran []string
	flaggedGo(p, &ran, sio.Result{Exit: 1, Stdout: `{"Action":"fail","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"fail","Package":"m/a"}
`})
	if a := Test(x, []string{"a", "TestA", "--", "-count=2"}, nil); a.Exit != exitFailed || !strings.Contains(a.Result, "1 failed") {
		t.Errorf("a fail in one of two: %+v", a)
	}
	if a := Test(x, []string{"a", "TestA", "--", "-race"}, nil); a.Exit != exitFailed || !strings.Contains(a.Result, "1 failed") {
		t.Errorf("a fail with a flag: %+v", a)
	}
	flaggedGo(p, &ran, sio.Result{Stdout: strings.ReplaceAll(aPasses, `{"Action":"pass","Package":"m/a","Test":"TestA/one"}`, "")})
	if a := Test(x, []string{"a", "TestA/two"}, nil); len(a.Warnings) == 0 || !strings.Contains(a.Warnings[0].Cause, "TestA has no case two") {
		t.Errorf("a case that is not there: %+v", a)
	}
	ran = nil
	if a := Test(x, []string{"a", "TestNone"}, nil); !strings.Contains(a.Note.Cause, "no test matches a TestNone") || len(ran) > 0 {
		t.Errorf("a test that is not there: %+v, %q", a, ran)
	}
	for _, args := range []string{"--update a TestA -- -race", "--mutate a -- -v", "--leg a -- -v", "--dry-run a -- -race"} {
		if a := Test(x, strings.Fields(args), nil); a.Note.Cause == "" || len(ran) > 0 {
			t.Errorf("se test %s: %+v; want it refused", args, a)
		}
	}
}

// pytest and Jest get their flags too.
// serves: F29.a
func TestFlagsOfPytest(t *testing.T) {
	x, _, _ := feeWorld(t)
	p := programs.NewFake()
	var ran []string
	p.TeachProgram("pytest", func(args []string, _ string) sio.Result {
		ran = append(ran, strings.Join(args, " "))
		return sio.Result{Stdout: feeRun}
	})
	x.Programs = p
	if a := Test(x, []string{".", "TestA", "--", "-race"}, nil); len(ran) > 0 {
		t.Errorf("pytest got the flags of a Go test: %q\n%+v", ran, a)
	}
	if a := Test(x, []string{"docs", "--", "-race"}, nil); len(ran) > 0 {
		t.Errorf("pytest got flags for a folder with no test of its own: %q\n%+v", ran, a)
	}
	a := Test(x, []string{"tests/test_fee.py", "--", "-k", "adult", "-x"}, nil)
	if len(ran) != 1 || !strings.HasSuffix(ran[0], "-k adult -x tests/test_fee.py") || !strings.Contains(a.Result, "no pass is kept") || len(runs(x.Files)) > 0 {
		t.Errorf("%q\n%+v", ran, a)
	}
}

// The refusal of a run by hand names the line of se test that does the same, ready to copy.
// serves: F29.a
func TestTheLineInsteadOfARunByHand(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	_ = tree.Seed("tests/test_y.py", []byte("def test_f(): pass\n"))
	_ = tree.Seed("web/a.test.js", []byte("test('a', () => {})\n"))
	for hand, want := range map[string]string{
		"go test ./...":                           "se test",
		"go test -v ./...":                        "se test -v",
		"go test ./a":                             "se test a",
		"go test ./a/...":                         "se test a",
		"go test -count=1 -run TestA ./a":         "se test a -- -run TestA", // it fits TestA2 too
		"go test -run TestA2 ./a":                 "se test a TestA2",
		"go test -run TestB ./b":                  "se test b TestB",
		"go test -run TestB ./b/...":              "se test b -- -run TestB", // a folder below may have one more
		"go test -run ^TestA$ ./a -v":             "se test a TestA -v",
		"go test -run ^TestA$/one ./a":            "se test a TestA/one",
		"go test -run Tes ./a":                    "se test a -- -run Tes",
		"go test -race -timeout 5m ./a ./b":       "se test a b -- -race -timeout 5m",
		"go test -run xxx -bench . -benchmem ./a": "se test a -- -run xxx -bench . -benchmem",
		"go test -count=20 -run TestB ./b":        "se test b TestB -- -count=20",
		"go test -race ./...":                     "se test . -- -race",
		"go test ./a -args -deep":                 "se test a -- -args -deep",
		"go -C a test -run TestA2":                "se test a TestA2",
		"go test":                                 "se test",
		"go test ./gone":                          "",
		"go test m/a":                             "",
		"pytest":                                  "se test",
		"pytest -q tests/test_y.py::test_f":       "se test tests/test_y.py::test_f",
		"pytest -k f tests":                       "se test tests -- -k f",
		"npx jest web/a.test.js -t a --coverage":  "se test web/a.test.js -- -t a --coverage",
		"go build ./...":                          "",
		// a word that nobody but the shell of the agent can read stays open for it; another one is one word
		"go test -run $T ./a":                  `se test a -- -run "$T"`,
		"go test -run ${T}x ./a":               `se test a -- -run "${T}x"`,
		"go test -run `x` ./a":                 "se test a -- -run \"`x`\"",
		"go test -cpuprofile ~/cpu.out ./a":    "se test a -- -cpuprofile ~/cpu.out",
		"go test -run Tes|Two$ ./a":            "se test a -- -run 'Tes|Two$'",
		"go test -run ^(Tes)$ ./a -timeout=5m": "se test a -- -run '^(Tes)$' -timeout=5m",
	} {
		if got := Instead(x, "", strings.Fields(hand)); got != want {
			t.Errorf("%s: %q; want %q", hand, got, want)
		}
	}
	if got := Instead(x, "a", strings.Fields("go test -run TestA2 .")); got != "se test a TestA2" {
		t.Errorf("in the folder a: %q", got)
	}
}

// A run of a benchmark alone has no test: it shows what go prints, and is no failure.
// serves: F29.a
func TestABenchmarkAlone(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\nfunc BenchmarkA(b *testing.B) {}\n"))
	var ran []string
	flaggedGo(p, &ran, sio.Result{Stdout: `{"Action":"output","Package":"m/a","Test":"BenchmarkA","Output":"BenchmarkA 100 12 ns/op\\n"}
{"Action":"pass","Package":"m/a"}
`})
	a := Test(x, []string{"a", "--", "-bench", "."}, nil)
	if len(ran) != 1 || !strings.HasSuffix(ran[0], "m/a -bench .") || a.Note.Cause != "" || !strings.Contains(a.Result, "12 ns/op") {
		t.Errorf("%q\n%+v", ran, a)
	}
}

// A run of named tests tells of the requirements that these tests serve, and asks nothing of the others: it does not look for
// the results of the tests that did not run (E7.holds).
// serves: F29.a
func TestANamedRunTellsOfItsRequirements(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	asked := 0
	x.Calls = sio.Calls{"E7.holds": func(x sio.IO, a json.RawMessage) (any, error) { asked++; return HoldsCall(x, a) }}
	_ = tree.Seed("reqs.md", []byte("- R1: a\n- R2: b\n- R3: c\n"))
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\n// serves: R1, R2\nfunc TestA(t *testing.T) {}\n\n// serves: R3\nfunc TestA2(t *testing.T) {}\n"))
	_ = tree.Seed("b/b_test.go", []byte("package b_test\n\nimport \"testing\"\n\n// serves: R2\nfunc TestB(t *testing.T) {}\n"))
	var ran []string
	flaggedGo(p, &ran, sio.Result{Stdout: aPasses})
	a := Test(x, []string{"a", "TestA"}, nil)
	for _, want := range []string{"requirements with every test passed: R1", "requirements with more tests: R2 (1 of 2 passed here); se check --trace"} {
		if !strings.Contains(a.Result, want) {
			t.Errorf("no %q in\n%s", want, a.Result)
		}
	}
	if asked > 0 || strings.Contains(a.Result, "R3") {
		t.Errorf("asked %d times for the whole project\n%s", asked, a.Result)
	}
	flaggedGo(p, &ran, sio.Result{Exit: 1, Stdout: `{"Action":"fail","Package":"m/a","Test":"TestA"}` + "\n" + `{"Action":"fail","Package":"m/a"}` + "\n"})
	if a := Test(x, []string{"a", "TestA"}, nil); !strings.Contains(a.Result, "requirements that failed: R1, R2") {
		t.Errorf("a failed test: %s", a.Result)
	}
	if Test(x, []string{"--all"}, nil); asked == 0 {
		t.Error("a run of every test does not check every requirement")
	}
}
