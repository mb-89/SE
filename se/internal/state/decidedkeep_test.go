package state

import (
	"strings"
	"testing"

	"se/internal/process"
	"se/internal/state/place"
	wstate "se/internal/work/state"
)

// The page of the decisions is one that a person can write in: a new row comes behind the last one, and all else stays byte for
// byte, also when the commit fails and the row goes again. What another hand wrote in between is not written over.
func TestADecisionKeepsTheTextOfAPerson(t *testing.T) {
	s := place.Step{Step: wstate.Step{ID: "s1"}, End: process.EndYes}
	row := func(what string) string { return "| " + what + " | yes | session: |" }
	for name, old := range map[string]string{
		"a text below":   decidedHead + row("one") + "\n\n\nMy words.\n\n\n",
		"no end of line": decidedHead + row("one"),
		"Windows":        strings.ReplaceAll("# mine\n\n"+decidedHead+row("one")+"\n\nMy words.\n", "\n", "\r\n"),
		"no row yet":     decidedHead + "\nMy words.\n",
	} {
		x, tree, _ := project(t, "work")
		p := decidedPath(s)
		_ = tree.Seed(p, []byte(old))
		_, undo, err := decide(x, s, Ending{Said: []Decision{{What: "two", Words: "yes"}}})
		if err != nil {
			t.Fatal(err)
		}
		b, _ := tree.Read(p)
		var rest []string
		added := 0
		for _, l := range strings.SplitAfter(string(b), "\n") {
			if strings.HasPrefix(l, "| two | yes |") {
				added++
				if strings.Contains(old, "\r\n") != strings.HasSuffix(l, "\r\n") {
					t.Errorf("%s: the row ends in %q", name, l[len(l)-2:])
				}
				continue
			}
			rest = append(rest, l)
		}
		if got := strings.Join(rest, ""); added != 1 || strings.TrimSuffix(got, "\n") != strings.TrimSuffix(old, "\n") {
			t.Errorf("%s: %d rows added, and the rest is\n%q\nit was\n%q", name, added, got, old)
		}
		if ds, err := Decided(x, s); err != nil || len(ds) == 0 || ds[len(ds)-1].What != "two" {
			t.Errorf("%s: the decisions are %+v %v", name, ds, err)
		}
		undo()
		if b, _ := tree.Read(p); string(b) != old {
			t.Errorf("%s: taken back, the page is\n%q", name, b)
		}
		_, undo, err = decide(x, s, Ending{Said: []Decision{{What: "two", Words: "yes"}}})
		if err != nil {
			t.Fatal(err)
		}
		_ = tree.Seed(p, []byte("Another hand.\n"))
		undo()
		if b, _ := tree.Read(p); string(b) != "Another hand.\n" {
			t.Errorf("%s: the page of another hand is written over: %q", name, b)
		}
	}
}
