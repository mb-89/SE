package parts

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// sample is a module with a plain package, one with real programs, one with faults, and files of one system.
func sample() map[string][]byte {
	const real, plain = "{ os.Getenv(\"SE_REAL\") }\n", "{}\n"
	return map[string][]byte{
		"internal/testkit/faults/faults.go":    []byte("package faults\n\nfunc Each() { os.Getenv(\"SE_REAL\") }\n"),
		"a/a_test.go":                          []byte("package a\n\nfunc TestA1(t *testing.T) {}\nfunc TestA2(t *testing.T) {}\nfunc FuzzA(f *testing.F) {}\nfunc Testing(t *testing.T) {}\n"),
		"b/b_test.go":                          []byte("package b\n\nfunc TestB(t *testing.T) " + plain + "func TestRealB(t *testing.T) " + real),
		"b/b_windows_test.go":                  []byte("package b\n\nfunc TestRealOnWindows(t *testing.T) " + real),
		"b/u_test.go":                          []byte("//go:" + "build !windows\n\npackage b\n\nfunc TestRealOnUnix(t *testing.T) " + real),
		"c/c_test.go":                          []byte("package c\n\nimport \"se/internal/testkit/faults\"\n\nfunc TestC(t *testing.T) {}\nfunc TestFaults(t *testing.T) { faults.Each() }\n"),
		walks + "/s_test.go":                   []byte("package s\n\nfunc TestWalk(t *testing.T) " + real),
		"internal/io/localdoor" + "/l_test.go": []byte("package l\n\nfunc TestLock(t *testing.T) {}\n"),
	}
}

// ofKind gives the tests of the parts of a kind, sorted, each as often as the plan has it.
func ofKind(p Plan, kind string) []string {
	var out []string
	for _, x := range p.Parts {
		for _, u := range x.Units {
			for _, t := range u.Tests {
				if x.Kind == kind {
					out = append(out, u.Dir+" "+t)
				}
			}
		}
	}
	slices.Sort(out)
	return out
}

// Q11: each test runs once on Linux, in the job where it proves the most, and the parts of Windows have those of its system.
func TestMakeGivesEachTestItsKind(t *testing.T) {
	p, err := Make(sample(), nil, true)
	if err != nil {
		t.Fatal(err)
	}
	for kind, want := range map[string][]string{
		Plain:   {"a FuzzA", "a TestA1", "a TestA2", "b TestB", "b TestRealB", "b TestRealOnUnix", "c TestC", "internal/io/localdoor" + " TestLock", walks + " TestWalk"},
		Real:    {"b TestRealB", "b TestRealOnUnix", "c TestFaults"},
		Windows: {"b TestB", "b TestRealB", "b TestRealOnWindows", "c TestC", "c TestFaults", "internal/io/localdoor" + " TestLock", walks + " TestWalk"},
	} {
		if got := ofKind(p, kind); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", kind, got, want)
		}
	}
	if p, _ := Make(sample(), nil, false); len(ofKind(p, Windows)) > 0 || len(ofKind(p, Real)) != 3 {
		t.Errorf("without Windows: %+v", p.Parts)
	}
}

// Q11: the parts end at about the same time: a long package is split, and the times of the last run decide.
func TestShareBalances(t *testing.T) {
	tests, times := map[string][]string{}, map[string]float64{}
	for d := range 12 {
		for n := range 10 {
			dir, name := fmt.Sprint("p", d), fmt.Sprint("Test", n)
			tests[dir] = append(tests[dir], name)
			times[key(Real, dir, name)] = float64(1 + (d*d)%7 + map[bool]int{true: 40}[d == 3])
		}
	}
	k := Kind{Name: Real, Machines: 4, AtOnce: 1}
	parts := share(k, tests, times)
	least, most, all := 1e9, 0.0, 0
	for _, p := range parts {
		s := 0.0
		for _, u := range p.Units {
			all += len(u.Tests)
			for _, n := range u.Tests {
				s += times[key(Real, u.Dir, n)]
			}
		}
		least, most = min(least, s), max(most, s)
	}
	if len(parts) != 4 || all != 120 || most > least*1.3 {
		t.Errorf("%d parts, %d tests, from %.0f to %.0f s", len(parts), all, least, most)
	}
	again := share(k, tests, maps.Clone(times))
	if fmt.Sprint(again) != fmt.Sprint(parts) {
		t.Error("the same times give another plan")
	}
	if parts := share(k, map[string][]string{"a": {"TestA"}}, nil); len(parts) != 4 {
		t.Errorf("fewer tests than machines: %d parts", len(parts))
	}
}

// Read takes the results of go test -json, and keeps the text of what is not green.
func TestReadKeepsWhatIsNotGreen(t *testing.T) {
	u := Unit{Dir: "a", Tests: []string{"TestGood", "TestBad", "TestOut", "TestHangs"}}
	got, why := u.Read(Real, `{"Action":"output","Test":"TestGood","Output":"good text\n"}
{"Action":"pass","Test":"TestGood/one","Elapsed":9}
{"Action":"pass","Test":"TestGood","Elapsed":1.5}
{"Action":"output","Test":"TestBad/one","Output":"    a_test.go:3: bad text\n"}
{"Action":"fail","Test":"TestBad/one","Elapsed":1}
{"Action":"fail","Test":"TestBad","Elapsed":2}
{"Action":"output","Test":"TestOut","Output":"    a_test.go:9: no browser here\n"}
{"Action":"skip","Test":"TestOut","Elapsed":0}
{"Action":"output","Test":"TestGood/two","Output":"    a_test.go:7: set SE_REAL=1\n"}
{"Action":"skip","Test":"TestGood/two","Elapsed":0}
{"Action":"output","Test":"TestHangs","Output":"last words\n"}
{"Action":"output","Output":"panic: test timed out\n"}
{"Action":"fail","Elapsed":3}
no json: a build error
`)
	want := []Result{{Real, "a", "TestGood", "pass", 1.5, ""}, {Real, "a", "TestBad", "fail", 2, ""}, {Real, "a", "TestOut", "skip", 0, "no browser here"},
		{Real, "a", "TestGood/two", "skip", 0, "set SE_REAL=1"}}
	if !slices.Equal(got, want) {
		t.Errorf("%+v", got)
	}
	for _, w := range []string{"bad text", "last words", "timed out", "a build error"} {
		if !strings.Contains(why, w) {
			t.Errorf("the text lacks %q: %s", w, why)
		}
	}
	if strings.Contains(why, "good text") || strings.Contains(why, "no browser") {
		t.Errorf("the text has what is green: %s", why)
	}
	if _, why := (Unit{Dir: "a", Tests: []string{"TestGood"}}).Read(Real, `{"Action":"pass","Test":"TestGood","Elapsed":1}`); why != "" {
		t.Errorf("all green: %q", why)
	}
}

// Q11: the check is green only when each planned test of Linux passed or says why it did not run, and each part ended.
func TestJudgeIsRedForWhatIsMissing(t *testing.T) {
	p, err := Make(sample(), map[string]float64{key(Windows, "gone", "TestOld"): 7}, true)
	if err != nil {
		t.Fatal(err)
	}
	var passed []string
	var good []Result
	for _, x := range p.Parts {
		if x.Kind != Windows {
			passed = append(passed, x.Name)
		}
		for _, u := range x.Units {
			for _, n := range u.Tests {
				good = append(good, Result{x.Kind, u.Dir, n, "pass", 3, ""})
			}
		}
	}
	but := func(kind, test string, change func(*Result)) []Result {
		out := slices.Clone(good)
		i := slices.IndexFunc(out, func(r Result) bool { return r.Kind == kind && r.Test == test })
		if change == nil {
			return slices.Delete(out, i, i+1)
		}
		change(&out[i])
		return out
	}
	is := func(outcome, why string) func(*Result) {
		return func(r *Result) { r.Outcome, r.Why = outcome, why }
	}
	const paid = "it starts the real agent, and each start is paid: run it with SE_REAL=1 and SE_PAID=1"
	aCase := func(kind, test, why string) []Result {
		return append(slices.Clone(good), Result{kind, "b", test + "/one", "skip", 0, why})
	}
	for name, c := range map[string]struct {
		results              []Result
		passed               []string
		red, beside, skipped string // a word of the one line; "": none
	}{
		"all green":                {good, passed, "", "", ""},
		"a test failed":            {but(Plain, "TestA1", is("fail", "")), passed, "a TestA1 failed", "", ""},
		"a test has no result":     {but(Real, "TestFaults", nil), passed, "c TestFaults has no result", "", ""},
		"no real module":           {but(Real, "TestRealB", is("skip", "real git: set SE_REAL=1")), passed, "without the real modules", "", ""},
		"a paid agent":             {but(Real, "TestRealB", is("skip", paid)), passed, "", "", "each start is paid"},
		"no real module in a case": {aCase(Real, "TestRealB", "set SE_REAL=1"), passed, "b TestRealB/one ran without", "", ""},
		"the same on Windows":      {aCase(Windows, "TestRealB", "set SE_REAL=1"), passed, "", "b TestRealB/one ran without", ""},
		"no tool for a case":       {aCase(Real, "TestRealB", "no node here"), passed, "", "", "no node here"},
		"a paid one beside a red":  {append(but(Real, "TestRealB", is("skip", paid)), Result{Real, "c", "TestFaults", "fail", 1, ""}), passed, "c TestFaults failed", "", "is paid"},
		"a real test no part runs": {but(Plain, "TestA1", is("skip", "set SE_REAL=1")), passed, "no part gives them", "", ""},
		"no tool":                  {but(Real, "TestRealB", is("skip", "no node here")), passed, "", "", "no node here"},
		"a skip where none counts": {but(Plain, "TestRealB", is("skip", "real git: set SE_REAL=1")), passed, "", "", ""},
		"a red part":               {good, passed[1:], passed[0] + ": did not end with success", "", ""},
		"red on Windows":           {but(Windows, "TestB", is("fail", "")), passed, "", "b TestB failed", ""},
		"lost on Windows":          {but(Windows, "TestLock", nil), passed, "", "TestLock has no result", ""},
		"red, and green elsewhere": {append(but(Real, "TestRealB", is("fail", "")), Result{Real, "b", "TestRealB", "pass", 1, ""}), passed, "b TestRealB failed", "", ""},
	} {
		v := p.Judge(c.results, c.passed)
		for what, x := range map[string]struct {
			got  []string
			want string
		}{"red": {v.Red, c.red}, "beside": {v.Beside, c.beside}, "skipped": {v.Skipped, c.skipped}} {
			if (x.want == "") != (len(x.got) == 0) || len(x.got) > 1 || x.want != "" && !strings.Contains(x.got[0], x.want) {
				t.Errorf("%s: %s is %q, want %q", name, what, x.got, x.want)
			}
		}
	}
	v := p.Judge(good, passed)
	if len(v.Twice) != 2 || !strings.Contains(v.Twice[0]+v.Twice[1], "b TestRealB: 3 s and 3 s") {
		t.Errorf("passed in both: %q", v.Twice)
	}
	if v.Times[key(Plain, "a", "TestA1")] != 3 || v.Times[key(Windows, "gone", "TestOld")] != 7 {
		t.Errorf("the times: %v", v.Times)
	}
	if v := p.Judge(nil, nil); len(v.Red) < 9 {
		t.Errorf("nothing ran: %q", v.Red)
	}
	if v := (Plan{}).Judge(nil, nil); len(v.Red) != 2 {
		t.Errorf("an empty plan: %q", v.Red)
	}
}

// Q11: a battery that works for more than 15 minutes is a finding, and it names the job that ended last. The wait for a machine is no work.
func TestSlowNamesTheLongestJob(t *testing.T) {
	at := func(m int) time.Time { return time.Date(2000, 1, 1, 10, m, 0, 0, time.UTC) }
	still, last := Job{"still", at(0), at(0), at(3)}, Job{"windows 2 of 7", at(1), at(1), at(17)}
	for name, c := range map[string]struct {
		jobs []Job
		want string
	}{
		"in time":               {[]Job{still, {"real 1 of 5", at(1), at(1), at(15)}}, ""},
		"too long":              {[]Job{still, last}, "17 minutes, and 15 is the most; windows 2 of 7 ended last, after 16 minutes of work"},
		"the wait is not work":  {[]Job{still, {"real 1 of 5", at(1), at(11), at(20)}}, ""},
		"too long with a wait":  {[]Job{still, {"real 1 of 5", at(1), at(3), at(20)}}, "18 minutes, and 15 is the most; real 1 of 5 ended last, after 17 minutes of work"},
		"a job that still runs": {[]Job{still, {"check", at(16), at(17), time.Time{}}}, ""},
		"nothing":               {nil, ""},
	} {
		if got := Slow(c.jobs); (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// Q11: this repository has a plan. It has no example that go would run, since the plan does not see one.
func TestThePlanOfThisRepository(t *testing.T) {
	files, tree := map[string][]byte{}, os.DirFS("../../..")
	if err := fs.WalkDir(tree, ".", func(p string, _ fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".go") && !strings.Contains(p, "testdata/") {
			files[p], err = fs.ReadFile(tree, p)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for p, b := range files {
		if strings.HasSuffix(p, "_test.go") && strings.Contains(string(b), "\nfunc Example") {
			t.Errorf("%s has an example: package parts does not run one; remedy: make it a test", p)
		}
	}
	p, err := Make(files, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range p.Parts {
		if len(x.Units) == 0 {
			t.Errorf("%s has nothing to do", x.Name)
		}
		for _, u := range x.Units {
			if n := len(strings.Join(u.Args("30m"), " ")); n > 30000 { // Windows takes 32,767 characters
				t.Errorf("%s %s: a command of %d characters", x.Name, u.Dir, n)
			}
		}
	}
}
