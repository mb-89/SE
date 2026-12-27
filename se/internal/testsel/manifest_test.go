package testsel

import (
	"slices"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/testkit/fakehub"
)

// manifestWorld is contractWorld with the module c told by its own module.yaml (manifest/1), as each module of SE is, and
// not by a modules.yaml. b builds from c. Each file of more is there from the start.
func manifestWorld(t *testing.T, more map[string]string) (x sio.IO, tree *files.Fake, runs *[]string, fail map[string]bool) {
	t.Helper()
	x, tree, p := contractWorld(t)
	if err := tree.Remove("modules.yaml", "checks"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("c/module.yaml", []byte("template: manifest/1\nelement: c\n"))
	for f, text := range more {
		_ = tree.Seed(f, []byte(text))
	}
	if _, err := x.VCS.(*vcs.Fake).CommitAll("the module c", false); err != nil {
		t.Fatal(err)
	}
	runs, fail = &[]string{}, map[string]bool{}
	p.TeachProgram("go", goPasses(runs, fail))
	p.Teach(programs.Line("go", goBuildArgs([]string{"m/b"})), sio.Result{Stdout: `{"ImportPath": "m/b"}`})
	return x, tree, runs, fail
}

// changeC gives c new code (and each file of more), and says whether the test of its user b ran, and else why not.
func changeC(t *testing.T, x sio.IO, tree *files.Fake, runs *[]string, code string, more map[string]string) string {
	t.Helper()
	changed := []string{"c/c.go"}
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\""+code+"\") }\n"))
	for f, text := range more {
		_ = tree.Seed(f, []byte(text))
		changed = append(changed, f)
	}
	n := len(*runs)
	o, err := SelectAsk(x, AskAll(), "HEAD", changed, code)
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc((*runs)[n:], func(r string) bool { return strings.Contains(r, "TestB") }) {
		return "ran"
	}
	return o.Left["b/b_test.go::TestB"]
}

// F29.c in a project such as SE itself, whose modules tell of themselves in a module.yaml: a change of a helper inside a
// module whose contract is unchanged and passes leaves its users closed.
func TestAModuleWithAManifestStopsAtItsContract(t *testing.T) {
	x, tree, runs, _ := manifestWorld(t, nil)
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v1\") }\n"))
	if o, err := SelectAsk(x, both(), "HEAD", []string{"c/c.go"}, "v1"); err != nil || o.Passed != 2 { // b has a pass
		t.Fatalf("%+v %v", o, err)
	}
	if got := changeC(t, x, tree, runs, "v2", nil); got != ReasonContract {
		t.Errorf("the contract passes: %s", got)
	}
}

// The other side: a contract that fails, that changed with the code or in what it expects, or that is not there selects the users.
func TestABrokenOrChangedContractSelectsTheUsers(t *testing.T) {
	t.Run("it fails", func(t *testing.T) {
		x, tree, runs, fail := manifestWorld(t, nil)
		changeC(t, x, tree, runs, "v1", nil)
		fail["m/c.TestContract"] = true
		if got := changeC(t, x, tree, runs, "v2", nil); got != "ran" {
			t.Errorf("%s", got)
		}
	})
	for file, text := range map[string]string{
		"c/contract_test.go":  "package c\n\nimport \"testing\"\n\nfunc TestContract(t *testing.T) { t.Log(1, F()) }\n",
		"c/examples.cue":      "package examples\n\n// more\n",
		"c/testdata/want.txt": "2\n",
		"c/module.yaml":       "template: manifest/1\nelement: c\nshort: c\n",
	} {
		t.Run(file+" changed", func(t *testing.T) {
			x, tree, runs, _ := manifestWorld(t, map[string]string{"c/examples.cue": "package examples\n"})
			changeC(t, x, tree, runs, "v1", nil)
			if got := changeC(t, x, tree, runs, "v2", map[string]string{file: text}); got != "ran" {
				t.Errorf("%s", got)
			}
		})
	}
	t.Run("a module with nothing but its manifest", func(t *testing.T) {
		x, tree, runs, _ := manifestWorld(t, nil)
		_ = tree.Seed("c/c_test.go", []byte("package c\n\nimport \"testing\"\n\nfunc TestContract(t *testing.T) { F() }\n"))
		_ = tree.Remove("c/contract_test.go", "checks")
		x.Programs.(*programs.Fake).Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: `{"ImportPath": "m/c", "Dir": "/r/c", "GoFiles": ["c.go"], "TestGoFiles": ["c_test.go"]}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/c.test", "Dir": "/tmp/go-build", "Deps": ["m/c [m/c.test]", "testing"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "m/c", "testing"]}
`})
		changeC(t, x, tree, runs, "v1", nil)
		if got := changeC(t, x, tree, runs, "v2", nil); got != "ran" {
			t.Errorf("%s", got)
		}
	})
}

// F29.c: a contract that passes in this run closes the users that have no pass of their own, such as in a new clone. The
// other side: one that fails or changed selects them, and so does a change that no contract stands before.
func TestAPassingContractClosesUsersWithNoPass(t *testing.T) {
	for name, world := range map[string]func(t *testing.T) (sio.IO, *files.Fake, *[]string, map[string]bool){
		"module.yaml": func(t *testing.T) (sio.IO, *files.Fake, *[]string, map[string]bool) {
			return manifestWorld(t, map[string]string{"c/examples.cue": "package examples\n"})
		},
		"modules.yaml": func(t *testing.T) (sio.IO, *files.Fake, *[]string, map[string]bool) {
			x, tree, p := contractWorld(t)
			runs, fail := &[]string{}, map[string]bool{}
			p.TeachProgram("go", goPasses(runs, fail))
			p.Teach(programs.Line("go", goBuildArgs([]string{"m/b"})), sio.Result{Stdout: `{"ImportPath": "m/b"}`})
			return x, tree, runs, fail
		},
	} {
		t.Run(name, func(t *testing.T) {
			x, tree, runs, _ := world(t)
			if got := changeC(t, x, tree, runs, "v1", nil); got != ReasonContract {
				t.Errorf("the contract passes: %s", got)
			}
			if ls := x.Programs.(*programs.Fake).SealedLines; !slices.Contains(ls, programs.Line("go", goBuildArgs([]string{"m/b"}))) {
				t.Errorf("the closed user is not compiled: %q", ls)
			}
			x, tree, runs, fail := world(t)
			fail["m/c.TestContract"] = true
			if got := changeC(t, x, tree, runs, "v1", nil); got != "ran" {
				t.Errorf("the contract fails: %s", got)
			}
			x, tree, runs, _ = world(t)
			if got := changeC(t, x, tree, runs, "v1", map[string]string{"c/contract_test.go": "package c\n\nimport \"testing\"\n\nfunc TestContract(t *testing.T) { t.Log(1, F()) }\n"}); got != "ran" {
				t.Errorf("the contract changed: %s", got)
			}
			x, tree, runs, _ = world(t)
			if got := changeC(t, x, tree, runs, "v1", map[string]string{"b/b.go": "package b\n\nfunc F() int { return len(\"changed\") }\n"}); got != "ran" {
				t.Errorf("its own code changed too: %s", got)
			}
			x, tree, runs, _ = world(t)
			if got := changeC(t, x, tree, runs, "v1", map[string]string{"go.mod": "module m\n\ngo 1.24\n\n// changed\n"}); got != "ran" {
				t.Errorf("go.mod changed too: %s", got)
			}
		})
	}
}

// The code of a module that its contract does not build from stands behind no contract: a change there selects the users.
func TestACodeOutsideTheContractSelectsTheUsers(t *testing.T) {
	x, tree, runs, _ := manifestWorld(t, map[string]string{"c/in/in.go": "package in\n\nfunc F() int { return 0 }\n",
		"b/b_test.go": "package b_test\n\nimport (\n\t\"testing\"\n\n\t\"m/c\"\n\t\"m/c/in\"\n)\n\nfunc TestB(t *testing.T) { t.Log(c.F(), in.F()) }\n"})
	x.Programs.(*programs.Fake).Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: `{"ImportPath": "m/c", "Dir": "/r/c", "GoFiles": ["c.go"], "TestGoFiles": ["contract_test.go"]}
{"ImportPath": "m/c/in", "Dir": "/r/c/in", "GoFiles": ["in.go"]}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/c.test", "Dir": "/tmp/go-build", "Deps": ["m/c [m/c.test]", "testing"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "m/c", "m/c/in", "testing"]}
`})
	if got := changeC(t, x, tree, runs, "v1", map[string]string{"c/in/in.go": "package in\n\nfunc F() int { return len(\"changed\") }\n"}); got != "ran" {
		t.Errorf("%s", got)
	}
}

// A user that failed stays open while the contract closes it, and se test runs it again; a finding that only waits for a
// pass is closed.
func TestAClosedUserKeepsItsFailure(t *testing.T) {
	x, tree, runs, fail := manifestWorld(t, nil)
	m := hub.NewFake(x.Clock)
	h := hub.NewLazy(func() (*hub.Bus, error) { return hub.Open(m, x.Clock, "test", fakehub.Contracts(t), hub.Options{}) })
	t.Cleanup(h.Close)
	x.Hub = h
	finding := func(cause, rule string) {
		if err := checks.Apply(x, []api.Finding{{Rule: rule, Path: "b/b_test.go", Severity: "error", Cause: "TestB" + cause, Remedy: "se test"}}); err != nil {
			t.Fatal(err)
		}
	}
	open := func() int {
		o, err := checks.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		return len(o.Findings)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v1\") }\n"))
	finding(noPass, AffectedRule)
	if a := Test(x, nil, nil); open() != 0 || strings.Contains(strings.Join(*runs, " "), "TestB") {
		t.Errorf("it waited for a pass only: %d open, %q %+v", open(), *runs, a)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v2\") }\n"))
	finding(failed, TestRule)
	fail["m/b.TestB"] = true
	if a := Test(x, nil, nil); open() != 1 || !strings.Contains(strings.Join(*runs, " "), "TestB") || a.Exit != exitFailed {
		t.Errorf("it failed: %d open, %q %+v", open(), *runs, a)
	}
}

// openCauses gives the causes of the open findings.
func openCauses(t *testing.T, x sio.IO) (out []string) {
	t.Helper()
	o, err := checks.Open(x)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range o.Findings {
		out = append(out, f.Cause)
	}
	return out
}

// withHub gives x a hub, for the findings.
func withHub(t *testing.T, x sio.IO) sio.IO {
	t.Helper()
	m := hub.NewFake(x.Clock)
	h := hub.NewLazy(func() (*hub.Bus, error) { return hub.Open(m, x.Clock, "test", fakehub.Contracts(t), hub.Options{}) })
	t.Cleanup(h.Close)
	x.Hub = h
	return x
}

// The release suite trusts no contract (F29.b, R4): a user whose code changed behind one runs there, for the release
// finds what the contract does not test.
func TestTheReleaseSuiteLooksBehindAContract(t *testing.T) {
	x, tree, runs, fail := manifestWorld(t, nil)
	files, _ := x.VCS.Files("HEAD")
	if o, err := All(x, files, "v0"); err != nil || o.Passed != 2 {
		t.Fatalf("%+v %v", o, err)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v1\") }\n"))
	fail["m/b.TestB"] = true
	if o, err := All(x, files, "v1"); err != nil || o.Failed != 1 {
		t.Errorf("%+v %v %q", o, err, *runs)
	}
}

// A test that failed runs again though it passed once behind the same contract, and its finding stays while it fails.
func TestAFailureBehindAContractStays(t *testing.T) {
	x, tree, _, fail := manifestWorld(t, nil)
	x = withHub(t, x)
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v1\") }\n"))
	Test(x, []string{"c/contract_test.go", "b/b_test.go"}, nil)
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v2\") }\n"))
	fail["m/b.TestB"] = true
	if a := Test(x, []string{"b/b_test.go"}, nil); a.Exit != exitFailed {
		t.Fatalf("%+v", a)
	}
	if a := Test(x, nil, nil); a.Exit != exitFailed || !slices.Equal(openCauses(t, x), []string{"TestB failed"}) {
		t.Errorf("%+v %q", a, openCauses(t, x))
	}
	// a push asks for no open finding: the failure stays there too
	o, err := Select(x, "HEAD", []string{"c/c.go"}, "push")
	if err != nil || KeepFindings(x, o) != nil || !slices.Equal(openCauses(t, x), []string{"TestB failed"}) {
		t.Errorf("after a push: %+v %v %q", o, err, openCauses(t, x))
	}
}

// Only results hold a contract: one whose tests all skip themselves, and one with a suite-only test, hold none. One test
// of it that passes, beside one that skips itself, does, when it uses what changed.
func TestOnlyResultsHoldAContract(t *testing.T) {
	suite := func(file, name, mark string) map[string]string {
		return map[string]string{file: mark + "package c\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) { F() }\n"}
	}
	list := `{"ImportPath": "m/c", "Dir": "/r/c", "GoFiles": ["c.go"], "TestGoFiles": ["contract_test.go", "suite_test.go"]}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/c.test", "Dir": "/tmp/go-build", "Deps": ["m/c [m/c.test]", "testing"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "m/c", "testing"]}
`
	for _, c := range []struct {
		name, mark string
		skips      []string
		want       string
	}{
		{"one skips itself", "", []string{"TestReal"}, ReasonContract},
		{"a case of the one that uses the change skips itself", "", []string{"TestContract/a", "TestReal"}, "ran"},
		{"the only one that uses the change skips itself", "", []string{"TestReal"}, "ran"},
		{"all skip themselves", "", []string{"TestReal", "TestContract"}, "ran"},
		{"one is suite-only", "// se: suite-only\n", nil, "ran"},
	} {
		more := suite("c/suite_test.go", "TestReal", c.mark)
		if strings.HasPrefix(c.name, "the only one") {
			more["c/contract_test.go"] = "package c\n\nimport \"testing\"\n\nfunc TestContract(t *testing.T) {}\n"
		}
		x, tree, runs, _ := manifestWorld(t, more)
		p := x.Programs.(*programs.Fake)
		p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: list})
		pass := goPasses(runs, nil)
		p.TeachProgram("go", func(args []string, in string) sio.Result {
			r := pass(args, in)
			for _, n := range c.skips {
				if strings.Contains(n, "/") && strings.Contains(r.Stdout, "TestContract") {
					r.Stdout = `{"Action":"skip","Package":"m/c","Test":"` + n + `"}` + "\n" + r.Stdout
				}
				r.Stdout = strings.ReplaceAll(r.Stdout, `{"Action":"pass","Package":"m/c","Test":"`+n+`"}`, `{"Action":"skip","Package":"m/c","Test":"`+n+`"}`)
			}
			return r
		})
		if got := changeC(t, x, tree, runs, "v1", nil); got != c.want {
			t.Errorf("%s: %s, want %s; %q", c.name, got, c.want, *runs)
		}
	}
}

// A suite that a contract closed has no result, so it holds nothing for its own users. c builds from d, b from both. c is
// broken, so its contract and b fail; then only d changes, and d's contract passes.
func TestAClosedSuiteHoldsNothing(t *testing.T) {
	x, tree, _, fail := manifestWorld(t, map[string]string{"d/d.go": "package d\n\nfunc F() int { return 0 }\n", "d/module.yaml": "template: manifest/1\nelement: d\n",
		"d/contract_test.go": "package d\n\nimport \"testing\"\n\nfunc TestD(t *testing.T) { F() }\n"})
	x = withHub(t, x)
	x.Programs.(*programs.Fake).Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: `{"ImportPath": "m/c", "Dir": "/r/c", "GoFiles": ["c.go"], "TestGoFiles": ["contract_test.go"], "Deps": ["m/d"]}
{"ImportPath": "m/d", "Dir": "/r/d", "GoFiles": ["d.go"], "TestGoFiles": ["contract_test.go"]}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/c.test", "Dir": "/tmp/go-build", "Deps": ["m/c [m/c.test]", "m/d", "testing"]}
{"ImportPath": "m/d.test", "Dir": "/tmp/go-build", "Deps": ["m/d [m/d.test]", "testing"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "m/c", "m/d", "testing"]}
`})
	all := []string{"c/contract_test.go", "b/b_test.go", "d/contract_test.go"}
	Test(x, all, nil)
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"broken\") }\n"))
	fail["m/c.TestContract"], fail["m/b.TestB"] = true, true
	Test(x, all, nil)
	want := []string{"TestB failed", "TestContract failed"}
	if got := openCauses(t, x); !slices.Equal(slices.Sorted(slices.Values(got)), want) {
		t.Fatalf("%q", got)
	}
	if _, err := x.VCS.(*vcs.Fake).CommitAll("broken", false); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("d/d.go", []byte("package d\n\nfunc F() int { return len(\"changed\") }\n"))
	if a := Test(x, nil, nil); a.Exit != exitFailed || !slices.Equal(slices.Sorted(slices.Values(openCauses(t, x))), want) {
		t.Errorf("%+v %q", a, openCauses(t, x))
	}
}

// A result is one of the code, whatever a contract says: a fail ends the pass that was kept for the same files, also for
// the release suite, and a test that fails after its code changed is not flaky.
func TestAContractHidesNoResult(t *testing.T) {
	x, tree, runs, fail := manifestWorld(t, map[string]string{"docs/x.md": "good\n"})
	x = withHub(t, x)
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v1\") }\n"))
	_ = tree.Seed("b/b.go", []byte("package b\n\nfunc F() int { return len(\"v1\") }\n"))
	Test(x, []string{"b/b_test.go"}, nil) // no contract runs here
	_ = tree.Seed("docs/x.md", []byte("bad\n"))
	fail["m/b.TestB"] = true
	Test(x, []string{"b/b_test.go"}, nil) // on the same Go files as its pass
	for i := range 2 {
		if a := Test(x, nil, nil); a.Exit != exitFailed || !slices.Contains(openCauses(t, x), "TestB failed") {
			t.Errorf("run %d: %+v %q", i, a, openCauses(t, x))
		}
	}
	_ = tree.Seed("lost/l.go", []byte("package lost\n"))
	all, _ := x.VCS.Files("HEAD")
	if o, err := All(x, all, "release"); err != nil || !slices.Contains(o.FailedIDs(), "b/b_test.go::TestB") {
		t.Errorf("the release suite: %+v %v %q", o, err, *runs)
	}

	x, tree, _, fail = manifestWorld(t, nil)
	x = withHub(t, x)
	both := []string{"c/contract_test.go", "b/b_test.go"}
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v1\") }\n"))
	Test(x, both, nil)
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"v2\") }\n"))
	fail["m/b.TestB"] = true
	Test(x, both, nil)
	if got := openCauses(t, x); !slices.Equal(got, []string{"TestB failed"}) {
		t.Errorf("after a change of the code: %q", got)
	}
}

// The suite of an I/O module reaches git and the network in the release suite too: it runs unsealed.
func TestTheReleaseSuiteRunsAnIOSuiteUnsealed(t *testing.T) {
	x, tree, p := contractWorld(t)
	_ = tree.Seed("modules.yaml", []byte("format: modules/1\nmodule:\n  - {name: c, folder: c/, suite: c/contract_test.go, io: true}\n"))
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	all, _ := x.VCS.Files("HEAD")
	if o, err := All(x, all, "release"); err != nil || o.Passed != 2 {
		t.Fatalf("%+v %v", o, err)
	}
	if s := strings.Join(p.SealedLines, "\n"); strings.Contains(s, "m/c") || !strings.Contains(s, "m/b") {
		t.Errorf("sealed: %q", s)
	}
}
