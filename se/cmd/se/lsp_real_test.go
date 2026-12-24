package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/testkit/real"
)

// SE_REAL=1: a scripted editor drives the real se lsp, as Neovim or VS Code does (CK6.1, F44.e). It starts the hub, shows a
// finding of a saved file and the faults of a text that is not saved, and clears both. It follows the hub over a kill.
// serves: F44.d, F44.e
func TestRealTheLanguageServer(t *testing.T) {
	r := newFaultRig(t)
	write := func(p, text string) {
		t.Helper()
		f := filepath.Join(r.proj, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r.commit()
	write("docs/a.md", "See [the plan](plan.md).\n")

	real.StopHub(r.pid())
	r.until("the hub ends", 10*time.Second, func() bool { return r.pid() == 0 })

	c := exec.Command(r.se, "lsp", "--stdio")
	c.Env, c.Dir, c.Stderr = r.env, r.proj, os.Stderr
	in, err := c.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	t.Cleanup(func() { _ = in.Close(); _ = c.Process.Kill() })

	say := func(m map[string]any) {
		t.Helper()
		m["jsonrpc"] = "2.0"
		b, _ := json.Marshal(m)
		if _, err := fmt.Fprintf(in, "Content-Length: %d\r\n\r\n%s", len(b), b); err != nil {
			t.Fatal(err)
		}
	}
	type note struct {
		ID     *int
		Method string
		Result json.RawMessage
		Params struct {
			URI         string
			Diagnostics []struct{ Code string }
		}
	}
	heard := make(chan note, 1000)
	go func() {
		defer func() { done <- c.Wait() }()
		for rd := bufio.NewReader(out); ; {
			n := 0
			for {
				l, err := rd.ReadString('\n')
				if err != nil {
					return
				}
				if l = strings.TrimSpace(l); l == "" {
					break
				}
				if v, ok := strings.CutPrefix(l, "Content-Length: "); ok {
					n, _ = strconv.Atoi(v)
				}
			}
			b := make([]byte, n)
			if _, err := io.ReadFull(rd, b); err != nil {
				return
			}
			var m note
			_ = json.Unmarshal(b, &m)
			heard <- m
		}
	}()
	marks := map[string]string{} // the end of a URI -> the codes that the editor shows on it
	until := func(what, file, want string) {
		t.Helper()
		end := time.After(60 * time.Second) // a hang guard
		for marks[file] != want {
			select {
			case m := <-heard:
				if m.Method != "textDocument/publishDiagnostics" {
					continue
				}
				var codes []string
				for _, d := range m.Params.Diagnostics {
					codes = append(codes, d.Code)
				}
				u, _ := url.Parse(m.Params.URI)
				marks[u.Path[strings.LastIndex(u.Path, "/")+1:]] = strings.Join(codes, " ")
			case <-end:
				t.Fatalf("%s: %s shows %q; want %q; all: %v", what, file, marks[file], want, marks)
			}
		}
	}
	top := "file://" + (&url.URL{Path: "/" + strings.TrimPrefix(filepath.ToSlash(r.proj), "/")}).EscapedPath()
	doc := func(method string, version int, text string) {
		t.Helper()
		d := map[string]any{"uri": top + "/docs/F1.md", "version": version, "languageId": "markdown"}
		p := map[string]any{"textDocument": d}
		if method == "didOpen" {
			d["text"] = text
		} else {
			p["contentChanges"] = []map[string]string{{"text": text}}
		}
		say(map[string]any{"method": "textDocument/" + method, "params": p})
	}
	const bad = "---\nid: F1\ntitle: 7\ntemplate: item\n---\n"

	say(map[string]any{"id": 1, "method": "initialize", "params": map[string]any{"workspaceFolders": []map[string]string{{"uri": top, "name": "p"}}}})
	if m := <-heard; m.ID == nil || *m.ID != 1 {
		t.Fatalf("the first message is no answer to initialize: %+v", m)
	}
	say(map[string]any{"method": "initialized", "params": map[string]any{}})
	until("the finding of a saved file, from no hub", "a.md", "chk-030")
	doc("didOpen", 1, bad)
	until("a text that is not saved", "F1.md", "itm-005")
	doc("didChange", 2, "---\nid: [\n---\n")
	until("a text that is no YAML", "F1.md", "itm-003")
	// The editor, the shell and the hook of a session name the same faults of a saved item, one for each field (F44.d, IT10).
	write("docs/F2.md", "---\nid: F2\ntitle: 7\ncolour: red\ntemplate: requirement\nstatus: review\nkind: quality\n"+
		"qualities: ['flexibility: adaptability']\nphases: ['6']\nwhy: It must.\ntraces: [F1]\nfacets: [{verification: {methods: [test], pass: Test}}]\n---\n")
	until("a saved item with a wrong, an unknown and a missing field", "F2.md", "chk-028 itm-007 itm-005 itm-006")
	for door, out := range map[string]string{"the shell": r.run("status", "E"), "the hook": r.post(r.proj, "SessionStart", "", nil)} {
		for _, code := range []string{"itm-005", "itm-006", "itm-007"} {
			if !strings.Contains(out, code) {
				t.Errorf("%s does not name %s of docs/F2.md: %s", door, code, out)
			}
		}
	}
	// A hub that just started can keep a finding open whose file is repaired within about a second. That is a fault of the
	// background check, also with no editor: this test is about the server, so it lets the start pass.
	time.Sleep(3 * time.Second)
	write("docs/a.md", "See no plan.\n")
	until("the saved file is good", "a.md", "")

	kill(t, r.pid())
	write("docs/a.md", "See [the plan](plan.md).\n")
	until("a finding after the hub was killed", "a.md", "chk-030")
	until("the open text after the hub was killed", "F1.md", "itm-003")

	conf := map[string]any{"uri": top + "/se.yaml", "version": 1, "languageId": "yaml", "text": "components:\n  se:\n    connect:\n      work.status: \n"}
	say(map[string]any{"method": "textDocument/didOpen", "params": map[string]any{"textDocument": conf}})
	say(map[string]any{"id": 7, "method": "textDocument/completion", "params": map[string]any{"textDocument": conf, "position": map[string]int{"line": 3, "character": 19}}})
	for m := range heard {
		if m.ID != nil && *m.ID == 7 {
			if !strings.Contains(string(m.Result), `"label":"work/state"`) {
				t.Errorf("no offer of work/state for work.status: %s", m.Result)
			}
			break
		}
	}

	say(map[string]any{"id": 2, "method": "shutdown"})
	say(map[string]any{"method": "exit"})
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("the end of se lsp: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Error("se lsp does not end")
	}
}
