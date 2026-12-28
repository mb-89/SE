package checks

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	wstate "se/internal/work/state"
)

// goneGraph gives the graph of the files where the IDs gone are gone.
func goneGraph(fs map[string]string, gone ...string) *graph {
	var all []Node
	for p, s := range fs {
		ns := nodesOf(p, []byte(s), nil)
		for i := range ns {
			for _, id := range ns[i].names() {
				if canGo(ns[i].Kind) && slices.Contains(gone, id) {
					ns[i].Gone = append(ns[i].Gone, id)
				}
			}
		}
		all = append(all, ns...)
	}
	return newGraph(all)
}

func design(id, serves string) string {
	return "---\nid: " + id + "\nkind: element\nserves: [" + serves + "]\n---\n\nText.\n"
}

// F37.d: what is in the list. R4 is gone, and R1 is there.
func TestWhatNothingNeedsAnyMore(t *testing.T) {
	test := func(name, serves string) string {
		return "# serves: " + serves + "\ndef " + name + "():\n    pass\n\n\n"
	}
	for _, c := range []struct {
		name string
		fs   map[string]string
		want string
	}{
		{"down the chain", map[string]string{"d/D4.md": design("D4", "R4"), "fee.py": "# serves: D4\n", "tests/test_f.py": test("test_f", "R4")},
			"D4 (d/D4.md) names R4, which is gone | fee.py names D4, which nothing needs any more | tests/test_f.py names R4, which is gone"},
		{"one live link", map[string]string{"d/D4.md": design("D4", "R4, R1"), "fee.py": "# serves: D4\n"}, ""},
		{"a link to a module or into the backlog", map[string]string{"a.py": "# serves: R4, pump\n", "b.py": "# serves: R4, R8\n"}, ""},
		{"a use of a contract", map[string]string{"a.py": "# serves: R4, C01.u1\n"}, ""},
		{"no link at all", map[string]string{"d/D4.md": "---\nid: D4\nkind: element\n---\n", "fee.py": "x = 1\n"}, ""},
		{"two that name each other", map[string]string{"d/D5.md": design("D5", "D6"), "d/D6.md": design("D6", "D5")}, ""},
		{"a requirement and a use case", map[string]string{"reqs/R9.md": "---\nid: R9\nkind: requirement\nserves: [R4]\n---\n",
			"uc/UC9.md": "---\nid: UC9\nkind: use-case\nserves: [R4]\n---\n"}, ""},
		{"an item of no kind", map[string]string{"m.md": "| ID | Mark | Serves |\n|---|---|---|\n| X1 | one | R4 |\n"}, ""},
		{"a plan", map[string]string{"packages.yaml": "cross_cutting: [R4]\n"}, ""},
		{"one test of a file", map[string]string{"tests/test_f.py": test("test_f", "R1") + test("test_g", "R4")},
			"test_g (tests/test_f.py:6) names R4, which is gone; the file stays"},
		{"every test of a file", map[string]string{"tests/test_f.py": test("test_f", "R4") + test("test_g", "R5")},
			"tests/test_f.py names R4, R5, which are gone"},
		{"a row of a page", map[string]string{"docs/design.md": "# Design\n\nHow it works.\n\n- D7: a pump (serves R4)\n"},
			"D7 (docs/design.md:5) names R4, which is gone; the file stays"},
		{"a part of an item that is gone", map[string]string{"d/D1.md": "---\nid: DEC-1\nkind: element\nserves: [R4]\n---\n\n## DEC-A2 Below\n\nText.\n"},
			"DEC-1 (d/D1.md:7) names R4, which is gone; the file stays"},
	} {
		c.fs["docs/requirements.md"] = "- R1: one\n"
		got := unneededLines(unneeded(goneGraph(c.fs, "R4", "R5")))
		if len(got) > 0 {
			got = got[1:]
		}
		if s := strings.ReplaceAll(strings.TrimSpace(strings.Join(got, "|")), "|  ", " | "); s != c.want {
			t.Errorf("%s\n got  %s\n want %s", c.name, s, c.want)
		}
	}
}

// F37.d: a requirement goes, and the background names what it leaves: on the hub for the status and /se:next, and in
// se check --trace with the reason. It comes back, and the list is empty. An item in the backlog is not gone.
func TestOrphansAreListed(t *testing.T) {
	const pageAll = "- R1: a day costs at most 15 euros\n- R4: the exit opens\n"
	w := newOwned(t, map[string]string{"docs/requirements.md": pageAll, "docs/design/D1.md": design("D1", "R1"),
		"docs/design/D4.md": design("D4", "R4"), "exit.py": "# serves: D4\nx = 1\n", "tests/test_exit.py": "# serves: R4\ndef test_exit():\n    pass\n",
		"reqs/R8.md": "---\nid: R8\nkind: requirement\nstate: backlogged\n---\n", "late.py": "# serves: R8\n"})
	w.x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { return map[string]string{}, nil }
	orphans := func() string {
		p, _ := w.x.Hub.Port(Instance)
		v, err := p.Read(TraceName)
		if err != nil || len(v.Messages) != 1 {
			t.Fatalf("the trace on the hub: %+v %v", v, err)
		}
		return strings.Join(v.Messages[0].(*msg.Trace).Orphans, " ")
	}
	if got := orphans(); got != "" {
		t.Errorf("at the start: %s", got)
	}
	w.edit("docs/requirements.md", "- R1: a day costs at most 15 euros\n")
	if got := orphans(); got != "D4 exit.py tests/test_exit.py::test_exit" {
		t.Errorf("R4 is gone: %q", got)
	}
	const want = `no requirement needs any more:
  D4 (docs/design/D4.md) names R4, which is gone
  exit.py names D4, which nothing needs any more
  tests/test_exit.py names R4, which is gone
`
	a := Check(w.x, []string{"--trace"})
	if a.Kind != cli.Done || !strings.Contains(a.Result, want) {
		t.Errorf("se check --trace\n%s\nwant in it\n%s", a.Result, want)
	}
	alone := w.x
	alone.Hub = nil
	alone = withIndex(t, alone)
	if own := Check(alone, []string{"--trace"}); !strings.Contains(own.Result, want) {
		t.Errorf("this process alone\n%s", own.Result)
	}
	for _, p := range []string{"docs/design/D4.md", "exit.py", "tests/test_exit.py"} {
		if _, err := w.disk().Read(p); err != nil {
			t.Errorf("SE took %s away", p)
		}
	}
	w.edit("docs/requirements.md", pageAll)
	if got := orphans(); got != "" {
		t.Errorf("R4 is back: %s", got)
	}
}

// A small project keeps its requirements in docs/need.md, which gives no node: what serves one of them is needed. With no
// index nothing is gone.
func TestWhatADocumentDefinesIsNeeded(t *testing.T) {
	seed := map[string]string{
		"se.yaml":         "process:\n  size: small\n",
		"docs/need.md":    "# Need\n\n- R1: It counts. Check: run it and see 3.\n",
		"tests/test_a.py": "# serves: R1\ndef test_a():\n    pass\n", "tests/test_b.py": "# serves: R9\ndef test_b():\n    pass\n",
	}
	x := ruleWorld(t, seed)
	left := func() string {
		r := newRun(x)
		var out []string
		for _, u := range unneeded(r.graph()) {
			out = append(out, u.Node.ID)
		}
		return strings.Join(out, " ")
	}
	if got := left(); got != "" {
		t.Errorf("not needed: %q; R9 never was, so its test only lacks a link", got)
	}
	x.Files.(*files.Fake).Delete("docs/need.md")
	if got := left(); got != "tests/test_a.py::test_a" {
		t.Errorf("the need is gone: %q", got)
	}
	x.Hub = kvHub(t)
	if got := left(); got != "" {
		t.Errorf("no index: %q", got)
	}
}

// F37.d, F31.c: what only lacks a link stands apart from what nothing needs any more, nothing stands in both, and S counts each once.
func TestWhatOnlyLacksALinkStandsApart(t *testing.T) {
	const all = "- R1: one\n- R4: the exit opens\n"
	w := newOwned(t, map[string]string{"docs/requirements.md": all, "docs/design/D4.md": design("D4", "R4"), "exit.py": "# serves: D4\n", "tools/clean.py": "x = 1\n",
		"tests/test_a.py": "# serves: R4\ndef test_a():\n    pass\n\n\ndef test_free():\n    pass\n", "a.py": "# serves: R1\n", "modules.yaml": "format: modules/1\nmodule: []\n"})
	w.edit("docs/requirements.md", "- R1: one\n")
	p, _ := w.x.Hub.Port("work")
	v, err := p.Read(TraceName)
	if err != nil || len(v.Messages) != 1 {
		t.Fatal(err, v)
	}
	tr := v.Messages[0].(*msg.Trace)
	free, bare := strings.Join(tr.Orphans, " "), strings.Join(tr.Bare, " ")
	if bare != "tests/test_a.py::test_free tools/clean.py" || !strings.Contains(free, "D4") || !strings.Contains(free, "exit.py") {
		t.Errorf("needed by nothing: %s; without a link: %s", free, bare)
	}
	if n, _ := wstate.Counts(v); n["S"] != len(tr.Orphans)+len(tr.Bare) {
		t.Errorf("S is %v; %s; %s", n["S"], free, bare)
	}
}

// F37.d: an ID that no commit of this branch ever defined was not deleted: a slip of the pen, or a requirement of another branch. In a cut clone
// nobody knows, and SE says so.
func TestAnIDThatNeverWasIsAMissingLink(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/requirements.md": "- R1: one\n- R4: the exit opens\n- R5: it stops. a. at once. b. for good.\n", "docs/design/D4.md": design("D4", "R4"),
		"docs/design/D5.md": design("D5", "R5.b"), "docs/design/D6.md": design("D6", "R5.c"), "docs/design/D8.md": design("D8", "R44"), "docs/design/D9.md": design("D9", "R9")})
	tree, g := x.Files.(*files.Fake), x.VCS.(*vcs.Fake)
	commit := func(p, text string) string {
		t.Helper()
		_ = tree.Seed(p, []byte(text))
		id, err := g.Commit("change "+p, nil, []string{p})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	if err := g.CheckoutNew("other"); err != nil {
		t.Fatal(err)
	}
	commit("docs/more.md", "- R9: of another branch\n")
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	last := commit("docs/requirements.md", "- R1: one\n")
	for name, c := range map[string]struct{ cut, free, says string }{
		"the whole history": {"", "D4 D5", ""},
		"a cut clone":       {last, "", "R4: the history here is cut; git fetch --unshallow tells whether it was deleted"},
	} {
		g.SetCut(c.cut)
		r := newRun(withIndex(t, x))
		var free []string
		g := r.graph()
		for _, u := range unneeded(g) {
			free = append(free, u.Node.ID)
		}
		doubts := r.doubts(g)
		if got := strings.Join(free, " "); got != c.free || !strings.Contains(strings.Join(doubts, "\n"), c.says) || c.says == "" && len(doubts) > 0 {
			t.Errorf("%s: %q, want %q; %q", name, got, c.free, doubts)
		}
	}
}

// What the owner of the findings names follows the files: a requirement that goes from a document of a small project, and one that comes back.
func TestTheOwnerFollowsADocument(t *testing.T) {
	const need = "# Need\n\n- R1: It counts. Check: run it and see 3.\n"
	w := newOwned(t, map[string]string{"se.yaml": "project: {}\nprocess:\n  size: small\n", "docs/need.md": need + "- R4: It stops. Check: run it and see 0.\n",
		"modules.yaml": "format: modules/1\nmodule: []\n", "docs/D4.md": design("D4", "R4"), "fee.py": "# serves: D4\n", "tests/test_a.py": "# serves: R1\ndef test_a():\n    pass\n"})
	free := func() string {
		t.Helper()
		if _, err := Looks(w.x); err != nil { // the look at what changed is done
			t.Fatal(err)
		}
		p, _ := w.x.Hub.Port(Instance)
		v, err := p.Read(TraceName)
		if err != nil || len(v.Messages) != 1 {
			t.Fatal(v, err)
		}
		return strings.Join(v.Messages[0].(*msg.Trace).Orphans, " ")
	}
	if got := free(); got != "" {
		t.Errorf("at the start: %s", got)
	}
	w.edit("docs/need.md", need)
	if got := free(); got != "D4 fee.py" {
		t.Errorf("R4 went: %q", got)
	}
	w.edit("docs/need.md", need+"- R4: It stops. Check: run it and see 0.\n")
	if got := free(); got != "" {
		t.Errorf("and came back: %s", got)
	}
}

// A page of requirements with another name or another form, a record of a decision, and an ID that only another branch had: nothing of it is
// offered for removal.
func TestWhatIsNotGone(t *testing.T) {
	const list = "- R1: one\n- R4: the exit opens\n"
	x := ruleWorld(t, map[string]string{"docs/requirements.md": list, "docs/design/D4.md": design("D4", "R4"), "fee.py": "# serves: R1\n",
		"docs/DEC-1.md": "---\nid: DEC-1\nkind: decision\nserves: [R4]\n---\n"})
	tree := x.Files.(*files.Fake)
	for name, c := range map[string]struct{ page, text, free, says string }{
		"another name":  {"docs/product.md", "# Product\n\n" + list, "", "R4: it stands in docs/product.md, where SE reads no requirement"},
		"another form":  {"docs/requirements.txt", list, "", "R1: it stands in docs/requirements.txt"},
		"a list of two": {"docs/plan.txt", "The exit, R4, is out.\n", "D4 fee.py", ""},
	} {
		tree.Delete("docs/requirements.md")
		_ = tree.Seed(c.page, []byte(c.text))
		r := newRun(withIndex(t, x))
		g := r.graph()
		var free []string
		for _, u := range unneeded(g) {
			free = append(free, u.Node.ID)
		}
		if got := strings.Join(free, " "); got != c.free || !strings.Contains(strings.Join(r.doubts(g), "\n"), c.says) {
			t.Errorf("%s: %q, want %q; %q", name, got, c.free, r.doubts(g))
		}
		tree.Delete(c.page)
	}
}

// The answer of the history holds for the branch that has it.
func TestTheHistoryOfAnotherBranch(t *testing.T) {
	x := ruleWorld(t, map[string]string{"docs/requirements.md": "- R1: one\n"})
	g, tree := x.VCS.(*vcs.Fake), x.Files.(*files.Fake)
	r := newRun(x)
	if err := g.CheckoutNew("a"); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"- R1: one\n- R8: eight\n", "- R1: one\n"} {
		_ = tree.Seed("docs/requirements.md", []byte(text))
		if _, err := g.Commit("change", nil, []string{"docs/requirements.md"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		branch string
		was    bool
	}{{"a", true}, {"main", false}, {"a", true}} {
		if err := g.Checkout(c.branch); err != nil {
			t.Fatal(err)
		}
		if got := r.everWas("R8"); got != c.was {
			t.Errorf("on %s: %v", c.branch, got)
		}
	}
}
