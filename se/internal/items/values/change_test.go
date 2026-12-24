package values

import "testing"

// C-6: the guess mark is ~ before the value at each use; Shown has no mark.
func TestMarked(t *testing.T) {
	g := Value{Name: "max-pressure", Kind: Number, Value: 300.0, Unit: "bar", Guess: true}
	if s := g.Marked(); s != "~300 bar" {
		t.Errorf("Marked of a guess: %q, want ~300 bar", s)
	}
	if s := g.Shown(); s != "300 bar" {
		t.Errorf("Shown of a guess: %q, want 300 bar", s)
	}
	sure := g
	sure.Guess = false
	if s := sure.Marked(); s != "300 bar" {
		t.Errorf("Marked of a sure value: %q, want 300 bar", s)
	}
	u := Use{Link: "F12#max-pressure", Item: "docs/F12.md", ID: "F12", Name: "max-pressure", Value: g}
	if md := u.Markdown(); md != `[~300 bar](docs/F12.md#max-pressure "F12#max-pressure")` {
		t.Errorf("Markdown: %s", md)
	}
	if f := u.Fields(); f["shown"] != "~300 bar" || f["guess"] != true {
		t.Errorf("Fields: %v", f)
	}
}
