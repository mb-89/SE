package land

import (
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
)

// F53.a: a push of the branch of an issue names each item that it puts into the backlog or takes out, with what leaves with it.
func TestPushNamesTheMark(t *testing.T) {
	const f12, d4 = "---\nid: F12\nkind: requirement\n---\n\nThe lamp dims.\n", "---\nid: D4\nkind: element\nserves: [F12]\n---\n\nThe dimmer.\n"
	parked := strings.Replace(f12, "kind: requirement\n", "kind: requirement\nstate: backlogged\nreason: not for the first customer\n", 1)
	for _, c := range []struct{ name, was, now, want string }{
		{"in", f12, parked, "the backlog changes: F12 goes in, with D4"},
		{"out", parked, f12, "the backlog changes: F12 comes out"},
		{"another reason", parked, strings.Replace(parked, "not for the", "after the", 1), "the backlog changes: F12 has another reason"},
		{"nothing", f12, f12, ""},
	} {
		x, tree, g := world(t)
		x = withIndex(t, x)
		if err := g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		for p, s := range map[string]string{".flow/flow.html": "the flow tool\n", "docs/F12.md": c.was, "docs/D4.md": d4} {
			if err := tree.Seed(p, []byte(s)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := g.CommitAll("the lamp", false); err != nil {
			t.Fatal(err)
		}
		g.InitBare("/far")
		if err := g.AddRemote("origin", "/far"); err != nil {
			t.Fatal(err)
		}
		if err := g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		if err := g.CheckoutNew("work/12"); err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(tree.Seed("docs/F12.md", []byte(c.now)), tree.Seed("a.md", []byte("a page\n"))); err != nil {
			t.Fatal(err)
		}
		if _, err := g.CommitAll("the item", false); err != nil {
			t.Fatal(err)
		}
		x.Hub = indexHub(t, tree, g)
		a := PushWork(x, schema(), "", verify)
		if a.Kind != cli.Done || !strings.Contains(a.Result, c.want) || c.want == "" && strings.Contains(a.Result, "backlog") {
			t.Errorf("%s: %+v; want in it %q", c.name, a, c.want)
		}
	}
}
