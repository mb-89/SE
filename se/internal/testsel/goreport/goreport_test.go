package goreport

import (
	"strings"
	"testing"

	sio "se/internal/io"
)

// What go says of a run decides which tests are red. Each row is one way in which a run ends; the test TestA of the package p is asked for.
func TestWhatARunSaysOfATest(t *testing.T) {
	event := func(action, test, more string) string {
		if test != "" {
			test = `,"Test":"` + test + `"`
		}
		return `{"Action":"` + action + `","Package":"p"` + test + more + "}\n"
	}
	says := func(test, text string) string { return event("output", test, `,"Output":"`+text+`\n"`) }
	for name, c := range map[string]struct {
		stdout, stderr string
		result, out    string // out: a part of what the test printed; only a fail and a stop have one
		skipped        string // "<case>=<reason>" of what skipped itself
		stopped        string // the line of a package over its time
	}{
		"passed":                  {stdout: event("pass", "TestA", "") + event("pass", "", ""), result: "pass"},
		"failed":                  {stdout: says("TestA", "a_test.go:3: no") + event("fail", "TestA", "") + event("fail", "", ""), result: "fail", out: "a_test.go:3: no"},
		"failed, then passed":     {stdout: event("fail", "TestA", "") + event("pass", "TestA", "") + event("fail", "", ""), result: "fail"},
		"another test failed":     {stdout: event("pass", "TestA", "") + event("fail", "TestB", "") + event("fail", "", ""), result: "fail"}, // nobody named TestB
		"the build failed":        {stdout: `{"Action":"build-output","ImportPath":"q","Output":"q.go:1:1: no\n"}` + "\n" + event("fail", "", `,"FailedBuild":"q"`), result: "fail", out: "q.go:1:1: no"},
		"TestMain failed":         {stdout: event("pass", "TestA", "") + says("", "exit status 3") + event("fail", "", ""), result: "fail", out: "exit status 3"},
		"the program stopped":     {stdout: says("TestA", "panic: boom") + event("fail", "", ""), result: "fail", out: "panic: boom"},
		"over time":               {stdout: says("TestA", "panic: test timed out after 10m0s") + says("TestA", `\t\tTestA (9m58s)`) + event("fail", "", ""), result: "stopped", stopped: "was stopped after 10m; 1 test had not finished: TestA; then ran TestA for 9m58s"},
		"passed, then over time":  {stdout: event("pass", "TestA", "") + says("TestB", "panic: test timed out after 2s") + event("fail", "", ""), result: "pass", stopped: "each test had finished"},
		"ended early with 0":      {stdout: event("pass", "", ""), result: "skip"},
		"no answer":               {stderr: "go: no such tool", result: "fail", out: "go: no such tool"},
		"skipped":                 {stdout: says("TestA", "    a_test.go:3: no tool") + event("skip", "TestA", "") + event("pass", "", ""), result: "skip", skipped: "=no tool"},
		"a case skipped":          {stdout: says("TestA/b", "a_test.go:3: later") + event("skip", "TestA/b", "") + event("pass", "TestA", "") + event("pass", "", ""), result: "pass", skipped: "/b=later"},
		"a red case, green above": {stdout: event("fail", "TestA/b", "") + event("pass", "TestA", "") + event("fail", "", ""), result: "fail"},
		"a line that is no event": {stdout: "ok\n" + event("pass", "TestA", "") + event("pass", "", ""), result: "pass"},
	} {
		g := new(Report)
		g.Read(sio.Result{Stdout: c.stdout, Stderr: c.stderr})
		g.Named("p", "TestA")
		result, out := g.Of("p", "TestA")
		if result != c.result || !strings.Contains(out, c.out) || result == "pass" && out != "" {
			t.Errorf("%s: %s %q; want %s %q", name, result, out, c.result, c.out)
		}
		var skipped []string
		for id, why := range g.At("p.TestA").Skipped {
			skipped = append(skipped, id+"="+why)
		}
		if got := strings.Join(skipped, " "); got != c.skipped {
			t.Errorf("%s: skipped %q; want %q", name, got, c.skipped)
		}
		if ps := g.Stopped(); (len(ps) == 1) != (c.stopped != "") || c.stopped != "" && !strings.HasSuffix(g.OverTime(ps[0], "p", []string{"TestA"}), c.stopped) {
			t.Errorf("%s: stopped %q %q; want %q", name, ps, g.OverTime("p", "p", []string{"TestA"}), c.stopped)
		}
	}
	g := new(Report) // a fail of a test that the answer names explains the fail of its package
	g.Read(sio.Result{Stdout: event("pass", "TestA", "") + event("fail", "TestB", "") + event("fail", "", "")})
	g.Named("p", "TestB")
	if result, _ := g.Of("p", "TestA"); result != "pass" {
		t.Errorf("beside a named fail: %s; want pass", result)
	}
}
