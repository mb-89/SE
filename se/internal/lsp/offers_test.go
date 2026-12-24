package lsp

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/msg/wiring"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// project is a se.yaml with a value that somebody writes at |.
const project = `project:
  name: demo
components:
  se:
    connect:
      # the queue
      work.status: work/|
    config: {}
`

// place cuts the mark | out of text and gives its position.
func place(text string) (string, position) {
	before, after, _ := strings.Cut(text, "|")
	lines := strings.Split(before, "\n")
	return before + after, position{Line: len(lines) - 1, Character: units(lines[len(lines)-1])}
}

// names gives the catalog of SE as it is.
func names(t *testing.T) func() (wiring.Names, []*resolve.Manifest, error) {
	return func() (wiring.Names, []*resolve.Manifest, error) {
		names, err := hubkit.Contracts(t).Checker.Names()
		if err != nil {
			return nil, nil, err
		}
		ms, err := resolve.Load(resolve.Builtin())
		return names, ms, err
	}
}

func asks(uri string, at position) string {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 5, "method": "textDocument/completion",
		"params": map[string]any{"textDocument": map[string]string{"uri": uri}, "position": at}})
	return string(b)
}

// answered gives the items in the one answer of r.
func answered(t *testing.T, r reply) []item {
	t.Helper()
	var m struct{ Result []item }
	if len(r.Messages) != 1 || json.Unmarshal(r.Messages[0], &m) != nil || m.Result == nil {
		t.Fatalf("the answer %s; want a list", r.Messages)
	}
	return m.Result
}

// offered opens text, with the mark | at the cursor, as the file at uri, and gives the items for that place.
func offered(t *testing.T, uri, text0 string) []item {
	t.Helper()
	w := newWorld(t, "/w")
	e, _ := w.open("a", "file:///w")
	s, at := place(text0)
	return answered(t, e.post(true, false, text("didOpen", uri, s, 1), asks(uri, at)))
}

func labels(items []item) (out []string) {
	for _, i := range items {
		out = append(out, i.Label)
	}
	return out
}

// T4 of MOD1.14 (F44.e): for a connect: value the editor gets just what resolve.Complete gives for the port, and each
// value takes the place of what stands there.
func TestTheEditorIsOfferedTheValuesOfThePort(t *testing.T) {
	all, ms, err := names(t)()
	if err != nil {
		t.Fatal(err)
	}
	want := resolve.Complete(resolve.Project{}, all, ms, "work.status")
	items := offered(t, "file:///w/demo/se.yaml", project)
	if got := labels(items); len(got) == 0 || !slices.Equal(got, want) || !slices.Contains(got, "work/state") {
		t.Fatalf("offered %v; want %v", got, want)
	}
	if r := items[0].TextEdit.Range; r != (span{position{6, 19}, position{6, 24}}) {
		t.Errorf("the value replaces %+v; want the text work/", r)
	}
	link := offered(t, "file:///w/demo/se.yaml", strings.Replace(project, "work.status: work/|", "agent.status: |", 1))
	if got := labels(link); !slices.Contains(got, "work/state") || !slices.ContainsFunc(got, func(l string) bool { return !strings.Contains(l, "/") }) {
		t.Errorf("a port that reads a state is offered %v; want a name and a link", got)
	}
	for _, i := range link {
		if want := map[bool]string{true: "a standard name", false: "a direct link to the port of another module"}[strings.Contains(i.Label, "/")]; i.Detail != want {
			t.Errorf("%s is told as %q", i.Label, i.Detail)
		}
	}
}

// The value of a port is found in a text that somebody writes, and no other place is one.
func TestWhereAValueStands(t *testing.T) {
	in := func(line string) string { return strings.Replace(project, "work.status: work/|", line, 1) }
	for text, want := range map[string]string{
		in("work.status: |"):                                    "work.status 19-19",
		in("work.status:   |  # why"):                           "work.status 21-21",
		in("work.status: wo|rk/state # why"):                    "work.status 19-29",
		in(`"work.status": 'work/|state'`):                      "work.status 21-33",
		in("a.b: 😀|"):                                           "a.b 11-13",
		in("work.status:|"):                                     "",
		in("work.status: work/state # wh|y"):                    "",
		in("work.sta|tus: work/state"):                          "",
		in("# work.status: |"):                                  "",
		strings.Replace(in("x.y: |"), "se:", "other:", 1):       "",
		strings.Replace(in("x.y: |"), "connect:", "config:", 1): "",
		"work.status: |":                                        "",
		"components:\n  se:\n    connect:\n    - x\n    config:\n      work.status: |\n": "",
		"components:\r\n  se:\r\n    connect:\r\n      a.b: x|\r\n":                      "a.b 11-12",
	} {
		text, at := place(text)
		got := ""
		if key, from, to, ok := connectAt(text, at); ok {
			got = fmt.Sprintf("%s %d-%d", key, from, to)
		}
		if got != want {
			t.Errorf("%q at %+v: %q; want %q", text, at, got, want)
		}
	}
	if _, _, _, ok := connectAt("a: b", position{Line: 7}); ok {
		t.Error("a line after the text has a value")
	}
}

// Another fault in se.yaml, or a text that is no YAML, does not take the offers away. Another file gets none.
func TestOffersStayWhileTheFileIsWrong(t *testing.T) {
	for name, text := range map[string]string{
		"a wrong value beside it": strings.Replace(project, "      # the queue", "      ghost.port: work/state", 1),
		"no YAML":                 project + "x: [\n",
	} {
		if got := offered(t, "file:///w/demo/se.yaml", text); len(got) == 0 {
			t.Errorf("%s: nothing is offered", name)
		}
	}
	if got := offered(t, "file:///w/demo/other.yaml", project); len(got) != 0 {
		t.Errorf("another file: offered %v", labels(got))
	}
}

// The offers follow the text of the editor, and a document that is not open has none. The findings of the daemon go on.
func TestOffersFollowTheText(t *testing.T) {
	w := newWorld(t, "/w")
	e, _ := w.open("a", "file:///w")
	const uri = "file:///w/se.yaml"
	empty, at := place(strings.Replace(project, "work/|", "|", 1))
	if got := answered(t, e.post(true, false, text("didOpen", uri, "project: {}\n", 1), asks(uri, at))); len(got) != 0 {
		t.Errorf("a text with no port: %v", labels(got))
	}
	if got := labels(answered(t, e.post(true, false, text("didChange", uri, empty, 2), asks(uri, at)))); !slices.Contains(got, "work/state") {
		t.Errorf("the text of now: %v", got)
	}
	w.finds("/w", "findings/sentinel", finding("doc-001", "warning", "se.yaml", 1, "a"))
	w.want("a finding beside it", told(e.post(true, false)), uri+": 2 0 doc-001")
	if got := answered(t, e.post(true, false, asks("file:///w/b/se.yaml", at))); len(got) != 0 {
		t.Errorf("a file that is not open: %v", labels(got))
	}
}
