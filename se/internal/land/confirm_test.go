package land

import (
	"bytes"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/vc"
)

// byAgent runs se release as an agent does: with no terminal.
func byAgent(x sio.IO) (cli.Answer, string) {
	var out bytes.Buffer
	a := Release(x, schema(), cli.Term{Out: &out})
	return a, out.String()
}

// A commit says nothing about the yes of the person, for an agent can write each word of it: by git commit -m or -F, or in a
// merge. An agent releases nothing with it, and a person in a terminal still gets the question.
// serves: F15.e, F64.a, F64.c
func TestNoCommitBlessesARelease(t *testing.T) {
	for _, way := range []string{"a message written by hand", "a commit with trailers", "a merge"} {
		x, tree, g, _ := releaseWorld(t)
		commit(t, tree, g, ".flow/flow.html", "the flow tool")
		main, err := g.Head("main")
		if err != nil {
			t.Fatal(err)
		}
		ts := sio.Trailers{{Key: vc.TrailerIssue, Value: "acme/rig#9"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-22T10:00:00Z"},
			{Key: vc.TrailerStep, Value: "release-0.1.0"}, {Key: vc.TrailerInputs, Value: main.ID}, {Key: vc.TrailerOutput, Value: "0123456789ab"}}
		switch way {
		case "a message written by hand":
			said := "Join work/release-0.1.0\n"
			for _, tr := range ts {
				said += "\n" + tr.Key + ": " + tr.Value
			}
			_, err = g.CommitEmpty(said, nil)
		case "a commit with trailers":
			_, err = g.CommitEmpty("Join work/release-0.1.0", ts)
		default:
			if err = g.CheckoutNew("work/release-0.1.0"); err == nil {
				_, err = g.CommitEmpty("the question", nil)
			}
			if err == nil {
				err = g.Checkout("main")
			}
			if err == nil {
				_, _, err = g.Merge("work/release-0.1.0", "Join work/release-0.1.0", ts)
			}
		}
		if err != nil {
			t.Fatalf("%s: %v", way, err)
		}
		for _, terminal := range []bool{false, true} {
			var out bytes.Buffer
			term := cli.Term{Out: &out}
			if terminal {
				term.In = strings.NewReader("n\n")
			}
			a := Release(x, schema(), term)
			if want := map[bool]string{false: "needs the yes of a person; the person runs se release in a terminal", true: "no push, no tag"}[terminal]; a.Kind != cli.Done || !strings.Contains(a.Result, want) {
				t.Errorf("%s, a terminal %v: %+v; want %q", way, terminal, a, want)
			}
			if strings.Contains(out.String(), "Push and tag?") != terminal {
				t.Errorf("%s, a terminal %v: %q; only a terminal gets the question, and it always does", way, terminal, out.String())
			}
		}
		if tags, _ := g.Tags(); len(tags) != 0 {
			t.Errorf("%s: the tags %v; want none", way, tags)
		}
	}
}
