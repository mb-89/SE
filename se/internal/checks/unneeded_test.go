package checks

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/checks/finds"
	"se/internal/checks/looks"
	"se/internal/checks/trace"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
)

func aDesign(id, serves string) string {
	return "---\nid: " + id + "\nkind: element\nserves: [" + serves + "]\n---\n\nText.\n"
}

// F37.d: a requirement goes, and the background names what it leaves: on the hub for the status and /se:next, and in
// se check --trace with the reason. It comes back, and the list is empty. An item in the backlog is not gone.
func TestOrphansAreListed(t *testing.T) {
	const pageAll = "- R1: a day costs at most 15 euros\n- R4: the exit opens\n"
	w := newOwned(t, map[string]string{"docs/requirements.md": pageAll, "docs/design/D1.md": aDesign("D1", "R1"),
		"docs/design/D4.md": aDesign("D4", "R4"), "exit.py": "# serves: D4\nx = 1\n", "tests/test_exit.py": "# serves: R4\ndef test_exit():\n    pass\n",
		"reqs/R8.md": "---\nid: R8\nkind: requirement\nstate: backlogged\n---\n", "late.py": "# serves: R8\n"})
	w.x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { return map[string]string{}, nil }
	orphans := func() string {
		p, _ := w.x.Hub.Port(finds.Instance)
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
		for _, u := range trace.Leftovers(r.Graph()) {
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
