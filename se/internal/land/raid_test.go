package land

import (
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// The register of risks with a right row, one that is wrong, and one more wrong one. All three are typed by hand.
const (
	raidHead = "---\nformat: raid/1\n---\n\n# RAID register\n\n| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n"
	raidGood = "| I1 | issue | Gap |  |  |  |  | person |  |\n"
	raidOld  = "| R1 | risk | Big | 2 | 5 |  |  | person |  |\n"
	raidNew  = "| R2 | risk | Late | 2 | high |  |  | person |  |\n"
)

func putRaid(t *testing.T, tree *files.Fake, g *vcs.Fake, rows string) {
	t.Helper()
	_ = tree.Seed("docs/raid.md", []byte(raidHead+rows))
	if _, err := g.Commit("docs: the risks", nil, []string{"docs/raid.md"}); err != nil {
		t.Fatal(err)
	}
}

// PS2.8 (F44.d): a wrong entry of the register stops a push when it is new, and the refusal says which and where. One that
// stood there at the last push is a warning.
func TestPushAndAWrongRisk(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	putRaid(t, tree, g, raidOld)
	far(t, g)
	if err := g.CheckoutNew("more"); err != nil {
		t.Fatal(err)
	}
	putRaid(t, tree, g, raidGood+raidOld+raidNew)
	before, _ := g.Tip("main")
	a := Push(x, schema())
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, `docs/raid.md:11`) || !strings.Contains(a.Note.Cause, `the entry R2: the column impact is "high"`) ||
		strings.Contains(a.Note.Cause, "R1") {
		t.Errorf("a new wrong risk: %+v; want a refusal that names R2 alone, with its line", a)
	}
	if after, _ := g.Tip("main"); after != before {
		t.Error("the refused push moved main")
	}
	putRaid(t, tree, g, raidGood+raidOld)
	if a := Push(x, schema()); a.Kind != cli.Done || !strings.Contains(a.Result, "1 warning (chk-100") {
		t.Errorf("the old wrong risk: %+v; want a push with one warning", a)
	}
}

// PS2.8 (F44.d): a wrong entry stops a release, also an old one that a push let through. With the sign written, the release
// goes on.
func TestReleaseAndAWrongRisk(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	putRaid(t, tree, g, raidOld)
	a, out := release(x, "y\n")
	if a.Kind != cli.Refusal || strings.Contains(out, "Push and tag?") || !strings.Contains(a.Note.Cause, "docs/raid.md:9") ||
		!strings.Contains(a.Note.Cause, "R1 is a risk with impact 4 or more and has no tripwire") {
		t.Errorf("%+v %q; want a refusal that names R1", a, out)
	}
	if tags, _ := g.Tags(); len(tags) != 0 {
		t.Errorf("tags %v; want none", tags)
	}
	putRaid(t, tree, g, strings.Replace(raidOld, "| 5 |  |", "| 5 | the sign |", 1))
	if a, out := release(x, "y\n"); strings.Contains(a.Note.Cause, "docs/raid.md") || !strings.Contains(out, "Push and tag?") {
		t.Errorf("%+v %q; want no word of the register, and the question", a, out)
	}
}
