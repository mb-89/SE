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
		{"gh api */merge", "gh api -X PUT repos/o/r/pulls/1/merge", true},
		{"gh api */merge", "gh api repos/o/r/merge/1", false},
		{"curl */page/*/arm*", "curl -d x http://127.0.0.1:5/page/retro/arm?t=1", true},
		{"curl */page/*/arm*", "curl http://127.0.0.1:5/page/retro?t=1", false},
		{"curl */page/*/arm*", "curl http://127.0.0.1:5/arm/page/x", false},
	} {
		if got, _, _ := Match(c.match, strings.Fields(c.line), nil); got != c.want {
			t.Errorf("Match(%q, %q) = %v; want %v", c.match, c.line, got, c.want)
		}
	}
}
