package line

import (
	"strings"
	"testing"
)

// V5: the match syntax (git's own options, abbreviations, `*`, order) and `+*`; cases ported from
// TestRead of read_test.go.
func TestMatchSyntax(t *testing.T) {
	for _, c := range []struct {
		match, line string
		want        bool
	}{
		{"git push --no-verify", "git push --no-verify", true},
		{"git push --no-verify", "git push origin HEAD --no-verify", true},
		{"git push --no-verify", "git push --no-verif origin work", true},
		{"git push --no-verify", "git push --no-veri", true},
		{"git push --no-verify", "git push --no-verbose origin work", false},
		{"git push --no-verify", "git push origin work", false},
		{"git push --no-verify", "git -C sub push --no-verify", true},
		{"git push --no-verify", "/usr/bin/git push --no-verify", true},
		{"git push --force", "git push --force-with-lease", false},
		{"git push --force-with-lease", "git push --force-with-lease=main:abc origin main", true},
		{"git push -f", "git push -F", true},
		{"git push +*", "git push origin +main:main", true},
		{"git push +*", "git push origin main", false},
		{"git -c core.hooksPath", "git -c core.hooksPath=/dev/null push origin work", true},
		{"git -c core.hooksPath", "git -c core.hookspath=x commit -m x", true},
		{"git -c core.hooksPath", "git --config-env=core.hooksPath=X push", true},
		{"git -c core.hooksPath", "git -c user.name=x push", false},
		{"git config core.hooksPath *", "git config core.hooksPath /dev/null", true},
		{"git config core.hooksPath *", "git config --local core.hooksPath /dev/null", true},
		{"git config core.hooksPath *", "git config core.hooksPath", false},
		{"git config core.hooksPath *", "git config --get core.hooksPath", false},
		{"git config core.hooksPath *", "git config --unset core.hooksPath", false},
		{"git push --force", "gitk push --force", false},
	} {
		if got, _, _ := Match(c.match, strings.Fields(c.line), nil); got != c.want {
			t.Errorf("Match(%q, %q) = %v; want %v", c.match, c.line, got, c.want)
		}
	}
}

// {args} in the cause and the remedy of an entry is the rest of the command, so that the remedy is what somebody types.
func TestAnEntryNamesTheRestOfTheCommand(t *testing.T) {
	e := Entry{Rule: "r", Match: "tool set", Cause: "not {args} here", Remedy: "other set {args}"}
	got, ok := e.Meets([]string{"tool", "set", "a.b", "two words"}, nil)
	if want := "other set a.b 'two words'"; !ok || got.Remedy != want && got.Remedy != `other set a.b "two words"` || got.Cause == e.Cause {
		t.Errorf("%v %+v; want %s", ok, got, want)
	}
}
