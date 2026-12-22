package checks

import (
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/io/vcs"
)

// A rule that comes into a project with work in it finds faults that nobody touched. Those that stood there at the last push
// are warnings, and the others stop the push. Each rule at the level error says so with its field places. The rules of
// before stand here: they were there when the projects of today began. A new one does not go onto this list.
func TestANewRuleSparesTheOldPlaces(t *testing.T) {
	before := strings.Fields("des-004 mod-001 tst-002 tst-003 ids-001 se-002")
	for _, r := range fileRules(nil) {
		if l := levels()[r.id]; (l == "error" || l == "critical") && r.places == nil && !slices.Contains(before, r.id) {
			t.Errorf("the rule %s stops a push for what stood in the project before it: give it places (olds.go)", r.id)
		} else if slices.Contains(before, r.id) && r.places != nil {
			t.Errorf("the rule %s has places: take it off the list", r.id)
		}
	}
}

// se-010 is a rule of one line: what the row says is its place, so a row that moves is as old as it was.
func TestStoredFileOldPlaces(t *testing.T) {
	const (
		p    = "docs/raid.md"
		head = "---\nformat: raid/1\n---\n\n| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n"
		old  = "| R1 | risk | Big | 2 | 5 |  |  | person |  |\n"
		good = "| I1 | issue | Gap |  |  |  |  | person |  |\n"
	)
	for name, c := range map[string]struct {
		text, se string
		want     string // the severities, by line
		stops    int    // the findings that stop a push
	}{
		"nothing changed":            {head + old, "{}\n", "warning", 0},
		"a right row above it":       {head + good + old, "{}\n", "warning", 0},
		"in other white space":       {head + strings.ReplaceAll(old, "  |", " |"), "{}\n", "warning", 0},
		"its words changed":          {head + strings.Replace(old, "Big", "Bigger", 1), "{}\n", "error", 1},
		"a new wrong row beside it":  {head + old + "| R2 | risk | New | 9 | 1 |  |  | person |  |\n", "{}\n", "warning error", 1},
		"a new row with the same ID": {head + old + "| R1 | risk | Other | 1 | 1 |  |  | person |  |\n", "{}\n", "warning error", 1},
		"the person set the level":   {head + old, "rule.se-010.level: error\n", "error", 1},
		"it is right now":            {head + good, "{}\n", "", 0},
	} {
		x := ruleWorld(t, map[string]string{p: head + old, "se.yaml": "{}\n"})
		if err := x.VCS.CheckoutNew("work"); err != nil {
			t.Fatal(err)
		}
		_ = x.Files.(*files.Fake).Seed(p, []byte(c.text))
		_ = x.Files.(*files.Fake).Seed("se.yaml", []byte(c.se))
		for _, commit := range []bool{false, true} {
			if _, err := x.VCS.(*vcs.Fake).CommitAll("work", true); commit && err != nil {
				t.Fatal(err)
			}
			res, err := Paths(x, "", []string{p})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range res.of([]string{StoredRule}).Found {
				got = append(got, f.Severity)
			}
			if strings.Join(got, " ") != c.want {
				t.Errorf("%s, committed %v: %q; want %q", name, commit, got, c.want)
			}
		}
		r, err := Blocking(x, []string{p, "se.yaml"})
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, f := range r.Blocking {
			if f.Rule == StoredRule {
				n++
			}
		}
		if n != c.stops {
			t.Errorf("%s: %d findings stop the push; want %d", name, n, c.stops)
		}
	}
}
