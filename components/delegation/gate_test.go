package delegation

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// The real gate asks SE's Python one step: the request's JSON on stdin, the answer's on stdout, what
// the step printed passed on, its warnings to stderr and its `error:` its refusal, word for word.
func TestTheGateAsksSEsPythonOneStepAndPassesItsWordsOn(t *testing.T) {
	var asked []string
	var given string
	run := func(_ context.Context, dir string, argv []string, stdin string) (string, string, int, error) {
		asked, given = argv, stdin
		if strings.Contains(stdin, "refuse") {
			return "", "warning: first\nerror: check: the work template refuses this text:\n  Goal: missing\n", 1, nil
		}
		return `{"held": true, "printed": "Before filing: run it\n"}`, "warning: a finding\n", 0, nil
	}
	var stdout, stderr bytes.Buffer
	gate := pythonGate{root: "/w", se: "/se", run: run, stdout: &stdout, stderr: &stderr}
	answer, err := gate.Ask(context.Background(), "check", O("title", "x"))
	if err != nil || answer.Get("held") != true {
		t.Fatalf("answer %v, %v", answer, err)
	}
	want := []string{"uv", "run", "--no-project", "--python", ">=3.11", "python", "/se/scripts/work_tickets.py", "filing-gate", "--worktree", "/w", "check"}
	if strings.Join(asked, " ") != strings.Join(want, " ") || given != `{"title": "x"}` {
		t.Fatalf("asked %q with %q", asked, given)
	}
	if stdout.String() != "Before filing: run it\n" || stderr.String() != "warning: a finding\n" {
		t.Fatalf("passed on %q and %q", stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	_, err = gate.Ask(context.Background(), "check", O("title", "refuse"))
	if err == nil || err.Error() != "check: the work template refuses this text:\n  Goal: missing" || stderr.String() != "warning: first\n" {
		t.Fatalf("refusal %v, stderr %q", err, stderr.String())
	}
	if _, err := (pythonGate{root: "/w", run: run}).Ask(context.Background(), "check", O()); err == nil {
		t.Fatal("a gate without SE's checkout asked Python")
	}
}

// The command line keeps the words kern's flag set parsed, so positionals stand anywhere, as
// argparse takes them, and `backlog <command>` is one command.
func TestTheVerbTakesFlagsAndPositionalsInAnyOrder(t *testing.T) {
	for _, words := range [][]string{{"--by", "3", "12"}, {"12", "--by", "3"}, {"--by=3", "12"}} {
		a, err := Parse("block", append([]string{"--worktree", "w"}, words...))
		if err != nil || a.Pos("issue") != "12" || a.Int("by") != 3 {
			t.Fatalf("%q: %v %v", words, a, err)
		}
	}
	if _, err := Parse("block", []string{"--worktree", "w", "12"}); err == nil || !strings.Contains(err.Error(), "the following arguments are required: --by") {
		t.Fatalf("a missing flag: %v", err)
	}
	if _, err := Parse("block", []string{"--worktree", "w", "--by", "x", "1"}); err == nil || !strings.Contains(err.Error(), "invalid int value: 'x'") {
		t.Fatalf("a word for a number: %v", err)
	}
	a, err := Parse("file", []string{"--worktree", "w", "--title", "t", "--fields", "f", "--label", "a", "--label", "b", "--blocked-by", "4"})
	if err != nil || strings.Join(a.All("label"), ",") != "a,b" || a.Ints("blocked-by")[0] != 4 {
		t.Fatalf("repeated flags: %v %v", a, err)
	}
	se, rest := seFlag([]string{"--se", "/s", "--worktree", "w"})
	if se != "/s" || strings.Join(rest, " ") != "--worktree w" {
		t.Fatalf("--se: %q %q", se, rest)
	}
}
