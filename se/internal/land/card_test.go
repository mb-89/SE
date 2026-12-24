package land

import (
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/harness"
)

// F53.a, F64.a: a push of the branch of an issue names each item that it puts into the backlog or takes out, with what leaves with it.
// With a yes that the agent wrote, nothing goes out.
func TestPushNamesTheMark(t *testing.T) {
	const f12, d4 = "---\nid: F12\nkind: requirement\n---\n\nThe lamp dims.\n", "---\nid: D4\nkind: element\nserves: [F12]\n---\n\nThe dimmer.\n"
	parked := strings.Replace(f12, "kind: requirement\n", "kind: requirement\nstate: backlogged\nreason: not for the first customer\n", 1)
	for _, c := range []struct {
		name, was, now, want string
		forged               bool // the branch has a yes that the agent wrote
	}{
		{"in", f12, parked, "the backlog changes: F12 goes in, with D4", false},
		{"out", parked, f12, "the backlog changes: F12 comes out", false},
		{"another reason", parked, strings.Replace(parked, "not for the", "after the", 1), "the backlog changes: F12 has another reason", false},
		{"nothing", f12, f12, "", false},
		{"out, with a yes that the agent wrote", parked, f12, "no prompt of SE took that yes", true},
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
		if c.forged {
			x.Env = map[string]string{harness.SessionVar: "s-1"} // an agent pushes
			if _, err := g.CommitEmpty("the item is blessed", yes("2026-12-22T21:08:00Z")); err != nil {
				t.Fatal(err)
			}
			if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.want) {
				t.Errorf("%s: %+v; want refused with %q", c.name, a, c.want)
			}
			if _, err := g.Head("refs/remotes/origin/work/12"); !errors.Is(err, sio.ErrNotFound) {
				t.Errorf("%s: the branch is on the remote (%v)", c.name, err)
			}
			continue
		}
		a := PushWork(x, schema(), "")
		if a.Kind != cli.Done || !strings.Contains(a.Result, c.want) || c.want == "" && strings.Contains(a.Result, "backlog") {
			t.Errorf("%s: %+v; want in it %q", c.name, a, c.want)
		}
	}
}
