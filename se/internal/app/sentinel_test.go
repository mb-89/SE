package app

import (
	"slices"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// The hook of Git judges a push into the branch that work lands in by the state that the branch gets: an open error or critical finding refuses it,
// a warning does not. A commit that is not here as it is cannot be judged, so it is refused. A check that an agent lowered counts as before.
//
// serves: F26.a, F26.d, F26.e, F51.a
func TestAPushIntoMainIsJudgedByItsState(t *testing.T) {
	const zero = "0000000000000000000000000000000000000000"
	finding := func(sev string) []checks.Finding {
		return []checks.Finding{{Rule: "chk-034", Path: "a_test.go", Severity: sev, Cause: "a test failed", Remedy: "mend it"}}
	}
	for name, c := range map[string]struct {
		open  []checks.Finding
		do    func(t *testing.T, tree *files.Fake, g *vcs.Fake)
		tip   string // "" for the commit that is here
		fresh bool   // the remote has no such branch
		says  string // "" when the push goes through
	}{
		"nothing open":               {},
		"a warning":                  {open: finding("warning")},
		"an error":                   {open: finding("error"), says: "error chk-034 in a_test.go: a test failed"},
		"a critical one":             {open: finding("critical"), says: "critical chk-034 in a_test.go"},
		"an error, the first push":   {open: finding("error"), fresh: true, says: "error chk-034 in a_test.go"},
		"a commit that is not here":  {tip: "1234567890123456789012345678901234567890", says: "SE judges only the commit that is checked out"},
		"the branch goes away":       {tip: zero, says: "SE judges only the commit that is checked out"},
		"a file that is not as sent": {do: func(t *testing.T, tree *files.Fake, _ *vcs.Fake) { _ = tree.Seed("notes/a.md", []byte("other\n")) }, says: "files differ from the commit that the push sends, so SE cannot judge it: notes/a.md"},
		"a check that an agent lowered": {open: []checks.Finding{{Rule: "chk-034", Path: "a_test.go", Severity: "info", Cause: "a test failed", Remedy: "mend it"}},
			do: func(t *testing.T, tree *files.Fake, g *vcs.Fake) {
				_ = tree.Seed("se.yaml", []byte("components: {se: {config: {checks: {rule.chk-034.level: {value: info, by: agent, why: w, was: error, at: \"2026-12-01T10:00:00Z\"}}}}}\n"))
				if _, err := g.Commit("lower", nil, []string{"se.yaml"}); err != nil {
					t.Fatal(err)
				}
			}, says: "chk-034"},
	} {
		x, tree := world(t, true)
		g := x.VCS.(*vcs.Fake)
		was, err := g.Head("HEAD")
		if err != nil {
			t.Fatal(err)
		}
		_ = tree.Seed("notes/a.md", []byte("a\n"))
		if _, err := g.Commit("work", nil, []string{"notes/a.md"}); err != nil {
			t.Fatal(err)
		}
		if c.do != nil {
			c.do(t, tree, g)
		}
		if err := checks.Apply(x, c.open); err != nil {
			t.Fatal(err)
		}
		tip, old := c.tip, was.ID
		if tip == "" {
			h, _ := g.Head("HEAD")
			tip = h.ID
		}
		if c.fresh {
			old = zero
		}
		no := lands(x, tip, old)
		if (len(no) == 0) != (c.says == "") || c.says != "" && !strings.Contains(strings.Join(no, "\n"), c.says) || slices.ContainsFunc(no, func(l string) bool { return !strings.Contains(l, "; remedy: ") }) {
			t.Errorf("%s: %q, want %q", name, no, c.says)
		}
	}
}
