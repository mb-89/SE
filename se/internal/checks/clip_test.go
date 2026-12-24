package checks

import (
	"slices"
	"strings"
	"testing"

	"se/internal/checks/finds"
	"se/internal/checks/looks"
	"se/internal/checks/trace"
	"se/internal/checks/worktree"
	"se/internal/cli"
	"se/internal/errid"
)

// branch is a project whose requirement F12 has a branch below it: D4 and D5, pump.py and its test. D6 also serves F13, and
// F13 stays in the work.
func branch(f12 string) map[string]string {
	return map[string]string{
		"docs/reqs/F12.md":   "---\nid: F12\nkind: requirement\n" + f12 + "---\n\nIt shines.\n",
		"docs/reqs/F13.md":   "---\nid: F13\nkind: requirement\n---\n\nIt pumps.\n",
		"docs/design/D4.md":  "---\nid: D4\nkind: element\nserves: [F12]\n---\n\nThe lamp.\n",
		"docs/design/D5.md":  "---\nid: D5\nkind: element\nserves: [D4, GONE-1]\n---\n\nThe bulb.\n",
		"docs/design/D7.md":  "---\nid: D7\nkind: element\nserves: [F13]\n---\n\nThe motor.\n",
		"lamp.py":            "# serves: D5\n",
		"motor.py":           "# serves: D7\n",
		"tests/test_lamp.py": "# serves: F12\ndef test_lamp():\n    assert lamp()\n\n\n# serves: F13\ndef test_motor():\n    assert motor()\n",
	}
}

// graphFrom gives the graph of the files.
func graphFrom(fs map[string]string) *trace.Graph {
	var ns []trace.Node
	for p, s := range fs {
		ns = append(ns, trace.NodesOf(p, []byte(s), nil)...)
	}
	return trace.NewGraph(ns)
}

const backlogged = "state: backlogged\nreason: not for the first customer\n"

// F53.b, "Demonstration": the branch of a backlogged item is missing from se trace, se check --trace, the looks and the links
// of trace/current; the rest is there. trace/current names what is clipped.
func TestClipRemovesBranch(t *testing.T) {
	g := graphFrom(branch(backlogged))
	want := []string{"D4", "D5", "F12", "lamp.py", "tests/test_lamp.py::test_lamp"}
	tr := looks.TraceOf(g, nil)
	if !slices.Equal(tr.Clipped, want) {
		t.Errorf("clipped %v; want %v", tr.Clipped, want)
	}
	for _, id := range want {
		if _, there := tr.Links[id]; there {
			t.Errorf("trace/current links %s", id)
		}
	}
	if len(tr.Links["motor.py"]) != 1 || len(tr.Links["tests/test_lamp.py::test_motor"]) != 1 {
		t.Errorf("the rest: %v", tr.Links)
	}
	x := ruleWorld(t, branch(backlogged))
	if a := looks.Trace(x, []string{"F12"}); a.Kind != cli.Done || a.Result != "F12 is in the backlog, and out of the trace; with it: D4, D5, lamp.py, tests/test_lamp.py::test_lamp" {
		t.Errorf("se trace F12: %+v", a)
	}
	if a := looks.Trace(x, []string{"D4"}); a.Result != "D4 is in the backlog, and out of the trace" { // no mark of its own
		t.Errorf("se trace D4: %+v", a)
	}
	a := Check(x, []string{"--trace"}).Result
	for _, id := range []string{"F12", "D4", "D5", "lamp.py", "test_lamp"} {
		if strings.Contains(strings.ReplaceAll(a, "tests/test_lamp.py", ""), id) {
			t.Errorf("se check --trace names %s:\n%s", id, a)
		}
	}
	if got := looks.TraceOf(graphFrom(branch("")), nil).Clipped; len(got) != 0 {
		t.Errorf("nothing is in the backlog: %v", got)
	}
}

// F53.c, "Test": a link from outside into the branch is one error with the agreed text; a link from inside out says nothing,
// also when it names an ID that nobody has.
func TestLinkInIsError(t *testing.T) {
	fs := branch(backlogged)
	fs["docs/design/D6.md"] = "---\nid: D6\nkind: element\nserves: [F13, F12]\n---\n\nThe switch.\n"
	fs["both.py"] = "# serves: D7, D4\n"
	var got []string
	for _, f := range trace.LinksIntoBacklog(graphFrom(fs)) {
		got = append(got, f.Cause+"; "+f.Remedy)
	}
	want := []string{
		"D6 (docs/design/D6.md) traces to F12, which is backlogged; drop the link, backlog D6 too, or unbacklog F12",
		"both.py traces to D4, which is backlogged; drop the link, or unbacklog D4",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if finds.Levels()[string(errid.TraceClipped)] != "error" {
		t.Errorf("the level is %s", finds.Levels()[string(errid.TraceClipped)])
	}
	x := ruleWorld(t, fs)
	tree, err := worktree.Tree(x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Whole(x, "", tree)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(res.of([]string{string(errid.TraceClipped)}).Found); n != 2 {
		t.Errorf("a check of the tree gives %d errors; want 2", n)
	}
}

func TestLinkOutIsIgnored(t *testing.T) {
	if got := trace.LinksIntoBacklog(graphFrom(branch(backlogged))); len(got) != 0 {
		t.Errorf("%+v", got)
	}
}

// F53.e: the parent leaves the backlog, and the child with its own mark stays, with what hangs on it alone.
func TestUnbacklogAParentKeepsTheChild(t *testing.T) {
	fs := branch("")
	fs["docs/design/D5.md"] = strings.Replace(fs["docs/design/D5.md"], "serves:", backlogged+"serves:", 1)
	g := graphFrom(fs)
	if got := g.Clipped; !slices.Equal(got, []string{"D5", "lamp.py"}) {
		t.Errorf("clipped %v", got)
	}
	if _, _, ok := g.Find("D4"); !ok {
		t.Error("D4 is not back")
	}
}

// Items that link in a circle do not stop the clip, and a circle that nothing backlogged holds stays.
func TestClipOfACircle(t *testing.T) {
	item := func(id, on string) string {
		return "---\nid: " + id + "\nkind: element\nserves: [" + on + "]\n---\n\nx\n"
	}
	g := graphFrom(map[string]string{"docs/F12.md": "---\nid: F12\nkind: requirement\n" + backlogged + "---\n",
		"docs/A1.md": item("A1", "A2, F12"), "docs/A2.md": item("A2", "A1"), "docs/B1.md": item("B1", "B2"), "docs/B2.md": item("B2", "B1")})
	if got := g.Clipped; !slices.Equal(got, []string{"F12"}) {
		t.Errorf("clipped %v; want F12 alone: A1 and A2 hold each other", got)
	}
}

// An item that goes into the backlog and comes back is no change of its text: it opens no look.
func TestBacklogAndBackOpensNoLook(t *testing.T) {
	x, write, commit := chain(t)
	mark := func(m string) {
		t.Helper()
		write("docs/reqs/F12.md", branch(m)["docs/reqs/F12.md"])
		write("lamp.py", "# serves: F12\n")
		commit("the mark")
	}
	mark(backlogged)
	pushed(t, x)
	for _, m := range []string{"", backlogged, ""} {
		mark(m)
		if ls, err := looks.Looks(x); err != nil || len(ls) != 0 {
			t.Errorf("mark %q: %v %v", m, ls, err)
		}
	}
}
