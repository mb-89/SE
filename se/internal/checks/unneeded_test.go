package checks

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"se/internal/checks/looks"
	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
)

// goneGraph gives the graph of the files where the IDs gone are gone.
func goneGraph(fs map[string]string, gone ...string) *trace.Graph {
	var all []trace.Node
	for p, s := range fs {
		ns := trace.NodesOf(p, []byte(s), nil)
		for i := range ns {
			for _, id := range ns[i].Names() {
				if trace.CanGo(ns[i].Kind) && slices.Contains(gone, id) {
					ns[i].Gone = append(ns[i].Gone, id)
				}
			}
		}
		all = append(all, ns...)
	}
	return trace.NewGraph(all)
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
		got := trace.UnneededLines(trace.NotNeeded(goneGraph(c.fs, "R4", "R5")))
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
		p, _ := w.x.Hub.Port(store.Instance)
		v, err := p.Read(looks.TraceName)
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
		for _, u := range trace.NotNeeded(r.Graph()) {
			out = append(out, u.Node.ID)
		}
		return strings.Join(out, " ")
	}
	if got := left(); got != "tests/test_b.py::test_b" {
		t.Errorf("not needed: %q; want the test of R9, which nobody wrote", got)
	}
	x.Files.(*files.Fake).Delete("docs/need.md")
	if got := left(); got != "tests/test_a.py::test_a tests/test_b.py::test_b" {
		t.Errorf("the need is gone: %q", got)
	}
	x.Hub = kvHub(t)
	if got := left(); got != "" {
		t.Errorf("no index: %q", got)
	}
}
