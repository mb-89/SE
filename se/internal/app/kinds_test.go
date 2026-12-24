package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/msg"
)

// tools calls each tool, a name with its arguments in JSON, in one session of se mcp, and gives the text of each answer.
func tools(t *testing.T, x doorset.IO, calls ...string) (texts []string) {
	t.Helper()
	var in []string
	for i, c := range calls {
		name, args, _ := strings.Cut(c, " ")
		in = append(in, fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, i+1, name, args))
	}
	code, out, errs := run(x, strings.Join(in, "\n"), "mcp")
	if code != 0 || errs != "" {
		t.Fatalf("se mcp: %d %q", code, errs)
	}
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		var m struct {
			Result struct{ Content []struct{ Text string } }
		}
		if err := json.Unmarshal([]byte(l), &m); err != nil || len(m.Result.Content) == 0 {
			t.Fatalf("%q: %v", l, err)
		}
		texts = append(texts, m.Result.Content[0].Text)
	}
	return texts
}

// A tool of the agent in a folder above several projects is for the one that the call names. With no name the answer has the choices; the
// only one is taken, and said. Each project is opened once for the session.
//
// serves: F10
func TestAToolAboveProjectsIsOfOne(t *testing.T) {
	x, _, opened := aboveWorld(t)
	got := tools(t, x, "se_push {}", `se_push {"project":"bee"}`, `se_push {"project":"bee"}`, `se_push {"project":"gnu"}`)
	for i, want := range []string{"ant, bee, cat", "has no remote", "has no remote", "ant, bee, cat"} {
		if !strings.Contains(got[i], want) || want != "has no remote" && !strings.Contains(got[i], "call the tool again with project: ant") {
			t.Errorf("call %d: %q; want %q", i, got[i], want)
		}
	}
	if tops := opened(); !slices.Equal(tops, []string{"bee"}) {
		t.Errorf("opened %q", tops)
	}
	x, _, opened = aboveWorld(t, "bee", "cat")
	if got := tools(t, x, "se_push {}"); !strings.Contains(got[0], "ant: it is the only project here") || len(opened()) != 1 {
		t.Errorf("one project: %q", got)
	}
}

// A start that is the harness's, an editor's or SE's own says who makes it, and takes no words of a person. What it needs and does not
// have is a refusal.
//
// serves: F8.g
func TestTheStartsOfNoPerson(t *testing.T) {
	x, _ := world(t, true)
	for name, who := range map[string]string{"lsp": "the editor starts it", "mcp": "the harness starts it", "release-run": "se release starts it"} {
		if code, out, _ := run(x, "", name, "-h"); code != 0 || !strings.HasPrefix(out, "usage: se "+name+"\n") || !strings.Contains(out, who) {
			t.Errorf("se %s -h: %d %q", name, code, out)
		}
		if code, out, errs := run(x, "", name, "now"); code != 2 || out != "" || !strings.Contains(errs, "se "+name+" takes no arguments") {
			t.Errorf("se %s now: %d %q %q", name, code, out, errs)
		}
	}
	x.Hub = nil
	if code, _, errs := run(x, "", "release-run"); code != 2 || !strings.Contains(errs, "no hub or no repository in this run; remedy: run se release in the project") {
		t.Errorf("no hub: %d %q", code, errs)
	}
	x.Hub = deaf{}
	if code, _, errs := run(x, "", "release-run"); code != 1 || !strings.Contains(errs, "deaf; remedy: run se release again") {
		t.Errorf("a hub that does not answer: %d %q", code, errs)
	}
}

func (deaf) Close() {}

// The showcase makes its project in the temp folder and starts the agent there, each agent with its own words; the person reads the
// folder first. With no agent and with one that does not start they read what to do.
//
// serves: F1.a
func TestTheShowcaseOfEachAgent(t *testing.T) {
	const folder = "/tmp/se-showcase-20261208-000000"
	for agent, want := range map[string]string{"claude": "claude --agent se:se The project: ", "copilot": "copilot --agent se -i The project: "} {
		x, tree := world(t, false)
		p, there := programs.NewFake(), programs.NewFake()
		p.TeachProgram(agent, func([]string, string) sio.Result { return sio.Result{} })
		there.TeachProgram(agent, func([]string, string) sio.Result { return sio.Result{} })
		x.Programs, x.Temp, x.OS = p, "/tmp", osdoor.NewFake("linux")
		home := x
		x.At = func(dir string) doorset.IO {
			y := home
			if dir == folder {
				y.Files, _ = tree.In(strings.TrimPrefix(dir, "/tmp/"))
				y.Programs = there
			}
			return y
		}
		code, out, errs := run(x, "", "showcase")
		if code != 0 || out != "showcase project: "+folder+"\n" || errs != "" || len(p.Interactives) > 0 || len(there.Interactives) != 1 || !strings.HasPrefix(there.Interactives[0], want) {
			t.Errorf("%s: %d %q %q, it ran %q in the project and %q elsewhere", agent, code, out, errs, there.Interactives, p.Interactives)
		}
	}
	x, _ := world(t, false)
	if code, _, errs := run(x, "", "showcase"); code != 2 || !strings.Contains(errs, "the showcase needs an agent; remedy: install Claude Code or Copilot") {
		t.Errorf("no agent: %d %q", code, errs)
	}
	p := programs.NewFake()
	p.TeachProgram("claude", func([]string, string) sio.Result { return sio.Result{} })
	x.Programs = gone{p}
	if code, _, errs := run(x, "", "showcase"); code != 0 || !strings.Contains(errs, "cannot start claude (it is gone); remedy: cd se-showcase-20261208-000000, then claude --agent se:se") {
		t.Errorf("an agent that does not start: %d %q", code, errs)
	}
}

// gone has agents that answer and do not start.
type gone struct{ *programs.Fake }

func (gone) Interactive(string, []string, io.Reader, io.Writer, io.Writer) (int, error) {
	return 0, errors.New("it is gone")
}

// se hook answers in a process of its own what the daemon answers: the agent gets the state at the start of its session, with the
// settings of the chat that did not come back.
//
// serves: F11.b
func TestAHookInAProcessOfItsOwn(t *testing.T) {
	r := newRestarts(t)
	r.types(r.x, "set component.demo-notes off")
	r.installed()
	r.restart()
	start := `{"hook_event_name": "SessionStart", "session_id": "c1", "cwd": "/w/repo/ch6", "source": "resume"}`
	r.x.At = func(string) doorset.IO { y := r.x; y.Calls = nil; return y }
	r.x.Hub = kept{r.x.Hub}
	if code, out, errs := run(r.x, start, "hook", "SessionStart"); code != 0 || !strings.Contains(out, "git checkout -b <name>") || !strings.Contains(out, "type again: /se:cfg set component.demo-notes off") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

// kept is a hub that stays open after a command.
type kept struct{ sio.Hub }

func (kept) Close() {}

// /se:new has no process of the person: the daemon makes the project, or the repository of a module, and a refusal keeps its remedy.
//
// serves: F4
func TestTheDaemonMakesAProject(t *testing.T) {
	x, tree := world(t, false)
	x.Hub = busOf(t, x)
	answering(t, x)
	p, err := x.Hub.Port(cli.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	ask := func(args map[string]any) string {
		ms, err := p.Call(newName, &msg.Request{Kind: newName, Actor: "person", Proof: cli.ProofTyped, Args: args})
		if err != nil {
			return err.Error()
		}
		return ms[0].(*msg.Answer).Text
	}
	if got := ask(map[string]any{"name": "demo"}); !strings.HasPrefix(got, "new SE project demo") || read(tree, "demo/se.yaml") == "" {
		t.Errorf("%q", got)
	}
	if got := ask(map[string]any{"name": "pump", "kind": "module"}); !strings.HasPrefix(got, "new module repository pump") || !strings.Contains(got, "skills/.gitkeep") {
		t.Errorf("%q", got)
	}
	for _, args := range []map[string]any{{"name": "demo"}, {"name": "No Module", "kind": "module"}} {
		if got := ask(args); strings.HasPrefix(got, "new ") || !strings.Contains(got, "Remedy: se new ") {
			t.Errorf("%v: %q", args, got)
		}
	}
}
