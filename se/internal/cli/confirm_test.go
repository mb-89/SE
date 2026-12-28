package cli_test

import (
	"encoding/json"
	"io"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// The tests of RG1.6: a reserved act from the shell runs only after a person's y at a prompt on a terminal.

// terminal says that every stdin is a terminal; piped says none is.
func terminal(io.Reader) bool { return true }
func piped(io.Reader) bool    { return false }

var projectSetting = []string{"cfg", "set", "guard.git.force-push", "warn", "--project", "--why", "one person works here"} // a wall

// Y2 (card): a reserved act asks y/N; y sends the proof shell prompt, anything else sends nothing. A session
// setting asks nothing.
func TestReservedActNeedsThePrompt(t *testing.T) {
	for _, answer := range []string{"y\n", "yes\n", "n\n", "\n", ""} {
		h := fakehub.New(t, "shell")
		reply, _ := sample(t, "settings")
		yes := answer == "y\n" || answer == "yes\n"
		if yes {
			h.Script(fakehub.Call{Name: "cfg/set", Reply: reply})
		}
		l := cli.Line{Tools: tools(t), Hub: h.Hub(),
			Stdin: strings.NewReader(answer), Terminal: terminal}
		code, out, errs := run(l, projectSetting...)
		h.Done()
		if !strings.HasPrefix(errs, "se: cfg set is a reserved act: ") || !strings.Contains(errs, "Go on? [y/N] ") {
			t.Errorf("%q: stderr %q; want the prompt", answer, errs)
		}
		if !yes {
			if code != 2 || len(h.Made()) != 0 || !strings.Contains(errs, "se: refused: cli-010: the person did not confirm se cfg set") {
				t.Errorf("%q: %d %q %q, %d calls; want a refusal and no call", answer, code, out, errs, len(h.Made()))
			}
			continue
		}
		var sent msg.Request
		if code != 0 || len(h.Made()) != 1 || json.Unmarshal(h.Made()[0].Ask, &sent) != nil || sent.Proof != "shell prompt" ||
			sent.Actor != "person" || sent.Args["scope"] != "project" {
			t.Errorf("%q: %d %q %q; want the ask with the proof shell prompt", answer, code, out, errs)
		}
	}
	h := fakehub.New(t, "shell")
	reply, _ := sample(t, "settings")
	h.Script(fakehub.Call{Name: "cfg/set", Reply: reply})
	l := cli.Line{Tools: tools(t), Hub: h.Hub(),
		Stdin: strings.NewReader(""), Terminal: piped}
	code, _, errs := run(l, "cfg", "set", "rule.chk-001.level", "warn")
	h.Done()
	var sent msg.Request
	if code != 0 || errs != "" || json.Unmarshal(h.Made()[0].Ask, &sent) != nil || sent.Proof != "typed command" {
		t.Errorf("a session setting: %d %q %s; want no prompt and typed command", code, errs, h.Made()[0].Ask)
	}
}

// Y3 (card): piped input is refused before any prompt, even when it holds y; so is a line with no stdin.
func TestPipedInputIsRefused(t *testing.T) {
	for name, l := range map[string]cli.Line{
		"a pipe":                  {Stdin: strings.NewReader("y\n"), Terminal: piped},
		"a terminal of a session": {Stdin: strings.NewReader("y\n"), Terminal: terminal, Caller: func() sio.Caller { return sio.Caller{By: "agent", Within: true} }},
		"no stdin":                {Terminal: terminal},
		"no check":                {Stdin: strings.NewReader("y\n")},
	} {
		h := fakehub.New(t, "shell")
		l.Tools, l.Hub = tools(t), h.Hub()
		var out, errs strings.Builder
		code, _ := l.Run(projectSetting, &out, &errs)
		h.Done()
		if code != 2 || len(h.Made()) != 0 || strings.Contains(errs.String(), "[y/N]") {
			t.Errorf("%s: %d %q %q; want a refusal before any prompt", name, code, out.String(), errs.String())
			continue
		}
		if !strings.HasPrefix(errs.String(), "se: refused: ") || !strings.Contains(errs.String(), "terminal") ||
			!strings.Contains(errs.String(), "; remedy: ") {
			t.Errorf("%s: %q; want a refusal that names the terminal", name, errs.String())
		}
	}
}

// Y4: each example of a request of a shell tool acts exactly when the tool's reserved conditions are met, and a
// tool declares conditions exactly when its request is reserved.
func TestReservedMatchesTheContracts(t *testing.T) {
	var doc struct {
		Requests map[string]struct {
			Reserved bool
			Examples map[string]struct {
				Acts bool
				Ask  struct{ Args json.RawMessage }
			}
		}
	}
	if err := json.Unmarshal(fakehub.ContractsJSON(t), &doc); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, tl := range tools(t).Tools() {
		r, ok := doc.Requests[tl.Request]
		if !ok {
			continue
		}
		if r.Reserved != (len(tl.Reserved) > 0) {
			t.Errorf("%s: the request %s is reserved: %v; the tool declares %d conditions", tl.Name, tl.Request, r.Reserved, len(tl.Reserved))
		}
		for name, ex := range r.Examples {
			n++
			var args map[string]any
			if err := json.Unmarshal(ex.Ask.Args, &args); err != nil {
				t.Fatalf("%s, example %q: %v", tl.Name, name, err)
			}
			if got := tl.ReservedFor(args); got != ex.Acts {
				t.Errorf("%s, example %q: reserved %v, the example acts %v", tl.Name, name, got, ex.Acts)
			}
		}
	}
	if n == 0 {
		t.Fatal("no example")
	}
}

// An agent's call of se in a shell is the agent's, with its chat: SE never takes it for the person's.
func TestAnAgentsShellCallIsTheAgents(t *testing.T) {
	h := fakehub.New(t, "shell")
	reply, _ := sample(t, "settings")
	h.Script(fakehub.Call{Name: "cfg/set", Reply: reply})
	l := cli.Line{Tools: tools(t), Hub: h.Hub(),
		Caller: func() sio.Caller { return sio.Caller{By: "agent", Chat: "c-1"} }}
	run(l, "cfg", "set", "rule.chk-001.level", "warn")
	h.Done()
	var sent msg.Request
	if json.Unmarshal(h.Made()[0].Ask, &sent) != nil || sent.Actor != "agent" || sent.Session != "c-1" {
		t.Errorf("sent %s; want the actor agent and the session c-1", h.Made()[0].Ask)
	}
}

// A question of SE for the person is no refusal: the agent gets its text, and the exit code still says that nothing is
// done. The shell call of an agent meets no y/N prompt, for the owner of the settings asks the person itself.
func TestAQuestionForThePersonIsNoRefusal(t *testing.T) {
	h := fakehub.New(t, "shell")
	h.Script(fakehub.Call{Name: "cfg/set", Reply: json.RawMessage(`{"refused":{"id":"cfg-056","cause":"nothing is changed yet","expectation":"a yes",` +
		`"remedy":"send it.\nSet it?"}}`)})
	l := cli.Line{Tools: tools(t), Hub: h.Hub(), Stdin: strings.NewReader(""), Terminal: piped,
		Caller: func() sio.Caller { return sio.Caller{By: "agent", Chat: "c-1"} }}
	code, out, errs := run(l, projectSetting...)
	h.Done()
	if code != 2 || out != "nothing is changed yet. send it.\nSet it?\n" || errs != "" {
		t.Errorf("%d %q %q; want the question on standard output, and a code that stops the next command", code, out, errs)
	}
	if _, ok := cli.AskLines(io.EOF); ok {
		t.Error("another error is a question")
	}
}

// The request names who asks as the caller does: a shell of a session with no chat is the agent's, and its note has the session that the harness
// names, else "agent".
//
// serves: F64.a
func TestTheRequestNamesTheAgentOfAShell(t *testing.T) {
	for _, c := range []struct {
		starter, session string
		words            []string
	}{
		{"s-1", "", []string{"cfg", "set", "process.outputs", "2.1 = a/", "--project", "--why", "a test"}},
		{"s-1", "s-1", []string{"note", "a text"}},
		{"", "agent", []string{"note", "a text"}},
	} {
		name := map[bool]string{true: "cfg/set", false: "notes/add"}[c.words[0] == "cfg"]
		h := fakehub.New(t, "shell")
		reply, _ := sample(t, map[bool]string{true: "settings", false: "answer"}[c.words[0] == "cfg"])
		h.Script(fakehub.Call{Name: name, Reply: reply})
		l := cli.Line{Tools: tools(t), Hub: h.Hub(), Stdin: strings.NewReader(""), Terminal: piped,
			Caller: func() sio.Caller { return sio.Caller{By: "agent", Within: true} }, Starter: func() string { return c.starter }}
		code, _, errs := run(l, c.words...)
		h.Done()
		var sent msg.Request
		if code != 0 || len(h.Made()) != 1 || json.Unmarshal(h.Made()[0].Ask, &sent) != nil || sent.Actor != "agent" || sent.Session != c.session {
			t.Errorf("%v: %d %q %+v; want the agent and the session %q", c.words, code, errs, sent, c.session)
		}
	}
}
