package bridgehead

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// F51.a: a warning comes whole once. The same rule on the same thing again is one line with how often, and another thing is new.
func TestAWarningComesWholeOnce(t *testing.T) {
	say := func(rule, cause string) string {
		return "sentinel rule " + rule + " warns and lets the action through: " + cause + ". Expected: a. Remedy: b."
	}
	const undo = "No undo for this: Git holds no copy of a file outside the project. "
	nested, out := say("shell.nested", "bash -c runs an inline script inside the shell"), undo+say("files.outside", "/x/a.txt is outside the repository")
	told := &Told{}
	for i, c := range []struct{ session, reason, want string }{
		{"s-1", nested, nested},
		{"s-1", nested, "again, 2nd time: shell.nested"},
		{"s-1", nested + "\n" + out, "again, 3rd time: shell.nested\n" + out},
		{"s-1", strings.Replace(out, "a.txt", "b.txt", 1), undo + "again, 2nd time: files.outside in /x"},
		{"s-1", strings.Replace(out, "/x/", "/y/", 1), strings.Replace(out, "/x/", "/y/", 1)},
		{"s-2", nested, nested},
		{"", nested, nested},
		{"s-1", "no warning", "no warning"},
	} {
		if got := told.Short(c.session, c.reason); got != c.want {
			t.Errorf("%d: %q; want %q", i, got, c.want)
		}
	}
	told.Forget("s-1") // a compaction
	if got := told.Short("s-1", nested); got != nested {
		t.Errorf("after a compaction: %q; want it whole", got)
	}
	if got := (*Told)(nil).Short("s-1", nested); got != nested {
		t.Errorf("with nobody who counts: %q", got)
	}
	for n, want := range map[int]string{1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 11: "11th", 12: "12th", 13: "13th", 21: "21st", 112: "112th"} {
		if got := nth(n); got != want {
			t.Errorf("%d: %s", n, got)
		}
	}
}

// F22.b: the calls of one message are one turn, and each warning, refusal and end goes to the log once, with its turn.
func TestTheTurnsOfASession(t *testing.T) {
	told := &Told{}
	const w = "sentinel rule tests.direct warns and lets the action through: go test. Expected: a. Remedy: b."
	for _, e := range []string{"SessionStart", "PreToolUse", "PreToolUse", "PostToolUse", "PostToolUse", "PreToolUse"} {
		told.Begin("s", e)
	}
	told.Short("s", w)
	told.Refused("s", "git.force-push", "git push -f")
	told.Begin("s", "PreToolUse") // after a refusal no answer of the tool comes
	told.Short("s", w)
	told.Forget("s")
	var got []string
	for _, l := range told.Lines("s", "worker") {
		if l.Session != "s" || l.Role != "worker" {
			t.Errorf("%+v", l)
		}
		got = append(got, fmt.Sprint(l.Kind, " ", l.Rule, " ", l.Thing, " ", l.Turn, " ", l.Call))
	}
	want := []string{"warning tests.direct go test 2 3", "refusal git.force-push git push -f 2 3", "warning tests.direct go test 3 4", "end   3 4"}
	if !slices.Equal(got, want) {
		t.Errorf("%q\nwant\n%q", got, want)
	}
	if again := told.Lines("s", ""); len(again) != 0 || told.Turn("s") != 0 {
		t.Errorf("after the end: %+v, turn %d", again, told.Turn("s"))
	}
}
