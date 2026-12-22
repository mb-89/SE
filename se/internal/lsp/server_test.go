package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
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

func server(t *testing.T) *Server {
	t.Helper()
	return &Server{Version: "1.2.3", Catalog: func() (msg.Names, []*resolve.Manifest, error) {
		names, err := fakehub.Contracts(t).Checker.Names()
		if err != nil {
			return nil, nil, err
		}
		ms, err := resolve.Load(resolve.Builtin())
		return names, ms, err
	}}
}

// talk sends the messages to a server as an editor does, and gives its answers by ID.
func talk(t *testing.T, s *Server, messages ...string) (map[string]json.RawMessage, error) {
	t.Helper()
	var in, out bytes.Buffer
	for _, m := range messages {
		fmt.Fprintf(&in, "Content-Length: %d\r\n\r\n%s", len(m), m)
	}
	err := s.Serve(&in, &out)
	got := map[string]json.RawMessage{}
	for r := bufio.NewReader(&out); ; {
		b, ferr := frame(r)
		if ferr != nil {
			return got, err
		}
		var a struct {
			ID     json.RawMessage
			Result json.RawMessage
			Error  json.RawMessage
		}
		if err := json.Unmarshal(b, &a); err != nil {
			t.Fatal(err)
		}
		got[string(a.ID)] = append(a.Result, a.Error...)
	}
}

func note(method string, params any) string {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
	return string(b)
}

func ask(id int, method string, params any) string {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	return string(b)
}

// offered opens text, with the mark | at the cursor, as the file at uri, and gives the items for that place.
func offered(t *testing.T, uri, text string) []item {
	t.Helper()
	text, at := place(text)
	doc := map[string]any{"uri": uri, "text": text}
	got, err := talk(t, server(t), note("textDocument/didOpen", map[string]any{"textDocument": doc}),
		ask(1, "textDocument/completion", map[string]any{"textDocument": doc, "position": at}), ask(2, "shutdown", nil), note("exit", nil))
	if err != nil {
		t.Fatal(err)
	}
	var items []item
	if err := json.Unmarshal(got["1"], &items); err != nil || items == nil {
		t.Fatalf("the answer %s: %v; want a list", got["1"], err)
	}
	return items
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
	s := server(t)
	names, ms, err := s.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	want := resolve.Complete(resolve.Project{}, names, ms, "work.status")
	items := offered(t, "file:///w/demo/se.yaml", project)
	if got := labels(items); len(got) == 0 || !slices.Equal(got, want) || !slices.Contains(got, "work/state") {
		t.Fatalf("offered %v; want %v", got, want)
	}
	if r := items[0].TextEdit.Range; r != (span{position{6, 19}, position{6, 24}}) {
		t.Errorf("the value replaces %+v; want the text work/", r)
	}
	link := offered(t, "file:///w/demo/se.yaml", strings.Replace(project, "work.status: work/|", "agent.state: |", 1))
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

// The session: what the server can do, a change of the text, a document that is closed, a request that it does not know,
// a message that is no JSON, and its end.
func TestSession(t *testing.T) {
	empty, at := place(strings.Replace(project, "work/|", "|", 1))
	doc := map[string]any{"uri": "file:///w/se.yaml"}
	complete := func(id int) string {
		return ask(id, "textDocument/completion", map[string]any{"textDocument": doc, "position": at})
	}
	got, err := talk(t, server(t), ask(1, "initialize", map[string]any{}), note("initialized", map[string]any{}),
		note("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": doc["uri"], "text": "project: {}\n"}}), complete(2),
		note("textDocument/didChange", map[string]any{"textDocument": doc, "contentChanges": []any{map[string]any{"text": empty}}}), complete(3),
		note("textDocument/didClose", map[string]any{"textDocument": doc}), complete(4),
		ask(5, "textDocument/hover", map[string]any{}), "{", ask(6, "shutdown", nil), note("exit", nil))
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{"1": `"completionProvider"`, "2": "[]", "3": "work/state", "4": "[]", "5": "-32601", "null": "-32700", "6": "null"} {
		if !strings.Contains(string(got[id]), want) {
			t.Errorf("the answer to %s is %s; want %s in it", id, got[id], want)
		}
	}
	if !strings.Contains(string(got["1"]), `"version":"1.2.3"`) {
		t.Errorf("the server does not name itself: %s", got["1"])
	}
	if _, err := talk(t, server(t), ask(1, "initialize", map[string]any{})); err == nil {
		t.Error("the editor went with no shutdown, and the server says nothing")
	}
	for _, in := range []string{"Content-Length: 9\r\n\r\n{}", "Content-Length: 9", "Content-Type: x\r\n\r\n{}", "Content-Length: -1\r\n\r\n", "Content-Length: 99999999999\r\n\r\n"} {
		if err := server(t).Serve(strings.NewReader(in), &bytes.Buffer{}); err == nil || strings.Contains(err.Error(), "shutdown") {
			t.Errorf("%q: %v; want an error that names the message", in, err)
		}
	}
}
