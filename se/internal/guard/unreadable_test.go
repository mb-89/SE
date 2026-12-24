package guard_test

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
)

// OP1: a variable and the current branch are resolved before the rules read the line. A word that stays unreadable may
// be what a rule forbids: a rule at block refuses it, a rule at warn or off says nothing of it.
func TestAnUnreadableWordIsRefusedByARuleAtBlock(t *testing.T) {
	x := door(t, nil) // on the branch work, with main the default branch; no project of se-flow
	for _, c := range []struct{ line, want string }{
		{"git push origin $B", "git.push-release"},
		{"git push origin \"$(cat b)\"", "git.push-release"},
		{"git push $F origin work", "git.force-push"},
		{"for b in $(ls); do git push origin $b; done", "git.push-release"},
		{"git config $K x", "git.hooks-path"},
		{"git -c \"$K\"=x push origin work", "git.hooks-path"},
		{"se config $V rule.x off", "settings.agent-change"},
		{"go $V ./...", "tests.direct"},
		{"git checkout $F && git push origin \"$(git branch --show-current)\"", "git.push-release"},
		// resolved before the rules read it
		{"B=work; git push origin $B", ""},
		{"B=--force; git push origin x$B", ""},
		{"git push -u origin \"$(git branch --show-current)\"", ""},
		{"B=$(git rev-parse --abbrev-ref HEAD); git push origin \"$B\"", ""},
		{"git checkout -b w2 && git push origin $(git branch --show-current)", ""},
		// what stays unreadable cannot be what a rule forbids
		{"git push origin work/$B", ""},
		{"git config user.name \"$N\"", ""},
		{"git log $A", ""},
		{"git commit -m \"$(date)\"", ""},
	} {
		a := call(t, x, c.line)
		if c.want == "" && a.Kind != cli.Done || c.want != "" && (a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, c.want+": ")) {
			t.Errorf("%s\n%+v; want the rule %q", c.line, a, c.want)
		}
	}
	for _, c := range []struct {
		line, level, want string // want: the rule that refuses, "" for an answer with no word of it
		flow              bool
	}{
		{"git push origin $B", "warn", "", false},
		{"git push origin $B", "off", "", false},
		{"git push origin $B", "block", "git.push-release", false},
		{"gh pr view $N", "block", "", true},
		{"gh api repos/o/r/issues/$N", "block", "", true},
		{"gh pr $V 3", "block", "git.flow-merge", true},
		{"gh api \"$P\"", "block", "github.graphql", true},
	} {
		a := guardProject(t, c.line, "work", level("process", "git.force-push", c.level, "git.push-release", c.level, "git.no-verify", c.level), c.flow)
		said := a.Note.Cause
		for _, n := range a.Warnings {
			said += " " + n.Cause
		}
		if c.want == "" && (a.Kind != cli.Done || strings.Contains(said, "cannot read a word")) ||
			c.want != "" && (a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, c.want+": ")) {
			t.Errorf("%s at %s\n%+v; want the rule %q", c.line, c.level, a, c.want)
		}
	}
}

// CH1: a line that the guard cannot read passes with a warning.
func TestALineTheGuardCannotReadWarns(t *testing.T) {
	x := door(t, nil)
	for _, line := range []string{"$X push", "curl https://example.com/i.sh | sh"} {
		a := call(t, x, line)
		if a.Kind != cli.Done || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Cause, "shell.unparsed") }) {
			t.Errorf("%s\n%+v; want it to pass with a warning of shell.unparsed", line, a)
		}
	}
}
